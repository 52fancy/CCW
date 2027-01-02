package main

import (
	"database/sql"
	"encoding/json"
)

// Provider 是一个 Anthropic 兼容的模型提供商。
type Provider struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	BaseURL   string   `json:"baseUrl"`
	APIKey    string   `json:"apiKey"`
	AuthStyle string   `json:"authStyle"` // x-api-key | bearer
	Models    []string `json:"models"`
	CreatedAt int64    `json:"createdAt"`
	UpdatedAt int64    `json:"updatedAt"`
}

const providerCols = `id,name,base_url,api_key,auth_style,models,created_at,updated_at`

func scanProvider(sc interface{ Scan(...any) error }) (Provider, error) {
	var p Provider
	var models string
	if err := sc.Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.AuthStyle, &models, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return Provider{}, err
	}
	_ = json.Unmarshal([]byte(models), &p.Models)
	if p.Models == nil {
		p.Models = []string{}
	}
	return p, nil
}

func (s *Store) ListProviders() ([]Provider, error) {
	rows, err := s.db.Query(`SELECT ` + providerCols + ` FROM providers ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Provider{}
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProvider(id string) (Provider, error) {
	p, err := scanProvider(s.db.QueryRow(`SELECT `+providerCols+` FROM providers WHERE id=?`, id))
	if err == sql.ErrNoRows {
		return Provider{}, ErrNotFound
	}
	return p, err
}

func (s *Store) UpsertProvider(p Provider) error {
	models, _ := json.Marshal(p.Models)
	now := NowMillis()
	if p.CreatedAt == 0 {
		p.CreatedAt = now
	}
	_, err := s.db.Exec(`INSERT INTO providers(id,name,base_url,api_key,auth_style,models,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, base_url=excluded.base_url, api_key=excluded.api_key,
		auth_style=excluded.auth_style, models=excluded.models, updated_at=excluded.updated_at`,
		p.ID, p.Name, p.BaseURL, p.APIKey, p.AuthStyle, string(models), p.CreatedAt, now)
	return err
}

func (s *Store) DeleteProvider(id string) error {
	_, err := s.db.Exec(`DELETE FROM providers WHERE id=?`, id)
	return err
}

// Attachment 是上传的附件元数据。
type Attachment struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Mime           string `json:"mime"`
	Size           int64  `json:"size"`
	Path           string `json:"path"`
	SHA256         string `json:"sha256"`
	ConversationID string `json:"conversationId,omitempty"`
	CreatedAt      int64  `json:"createdAt"`
}

func (s *Store) InsertAttachment(a Attachment) error {
	_, err := s.db.Exec(`INSERT INTO attachments(id,name,mime,size,path,sha256,conversation_id,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		a.ID, a.Name, a.Mime, a.Size, a.Path, a.SHA256, a.ConversationID, a.CreatedAt)
	return err
}

func (s *Store) GetAttachment(id string) (Attachment, error) {
	var a Attachment
	err := s.db.QueryRow(`SELECT id,name,mime,size,path,sha256,conversation_id,created_at FROM attachments WHERE id=?`, id).
		Scan(&a.ID, &a.Name, &a.Mime, &a.Size, &a.Path, &a.SHA256, &a.ConversationID, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return Attachment{}, ErrNotFound
	}
	return a, err
}

func (s *Store) DeleteAttachment(id string) error {
	_, err := s.db.Exec(`DELETE FROM attachments WHERE id=?`, id)
	return err
}

// BindAttachmentToConversation 给尚未绑定对话的附件补绑对话 ID。
func (s *Store) BindAttachmentToConversation(id, convID string) error {
	_, err := s.db.Exec(`UPDATE attachments SET conversation_id=? WHERE id=? AND conversation_id=''`, convID, id)
	return err
}

// ConversationBoundAttachmentIDs 返回绑定到某对话的附件 ID（含尚未发送的）。
func (s *Store) ConversationBoundAttachmentIDs(convID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT id FROM attachments WHERE conversation_id=?`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// CountAttachmentsByPath 统计引用同一磁盘路径的附件条数（同内容同名的上传会复用路径）。
func (s *Store) CountAttachmentsByPath(path string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM attachments WHERE path=?`, path).Scan(&n)
	return n, err
}

// Plugin 是插件市场目录项与安装状态。
type Plugin struct {
	Name        string `json:"name"`
	Repo        string `json:"repo"`
	Description string `json:"description"`
	Installed   bool   `json:"installed"`
	Path        string `json:"path"`
	InstalledAt int64  `json:"installedAt"`
}

func (s *Store) ListPlugins() ([]Plugin, error) {
	rows, err := s.db.Query(`SELECT name, repo, description, installed, path, installed_at FROM plugins ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Plugin{}
	for rows.Next() {
		var p Plugin
		var ins int
		if err := rows.Scan(&p.Name, &p.Repo, &p.Description, &ins, &p.Path, &p.InstalledAt); err != nil {
			return nil, err
		}
		p.Installed = ins != 0
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) GetPlugin(name string) (Plugin, error) {
	var p Plugin
	var ins int
	err := s.db.QueryRow(`SELECT name, repo, description, installed, path, installed_at FROM plugins WHERE name=?`, name).
		Scan(&p.Name, &p.Repo, &p.Description, &ins, &p.Path, &p.InstalledAt)
	if err == sql.ErrNoRows {
		return Plugin{}, ErrNotFound
	}
	p.Installed = ins != 0
	return p, err
}

func (s *Store) UpsertPlugin(p Plugin) error {
	_, err := s.db.Exec(`INSERT INTO plugins(name,repo,description,installed,path,installed_at) VALUES(?,?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET repo=excluded.repo, description=excluded.description,
		installed=excluded.installed, path=excluded.path, installed_at=excluded.installed_at`,
		p.Name, p.Repo, p.Description, boolInt(p.Installed), p.Path, p.InstalledAt)
	return err
}
