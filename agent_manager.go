package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

// Manager 管理全部对话的 claude 会话（懒启动、按对话隔离、退出可重开）。
type Manager struct {
	store      *Store
	hub        *Hub
	dataDir    string
	claudeHome string
	claudeBin  string
	mu         sync.Mutex
	sessions   map[string]*Session
}

func NewManager(store *Store, hub *Hub, dataDir, claudeHome, claudeBin string) *Manager {
	return &Manager{store: store, hub: hub, dataDir: dataDir, claudeHome: claudeHome, claudeBin: claudeBin, sessions: map[string]*Session{}}
}

// providerEnv 根据对话绑定的提供商计算注入给 claude 的环境变量。
func (m *Manager) providerEnv(conv Conversation) map[string]string {
	env := map[string]string{}
	providerID := conv.ProviderID
	if providerID == "" {
		providerID = m.store.GetSetting("defaultProviderId", "")
	}
	model := conv.Model
	if model == "" {
		model = m.store.GetSetting("defaultModel", "")
	}
	if providerID != "" {
		if p, err := m.store.GetProvider(providerID); err == nil {
			base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
			if base != "" {
				env["ANTHROPIC_BASE_URL"] = base
			}
			if p.APIKey != "" {
				if p.AuthStyle == "bearer" {
					env["ANTHROPIC_AUTH_TOKEN"] = p.APIKey
				} else {
					env["ANTHROPIC_API_KEY"] = p.APIKey
				}
			}
		}
	}
	if model != "" {
		env["ANTHROPIC_MODEL"] = model
		env["ANTHROPIC_DEFAULT_OPUS_MODEL"] = model
		env["ANTHROPIC_DEFAULT_SONNET_MODEL"] = model
		env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] = model
	}
	if conv.MaxOutput > 0 {
		env["CLAUDE_CODE_MAX_OUTPUT_TOKENS"] = fmt.Sprintf("%d", conv.MaxOutput)
	}
	if conv.ContextWindow > 0 {
		env["CLAUDE_CODE_MAX_CONTEXT_TOKENS"] = fmt.Sprintf("%d", conv.ContextWindow)
	}
	return env
}

// pluginDirs 返回已安装插件目录，作为 --plugin-dir 传给 claude。
func (m *Manager) pluginDirs() []string {
	list, err := m.store.ListPlugins()
	if err != nil {
		return nil
	}
	out := []string{}
	for _, p := range list {
		if p.Installed && p.Path != "" {
			if info, err := os.Stat(p.Path); err == nil && info.IsDir() {
				out = append(out, p.Path)
			}
		}
	}
	return out
}

func (m *Manager) sessionMCPConfig(conv Conversation) (string, error) {
	disabled := map[string]bool{}
	if raw := m.store.GetSetting("mcpDisabled", ""); raw != "" {
		var names []string
		if json.Unmarshal([]byte(raw), &names) == nil {
			for _, n := range names {
				disabled[n] = true
			}
		}
	}
	path := filepath.Join(m.dataDir, "mcp", conv.ID+".json")
	_, err := BuildSessionConfig(path, m.claudeHome, conv.Cwd, disabled)
	return path, err
}

// ensureSession 返回运行中的会话，没有则按对话记录启动一个新进程。
// 调用方不得持有 m.mu。
func (m *Manager) ensureSession(conv Conversation) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[conv.ID]; ok {
		if state := s.State(); state != "exited" && state != "error" {
			return s, nil
		}
		delete(m.sessions, conv.ID)
	}
	model := conv.Model
	effort := conv.Effort
	if model == "" {
		model = m.store.GetSetting("defaultModel", "")
	}
	mcpConfigPath, err := m.sessionMCPConfig(conv)
	if err != nil {
		mcpConfigPath = ""
	}
	mode := normalizePermissionMode(conv.PermissionMode)
	if conv.PermissionMode != "" && mode != conv.PermissionMode {
		// root 下历史遗留的跳过权限设置不可用，落库回落，避免前端与实际模式不一致
		_ = m.store.UpdateConversation(conv.ID, map[string]any{"permission_mode": mode})
	}
	opts := StartOptions{
		Bin:             m.claudeBin,
		Cwd:             conv.Cwd,
		Home:            m.claudeHome,
		SessionID:       conv.ID,
		Resume:          conv.Started,
		Model:           model,
		Effort:          effort,
		PermissionMode:  mode,
		MCPConfigPath:   mcpConfigPath,
		AddDirs:         []string{m.dataDir},
		PluginDirs:      m.pluginDirs(),
		SkipPermissions: !runningAsRoot(),
		EnvVars:         m.providerEnv(conv),
	}
	s := newSession(conv.ID, conv.Cwd, m.store, m.hub)
	if err := s.Start(opts); err != nil {
		return nil, err
	}
	m.sessions[conv.ID] = s
	if !conv.Started {
		_ = m.store.UpdateConversation(conv.ID, map[string]any{"started": 1})
	}
	return s, nil
}

