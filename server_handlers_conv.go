package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// sanitizeConv 返回对外展示的对话：root 下不可用的「跳过权限」统一显示为 default。
func sanitizeConv(c Conversation) Conversation {
	c.PermissionMode = normalizePermissionMode(c.PermissionMode)
	return c
}

// respondConversation 写出最新对话并广播 conversation_updated。
func (s *Server) respondConversation(w http.ResponseWriter, id string) {
	updated, _ := s.store.GetConversation(id)
	updated = sanitizeConv(updated)
	s.hub.Broadcast(map[string]any{"type": "conversation_updated", "conversation": updated})
	writeJSON(w, http.StatusOK, map[string]any{"conversation": updated})
}

// applyModelSwitch 处理模型选择变更：仅模型变化时走 set_model 控制请求；
// 推理档位或提供商变化需要关闭进程，下一条消息以同一会话 ID --resume 重开。
func (s *Server) applyModelSwitch(id string, providerChanged, modelChanged, effortChanged bool, model string) {
	restart := effortChanged || providerChanged
	if modelChanged && !restart {
		_ = s.mgr.SetModel(id, model)
	}
	if restart && s.mgr.IsRunning(id) {
		s.mgr.CloseSession(id)
	}
}

func (s *Server) handleListConversations(w http.ResponseWriter, r *http.Request) {
	includeArchived := r.URL.Query().Get("archived") == "1"
	list, err := s.store.ListConversations(includeArchived)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range list {
		list[i] = sanitizeConv(list[i])
	}
	states := map[string]string{}
	for _, c := range list {
		states[c.ID] = s.mgr.State(c.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": list, "states": states})
}

func (s *Server) handleCreateConversation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cwd            string `json:"cwd"`
		Title          string `json:"title"`
		ProviderID     string `json:"providerId"`
		Model          string `json:"model"`
		Effort         string `json:"effort"`
		Mode           string `json:"mode"`
		PermissionMode string `json:"permissionMode"`
		ContextWindow  int    `json:"contextWindow"`
		MaxOutput      int    `json:"maxOutput"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !s.authorizedCwd(req.Cwd) {
		writeErr(w, http.StatusForbidden, "目录未授权，请先添加工作区")
		return
	}
	now := NowMillis()
	conv := Conversation{
		ID: newUUID(), Title: strings.TrimSpace(req.Title), Cwd: req.Cwd,
		ProviderID: req.ProviderID, Model: req.Model, Effort: req.Effort,
		ContextWindow: req.ContextWindow, MaxOutput: req.MaxOutput,
		Mode:           req.Mode,
		PermissionMode: req.PermissionMode,
		CreatedAt:      now, UpdatedAt: now, LastMessageAt: now,
	}
	if conv.Mode == "" {
		conv.Mode = s.store.GetSetting("defaultMode", "standard")
	}
	if conv.PermissionMode == "" {
		conv.PermissionMode = s.store.GetSetting("defaultPermissionMode", "default")
	}
	conv = sanitizeConv(conv)
	if conv.ProviderID == "" {
		conv.ProviderID = s.store.GetSetting("defaultProviderId", "")
	}
	if conv.Model == "" {
		conv.Model = s.store.GetSetting("defaultModel", "")
	}
	if conv.Effort == "" {
		conv.Effort = s.store.GetSetting("defaultEffort", "")
	}
	if err := s.store.CreateConversation(conv); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.hub.Broadcast(map[string]any{"type": "conversations_changed"})
	writeJSON(w, http.StatusOK, map[string]any{"conversation": conv})
}

func (s *Server) handleGetConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	conv, err := s.store.GetConversation(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "对话不存在")
		return
	}
	conv = sanitizeConv(conv)
	msgs, _ := s.store.ListMessages(id)
	if msgs == nil {
		msgs = []Message{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"conversation": conv,
		"messages":     msgs,
		"state":        s.mgr.State(id),
		"pending":      s.mgr.Pending(id),
	})
}

func (s *Server) handlePatchConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	conv, err := s.store.GetConversation(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "对话不存在")
		return
	}
	var req struct {
		Title          *string `json:"title"`
		Archived       *bool   `json:"archived"`
		Pinned         *bool   `json:"pinned"`
		ProviderID     *string `json:"providerId"`
		Model          *string `json:"model"`
		Effort         *string `json:"effort"`
		PermissionMode *string `json:"permissionMode"`
		ContextWindow  *int    `json:"contextWindow"`
		MaxOutput      *int    `json:"maxOutput"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	fields := map[string]any{}
	if req.Title != nil {
		fields["title"] = strings.TrimSpace(*req.Title)
	}
	if req.Archived != nil {
		fields["archived"] = boolInt(*req.Archived)
	}
	if req.Pinned != nil {
		fields["pinned"] = boolInt(*req.Pinned)
	}
	if req.ProviderID != nil {
		fields["provider_id"] = *req.ProviderID
	}
	if req.Model != nil {
		fields["model"] = *req.Model
	}
	if req.Effort != nil {
		fields["effort"] = *req.Effort
	}
	if req.ContextWindow != nil {
		fields["context_window"] = *req.ContextWindow
	}
	if req.MaxOutput != nil {
		fields["max_output"] = *req.MaxOutput
	}
	if len(fields) > 0 {
		if err := s.store.UpdateConversation(id, fields); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if req.PermissionMode != nil {
		if err := s.mgr.SetPermissionMode(id, *req.PermissionMode); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	effortChanged := req.Effort != nil && *req.Effort != conv.Effort
	providerChanged := req.ProviderID != nil && *req.ProviderID != conv.ProviderID
	modelChanged := req.Model != nil && *req.Model != conv.Model
	model := conv.Model
	if req.Model != nil {
		model = *req.Model
	}
	s.applyModelSwitch(id, providerChanged, modelChanged, effortChanged, model)
	s.respondConversation(w, id)
}

func (s *Server) handleDeleteConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mgr.CloseSession(id)
	attachmentIDSet := map[string]bool{}
	if attachmentIDs, err := s.store.ConversationAttachmentIDs(id); err == nil {
		for _, attachmentID := range attachmentIDs {
			attachmentIDSet[attachmentID] = true
		}
	}
	if boundIDs, err := s.store.ConversationBoundAttachmentIDs(id); err == nil {
		for _, attachmentID := range boundIDs {
			attachmentIDSet[attachmentID] = true
		}
	}
	if err := s.store.DeleteConversation(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	// 删除该会话生成的 MCP 配置。
	if id != "" && id != "." && id != ".." && filepath.Base(id) == id {
		_ = os.Remove(filepath.Join(s.cfg.DataDir, "mcp", id+".json"))
	}
	// 清理仅被该对话引用的附件（数据库记录；磁盘文件无其他引用时一并删除）。
	for attachmentID := range attachmentIDSet {
		if ref, err := s.store.AttachmentReferenced(attachmentID); err != nil || ref {
			continue
		}
		attachment, err := s.store.GetAttachment(attachmentID)
		if err != nil {
			continue
		}
		if err := s.store.DeleteAttachment(attachmentID); err != nil {
			continue
		}
		if n, err := s.store.CountAttachmentsByPath(attachment.Path); err == nil && n == 0 {
			_ = os.Remove(attachment.Path)
			_ = os.Remove(filepath.Dir(attachment.Path))
		}
	}
	// 同时删掉 claude 托管家目录下的转录（含子代理目录）。
	projDir := filepath.Join(s.cfg.ClaudeHome, ".claude", "projects")
	if entries, err := os.ReadDir(projDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			target := filepath.Join(projDir, e.Name(), id+".jsonl")
			if _, err := os.Stat(target); err == nil {
				_ = os.Remove(target)
				_ = os.RemoveAll(filepath.Join(projDir, e.Name(), id))
			}
		}
	}
	s.hub.Broadcast(map[string]any{"type": "conversations_changed"})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTimeline(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.GetConversation(id); err != nil {
		writeErr(w, http.StatusNotFound, "对话不存在")
		return
	}
	msgs, err := s.store.ListMessages(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"turns": BuildTimeline(msgs)})
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	conv, err := s.store.GetConversation(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "对话不存在")
		return
	}
	if !s.requireWorkingDir(w, conv.Cwd) {
		return
	}
	var req struct {
		Text        string   `json:"text"`
		Attachments []string `json:"attachments"`
		Priority    string   `json:"priority"` // "" | "now"
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Priority != "" && req.Priority != "now" && req.Priority != "later" {
		writeErr(w, http.StatusBadRequest, "priority 只能是 now / later")
		return
	}
	msg, err := s.mgr.Send(id, req.Text, req.Attachments, req.Priority)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": msg, "state": s.mgr.State(id)})
}

func (s *Server) handleInterrupt(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Interrupt(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleCloseSession(w http.ResponseWriter, r *http.Request) {
	s.mgr.CloseSession(r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePermission(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		RequestID          string          `json:"requestId"`
		Behavior           string          `json:"behavior"` // allow | deny
		Message            string          `json:"message"`
		UpdatedInput       json.RawMessage `json:"updatedInput"`
		UpdatedPermissions json.RawMessage `json:"updatedPermissions"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.RequestID == "" || (req.Behavior != "allow" && req.Behavior != "deny") {
		writeErr(w, http.StatusBadRequest, "缺少 requestId 或 behavior 非法")
		return
	}
	if err := s.mgr.ReplyPermission(id, req.RequestID, req.Behavior, req.Message, req.UpdatedInput, req.UpdatedPermissions); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleSetPermissionMode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Mode string `json:"mode"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.mgr.SetPermissionMode(id, req.Mode); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.respondConversation(w, id)
}

func (s *Server) handleSetModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	conv, err := s.store.GetConversation(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "对话不存在")
		return
	}
	var req struct {
		ProviderID    *string `json:"providerId"`
		Model         *string `json:"model"`
		Effort        *string `json:"effort"`
		ContextWindow *int    `json:"contextWindow"`
		MaxOutput     *int    `json:"maxOutput"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	fields := map[string]any{}
	if req.ProviderID != nil && *req.ProviderID != conv.ProviderID {
		fields["provider_id"] = *req.ProviderID
	}
	if req.Model != nil {
		fields["model"] = *req.Model
	}
	if req.Effort != nil {
		fields["effort"] = *req.Effort
	}
	if req.ContextWindow != nil {
		fields["context_window"] = *req.ContextWindow
	}
	if req.MaxOutput != nil {
		fields["max_output"] = *req.MaxOutput
	}
	if len(fields) > 0 {
		if err := s.store.UpdateConversation(id, fields); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	providerChanged := req.ProviderID != nil && *req.ProviderID != conv.ProviderID
	modelChanged := req.Model != nil && *req.Model != conv.Model
	effortChanged := req.Effort != nil && *req.Effort != conv.Effort
	model := conv.Model
	if req.Model != nil {
		model = *req.Model
	}
	s.applyModelSwitch(id, providerChanged, modelChanged, effortChanged, model)
	s.respondConversation(w, id)
}
