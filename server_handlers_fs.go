package main

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (s *Server) handleListWorkspaces(w http.ResponseWriter, r *http.Request) {
	list := s.store.ListWorkspaces()
	if list == nil {
		list = []Workspace{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": list})
}

func (s *Server) handleAddWorkspace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	p := strings.TrimSpace(req.Path)
	if p == "" {
		writeErr(w, http.StatusBadRequest, "目录不能为空")
		return
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "路径无效")
		return
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		writeErr(w, http.StatusBadRequest, "目录不存在："+abs)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = filepath.Base(abs)
	}
	if err := s.store.AddWorkspace(abs, name); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": s.store.ListWorkspaces()})
}

func (s *Server) handleRemoveWorkspace(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSpace(r.URL.Query().Get("path"))
	if p == "" {
		writeErr(w, http.StatusBadRequest, "缺少 path")
		return
	}
	if err := s.store.RemoveWorkspace(p); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspaces": s.store.ListWorkspaces()})
}

// handleFsBrowse 给「添加工作区」提供一个只列目录的服务器端浏览器。
func (s *Server) handleFsBrowse(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSpace(r.URL.Query().Get("path"))
	if p == "" {
		if home, err := os.UserHomeDir(); err == nil {
			p = home
		} else {
			p = "."
		}
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "路径无效")
		return
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		writeErr(w, http.StatusBadRequest, "目录不存在")
		return
	}
	entries, _ := os.ReadDir(abs)
	dirs := []map[string]any{}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dirs = append(dirs, map[string]any{"name": e.Name(), "path": filepath.Join(abs, e.Name())})
	}
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i]["name"].(string)) < strings.ToLower(dirs[j]["name"].(string))
	})
	parent := filepath.Dir(abs)
	if parent == abs {
		parent = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": abs, "parent": parent, "dirs": dirs})
}

func (s *Server) handleFsTree(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	rel := r.URL.Query().Get("path")
	hidden := r.URL.Query().Get("hidden") == "1"
	entries, err := ListDir(cwd, rel, hidden)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": rel, "entries": entries})
}

func (s *Server) handleFsRead(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	rel := r.URL.Query().Get("path")
	res, err := ReadTextFile(cwd, rel)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path": rel, "content": res.Content, "size": res.Size, "truncated": res.Truncated,
		"binary": res.Binary, "mtime": res.MTime, "kind": FileKind(rel),
	})
}

func (s *Server) handleFsRaw(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	rel := r.URL.Query().Get("path")
	target, mime, err := RawFile(cwd, rel)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := os.ReadFile(target)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "读取失败")
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'")
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}
