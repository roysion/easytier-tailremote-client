// Package webui 内嵌管理界面静态资源。
package webui

import "embed"

// FS 包含 assets 目录下的全部静态文件。
//
//go:embed assets
var FS embed.FS
