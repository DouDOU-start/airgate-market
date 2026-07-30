// Package web 暴露构建后内嵌进 Go 二进制的前端文件。
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:webdist
var embedded embed.FS

// Dist 返回 webdist 子文件系统。
func Dist() (fs.FS, error) {
	return fs.Sub(embedded, "webdist")
}
