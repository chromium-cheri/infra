package material_web_components

import (
	"embed"
	"io/fs"
)

var (
	//go:embed components-chromium/*
	embedFS          embed.FS
	NodeModulesFS, _ = fs.Sub(embedFS, "components-chromium/node_modules")
)
