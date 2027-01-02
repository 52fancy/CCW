package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Command 构造 claude 进程。
//
// Windows 上 npm 全局安装的 claude 是 claude.cmd 批处理，CreateProcess 不能直接执行它，
// 必须经 cmd.exe /d /s /c 包装；否则会报“不是有效的 Win32 应用程序”。
func Command(o StartOptions) *exec.Cmd {
	args := BuildArgs(o)
	if runtime.GOOS == "windows" {
		ext := strings.ToLower(filepath.Ext(o.Bin))
		if ext == ".cmd" || ext == ".bat" {
			var inner strings.Builder
			inner.WriteString(quoteCmdArg(o.Bin))
			for _, a := range args {
				inner.WriteByte(' ')
				inner.WriteString(quoteCmdArg(a))
			}
			// /s 让 cmd 去掉最外层引号后按原样解析，内部引号由我们自己控制。
			cmdline := `cmd.exe /d /s /c "` + inner.String() + `"`
			return newCmdExe(cmdline)
		}
	}
	return exec.Command(o.Bin, args...)
}

func quoteCmdArg(a string) string {
	if a == "" {
		return `""`
	}
	if !strings.ContainsAny(a, " \t\r\n\"&|<>^()%!") {
		return a
	}
	return `"` + strings.ReplaceAll(a, `"`, `\"`) + `"`
}

// StartOptions 描述一次 claude 进程启动。
type StartOptions struct {
	Bin             string
	Cwd             string
	Home            string
	SessionID       string
	Resume          bool
	Model           string
	Effort          string
	PermissionMode  string
	MCPConfigPath   string
	AddDirs         []string
	PluginDirs      []string
	SkipPermissions bool
	EnvVars         map[string]string // 额外注入（ANTHROPIC_*、上下文/输出上限等）
}

// BuildArgs 组装 claude 命令行参数（不含程序名）。
//
// 关键点：--permission-prompt-tool stdio 必须带，否则需要审批的工具会被 fail-closed 静默拒绝，
// can_use_tool 控制请求永远不会到达前端。
func BuildArgs(o StartOptions) []string {
	args := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--permission-prompt-tool", "stdio",
		"--include-partial-messages",
	}
	// root 下 claude CLI 禁止绕过权限：不传能力开关，权限模式也回落为 default
	if o.SkipPermissions && !runningAsRoot() {
		args = append(args, "--allow-dangerously-skip-permissions")
	}
	if o.Model != "" {
		args = append(args, "--model", o.Model)
	}
	if o.Effort != "" {
		args = append(args, "--effort", o.Effort)
	}
	mode := o.PermissionMode
	if mode == "bypassPermissions" && runningAsRoot() {
		mode = "default"
	}
	if mode != "" {
		args = append(args, "--permission-mode", mode)
	}
	if o.Resume {
		args = append(args, "--resume", o.SessionID)
	} else if o.SessionID != "" {
		args = append(args, "--session-id", o.SessionID)
	}
	if o.MCPConfigPath != "" {
		args = append(args, "--mcp-config", o.MCPConfigPath, "--strict-mcp-config")
	}
	for _, d := range o.AddDirs {
		if d != "" {
			args = append(args, "--add-dir", d)
		}
	}
	for _, d := range o.PluginDirs {
		if d != "" {
			args = append(args, "--plugin-dir", d)
		}
	}
	return args
}

// strippedEnvKeys 是从继承环境里剔除的变量：
//   - CLAUDECODE / CLAUDE_CODE_ENTRYPOINT：避免子进程以为自己在嵌套会话里；
//   - CLAUDE_CODE_* 里的模型/重试类参数会被本应用重新精确注入；
//   - ANTHROPIC_* 凭据一律由提供商设置决定：继承来的官方 key 不能泄漏给第三方中转地址。
var strippedEnvKeys = map[string]bool{
	"CLAUDECODE":                         true,
	"CLAUDE_CODE_ENTRYPOINT":             true,
	"CLAUDE_CODE_SSE_PORT":               true,
	"CLAUDE_CODE_SUBAGENT_MODEL":         true,
	"CLAUDE_CODE_MAX_RETRIES":            true,
	"CLAUDE_CODE_MAX_OUTPUT_TOKENS":      true,
	"CLAUDE_CODE_MAX_CONTEXT_TOKENS":     true,
	"ANTHROPIC_API_KEY":                  true,
	"ANTHROPIC_AUTH_TOKEN":               true,
	"ANTHROPIC_BASE_URL":                 true,
	"ANTHROPIC_MODEL":                    true,
	"ANTHROPIC_DEFAULT_OPUS_MODEL":       true,
	"ANTHROPIC_DEFAULT_SONNET_MODEL":     true,
	"ANTHROPIC_DEFAULT_HAIKU_MODEL":      true,
	"ANTHROPIC_SMALL_FAST_MODEL":         true,
	"CLAUDE_BYTE_STREAM_IDLE_TIMEOUT_MS": true,
	"CLAUDE_CODE_NO_MODEL_FALLBACK":      true,
	"HOME":                               true,
	"USERPROFILE":                        true,
	"PWD":                                true,
}

// BuildEnv 构造子进程环境：继承变量剔除后追加应用注入项。
func BuildEnv(inherited []string, home, cwd string, extra map[string]string) []string {
	out := make([]string, 0, len(inherited)+len(extra)+4)
	for _, kv := range inherited {
		k, _, ok := strings.Cut(kv, "=")
		if !ok || strippedEnvKeys[k] {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "HOME="+home)
	if runtime.GOOS == "windows" {
		out = append(out, "USERPROFILE="+home)
	}
	out = append(out, "PWD="+cwd)
	for k, v := range extra {
		out = append(out, k+"="+v)
	}
	return out
}

// ExpandPath 展开 ~ 并转绝对路径；空字符串返回空字符串。
func ExpandPath(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[1:])
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}
