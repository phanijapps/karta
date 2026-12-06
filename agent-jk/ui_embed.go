//go:build embedui

package main

import (
	"embed"
	"io/fs"
)

// uiDist is the product's web UI, embedded at build time — only when the
// binary is built with -tags embedui (task build:agent-jk, after task
// build:ui). A fresh checkout's go test compiles without a UI build; the
// shipped binary carries it. `all:` keeps the dotfiles (vite emits none
// today; the prefix is the honest form).
//
//go:embed all:ui/dist
var uiDist embed.FS

// embeddedUI is the dist tree itself (//go:embed keeps the ui/dist
// prefix; MountUI takes the SPA's root — the directory holding
// index.html).
func embeddedUI() fs.FS {
	sub, err := fs.Sub(uiDist, "ui/dist")
	if err != nil {
		panic(err) // the embed directive names the directory; impossible by construction
	}
	return sub
}
