package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// Conversation 是一条对话的元数据。ID 同时用作 claude 的 --session-id / --resume。
type Conversation struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Cwd            string `json:"cwd"`
	ProviderID     string `json:"providerId"`
	Model          string `json:"model"`
	Effort         string `json:"effort"`
	ContextWindow  int    `json:"contextWindow"`
	MaxOutput      int    `json:"maxOutput"`
	PermissionMode string `json:"permissionMode"`
	Mode           string `json:"mode"`
	Archived       bool   `json:"archived"`
	Pinned         bool   `json:"pinned"`
	Started        bool   `json:"started"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
	LastMessageAt  int64  `json:"lastMessageAt"`
}

// Message 是持久化的一条消息事件（结构化渲染的原始数据）。
type Message struct {
	Seq     int             `json:"seq"`
	Role    string          `json:"role"`
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	TS      int64           `json:"ts"`
}

const convCols = `id,title,cwd,provider_id,model,effort,context_window,max_output,permission_mode,mode,archived,pinned,started,created_at,updated_at,last_message_at`

func scanConversation(sc interface{ Scan(...any) error }) (Conversation, error) {
	var c Conversation
	var archived, pinned, started int
	err := sc.Scan(&c.ID, &c.Title, &c.Cwd, &c.ProviderID, &c.Model, &c.Effort, &c.ContextWindow, &c.MaxOutput,
		&c.PermissionMode, &c.Mode, &archived, &pinned, &started, &c.CreatedAt, &c.UpdatedAt, &c.LastMessageAt)
	c.Archived, c.Pinned, c.Started = archived != 0, pinned != 0, started != 0
	return c, err
}

func (s *Store) CreateConversation(c Conversation) error {
	now := NowMillis()
	if c.ID == "" {
		return fmt.Errorf("conversation id required")
	}
	if c.PermissionMode == "" {
		c.PermissionMode = "default"
	}
	if c.Mode == "" {
		c.Mode = "standard"
	}
	if c.CreatedAt == 0 {
		c.CreatedAt = now
	}
	if c.UpdatedAt == 0 {
		c.UpdatedAt = now
	}
	if c.LastMessageAt == 0 {
		c.LastMessageAt = c.CreatedAt
	}
	_, err := s.db.Exec(`INSERT INTO conversations(id,title,cwd,provider_id,model,effort,context_window,max_output,permission_mode,mode,archived,pinned,started,created_at,updated_at,last_message_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.Title, c.Cwd, c.ProviderID, c.Model, c.Effort, c.ContextWindow, c.MaxOutput,
		c.PermissionMode, c.Mode, boolInt(c.Archived), boolInt(c.Pinned), boolInt(c.Started),
		c.CreatedAt, c.UpdatedAt, c.LastMessageAt)
	return err
}

func (s *Store) GetConversation(id string) (Conversation, error) {
	row := s.db.QueryRow(`SELECT `+convCols+` FROM conversations WHERE id=?`, id)
	c, err := scanConversation(row)
	if err == sql.ErrNoRows {
		return Conversation{}, ErrNotFound
	}
	return c, err
}

