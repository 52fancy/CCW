package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// 协议帧构造：全部按 claude CLI 的 stream-json NDJSON 约定。

const (
	TypeUser            = "user"
	TypeAssistant       = "assistant"
	TypeSystem          = "system"
	TypeResult          = "result"
	TypeStreamEvent     = "stream_event"
	TypeControlRequest  = "control_request"
	TypeControlResponse = "control_response"
	TypeControlCancel   = "control_cancel_request"

	SubtypeInitialize       = "initialize"
	SubtypeCanUseTool       = "can_use_tool"
	SubtypeSetPermission    = "set_permission_mode"
	SubtypeSetModel         = "set_model"
	SubtypeInterrupt        = "interrupt"
	SubtypeSupportedModels  = "supported_models"
	SubtypeSupportedCmds    = "supported_commands"
	SubtypeUnsupportedError = "unsupported_request"
)

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		// 输入都是 map/string，不会失败。
		return []byte("{}")
	}
	return b
}

// FrameInitialize 构造握手请求。CLI 在收到 initialize 前不产出任何消息。
func FrameInitialize(requestID string) []byte {
	return mustMarshal(map[string]any{
		"type":       TypeControlRequest,
		"request_id": requestID,
		"request": map[string]any{
			"subtype":                SubtypeInitialize,
			"hooks":                  nil,
			"agents":                 nil,
			"agentProgressSummaries": true,
		},
	})
}

// OutAttachment 是随用户消息发出去的附件。
type OutAttachment struct {
	Name      string
	MediaType string
	Path      string // 服务器上的可读路径（非图片/无内联时给路径引用）
	Data      []byte // 图片内联用
	Size      int64
}

func safeName(s string) string {
	return strings.NewReplacer("\"", "'", "\n", " ", "\r", " ").Replace(s)
}

// FrameUserMessage 构造用户消息帧。priority: "" | "later" | "now"。
func FrameUserMessage(text string, atts []OutAttachment, priority string, clientUUID string) []byte {
	content := make([]map[string]any, 0, len(atts)+1)
	if text != "" {
		content = append(content, map[string]any{"type": "text", "text": text})
	}
	for _, a := range atts {
		mt := strings.ToLower(strings.TrimSpace(a.MediaType))
		isImage := mt == "image/png" || mt == "image/jpeg" || mt == "image/gif" || mt == "image/webp"
		if isImage && len(a.Data) > 0 {
			content = append(content, map[string]any{
				"type": "image",
				"source": map[string]any{
					"type":       "base64",
					"media_type": mt,
					"data":       base64.StdEncoding.EncodeToString(a.Data),
				},
			})
			if a.Path != "" {
				content = append(content, map[string]any{
					"type": "text",
					"text": fmt.Sprintf("用户附带了一张图片「%s」，已作为图片块提供；如需处理（复制/裁剪/交给子代理）可读取路径：%s", a.Name, a.Path),
				})
			}
			continue
		}
		if a.Path != "" {
			size := a.Size
			if size == 0 {
				size = int64(len(a.Data))
			}
			content = append(content, map[string]any{
				"type": "text",
				"text": fmt.Sprintf("用户上传了附件「%s」（%d bytes），已保存在：%s。可按需读取该文件。", a.Name, size, a.Path),
			})
			continue
		}
		content = append(content, map[string]any{
			"type": "text",
			"text": fmt.Sprintf("<file name=%q>\n%s\n</file>", safeName(a.Name), string(a.Data)),
		})
	}
	if len(content) == 0 {
		content = append(content, map[string]any{"type": "text", "text": text})
	}
	frame := map[string]any{
		"type":       TypeUser,
		"session_id": nil,
		"message": map[string]any{
			"role":    "user",
			"content": content,
		},
		"parent_tool_use_id": nil,
	}
	if priority != "" {
		frame["priority"] = priority
		frame["origin"] = map[string]any{"kind": "human"}
	}
	if clientUUID != "" {
		frame["uuid"] = clientUUID
	}
	return mustMarshal(frame)
}

// FrameControlResponse 构造成功响应。
func FrameControlResponse(requestID string, payload map[string]any) []byte {
	return mustMarshal(map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": requestID,
			"response":   payload,
		},
	})
}

// FrameAllow 允许一次工具调用。
func FrameAllow(requestID string, updatedInput, updatedPermissions json.RawMessage) []byte {
	resp := map[string]any{"behavior": "allow"}
	if len(updatedInput) > 0 {
		resp["updatedInput"] = updatedInput
	}
	if len(updatedPermissions) > 0 {
		resp["updatedPermissions"] = updatedPermissions
	}
	return FrameControlResponse(requestID, resp)
}

// FrameDeny 拒绝一次工具调用，message 会作为拒绝理由回给模型。
func FrameDeny(requestID, message string) []byte {
	resp := map[string]any{"behavior": "deny"}
	if message != "" {
		resp["message"] = message
	}
	return FrameControlResponse(requestID, resp)
}

// FrameUnsupported 对未知控制请求回错，避免 CLI 干等。
func FrameUnsupported(requestID string) []byte {
	return mustMarshal(map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "error",
			"request_id": requestID,
			"error":      "unsupported control request subtype",
			"error_code": SubtypeUnsupportedError,
		},
	})
}

func FrameControl(requestID, subtype string) []byte {
	return mustMarshal(map[string]any{
		"type":       TypeControlRequest,
		"request_id": requestID,
		"request":    map[string]any{"subtype": subtype},
	})
}

func FrameSetPermissionMode(requestID, mode string) []byte {
	return mustMarshal(map[string]any{
		"type":       TypeControlRequest,
		"request_id": requestID,
		"request":    map[string]any{"subtype": SubtypeSetPermission, "mode": mode},
	})
}

func FrameSetModel(requestID, model string) []byte {
	return mustMarshal(map[string]any{
		"type":       TypeControlRequest,
		"request_id": requestID,
		"request":    map[string]any{"subtype": SubtypeSetModel, "model": model},
	})
}
