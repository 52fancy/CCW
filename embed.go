package main

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var webDist embed.FS

// webDistFS 返回内嵌的前端构建产物（web/dist）。
func webDistFS() (fs.FS, error) {
	return fs.Sub(webDist, "web/dist")
}