// Send 发送一条用户消息：必要时拉起进程，落库并推给前端。
func (m *Manager) Send(convID, text string, attachmentIDs []string, priority string) (Message, error) {
	conv, err := m.store.GetConversation(convID)
	if err != nil {
		return Message{}, err
	}
	if strings.TrimSpace(text) == "" && len(attachmentIDs) == 0 {
		return Message{}, errors.New("消息不能为空")
	}
	// 附件元数据
	attachmentsMeta := []map[string]any{}
	outAttachments := []OutAttachment{}
	for _, attachmentID := range attachmentIDs {
		a, err := m.store.GetAttachment(attachmentID)
		if err != nil {
			continue
		}
		if a.ConversationID == "" {
			_ = m.store.BindAttachmentToConversation(a.ID, convID)
		}
		attachmentsMeta = append(attachmentsMeta, map[string]any{"id": a.ID, "name": a.Name, "mime": a.Mime, "size": a.Size})
		outAttachment := OutAttachment{Name: a.Name, MediaType: a.Mime, Path: a.Path, Size: a.Size}
		mimeType := strings.ToLower(a.Mime)
		if mimeType == "image/png" || mimeType == "image/jpeg" || mimeType == "image/gif" || mimeType == "image/webp" {
			if data, err := os.ReadFile(a.Path); err == nil && len(data) <= 8<<20 {
				outAttachment.Data = data
			}
		}
		outAttachments = append(outAttachments, outAttachment)
	}
	sess, err := m.ensureSession(conv)
	if err != nil {
		return Message{}, err
	}
	msg, err := m.store.AppendMessage(convID, "user", "text", map[string]any{"text": text, "attachments": attachmentsMeta})
	if err != nil {
		return Message{}, err
	}
	// 首条消息生成对话标题
	if strings.TrimSpace(conv.Title) == "" {
		title := deriveTitle(text, attachmentsMeta)
		_ = m.store.UpdateConversation(convID, map[string]any{"title": title})
		m.hub.Broadcast(map[string]any{"type": "conversations_changed"})
	}
	m.hub.Broadcast(map[string]any{"type": "entry", "conversationId": convID, "entry": msg})

	frame := FrameUserMessage(text, outAttachments, priority, newUUID())
	sess.EnqueueUser(frame)
	return msg, nil
}

func deriveTitle(text string, atts []map[string]any) string {
	t := strings.TrimSpace(text)
	t = strings.ReplaceAll(t, "\r", " ")
	if i := strings.IndexByte(t, '\n'); i >= 0 {
		t = strings.TrimSpace(t[:i])
	}
	if t == "" && len(atts) > 0 {
		if n, ok := atts[0]["name"].(string); ok {
			t = n
		}
	}
	if t == "" {
		t = "新对话"
	}
	if utf8.RuneCountInString(t) > 30 {
		r := []rune(t)
		t = string(r[:30]) + "…"
	}
	return t
}

// Interrupt 中断当前回合。
func (m *Manager) Interrupt(convID string) error {
	s := m.get(convID)
	if s == nil {
		return errors.New("会话未运行")
	}
	return s.send(FrameControl(s.nextReqID(), SubtypeInterrupt))
}

// SetPermissionMode 会话级实时切换权限模式（无活进程时只落库）。
func (m *Manager) SetPermissionMode(convID, mode string) error {
	switch mode {
	case "default", "acceptEdits", "plan", "auto", "bypassPermissions":
	default:
		return fmt.Errorf("不支持的权限模式: %s", mode)
	}
	if mode == "bypassPermissions" && runningAsRoot() {
		return errors.New(errBypassAsRoot)
	}
	if err := m.store.UpdateConversation(convID, map[string]any{"permission_mode": mode}); err != nil {
		return err
	}
	if s := m.get(convID); s != nil && s.State() != "exited" {
		return s.send(FrameSetPermissionMode(s.nextReqID(), mode))
	}
	return nil
}

// SetModel 切换当前会话模型（有活进程时走 set_model 控制请求）。
func (m *Manager) SetModel(convID, model string) error {
	if err := m.store.UpdateConversation(convID, map[string]any{"model": model}); err != nil {
		return err
	}
	if s := m.get(convID); s != nil && s.State() != "exited" && model != "" {
		_ = s.send(FrameSetModel(s.nextReqID(), model))
	}
	return nil
}

// ReplyPermission 回传审批结果。
func (m *Manager) ReplyPermission(convID, requestID, behavior, message string, updatedInput, updatedPermissions json.RawMessage) error {
	s := m.get(convID)
	if s == nil {
		return ErrNotRunning
	}
	return s.ReplyPermission(requestID, behavior, message, updatedInput, updatedPermissions)
}

// CloseSession 结束对话的 claude 进程（对话记录保留，下次发消息 --resume 恢复）。
func (m *Manager) CloseSession(convID string) {
	m.mu.Lock()
	s := m.sessions[convID]
	delete(m.sessions, convID)
	m.mu.Unlock()
	if s != nil {
		s.Close()
	}
}

// Shutdown 结束全部会话。
func (m *Manager) Shutdown() {
	m.mu.Lock()
	list := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		list = append(list, s)
	}
	m.sessions = map[string]*Session{}
	m.mu.Unlock()
	for _, s := range list {
		s.Close()
	}
}

func (m *Manager) get(convID string) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[convID]
}

// State 返回会话进程状态：running 时返回 starting/idle/busy/error，否则 offline。
func (m *Manager) State(convID string) string {
	if s := m.get(convID); s != nil {
		state := s.State()
		if state != "exited" && state != "error" {
			return state
		}
	}
	return "offline"
}

// Pending 返回当前未决审批。
func (m *Manager) Pending(convID string) []Permission {
	if s := m.get(convID); s != nil {
		return s.PendingPermissions()
	}
	return []Permission{}
}

// EnqueueUser 把用户帧排队（未握手）或直接写入。
func (s *Session) EnqueueUser(frame []byte) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if !s.initialized {
		s.queue = append(s.queue, frame)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if err := s.send(frame); err == nil {
		s.setState("busy")
	}
}

// IsRunning 报告会话是否活着。
func (m *Manager) IsRunning(convID string) bool {
	state := m.State(convID)
	return state != "offline"
}