func (s *Store) ListConversations(includeArchived bool) ([]Conversation, error) {
	q := `SELECT ` + convCols + ` FROM conversations`
	if !includeArchived {
		q += ` WHERE archived=0`
	}
	q += ` ORDER BY pinned DESC, last_message_at DESC`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Conversation{}
	for rows.Next() {
		c, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// convUpdatable 是允许通过 UpdateConversation 修改的列。
var convUpdatable = map[string]bool{
	"title": true, "cwd": true, "provider_id": true, "model": true, "effort": true,
	"context_window": true, "max_output": true, "permission_mode": true, "mode": true,
	"archived": true, "pinned": true, "started": true, "last_message_at": true,
}

func (s *Store) UpdateConversation(id string, fields map[string]any) error {
	sets := []string{"updated_at=?"}
	args := []any{NowMillis()}
	for k, v := range fields {
		if !convUpdatable[k] {
			return fmt.Errorf("field %q not updatable", k)
		}
		sets = append(sets, k+"=?")
		args = append(args, v)
	}
	args = append(args, id)
	_, err := s.db.Exec(`UPDATE conversations SET `+strings.Join(sets, ",")+` WHERE id=?`, args...)
	return err
}

func (s *Store) DeleteConversation(id string) error {
	if _, err := s.db.Exec(`DELETE FROM messages WHERE conversation_id=?`, id); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM conversations WHERE id=?`, id)
	return err
}

// attachmentIDsFromPayload 提取用户消息载荷里的附件 ID。
func attachmentIDsFromPayload(payload []byte) []string {
	var p struct {
		Attachments []struct {
			ID string `json:"id"`
		} `json:"attachments"`
	}
	if json.Unmarshal(payload, &p) != nil {
		return nil
	}
	out := make([]string, 0, len(p.Attachments))
	for _, a := range p.Attachments {
		if a.ID != "" {
			out = append(out, a.ID)
		}
	}
	return out
}

// ConversationAttachmentIDs 返回某对话所有用户消息引用的附件 ID（去重）。
func (s *Store) ConversationAttachmentIDs(convID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT payload FROM messages WHERE conversation_id=? AND role='user' AND kind='text'`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	out := []string{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		for _, id := range attachmentIDsFromPayload(raw) {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out, rows.Err()
}

// AttachmentReferenced 报告是否仍有消息引用该附件 ID。
func (s *Store) AttachmentReferenced(id string) (bool, error) {
	rows, err := s.db.Query(`SELECT payload FROM messages WHERE role='user' AND kind='text' AND payload LIKE ?`, "%"+id+"%")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return false, err
		}
		for _, ref := range attachmentIDsFromPayload(raw) {
			if ref == id {
				return true, nil
			}
		}
	}
	return false, rows.Err()
}

// AppendMessage 追加一条消息并返回分配好的 seq。
func (s *Store) AppendMessage(conversationID, role, kind string, payload any) (Message, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Message{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback()
	var seq int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq),0)+1 FROM messages WHERE conversation_id=?`, conversationID).Scan(&seq); err != nil {
		return Message{}, err
	}
	ts := NowMillis()
	if _, err := tx.Exec(`INSERT INTO messages(conversation_id,seq,role,kind,payload,ts) VALUES(?,?,?,?,?,?)`,
		conversationID, seq, role, kind, string(raw), ts); err != nil {
		return Message{}, err
	}
	if role == "user" {
		if _, err := tx.Exec(`UPDATE conversations SET updated_at=?, last_message_at=? WHERE id=?`, ts, ts, conversationID); err != nil {
			return Message{}, err
		}
	} else {
		if _, err := tx.Exec(`UPDATE conversations SET updated_at=? WHERE id=?`, ts, conversationID); err != nil {
			return Message{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Message{}, err
	}
	return Message{Seq: seq, Role: role, Kind: kind, Payload: raw, TS: ts}, nil
}

func (s *Store) ListMessages(conversationID string) ([]Message, error) {
	rows, err := s.db.Query(`SELECT seq, role, kind, payload, ts FROM messages WHERE conversation_id=? ORDER BY seq`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		var payload string
		if err := rows.Scan(&m.Seq, &m.Role, &m.Kind, &payload, &m.TS); err != nil {
			return nil, err
		}
		m.Payload = json.RawMessage(payload)
		out = append(out, m)
	}
	return out, nil
}

// UsageSummary 汇总所有 result 行的用量。
type UsageSummary struct {
	Requests     int     `json:"requests"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	CacheRead    int64   `json:"cacheReadTokens"`
	CacheWrite   int64   `json:"cacheWriteTokens"`
	CostUSD      float64 `json:"costUsd"`
}

func (s *Store) UsageSummary() UsageSummary {
	rows, err := s.db.Query(`SELECT payload FROM messages WHERE kind='result'`)
	if err != nil {
		return UsageSummary{}
	}
	defer rows.Close()
	var sum UsageSummary
	for rows.Next() {
		var body string
		if rows.Scan(&body) != nil {
			continue
		}
		var r struct {
			CostUSD float64 `json:"costUsd"`
			Usage   struct {
				InputTokens              int64 `json:"input_tokens"`
				OutputTokens             int64 `json:"output_tokens"`
				CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
				CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal([]byte(body), &r) != nil {
			continue
		}
		sum.Requests++
		sum.InputTokens += r.Usage.InputTokens
		sum.OutputTokens += r.Usage.OutputTokens
		sum.CacheRead += r.Usage.CacheReadInputTokens
		sum.CacheWrite += r.Usage.CacheCreationInputTokens
		sum.CostUSD += r.CostUSD
	}
	return sum
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
