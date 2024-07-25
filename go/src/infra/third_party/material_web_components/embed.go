// Provides embed.FS with Material Web Components and dependencies.
package mwc

import (
	"embed"
	"io/fs"
)

var (
	//go:embed components-chromium/*
	embedFS          embed.FS
	NodeModulesFS, _ = fs.Sub(embedFS, "components-chromium/node_modules")
)
