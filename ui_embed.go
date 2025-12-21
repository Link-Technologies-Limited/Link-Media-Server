package main

import (
	"embed"
	"io/fs"
)

//go:embed web
var embeddedWeb embed.FS

func getWebFS() fs.FS {
	return embeddedWeb
}
