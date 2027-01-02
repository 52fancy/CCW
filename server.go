package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Server 聚合全部依赖并承载 HTTP / WebSocket 路由。
type Server struct {
	cfg   Config
	store *Store
	auth  *AuthService
	hub   *Hub
	mgr   *Manager
	webFS fs.FS
	mux   *http.ServeMux
}

func NewServer(cfg Config, store *Store, authSvc *AuthService, hub *Hub, mgr *Manager, webFS fs.FS) *Server {
	s := &Server{cfg: cfg, store: store, auth: authSvc, hub: hub, mgr: mgr, webFS: webFS, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) routes() {
	// 鉴权
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	s.mux.HandleFunc("GET /api/auth/me", s.handleMe)
	s.mux.HandleFunc("POST /api/auth/setup", s.handleSetup)
	s.mux.HandleFunc("POST /api/auth/password", s.handleChangePassword)

	// 工作区与文件
	s.mux.HandleFunc("GET /api/workspaces", s.handleListWorkspaces)
	s.mux.HandleFunc("POST /api/workspaces", s.handleAddWorkspace)
	s.mux.HandleFunc("DELETE /api/workspaces", s.handleRemoveWorkspace)
	s.mux.HandleFunc("GET /api/fs/tree", s.handleFsTree)
	s.mux.HandleFunc("GET /api/fs/read", s.handleFsRead)
	s.mux.HandleFunc("GET /api/fs/raw", s.handleFsRaw)
	s.mux.HandleFunc("GET /api/fs/browse", s.handleFsBrowse)

	// 对话
	s.mux.HandleFunc("GET /api/conversations", s.handleListConversations)
	s.mux.HandleFunc("POST /api/conversations", s.handleCreateConversation)
	s.mux.HandleFunc("GET /api/conversations/{id}", s.handleGetConversation)
	s.mux.HandleFunc("PATCH /api/conversations/{id}", s.handlePatchConversation)
	s.mux.HandleFunc("DELETE /api/conversations/{id}", s.handleDeleteConversation)
	s.mux.HandleFunc("GET /api/conversations/{id}/timeline", s.handleTimeline)
	s.mux.HandleFunc("POST /api/conversations/{id}/messages", s.handleSendMessage)
	s.mux.HandleFunc("POST /api/conversations/{id}/interrupt", s.handleInterrupt)
	s.mux.HandleFunc("POST /api/conversations/{id}/close", s.handleCloseSession)
	s.mux.HandleFunc("POST /api/conversations/{id}/permission", s.handlePermission)
	s.mux.HandleFunc("POST /api/conversations/{id}/permission-mode", s.handleSetPermissionMode)
	s.mux.HandleFunc("POST /api/conversations/{id}/model", s.handleSetModel)

	// 提供商与模型
	s.mux.HandleFunc("GET /api/providers", s.handleListProviders)
	s.mux.HandleFunc("GET /api/providers/presets", s.handlePresets)
	s.mux.HandleFunc("PUT /api/providers/{id}", s.handleSaveProvider)
	s.mux.HandleFunc("DELETE /api/providers/{id}", s.handleDeleteProvider)
	s.mux.HandleFunc("POST /api/providers/{id}/models/fetch", s.handleFetchModels)

	// Git / PR
	s.mux.HandleFunc("GET /api/git/status", s.handleGitStatus)
	s.mux.HandleFunc("GET /api/git/diff", s.handleGitDiff)
	s.mux.HandleFunc("POST /api/git/stage", s.handleGitStage)
	s.mux.HandleFunc("POST /api/git/unstage", s.handleGitUnstage)
	s.mux.HandleFunc("POST /api/git/discard", s.handleGitDiscard)
	s.mux.HandleFunc("POST /api/git/commit", s.handleGitCommit)
	s.mux.HandleFunc("GET /api/git/branches", s.handleGitBranches)
	s.mux.HandleFunc("POST /api/git/checkout", s.handleGitCheckout)
	s.mux.HandleFunc("GET /api/git/log", s.handleGitLog)
	s.mux.HandleFunc("GET /api/git/commit", s.handleGitCommitShow)
	s.mux.HandleFunc("GET /api/git/available", s.handleGitAvailable)
	s.mux.HandleFunc("GET /api/git/worktrees", s.handleWorktrees)
	s.mux.HandleFunc("POST /api/git/worktrees", s.handleAddWorktree)
	s.mux.HandleFunc("DELETE /api/git/worktrees", s.handleRemoveWorktree)
	s.mux.HandleFunc("GET /api/git/prs", s.handlePRList)
	s.mux.HandleFunc("GET /api/git/pr", s.handlePRView)
	s.mux.HandleFunc("POST /api/git/pr/review", s.handlePRReview)
	s.mux.HandleFunc("POST /api/git/pr/merge", s.handlePRMerge)

	// 附件
	s.mux.HandleFunc("POST /api/attachments", s.handleUploadAttachment)
	s.mux.HandleFunc("GET /api/attachments/{id}", s.handleGetAttachment)

	// 技能
	s.mux.HandleFunc("GET /api/skills", s.handleListSkills)
	s.mux.HandleFunc("PUT /api/skills", s.handleSaveSkill)
	s.mux.HandleFunc("DELETE /api/skills", s.handleDeleteSkill)

	// MCP 管理
	s.mux.HandleFunc("GET /api/mcp", s.handleListMCP)
	s.mux.HandleFunc("POST /api/mcp", s.handleSaveMCP)
	s.mux.HandleFunc("DELETE /api/mcp", s.handleDeleteMCP)
	s.mux.HandleFunc("POST /api/mcp/toggle", s.handleToggleMCP)

	// 插件市场
	s.mux.HandleFunc("GET /api/plugins", s.handleListPlugins)
	s.mux.HandleFunc("POST /api/plugins", s.handleAddPlugin)
	s.mux.HandleFunc("POST /api/plugins/{name}/install", s.handleInstallPlugin)
	s.mux.HandleFunc("POST /api/plugins/{name}/uninstall", s.handleUninstallPlugin)

	// 设置 / 用量 / 系统
	s.mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	s.mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	s.mux.HandleFunc("GET /api/usage", s.handleUsage)
	s.mux.HandleFunc("GET /api/info", s.handleInfo)
	s.mux.HandleFunc("GET /api/ws", s.handleWS)

	// 静态资源（SPA）
	s.mux.HandleFunc("/", s.handleStatic)
}

// Handler 返回带中间件的顶层 handler。
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") && !isPublicPath(r) {
			token := ""
			if c, err := r.Cookie(CookieName); err == nil {
				token = c.Value
			}
			// WebSocket 也允许 ?token=：非浏览器客户端（脚本 / 移动壳）没有 Cookie。
			if token == "" && strings.HasPrefix(r.URL.Path, "/api/ws") {
				token = r.URL.Query().Get("token")
			}
			u, ok := s.auth.Authenticate(token)
			if !ok {
				if strings.HasPrefix(r.URL.Path, "/api/ws") {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				writeErr(w, http.StatusUnauthorized, "未登录或登录已过期")
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), ctxUserKey{}, u))
		}
		s.mux.ServeHTTP(w, r)
	})
}

