package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Preset 是预置的 Anthropic 兼容提供商。
type Preset struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BaseURL   string `json:"baseUrl"`
	AuthStyle string `json:"authStyle"`
	Region    string `json:"region"` // cn | global
}

// Presets 内置 23 家预置提供商（仅收录 Anthropic 兼容端点）。
var Presets = []Preset{
	{ID: "anthropic", Name: "Anthropic", BaseURL: "https://api.anthropic.com", AuthStyle: "x-api-key", Region: "global"},
	{ID: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "moonshot", Name: "Moonshot AI (Kimi)", BaseURL: "https://api.moonshot.cn/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "qwen", Name: "通义千问 (Qwen)", BaseURL: "https://dashscope.aliyuncs.com/api/v2/apps/claude-code-proxy", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "minimax", Name: "MiniMax", BaseURL: "https://api.minimaxi.com/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "xiaomi", Name: "小米 MiMo", BaseURL: "https://api.xiaomimimo.com/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "zai", Name: "Z.AI", BaseURL: "https://api.z.ai/api/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "bigmodel", Name: "智谱 BigModel", BaseURL: "https://open.bigmodel.cn/api/anthropic", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "siliconflow", Name: "硅基流动 SiliconFlow", BaseURL: "https://api.siliconflow.cn", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "stepfun", Name: "阶跃星辰 StepFun", BaseURL: "https://api.stepfun.com/v1", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "baichuan", Name: "百川智能 Baichuan", BaseURL: "https://api.baichuan-ai.com/v1", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "hunyuan", Name: "腾讯混元 Hunyuan", BaseURL: "https://api.hunyuan.cloud.tencent.com/v1", AuthStyle: "bearer", Region: "cn"},
	{ID: "qianfan", Name: "百度千帆 Qianfan", BaseURL: "https://qianfan.baidubce.com/v1", AuthStyle: "bearer", Region: "cn"},
	{ID: "spark", Name: "讯飞星火 Spark", BaseURL: "https://spark-api-open.xf-yun.com/v1", AuthStyle: "bearer", Region: "cn"},
	{ID: "sensenova", Name: "商汤日日新 SenseNova", BaseURL: "https://api.sensenova.cn/compatible-mode/v1", AuthStyle: "bearer", Region: "cn"},
	{ID: "openrouter", Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", AuthStyle: "bearer", Region: "global"},
	{ID: "vercel", Name: "Vercel AI Gateway", BaseURL: "https://ai-gateway.vercel.sh", AuthStyle: "bearer", Region: "global"},
	{ID: "cloudflare", Name: "Cloudflare AI Gateway", BaseURL: "https://gateway.ai.cloudflare.com/v1", AuthStyle: "bearer", Region: "global"},
	{ID: "copilot", Name: "GitHub Copilot", BaseURL: "https://api.githubcopilot.com", AuthStyle: "bearer", Region: "global"},
	{ID: "fireworks", Name: "Fireworks AI", BaseURL: "https://api.fireworks.ai/inference/anthropic", AuthStyle: "bearer", Region: "global"},
	{ID: "opencode", Name: "OpenCode Zen", BaseURL: "https://opencode.ai/zen/v1", AuthStyle: "bearer", Region: "global"},
	{ID: "anyrouter", Name: "AnyRouter 中转", BaseURL: "https://anyrouter.top", AuthStyle: "x-api-key", Region: "cn"},
	{ID: "aihubmix", Name: "AiHubMix", BaseURL: "https://aihubmix.com", AuthStyle: "x-api-key", Region: "cn"},
}

// Model 是拉取到的模型条目。
type Model struct {
	ID            string `json:"id"`
	Name          string `json:"name,omitempty"`
	ContextWindow int    `json:"contextWindow,omitempty"`
	MaxOutput     int    `json:"maxOutput,omitempty"`
}

// rootURL 剥掉尾部斜杠与 /v1 —— 对话地址与列表地址都从这里拼。
func rootURL(base string) string {
	r := strings.TrimRight(strings.TrimSpace(base), "/")
	r = strings.TrimSuffix(r, "/v1")
	r = strings.TrimRight(r, "/")
	return r
}

func authHeaders(style, apiKey string) map[string]string {
	h := map[string]string{"anthropic-version": "2023-06-01"}
	if style == "bearer" {
		h["Authorization"] = "Bearer " + apiKey
	} else {
		h["x-api-key"] = apiKey
	}
	return h
}

// FetchModels 拉取 {root}/v1/models?limit=1000；401 时自动换另一种鉴权头重试一次。
func FetchModels(ctx context.Context, baseURL, apiKey, authStyle string) ([]Model, error) {
	root := rootURL(baseURL)
	if root == "" {
		return nil, fmt.Errorf("API 地址为空")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("缺少 API 密钥")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	try := func(style string) ([]Model, int, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/v1/models?limit=1000", nil)
		if err != nil {
			return nil, 0, err
		}
		for k, v := range authHeaders(style, apiKey) {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, 0, err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, resp.StatusCode, nil
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, resp.StatusCode, fmt.Errorf("上游返回 %d：%s", resp.StatusCode, snippet(body, 200))
		}
		var doc struct {
			Data []struct {
				ID          string `json:"id"`
				DisplayName string `json:"display_name"`
				ContextLen  int    `json:"context_length"`
				ContextWin  int    `json:"context_window"`
				MaxOutput   int    `json:"max_output_tokens"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, resp.StatusCode, fmt.Errorf("解析模型列表失败：%w", err)
		}
		out := make([]Model, 0, len(doc.Data))
		for _, d := range doc.Data {
			if d.ID == "" {
				continue
			}
			m := Model{ID: d.ID, Name: d.DisplayName}
			if d.ContextWin > 0 {
				m.ContextWindow = d.ContextWin
			} else if d.ContextLen > 0 {
				m.ContextWindow = d.ContextLen
			}
			m.MaxOutput = d.MaxOutput
			out = append(out, m)
		}
		return out, resp.StatusCode, nil
	}
	other := "bearer"
	if authStyle == "bearer" {
		other = "x-api-key"
	}
	models, code, err := try(authStyle)
	if err != nil {
		return nil, err
	}
	if code == http.StatusUnauthorized {
		models, _, err = try(other)
		if err != nil {
			return nil, err
		}
		if models == nil {
			return nil, fmt.Errorf("鉴权失败（401）：请检查 API 密钥与认证方式")
		}
	}
	return models, nil
}

func snippet(b []byte, n int) string {
	s := strings.TrimSpace(string(b))
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
