package main

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
)

var sep = string(os.PathSeparator)

func absPath(p string) (string, error) {
	return filepath.Abs(p)
}

func resolveLinks(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// newUUID 生成一个 UUIDv4 字符串（对话 ID、帧 ID、附件 ID 共用）。
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
