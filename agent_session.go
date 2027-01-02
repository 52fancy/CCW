package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Permission 是一条等待用户审批的工具调用（can_use_tool 控制请求）。
type Permission struct {
	RequestID   string          `json:"requestId"`
	ToolName    string          `json:"toolName"`
	DisplayName string          `json:"displayName,omitempty"`
	Description string          `json:"description,omitempty"`
	Input       json.RawMessage `json:"input"`
	Suggestions json.RawMessage `json:"suggestions,omitempty"`
	ToolUseID   string          `json:"toolUseId,omitempty"`
	AgentID     string          `json:"agentId,omitempty"`
	BlockedPath string          `json:"blockedPath,omitempty"`
	TS          int64           `json:"ts"`
}

// Session 是单个对话对应的 claude 子进程与状态机。
type Session struct {
	ID    string
	Cwd   string
	store *Store
	hub   *Hub

	mu          sync.Mutex
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	writeCh     chan []byte
	done        chan struct{}
	closed      bool
	state       string
	initialized bool
	queue       [][]byte
	pending     map[string]Permission
	reqSeq      int
	stderrTail  []string
	seen        map[string]bool
	startedAt   time.Time
}

const initRequestID = "init-1"

var (
	ErrNotRunning = errors.New("会话未运行")
	ErrQueueFull  = errors.New("写入队列已满")
)

func newSession(id, cwd string, store *Store, hub *Hub) *Session {
	return &Session{
		ID: id, Cwd: cwd, store: store, hub: hub,
		writeCh:    make(chan []byte, 256),
		done:       make(chan struct{}),
		state:      "starting",
		pending:    map[string]Permission{},
		seen:       map[string]bool{},
		startedAt:  time.Now(),
		stderrTail: []string{},
	}
}

func (s *Session) emit(m map[string]any) {
	m["conversationId"] = s.ID
	s.hub.Broadcast(m)
}

func (s *Session) setState(state string) {
	s.mu.Lock()
	if s.state == state {
		s.mu.Unlock()
		return
	}
	s.state = state
	s.mu.Unlock()
	s.emit(map[string]any{"type": "session", "state": state})
}

func (s *Session) State() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// checkWorkingDir 校验工作目录可用：必须存在且是目录。
func checkWorkingDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("工作目录不可用：%s（%w）", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("工作目录不是目录：%s", dir)
	}
	return nil
}

// Start 启动子进程并立即发送 initialize（CLI 在握手前不产出任何字节）。
func (s *Session) Start(o StartOptions) error {
	// 先检查工作目录：cmd.Dir 不存在时，设置了 SysProcAttr（hideWindow）会跳过 Go 的友好检查，
	// 子进程 chdir 失败会被误报成可执行文件不存在（fork/exec <claude>: no such file or directory）。
	if o.Cwd != "" {
		if err := checkWorkingDir(o.Cwd); err != nil {
			return err
		}
	}
	// Windows 上 claude.cmd 需经 cmd.exe 包装；其它情况等价于 exec.Command。
	cmd := Command(o)
	cmd.Dir = o.Cwd
	cmd.Env = BuildEnv(cmdEnv(), o.Home, o.Cwd, o.Env())
	hideWindow(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		// 启动失败时再复查一次工作目录，避免把 chdir 失败误报成 claude 不存在。
		if o.Cwd != "" {
			if dirErr := checkWorkingDir(o.Cwd); dirErr != nil {
				return dirErr
			}
		}
		return fmt.Errorf("启动 claude 失败（%s）：%w", o.Bin, err)
	}
	s.mu.Lock()
	s.cmd = cmd
	s.stdin = stdin
	s.state = "starting"
	s.mu.Unlock()

	go s.writeLoop()
	go s.readLoop(stdout)
	go s.stderrLoop(stderr)
	go s.waitLoop(cmd)

	// 立刻发 initialize。
	if err := s.send(FrameInitialize(initRequestID)); err != nil {
		return err
	}
	return nil
}

