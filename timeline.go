package main

import (
	"encoding/json"
	"strings"
)

// Point 是泳道里的一段（空隙不填：只有真实测得的两端才画）。
type Point struct {
	Start  int64  `json:"start"`
	End    int64  `json:"end"`
	Label  string `json:"label"`
	ID     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
}

// Lanes 是一轮对话的四条泳道。
type Lanes struct {
	Model     []Point `json:"model"`
	Tools     []Point `json:"tools"`
	Subagents []Point `json:"subagents"`
	Events    []Point `json:"events"`
}

// Turn 是一轮对话的时间线。
type Turn struct {
	Index     int    `json:"index"`
	StartedAt int64  `json:"startedAt"`
	EndedAt   int64  `json:"endedAt"`
	User      string `json:"user"`
	Lanes     Lanes  `json:"lanes"`
}

// BuildTimeline 从持久化消息计算机器可观测的时间线（只用事件时间戳，不猜测空隙）。
func BuildTimeline(msgs []Message) []Turn {
	turns := []Turn{}
	var cur *Turn
	var lastTS int64
	type openRef struct {
		turn *Turn
		idx  int
		sub  bool
	}
	open := map[string]openRef{}

	ensure := func(ts int64) *Turn {
		if cur == nil {
			cur = &Turn{Index: len(turns) + 1, StartedAt: ts, Lanes: Lanes{Model: []Point{}, Tools: []Point{}, Subagents: []Point{}, Events: []Point{}}}
			lastTS = ts
		}
		return cur
	}
	flush := func() {
		if cur == nil {
			return
		}
		end := cur.EndedAt
		if end == 0 {
			end = lastTS
			cur.EndedAt = end
		}
		for id, ref := range open {
			if ref.sub {
				p := &ref.turn.Lanes.Subagents[ref.idx]
				if p.End == 0 {
					p.End = end
					p.Status = "cancelled"
				}
			} else {
				p := &ref.turn.Lanes.Tools[ref.idx]
				if p.End == 0 {
					p.End = end
					p.Status = "cancelled"
				}
			}
			delete(open, id)
		}
		turns = append(turns, *cur)
		cur = nil
	}

	for _, m := range msgs {
		switch {
		case m.Role == "user" && m.Kind == "text":
			flush()
			var p struct {
				Text string `json:"text"`
			}
			_ = json.Unmarshal(m.Payload, &p)
			cur = &Turn{Index: len(turns) + 1, StartedAt: m.TS, User: p.Text, Lanes: Lanes{Model: []Point{}, Tools: []Point{}, Subagents: []Point{}, Events: []Point{}}}
			lastTS = m.TS
		case m.Kind == "event":
			t := ensure(m.TS)
			var p struct {
				Subtype        string `json:"subtype"`
				Model          string `json:"model"`
				PermissionMode string `json:"permissionMode"`
			}
			_ = json.Unmarshal(m.Payload, &p)
			label := p.Subtype
			if p.Subtype == "init" && p.Model != "" {
				label = "init · " + p.Model
			}
			if p.Subtype == "status" && p.PermissionMode != "" {
				label = "权限 " + p.PermissionMode
			}
			t.Lanes.Events = append(t.Lanes.Events, Point{Start: m.TS, End: m.TS, Label: label})
			lastTS = m.TS
		case m.Kind == "message" && m.Role == "assistant":
			t := ensure(m.TS)
			var p struct {
				Model  string `json:"model"`
				Blocks []struct {
					Type  string          `json:"type"`
					ID    string          `json:"id"`
					Name  string          `json:"name"`
					Input json.RawMessage `json:"input"`
				} `json:"blocks"`
			}
			_ = json.Unmarshal(m.Payload, &p)
			start := lastTS
			if start > m.TS {
				start = m.TS
			}
			label := "模型请求"
			if p.Model != "" {
				label = p.Model
			}
			t.Lanes.Model = append(t.Lanes.Model, Point{Start: start, End: m.TS, Label: label})
			for _, b := range p.Blocks {
				if b.Type != "tool_use" {
					continue
				}
				pt := Point{Start: m.TS, Label: ToolLabel(b.Name, b.Input), ID: b.ID, Status: "running"}
				if b.Name == "Task" || b.Name == "Agent" {
					t.Lanes.Subagents = append(t.Lanes.Subagents, pt)
					open[b.ID] = openRef{turn: t, idx: len(t.Lanes.Subagents) - 1, sub: true}
				} else {
					t.Lanes.Tools = append(t.Lanes.Tools, pt)
					open[b.ID] = openRef{turn: t, idx: len(t.Lanes.Tools) - 1}
				}
			}
			lastTS = m.TS
		case m.Kind == "tool_result":
			ensure(m.TS)
			var p struct {
				Results []struct {
					ToolUseID string `json:"toolUseId"`
					IsError   bool   `json:"isError"`
				} `json:"results"`
			}
			_ = json.Unmarshal(m.Payload, &p)
			for _, r := range p.Results {
				if ref, ok := open[r.ToolUseID]; ok {
					status := "done"
					if r.IsError {
						status = "error"
					}
					if ref.sub {
						pt := &ref.turn.Lanes.Subagents[ref.idx]
						pt.End = m.TS
						pt.Status = status
					} else {
						pt := &ref.turn.Lanes.Tools[ref.idx]
						pt.End = m.TS
						pt.Status = status
					}
					delete(open, r.ToolUseID)
				}
			}
			lastTS = m.TS
		case m.Kind == "result":
			t := ensure(m.TS)
			var p struct {
				Subtype  string  `json:"subtype"`
				IsError  bool    `json:"isError"`
				Duration int64   `json:"durationMs"`
				Cost     float64 `json:"costUsd"`
			}
			_ = json.Unmarshal(m.Payload, &p)
			label := "完成"
			if p.IsError {
				label = "出错"
			}
			t.Lanes.Events = append(t.Lanes.Events, Point{Start: m.TS, End: m.TS, Label: label})
			t.EndedAt = m.TS
			lastTS = m.TS
			flush()
		}
	}
	flush()
	return turns
}

// ToolLabel 生成工具调用的一句话标签。
func ToolLabel(name string, input json.RawMessage) string {
	var in map[string]any
	_ = json.Unmarshal(input, &in)
	str := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := in[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	short := func(s string) string {
		s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
		r := []rune(s)
		if len(r) > 48 {
			return string(r[:48]) + "…"
		}
		return s
	}
	switch name {
	case "Bash":
		return short("$ " + str("command"))
	case "Read", "Write", "Edit", "MultiEdit", "NotebookEdit":
		return short(str("file_path"))
	case "Grep":
		return short("grep " + str("pattern"))
	case "Glob":
		return short("glob " + str("pattern"))
	case "Task", "Agent":
		return short(str("description"))
	case "WebFetch":
		return short(str("url"))
	case "WebSearch":
		return short(str("query"))
	case "TodoWrite", "TaskCreate", "TaskUpdate":
		return name
	}
	if s := str("file_path", "path", "command", "pattern", "query", "url", "description", "name"); s != "" {
		return short(name + " · " + s)
	}
	return name
}
