package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxTextBytes = 1 << 20 // 1MB

// Entry 是文件树的一行。
type Entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"` // 相对工作区（统一用 / 分隔）
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

// ResolvePath 把相对路径解析到 root 内，并确保符号链接解析后仍在 root 内。
func ResolvePath(root, rel string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("工作区路径为空")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = r
	}
	var target string
	if filepath.IsAbs(rel) {
		target = filepath.Clean(rel)
	} else {
		target = filepath.Join(absRoot, rel)
	}
	// 逐级解析已存在的部分，避免 ../ 与符号链接逃逸。
	resolved := target
	if r, err := filepath.EvalSymlinks(target); err == nil {
		resolved = r
	} else {
		// 文件不存在时，解析其最近的已存在父目录。
		parent := filepath.Dir(target)
		for i := 0; i < 32; i++ {
			if r, err := filepath.EvalSymlinks(parent); err == nil {
				rest, _ := filepath.Rel(parent, target)
				resolved = filepath.Join(r, rest)
				break
			}
			next := filepath.Dir(parent)
			if next == parent {
				break
			}
			parent = next
		}
	}
	relToRoot, err := filepath.Rel(absRoot, resolved)
	if err != nil {
		return "", err
	}
	if relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("路径越界：%s", rel)
	}
	return target, nil
}

// RelPath 返回 target 相对 root 的 / 分隔路径。
func RelPath(root, target string) string {
	absRoot, _ := filepath.Abs(root)
	if r, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = r
	}
	absTarget, _ := filepath.Abs(target)
	r, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return filepath.ToSlash(target)
	}
	return filepath.ToSlash(r)
}

// ListDir 列出目录内容（懒加载：只列一层）。
func ListDir(root, rel string, hidden bool) ([]Entry, error) {
	dir, err := ResolvePath(root, rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("不是目录")
	}
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	items, err := f.Readdir(2000)
	if err != nil && err != io.EOF {
		return nil, err
	}
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		name := it.Name()
		if name == ".git" || name == "node_modules" || name == ".DS_Store" {
			continue
		}
		if strings.HasPrefix(name, ".") && !hidden {
			continue
		}
		full := filepath.Join(dir, name)
		out = append(out, Entry{
			Name:  name,
			Path:  RelPath(root, full),
			IsDir: it.IsDir(),
			Size:  it.Size(),
			Mtime: it.ModTime().UnixMilli(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// ReadResult 是文本预览结果。
type ReadResult struct {
	Content   string `json:"content"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	Binary    bool   `json:"binary"`
	MTime     int64  `json:"mtime"`
}

// ReadTextFile 读取文本文件用于预览（最多 1MB）。
func ReadTextFile(root, rel string) (ReadResult, error) {
	target, err := ResolvePath(root, rel)
	if err != nil {
		return ReadResult{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return ReadResult{}, err
	}
	if info.IsDir() {
		return ReadResult{}, errors.New("这是一个目录")
	}
	f, err := os.Open(target)
	if err != nil {
		return ReadResult{}, err
	}
	defer f.Close()
	buf, err := io.ReadAll(io.LimitReader(f, maxTextBytes+1))
	if err != nil {
		return ReadResult{}, err
	}
	res := ReadResult{Size: info.Size(), MTime: info.ModTime().UnixMilli()}
	if len(buf) > maxTextBytes {
		buf = buf[:maxTextBytes]
		res.Truncated = true
	}
	if bytes.IndexByte(buf, 0) >= 0 {
		res.Binary = true
		return res, nil
	}
	res.Content = strings.ToValidUTF8(string(buf), "\uFFFD")
	return res, nil
}

var rawTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
	".pdf":  "application/pdf",
}

// RawFile 返回原始字节白名单（仅光栅图片与 PDF）的路径与类型。
func RawFile(root, rel string) (string, string, error) {
	target, err := ResolvePath(root, rel)
	if err != nil {
		return "", "", err
	}
	ext := strings.ToLower(filepath.Ext(target))
	mimeType, ok := rawTypes[ext]
	if !ok {
		return "", "", errors.New("该类型不支持原始预览（仅图片与 PDF）")
	}
	info, err := os.Stat(target)
	if err != nil {
		return "", "", err
	}
	if info.IsDir() {
		return "", "", errors.New("这是一个目录")
	}
	return target, mimeType, nil
}

// FileKind 按扩展名判断预览类型。
func FileKind(rel string) string {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".md", ".markdown":
		return "markdown"
	case ".html", ".htm":
		return "html"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico":
		return "image"
	case ".pdf":
		return "pdf"
	default:
		return "text"
	}
}
