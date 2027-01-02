package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ServerConfig 是一条 MCP 服务器配置（stdio 或远程 url 形态原样保存）。
type ServerConfig map[string]any

// ReadServers 读取某个 JSON 文件里的 mcpServers 对象。
func ReadServers(path string) (map[string]ServerConfig, error) {
	out := map[string]ServerConfig{}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		}
		return out, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return out, nil
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return out, err
	}
	if servers, ok := doc["mcpServers"]; ok {
		_ = json.Unmarshal(servers, &out)
	}
	return out, nil
}

// WriteServers 只更新文件里的 mcpServers 字段，保留其余键。
func WriteServers(path string, servers map[string]ServerConfig) error {
	doc := map[string]json.RawMessage{}
	if raw, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(raw))) > 0 {
		_ = json.Unmarshal(raw, &doc)
	}
	b, err := json.Marshal(servers)
	if err != nil {
		return err
	}
	doc["mcpServers"] = b
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func UserConfigPath(claudeHome string) string { return filepath.Join(claudeHome, ".claude.json") }
func ProjectConfigPath(cwd string) string     { return filepath.Join(cwd, ".mcp.json") }

// BuildSessionConfig 为一次会话生成 --mcp-config 文件，返回文件路径。
// disabled：本次会话里被临时停用的服务器名集合。项目级同名覆盖用户级。
func BuildSessionConfig(path, claudeHome, cwd string, disabled map[string]bool) (string, error) {
	user, _ := ReadServers(UserConfigPath(claudeHome))
	project, _ := ReadServers(ProjectConfigPath(cwd))
	merged := map[string]any{}
	for k, v := range user {
		if !disabled[k] {
			merged[k] = v
		}
	}
	for k, v := range project {
		if !disabled[k] {
			merged[k] = v
		}
	}
	doc := map[string]any{"mcpServers": merged}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, b, 0o600)
}