// Env 是可注入的环境变量集合（由 StartOptions 携带）。
func (o StartOptions) Env() map[string]string {
	out := map[string]string{
		"CLAUDE_CODE_NO_MODEL_FALLBACK":            "1",
		"CLAUDE_CODE_MAX_RETRIES":                  "2",
		"CLAUDE_CODE_OVERLOADED_RETRY_MAX_WAIT_MS": "5000",
		"CLAUDE_BYTE_STREAM_IDLE_TIMEOUT_MS":       "60000",
	}
	for k, v := range o.EnvVars {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

func cmdEnv() []string { return environ() }

func (s *Session) send(frame []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrNotRunning
	}
	select {
	case s.writeCh <- frame:
		return nil
	default:
		return ErrQueueFull
	}
}

func (s *Session) writeLoop() {
	for {
		select {
		case frame := <-s.writeCh:
			s.mu.Lock()
			stdin := s.stdin
			s.mu.Unlock()
			if stdin == nil {
				continue
			}
			if _, err := stdin.Write(append(frame, '\n')); err != nil {
				s.emit(map[string]any{"type": "process_error", "message": "写入 claude 失败：" + err.Error()})
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *Session) readLoop(stdout io.Reader) {
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64*1024), 32*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		s.handleLine(line)
	}
}

func (s *Session) stderrLoop(stderr io.Reader) {
	sc := bufio.NewScanner(stderr)
	sc.Buffer(make([]byte, 16*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		s.mu.Lock()
		s.stderrTail = append(s.stderrTail, line)
		if len(s.stderrTail) > 30 {
			s.stderrTail = s.stderrTail[len(s.stderrTail)-30:]
		}
		s.mu.Unlock()
	}
}

func (s *Session) waitLoop(cmd *exec.Cmd) {
	err := cmd.Wait()
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.state = "exited"
	tail := ""
	if len(s.stderrTail) > 0 {
		tail = s.stderrTail[len(s.stderrTail)-1]
	}
	pendingIDs := make([]string, 0, len(s.pending))
	for id := range s.pending {
		pendingIDs = append(pendingIDs, id)
	}
	s.pending = map[string]Permission{}
	close(s.done)
	s.mu.Unlock()

	msg := ""
	if err != nil {
		msg = err.Error()
	}
	if tail != "" {
		if msg != "" {
			msg += "：" + tail
		} else {
			msg = tail
		}
	}
	s.emit(map[string]any{"type": "session", "state": "exited", "error": msg})
	for _, id := range pendingIDs {
		s.emit(map[string]any{"type": "permission_resolved", "requestId": id, "behavior": "cancelled"})
	}
}

// Close 结束进程（用户主动关闭或空闲回收）。
func (s *Session) Close() {
	s.mu.Lock()
	cmd := s.cmd
	closed := s.closed
	s.mu.Unlock()
	if closed || cmd == nil || cmd.Process == nil {
		return
	}
	killTree(cmd)
}

// ---------------------------------------------------------------------------
// 协议事件处理
// ---------------------------------------------------------------------------

func rawString(m map[string]json.RawMessage, key string) string {
	var v string
	if raw, ok := m[key]; ok {
		_ = json.Unmarshal(raw, &v)
	}
	return v
}

func (s *Session) handleLine(line []byte) {
	var env map[string]json.RawMessage
	if err := json.Unmarshal(line, &env); err != nil {
		return
	}
	switch rawString(env, "type") {
	case TypeControlResponse:
		s.handleControlResponse(env)
	case TypeControlRequest:
		s.handleControlRequest(rawString(env, "request_id"), env["request"])
	case TypeControlCancel:
		reqID := rawString(env, "request_id")
		s.mu.Lock()
		_, ok := s.pending[reqID]
		delete(s.pending, reqID)
		s.mu.Unlock()
		if ok {
			s.emit(map[string]any{"type": "permission_resolved", "requestId": reqID, "behavior": "cancelled"})
		}
	case TypeSystem:
		s.handleSystem(env)
	case TypeStreamEvent:
		if ev, ok := env["event"]; ok {
			s.emit(map[string]any{"type": "stream", "event": ev})
		}
	case TypeAssistant:
		s.handleAssistant(env)
	case TypeUser:
		s.handleUser(env)
	case TypeResult:
		s.handleResult(line)
	case "keep_alive", "rate_limit_event":
		// 忽略
	default:
		// 未知类型不落库、不打扰界面。
	}
}

func (s *Session) handleControlResponse(env map[string]json.RawMessage) {
	var resp struct {
		Subtype   string          `json:"subtype"`
		RequestID string          `json:"request_id"`
		Error     string          `json:"error"`
		Response  json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(env["response"], &resp); err != nil {
		return
	}
	if resp.RequestID != initRequestID {
		if resp.Subtype == "error" && resp.Error != "" {
			s.emit(map[string]any{"type": "process_error", "message": "控制请求失败：" + resp.Error})
		}
		return
	}
	if resp.Subtype == "error" {
		s.setState("error")
		s.emit(map[string]any{"type": "process_error", "message": "initialize 被拒绝：" + resp.Error})
		return
	}
	var payload struct {
		Model                 string `json:"model"`
		CurrentPermissionMode string `json:"current_permission_mode"`
	}
	_ = json.Unmarshal(resp.Response, &payload)

	s.mu.Lock()
	wasInit := s.initialized
	s.initialized = true
	queued := s.queue
	s.queue = nil
	s.mu.Unlock()
	if wasInit {
		return
	}
	s.emit(map[string]any{"type": "status", "model": payload.Model, "permissionMode": payload.CurrentPermissionMode, "initialized": true})
	if len(queued) > 0 {
		for _, f := range queued {
			_ = s.send(f)
		}
		s.setState("busy")
	} else {
		s.setState("idle")
	}
}

func (s *Session) nextReqID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reqSeq++
	return fmt.Sprintf("ccw-%d", s.reqSeq)
}

func (s *Session) handleControlRequest(requestID string, reqRaw json.RawMessage) {
	if requestID == "" {
		return
	}
	var head struct {
		Subtype string `json:"subtype"`
	}
	if err := json.Unmarshal(reqRaw, &head); err != nil {
		_ = s.send(FrameUnsupported(requestID))
		return
	}
	if head.Subtype != SubtypeCanUseTool {
		_ = s.send(FrameUnsupported(requestID))
		return
	}
	var p struct {
		ToolName              string          `json:"tool_name"`
		DisplayName           string          `json:"display_name"`
		Description           string          `json:"description"`
		Input                 json.RawMessage `json:"input"`
		BlockedPath           string          `json:"blocked_path"`
		ToolUseID             string          `json:"tool_use_id"`
		AgentID               string          `json:"agent_id"`
		PermissionSuggestions json.RawMessage `json:"permission_suggestions"`
	}
	if err := json.Unmarshal(reqRaw, &p); err != nil {
		_ = s.send(FrameDeny(requestID, "无法解析审批请求"))
		return
	}
	perm := Permission{
		RequestID: requestID, ToolName: p.ToolName, DisplayName: p.DisplayName, Description: p.Description,
		Input: p.Input, Suggestions: p.PermissionSuggestions, ToolUseID: p.ToolUseID, AgentID: p.AgentID,
		BlockedPath: p.BlockedPath, TS: NowMillis(),
	}
	s.mu.Lock()
	s.pending[requestID] = perm
	s.mu.Unlock()
	s.emit(map[string]any{"type": "permission_request", "permission": perm})
}

// PendingPermissions 返回当前未决审批（页面刷新后恢复审批面板用）。
func (s *Session) PendingPermissions() []Permission {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Permission, 0, len(s.pending))
	for _, p := range s.pending {
		out = append(out, p)
	}
	return out
}

// ReplyPermission 回传审批结果（通过 stdio 的 control_response）。
func (s *Session) ReplyPermission(requestID, behavior, message string, updatedInput, updatedPermissions json.RawMessage) error {
	s.mu.Lock()
	_, ok := s.pending[requestID]
	if ok {
		delete(s.pending, requestID)
	}
	s.mu.Unlock()
	if !ok {
		return errors.New("审批请求不存在或已处理")
	}
	var frame []byte
	if behavior == "allow" {
		frame = FrameAllow(requestID, updatedInput, updatedPermissions)
	} else {
		frame = FrameDeny(requestID, message)
	}
	if err := s.send(frame); err != nil {
		return err
	}
	s.emit(map[string]any{"type": "permission_resolved", "requestId": requestID, "behavior": behavior})
	return nil
}

func (s *Session) handleSystem(env map[string]json.RawMessage) {
	sub := rawString(env, "subtype")
	switch sub {
	case "init":
		model := rawString(env, "model")
		pm := rawString(env, "permissionMode")
		if pm == "" {
			pm = rawString(env, "permission_mode")
		}
		s.emit(map[string]any{"type": "status", "model": model, "permissionMode": pm})
		s.persist("system", "event", map[string]any{"subtype": "init", "model": model, "permissionMode": pm})
	case "status":
		pm := rawString(env, "permissionMode")
		if pm != "" {
			s.emit(map[string]any{"type": "status", "permissionMode": pm})
			s.persist("system", "event", map[string]any{"subtype": "status", "permissionMode": pm})
		}
	}
}

func (s *Session) persist(role, kind string, payload any) (Message, bool) {
	m, err := s.store.AppendMessage(s.ID, role, kind, payload)
	if err != nil {
		return Message{}, false
	}
	s.emit(map[string]any{"type": "entry", "entry": m})
	return m, true
}

func (s *Session) handleAssistant(env map[string]json.RawMessage) {
	var msg struct {
		Message struct {
			ID      string `json:"id"`
			Model   string `json:"model"`
			Content []struct {
				Type     string          `json:"type"`
				Text     string          `json:"text"`
				Thinking string          `json:"thinking"`
				ID       string          `json:"id"`
				Name     string          `json:"name"`
				Input    json.RawMessage `json:"input"`
			} `json:"content"`
			Usage      json.RawMessage `json:"usage"`
			StopReason string          `json:"stop_reason"`
		} `json:"message"`
	}
	if err := json.Unmarshal(env["message"], &msg.Message); err != nil {
		return
	}
	blocks := make([]map[string]any, 0, len(msg.Message.Content))
	for _, b := range msg.Message.Content {
		switch b.Type {
		case "text":
			if b.Text != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": b.Text})
			}
		case "thinking":
			if b.Thinking != "" {
				blocks = append(blocks, map[string]any{"type": "thinking", "thinking": b.Thinking})
			}
		case "tool_use":
			input := b.Input
			if len(input) == 0 {
				input = json.RawMessage("{}")
			}
			blocks = append(blocks, map[string]any{"type": "tool_use", "id": b.ID, "name": b.Name, "input": input})
		case "redacted_thinking":
			blocks = append(blocks, map[string]any{"type": "thinking", "thinking": "（该段思考已被模型隐藏）"})
		}
	}
	if len(blocks) == 0 {
		return
	}
	payload := map[string]any{
		"messageId":  msg.Message.ID,
		"model":      msg.Message.Model,
		"blocks":     blocks,
		"stopReason": msg.Message.StopReason,
	}
	if len(msg.Message.Usage) > 0 {
		payload["usage"] = msg.Message.Usage
	}
	// 同一帧重复到达时去重（部分版本会在工具轮次重复推同一 assistant 消息）。
	sigRaw, _ := json.Marshal(payload["blocks"])
	sum := sha1.Sum(sigRaw)
	sig := msg.Message.ID + ":" + hex.EncodeToString(sum[:])
	s.mu.Lock()
	if s.seen[sig] {
		s.mu.Unlock()
		return
	}
	s.seen[sig] = true
	if len(s.seen) > 400 {
		s.seen = map[string]bool{sig: true}
	}
	s.mu.Unlock()
	s.persist("assistant", "message", payload)
}

func (s *Session) handleUser(env map[string]json.RawMessage) {
	var msg struct {
		IsReplay bool `json:"isReplay"`
		Message  struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	_ = json.Unmarshal(env["message"], &msg.Message)
	if rawBool(env, "isReplay") {
		return
	}
	if len(msg.Message.Content) == 0 {
		return
	}
	var blocks []struct {
		Type      string          `json:"type"`
		ToolUseID string          `json:"tool_use_id"`
		Content   json.RawMessage `json:"content"`
		IsError   bool            `json:"is_error"`
	}
	if err := json.Unmarshal(msg.Message.Content, &blocks); err != nil {
		return
	}
	results := []map[string]any{}
	for _, b := range blocks {
		if b.Type != "tool_result" {
			continue
		}
		results = append(results, map[string]any{
			"toolUseId": b.ToolUseID,
			"content":   stringifyContent(b.Content),
			"isError":   b.IsError,
		})
	}
	if len(results) == 0 {
		return
	}
	s.persist("user", "tool_result", map[string]any{"results": results})
}

func rawBool(m map[string]json.RawMessage, key string) bool {
	var b bool
	if raw, ok := m[key]; ok {
		_ = json.Unmarshal(raw, &b)
	}
	return b
}

// stringifyContent 把 tool_result 的 content（字符串或 [{type:text,text}]）归一成文本。
func stringifyContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	var arr []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &arr); err == nil {
		out := ""
		for _, b := range arr {
			if b.Type == "text" {
				out += b.Text
			}
		}
		return out
	}
	return string(raw)
}

func (s *Session) handleResult(line []byte) {
	var r struct {
		Subtype       string          `json:"subtype"`
		IsError       bool            `json:"is_error"`
		DurationMs    int64           `json:"duration_ms"`
		DurationAPIMs int64           `json:"duration_api_ms"`
		NumTurns      int             `json:"num_turns"`
		TotalCostUSD  float64         `json:"total_cost_usd"`
		Result        string          `json:"result"`
		Usage         json.RawMessage `json:"usage"`
		Errors        []string        `json:"errors"`
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return
	}

	payload := map[string]any{
		"subtype":       r.Subtype,
		"isError":       r.IsError,
		"durationMs":    r.DurationMs,
		"durationApiMs": r.DurationAPIMs,
		"numTurns":      r.NumTurns,
		"costUsd":       r.TotalCostUSD,
		"result":        r.Result,
		"errors":        r.Errors,
	}
	if len(r.Usage) > 0 {
		var u any
		if json.Unmarshal(r.Usage, &u) == nil {
			payload["usage"] = u
		}
	}
	s.persist("system", "result", payload)
	s.setState("idle")
}
