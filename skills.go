package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Skill 是一个 SKILL.md 技能。
type Skill struct {
	Name        string `json:"name"`
	Scope       string `json:"scope"` // user | project
	Description string `json:"description"`
	Content     string `json:"content"`
	Path        string `json:"path"`
}

var nameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func dirFor(claudeHome, cwd, scope string) string {
	if scope == "project" {
		return filepath.Join(cwd, ".claude", "skills")
	}
	return filepath.Join(claudeHome, ".claude", "skills")
}

// skillDescription 从 frontmatter 的 description 或正文第一行提取简介。
func skillDescription(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(t), "description:") {
			return strings.Trim(strings.TrimSpace(t[len("description:"):]), "\"'")
		}
	}
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "---") || strings.HasPrefix(t, "#") {
			continue
		}
		if len([]rune(t)) > 80 {
			return string([]rune(t)[:80]) + "…"
		}
		return t
	}
	return ""
}

// ListSkills 读取个人技能与项目技能。
func ListSkills(claudeHome, cwd string) []Skill {
	out := []Skill{}
	for _, scope := range []string{"user", "project"} {
		dir := dirFor(claudeHome, cwd, scope)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			p := filepath.Join(dir, e.Name(), "SKILL.md")
			raw, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			content := string(raw)
			out = append(out, Skill{Name: e.Name(), Scope: scope, Description: skillDescription(content), Content: content, Path: p})
		}
	}
	return out
}

// SaveSkill 写入 SKILL.md（不存在则创建目录）。
func SaveSkill(claudeHome, cwd, scope, name, content string) (Skill, error) {
	if scope != "user" && scope != "project" {
		return Skill{}, errors.New("scope 只能是 user 或 project")
	}
	if scope == "project" && strings.TrimSpace(cwd) == "" {
		return Skill{}, errors.New("项目技能需要工作区路径")
	}
	if !nameRe.MatchString(name) {
		return Skill{}, errors.New("技能名只能包含字母、数字、- 和 _，且以字母或数字开头")
	}
	if strings.TrimSpace(content) == "" {
		return Skill{}, errors.New("技能内容不能为空")
	}
	dir := filepath.Join(dirFor(claudeHome, cwd, scope), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Skill{}, err
	}
	p := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return Skill{}, err
	}
	return Skill{Name: name, Scope: scope, Description: skillDescription(content), Content: content, Path: p}, nil
}

// DeleteSkill 删除一个技能目录。
func DeleteSkill(claudeHome, cwd, scope, name string) error {
	if !nameRe.MatchString(name) {
		return errors.New("非法技能名")
	}
	dir := filepath.Join(dirFor(claudeHome, cwd, scope), name)
	if _, err := os.Stat(dir); err != nil {
		return errors.New("技能不存在")
	}
	return os.RemoveAll(dir)
}
