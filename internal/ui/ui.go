package ui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var content embed.FS

func Assets() fs.FS {
	assets, err := fs.Sub(content, "dist")
	if err != nil {
		panic(err)
	}
	return assets
}