type ctxUserKey struct{}

func userFrom(r *http.Request) (User, bool) {
	u, ok := r.Context().Value(ctxUserKey{}).(User)
	return u, ok
}

func isPublicPath(r *http.Request) bool {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/auth/login":
		return true
	case r.Method == http.MethodPost && r.URL.Path == "/api/auth/setup":
		return true
	case r.Method == http.MethodGet && r.URL.Path == "/api/auth/me":
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// 响应与通用工具
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20))
	return dec.Decode(v)
}

// requireWorkingDir 校验 cwd 已授权且目录真实存在、是目录；失败时已写响应。
// 用于启动 claude 子进程或需要 chdir 的接口，避免目录失效时报出「fork/exec ...: no such file or directory」这类误导信息。
func (s *Server) requireWorkingDir(w http.ResponseWriter, cwd string) bool {
	if !s.authorizedCwd(cwd) {
		writeErr(w, http.StatusForbidden, "工作区未授权或已移除")
		return false
	}
	if err := checkWorkingDir(cwd); err != nil {
		writeErr(w, http.StatusConflict, "工作目录不存在或不可用："+cwd+"（请调整工作区或新建对话）")
		return false
	}
	return true
}

// authorizedCwd 判断 cwd 是否位于某个已授权工作区（含子目录）。
func (s *Server) authorizedCwd(cwd string) bool {
	if strings.TrimSpace(cwd) == "" {
		return false
	}
	abs, err := absPath(cwd)
	if err != nil {
		return false
	}
	resolved := resolveLinks(abs)
	for _, ws := range s.store.ListWorkspaces() {
		root := resolveLinks(ws.Path)
		if resolved == root || strings.HasPrefix(resolved+sep, root+sep) {
			return true
		}
	}
	return false
}

// requireCwd 从查询参数取 cwd 并校验授权，失败时已写响应。
func (s *Server) requireCwd(w http.ResponseWriter, r *http.Request) (string, bool) {
	cwd := r.URL.Query().Get("cwd")
	if cwd == "" {
		writeErr(w, http.StatusBadRequest, "缺少 cwd 参数")
		return "", false
	}
	if !s.authorizedCwd(cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权："+cwd)
		return "", false
	}
	return cwd, true
}

// handleStatic 提供内嵌的前端产物，SPA 路由回落到 index.html。
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if s.webFS == nil {
		http.Error(w, "frontend not built", http.StatusNotFound)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, http.StatusNotFound, "接口不存在")
		return
	}
	assetPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if assetPath == "" || assetPath == "." {
		assetPath = "index.html"
	}
	if info, err := fs.Stat(s.webFS, assetPath); err != nil || info.IsDir() {
		// 带扩展名的资源缺失要 404，避免把 HTML 当 JS 返回。
		if strings.Contains(path.Base(assetPath), ".") && path.Base(assetPath) != "index.html" {
			http.NotFound(w, r)
			return
		}
		assetPath = "index.html"
	}
	data, err := fs.ReadFile(s.webFS, assetPath)
	if err != nil {
		http.Error(w, "frontend not built", http.StatusNotFound)
		return
	}
	ctype := "text/html; charset=utf-8"
	switch {
	case strings.HasSuffix(assetPath, ".js"):
		ctype = "text/javascript; charset=utf-8"
	case strings.HasSuffix(assetPath, ".css"):
		ctype = "text/css; charset=utf-8"
	case strings.HasSuffix(assetPath, ".svg"):
		ctype = "image/svg+xml"
	case strings.HasSuffix(assetPath, ".png"):
		ctype = "image/png"
	case strings.HasSuffix(assetPath, ".json"):
		ctype = "application/json"
	case strings.HasSuffix(assetPath, ".woff2"):
		ctype = "font/woff2"
	case strings.HasSuffix(assetPath, ".ico"):
		ctype = "image/x-icon"
	}
	w.Header().Set("Content-Type", ctype)
	if assetPath == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	_, _ = w.Write(data)
}
