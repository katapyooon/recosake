// Package views は HTML テンプレートをバイナリに埋め込む。
package views

import "embed"

//go:embed */*.html
var FS embed.FS
