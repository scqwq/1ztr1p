package web

import (
	"embed"
	"net/http"
)

//go:embed index.html style.css app.js images
var assets embed.FS

func FileSystem() http.FileSystem {
	return http.FS(assets)
}
