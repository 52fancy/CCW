package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// 提供商与模型
// ---------------------------------------------------------------------------

func (s *Server) handlePresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"presets": Presets})
}

func (s *Server) handleListProviders(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListProviders()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": list})
}

func validProviderID(id string) bool {
	if id == "" || len(id) > 48 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func (s *Server) handleSaveProvider(w http.ResponseWriter, r *http.Request) {
	id := strings.ToLower(r.PathValue("id"))
	if !validProviderID(id) {
		writeErr(w, http.StatusBadRequest, "提供商 id 只能包含小写字母、数字、- 和 _")
		return
	}
	var req struct {
		Name      string   `json:"name"`
		BaseURL   string   `json:"baseUrl"`
		APIKey    string   `json:"apiKey"`
		AuthStyle string   `json:"authStyle"`
		Models    []string `json:"models"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.BaseURL) == "" {
		writeErr(w, http.StatusBadRequest, "API 地址不能为空")
		return
	}
	old, err := s.store.GetProvider(id)
	if err == nil {
		// apiKey 留空表示不修改
		if req.APIKey == "" {
			req.APIKey = old.APIKey
		}
	}
	if req.Name == "" {
		req.Name = id
	}
	if req.AuthStyle != "bearer" {
		req.AuthStyle = "x-api-key"
	}
	if req.Models == nil {
		req.Models = []string{}
	}
	if old.Models != nil && len(req.Models) == 0 {
		req.Models = old.Models
	}
	p := Provider{ID: id, Name: req.Name, BaseURL: strings.TrimSpace(req.BaseURL), APIKey: req.APIKey, AuthStyle: req.AuthStyle, Models: req.Models, CreatedAt: old.CreatedAt}
	if err := s.store.UpsertProvider(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, _ := s.store.GetProvider(id)
	writeJSON(w, http.StatusOK, map[string]any{"provider": updated})
}

func (s *Server) handleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteProvider(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleFetchModels(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := s.store.GetProvider(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "提供商不存在")
		return
	}
	var req struct {
		BaseURL   string `json:"baseUrl"`
		APIKey    string `json:"apiKey"`
		AuthStyle string `json:"authStyle"`
	}
	_ = decodeJSON(r, &req)
	if strings.TrimSpace(req.BaseURL) != "" {
		p.BaseURL = req.BaseURL
	}
	if strings.TrimSpace(req.APIKey) != "" {
		p.APIKey = req.APIKey
	}
	if req.AuthStyle != "" {
		p.AuthStyle = req.AuthStyle
	}
	models, err := FetchModels(r.Context(), p.BaseURL, p.APIKey, p.AuthStyle)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

// ---------------------------------------------------------------------------
// 设置 / 用量 / 信息
// ---------------------------------------------------------------------------

var settingKeys = map[string]bool{
	"defaultProviderId": true, "defaultModel": true, "defaultEffort": true,
	"defaultPermissionMode": true, "defaultMode": true,
	"maxSessions": true, "idleMinutes": true, "mcpDisabled": true,
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	all := s.store.AllSettings()
	out := map[string]string{}
	for k := range settingKeys {
		if v, ok := all[k]; ok {
			out[k] = v
		}
	}
	// root 下历史上保存的跳过权限默认值不可用，展示时回落为 default
	if runningAsRoot() && out["defaultPermissionMode"] == "bypassPermissions" {
		out["defaultPermissionMode"] = "default"
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": out})
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if runningAsRoot() && req["defaultPermissionMode"] == "bypassPermissions" {
		writeErr(w, http.StatusBadRequest, errBypassAsRoot)
		return
	}
	for k, v := range req {
		if !settingKeys[k] {
			continue
		}
		if err := s.store.SetSetting(k, v); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	s.hub.Broadcast(map[string]any{"type": "settings_changed"})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.UsageSummary())
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	_, claudeErr := exec.LookPath(s.cfg.ClaudeBin)
	writeJSON(w, http.StatusOK, map[string]any{
		"version":         s.cfg.Version,
		"claudeBin":       s.cfg.ClaudeBin,
		"claudeAvailable": claudeErr == nil,
		"dataDir":         s.cfg.DataDir,
		"claudeHome":      s.cfg.ClaudeHome,
		"isRoot":          runningAsRoot(),
	})
}

// ---------------------------------------------------------------------------
// 附件
// ---------------------------------------------------------------------------

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == '\x00' || r < 32 {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

func (s *Server) handleUploadAttachment(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "上传失败：文件过大或表单无效")
		return
	}
	convID := strings.TrimSpace(r.FormValue("conversationId"))
	if convID != "" {
		conv, err := s.store.GetConversation(convID)
		if err != nil {
			writeErr(w, http.StatusNotFound, "对话不存在")
			return
		}
		if !s.requireWorkingDir(w, conv.Cwd) {
			return
		}
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "缺少 file 字段")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "读取上传内容失败")
		return
	}
	sum := sha256.Sum256(data)
	sha256Hex := hex.EncodeToString(sum[:])
	name := sanitizeFileName(header.Filename)
	id := newUUID()
	dir := filepath.Join(s.cfg.AttachDir, sha256Hex[:2])
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	dst := filepath.Join(dir, sha256Hex+"_"+name)
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}
	att := Attachment{ID: id, Name: name, Mime: mimeType, Size: int64(len(data)), Path: dst, SHA256: sha256Hex, ConversationID: convID, CreatedAt: NowMillis()}
	if err := s.store.InsertAttachment(att); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": att.ID, "name": att.Name, "mime": att.Mime, "size": att.Size})
}

func (s *Server) handleGetAttachment(w http.ResponseWriter, r *http.Request) {
	a, err := s.store.GetAttachment(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "附件不存在")
		return
	}
	data, err := os.ReadFile(a.Path)
	if err != nil {
		writeErr(w, http.StatusNotFound, "附件文件已丢失")
		return
	}
	w.Header().Set("Content-Type", a.Mime)
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(data)
}

// ---------------------------------------------------------------------------
// 技能
// ---------------------------------------------------------------------------

func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	cwd := r.URL.Query().Get("cwd")
	if cwd != "" && !s.authorizedCwd(cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": ListSkills(s.cfg.ClaudeHome, cwd)})
}

func (s *Server) handleSaveSkill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Scope   string `json:"scope"`
		Cwd     string `json:"cwd"`
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Scope == "project" && !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	sk, err := SaveSkill(s.cfg.ClaudeHome, req.Cwd, req.Scope, req.Name, req.Content)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skill": sk})
}

func (s *Server) handleDeleteSkill(w http.ResponseWriter, r *http.Request) {
	scope, cwd, name := r.URL.Query().Get("scope"), r.URL.Query().Get("cwd"), r.URL.Query().Get("name")
	if scope == "project" && !s.authorizedCwd(cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if err := DeleteSkill(s.cfg.ClaudeHome, cwd, scope, name); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---------------------------------------------------------------------------
// MCP 管理
// ---------------------------------------------------------------------------

func (s *Server) handleListMCP(w http.ResponseWriter, r *http.Request) {
	cwd := r.URL.Query().Get("cwd")
	if cwd != "" && !s.authorizedCwd(cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	user, _ := ReadServers(UserConfigPath(s.cfg.ClaudeHome))
	project := map[string]ServerConfig{}
	if cwd != "" {
		project, _ = ReadServers(ProjectConfigPath(cwd))
	}
	disabled := []string{}
	if raw := s.store.GetSetting("mcpDisabled", ""); raw != "" {
		_ = json.Unmarshal([]byte(raw), &disabled)
	}
	projectPath := ""
	if cwd != "" {
		projectPath = ProjectConfigPath(cwd)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": user, "project": project,
		"disabled":    disabled,
		"userPath":    UserConfigPath(s.cfg.ClaudeHome),
		"projectPath": projectPath,
	})
}

// mcpConfigPath 解析 MCP 配置的 scope 与路径；失败时返回 HTTP 状态码与错误信息。
func (s *Server) mcpConfigPath(scope, cwd string) (string, int, string) {
	switch scope {
	case "user":
		return UserConfigPath(s.cfg.ClaudeHome), 0, ""
	case "project":
		if !s.authorizedCwd(cwd) {
			return "", http.StatusForbidden, "目录未授权"
		}
		return ProjectConfigPath(cwd), 0, ""
	default:
		return "", http.StatusBadRequest, "scope 只能是 user 或 project"
	}
}

func (s *Server) handleSaveMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Scope  string          `json:"scope"`
		Cwd    string          `json:"cwd"`
		Name   string          `json:"name"`
		Config json.RawMessage `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || strings.ContainsAny(name, " \t\n\"'") {
		writeErr(w, http.StatusBadRequest, "名称不能为空且不能含空白或引号")
		return
	}
	var cfg ServerConfig
	if err := json.Unmarshal(req.Config, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "config 必须是 JSON 对象")
		return
	}
	path, status, msg := s.mcpConfigPath(req.Scope, req.Cwd)
	if msg != "" {
		writeErr(w, status, msg)
		return
	}
	servers, _ := ReadServers(path)
	servers[name] = cfg
	if err := WriteServers(path, servers); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDeleteMCP(w http.ResponseWriter, r *http.Request) {
	scope, cwd, name := r.URL.Query().Get("scope"), r.URL.Query().Get("cwd"), r.URL.Query().Get("name")
	path, status, msg := s.mcpConfigPath(scope, cwd)
	if msg != "" {
		writeErr(w, status, msg)
		return
	}
	servers, _ := ReadServers(path)
	delete(servers, name)
	if err := WriteServers(path, servers); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleToggleMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Disabled bool   `json:"disabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	names := []string{}
	if raw := s.store.GetSetting("mcpDisabled", ""); raw != "" {
		_ = json.Unmarshal([]byte(raw), &names)
	}
	set := map[string]bool{}
	for _, n := range names {
		set[n] = true
	}
	if req.Disabled {
		set[req.Name] = true
	} else {
		delete(set, req.Name)
	}
	out := []string{}
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	b, _ := json.Marshal(out)
	_ = s.store.SetSetting("mcpDisabled", string(b))
	writeJSON(w, http.StatusOK, map[string]any{"disabled": out})
}

// ---------------------------------------------------------------------------
// 插件市场
// ---------------------------------------------------------------------------

func validPluginName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return name != "." && name != ".."
}

func validRepoURL(u string) bool {
	u = strings.TrimSpace(u)
	return strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "ssh://") || strings.HasPrefix(u, "git@")
}

func (s *Server) handleListPlugins(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListPlugins()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugins": list})
}

func (s *Server) handleAddPlugin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Repo        string `json:"repo"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !validPluginName(req.Name) {
		writeErr(w, http.StatusBadRequest, "插件名只能包含字母、数字、- _ .")
		return
	}
	if !validRepoURL(req.Repo) {
		writeErr(w, http.StatusBadRequest, "仓库地址必须为 http(s) 或 git 地址")
		return
	}
	p := Plugin{Name: req.Name, Repo: strings.TrimSpace(req.Repo), Description: req.Description}
	if err := s.store.UpsertPlugin(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugin": p})
}

func (s *Server) handleInstallPlugin(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	p, err := s.store.GetPlugin(name)
	if err != nil {
		writeErr(w, http.StatusNotFound, "插件不存在")
		return
	}
	if p.Installed {
		writeJSON(w, http.StatusOK, map[string]any{"plugin": p})
		return
	}
	dir := filepath.Join(s.cfg.PluginDir, name)
	_ = os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", p.Repo, dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(dir)
		writeErr(w, http.StatusBadGateway, "克隆仓库失败："+strings.TrimSpace(stderr.String()))
		return
	}
	p.Installed = true
	p.Path = dir
	p.InstalledAt = NowMillis()
	if err := s.store.UpsertPlugin(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugin": p})
}

func (s *Server) handleUninstallPlugin(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	p, err := s.store.GetPlugin(name)
	if err != nil {
		writeErr(w, http.StatusNotFound, "插件不存在")
		return
	}
	if p.Path != "" {
		abs, _ := filepath.Abs(p.Path)
		base, _ := filepath.Abs(s.cfg.PluginDir)
		if rel, err := filepath.Rel(base, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, "..") && rel != "." {
			_ = os.RemoveAll(abs)
		}
	}
	p.Installed = false
	p.Path = ""
	p.InstalledAt = 0
	if err := s.store.UpsertPlugin(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugin": p})
}
