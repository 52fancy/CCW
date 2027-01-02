package main

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

// sessionCookie 构造会话 Cookie；token 为空时用于清除（MaxAge=-1）。
func sessionCookie(r *http.Request, token string, expires time.Time) *http.Cookie {
	c := &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
	}
	if token == "" {
		c.MaxAge = -1
	}
	return c
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, sessionCookie(r, token, expires))
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, sessionCookie(r, "", time.Unix(0, 0)))
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	token, user, err := s.auth.Login(req.Username, req.Password)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	s.setSessionCookie(w, r, token, time.Now().Add(sessionTTL))
	writeJSON(w, http.StatusOK, map[string]any{"username": user.Username})
}

// handleSetup 首次使用时的管理员初始化：仅在没有任何账号时允许调用一次。
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	token, user, err := s.auth.Setup(req.Username, req.Password)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrAlreadySetup) {
			status = http.StatusConflict
		}
		writeErr(w, status, err.Error())
		return
	}
	s.setSessionCookie(w, r, token, time.Now().Add(sessionTTL))
	writeJSON(w, http.StatusOK, map[string]any{"username": user.Username})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil {
		s.auth.Logout(c.Value)
	}
	clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	token := ""
	if c, err := r.Cookie(CookieName); err == nil {
		token = c.Value
	}
	u, ok := s.auth.Authenticate(token)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"authenticated": false,
			"needsSetup":    s.auth.NeedsSetup(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"needsSetup":    false,
		"username":      u.Username,
		"version":       s.cfg.Version,
		"dataDir":       s.cfg.DataDir,
		"claudeBin":     s.cfg.ClaudeBin,
		"isRoot":        runningAsRoot(),
	})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r)
	var req struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.auth.ChangePassword(u.ID, req.Current, req.Next); err != nil {
		status := http.StatusBadRequest
		if err.Error() == ErrInvalidCredentials.Error() {
			status = http.StatusUnauthorized
		}
		writeErr(w, status, err.Error())
		return
	}
	// 其它会话全部失效，当前浏览器重新登录更安全。
	if c, err := r.Cookie(CookieName); err == nil {
		s.auth.Logout(c.Value)
	}
	clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "relogin": true})
}
