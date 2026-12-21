// Package web nhúng giao diện đã build (web/dist) vào binary Go.
// Build giao diện bằng: make web-build
package web

import "embed"

// Dist chứa web/dist. File .gitkeep luôn có để go build không lỗi khi chưa build giao diện.
//
//go:embed all:dist
var Dist embed.FS
