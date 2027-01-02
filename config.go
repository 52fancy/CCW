package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Config 是进程级配置，全部来自命令行参数。
type Config struct {
	Version    string
	Addr       string
	DataDir    string
	DBPath     string
	ClaudeBin  string
	ClaudeHome string
	AttachDir  string
	PluginDir  string
	TLSCert    string
	TLSKey     string
}

// DefaultDataDir 默认数据目录：~/.config/ccw。
func DefaultDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "ccw")
}

// Options 是命令行参数解析后的原始选项，空值由 LoadConfig 回落到默认值。
type Options struct {
	Addr       string
	DataDir    string
	ClaudeBin  string
	ClaudeHome string
	TLSCert    string
	TLSKey     string
}

// LoadConfig 根据命令行参数构建配置并创建所需目录。
//   - Addr 为空使用 127.0.0.1:18600
//   - DataDir 为空使用 ~/.config/ccw
//   - ClaudeBin 为空使用 PATH 中的 claude
//   - ClaudeHome 为空使用 <数据目录>/claude
//   - TLSCert / TLSKey 同时非空时启用 HTTPS
func LoadConfig(version string, opts Options) Config {
	addr := strings.TrimSpace(opts.Addr)
	if addr == "" {
		addr = "127.0.0.1:18600"
	}
	dataDir := strings.TrimSpace(opts.DataDir)
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	dataDir = ExpandPath(dataDir)
	claudeBin := strings.TrimSpace(opts.ClaudeBin)
	if claudeBin == "" {
		claudeBin = "claude"
	}
	claudeHome := strings.TrimSpace(opts.ClaudeHome)
	if claudeHome == "" {
		claudeHome = filepath.Join(dataDir, "claude")
	}
	claudeHome = ExpandPath(claudeHome)
	tlsCert := ExpandPath(strings.TrimSpace(opts.TLSCert))
	tlsKey := ExpandPath(strings.TrimSpace(opts.TLSKey))

	cfg := Config{
		Version:    version,
		Addr:       addr,
		DataDir:    dataDir,
		DBPath:     filepath.Join(dataDir, "ccw.db"),
		ClaudeBin:  claudeBin,
		ClaudeHome: claudeHome,
		AttachDir:  filepath.Join(dataDir, "attachments"),
		PluginDir:  filepath.Join(dataDir, "plugins"),
		TLSCert:    tlsCert,
		TLSKey:     tlsKey,
	}
	for _, d := range []string{cfg.DataDir, cfg.AttachDir, cfg.PluginDir, cfg.ClaudeHome} {
		_ = os.MkdirAll(d, 0o700)
	}
	return cfg
}

// runningAsRoot 表示当前进程以 root 身份运行（Windows 下 Geteuid 返回 -1，恒为 false）。
// claude CLI 在 root 下禁止使用绕过权限模式（--dangerously-skip-permissions）。
func runningAsRoot() bool {
	return os.Geteuid() == 0
}

const errBypassAsRoot = "当前以 root 身份运行，claude CLI 出于安全原因禁止使用「跳过权限」模式；请改用其它权限模式，或以非 root 用户运行 ccw"

// normalizePermissionMode 把不可用的 bypassPermissions 在 root 下回落到 default，空值回落到 default。
func normalizePermissionMode(mode string) string {
	if mode == "" || (mode == "bypassPermissions" && runningAsRoot()) {
		return "default"
	}
	return mode
}
