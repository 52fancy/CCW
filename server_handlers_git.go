package main

import (
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) handleGitAvailable(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, gitAvailable(cwd))
}

func (s *Server) handleGitStatus(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	res, err := gitStatus(cwd)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGitDiff(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		writeErr(w, http.StatusBadRequest, "缺少 path")
		return
	}
	diff, err := gitDiff(cwd, path, r.URL.Query().Get("staged") == "1")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": path, "diff": diff})
}

func (s *Server) handleGitStage(w http.ResponseWriter, r *http.Request) {
	s.gitPathsAction(w, r, gitStage)
}

func (s *Server) handleGitUnstage(w http.ResponseWriter, r *http.Request) {
	s.gitPathsAction(w, r, gitUnstage)
}

func (s *Server) handleGitDiscard(w http.ResponseWriter, r *http.Request) {
	s.gitPathsAction(w, r, gitDiscard)
}

func (s *Server) gitPathsAction(w http.ResponseWriter, r *http.Request, action func(string, []string) error) {
	var req struct {
		Cwd   string   `json:"cwd"`
		Paths []string `json:"paths"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if len(req.Paths) == 0 {
		writeErr(w, http.StatusBadRequest, "缺少 paths")
		return
	}
	for _, p := range req.Paths {
		if strings.HasPrefix(p, "-") || strings.Contains(p, "\x00") {
			writeErr(w, http.StatusBadRequest, "非法路径")
			return
		}
	}
	if err := action(req.Cwd, req.Paths); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	st, _ := gitStatus(req.Cwd)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleGitCommit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd     string `json:"cwd"`
		Message string `json:"message"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	sha, err := gitCommit(req.Cwd, req.Message)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sha": sha})
}

func (s *Server) handleGitBranches(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	list, err := gitBranches(cwd)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"branches": list})
}

func (s *Server) handleGitCheckout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd    string `json:"cwd"`
		Branch string `json:"branch"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if err := gitCheckout(req.Cwd, req.Branch); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGitLog(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := gitLog(cwd, limit)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"commits": list})
}

func (s *Server) handleGitCommitShow(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	hash := r.URL.Query().Get("hash")
	detail, err := gitCommitShow(cwd, hash)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleWorktrees(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	list, err := gitWorktrees(cwd)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"worktrees": list})
}

func (s *Server) handleAddWorktree(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd  string `json:"cwd"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	wt, err := gitAddWorktree(req.Cwd, req.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"worktree": wt})
}

func (s *Server) handleRemoveWorktree(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd  string `json:"cwd"`
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if err := gitRemoveWorktree(req.Cwd, req.Path); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePRList(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, gitPRList(cwd))
}

func (s *Server) handlePRView(w http.ResponseWriter, r *http.Request) {
	cwd, ok := s.requireCwd(w, r)
	if !ok {
		return
	}
	num, _ := strconv.Atoi(r.URL.Query().Get("number"))
	if num <= 0 {
		writeErr(w, http.StatusBadRequest, "无效的 PR 编号")
		return
	}
	detail, err := gitPRView(cwd, num)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePRReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd     string `json:"cwd"`
		Number  int    `json:"number"`
		Event   string `json:"event"`
		Body    string `json:"body"`
		HeadSHA string `json:"headSha"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if err := gitPRReview(req.Cwd, req.Number, req.Event, req.Body, req.HeadSHA); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePRMerge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd     string `json:"cwd"`
		Number  int    `json:"number"`
		Method  string `json:"method"`
		HeadSHA string `json:"headSha"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权")
		return
	}
	if err := gitPRMerge(req.Cwd, req.Number, req.Method, req.HeadSHA); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
