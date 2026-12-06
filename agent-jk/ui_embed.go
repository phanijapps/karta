//go:build embedui

package main

import (
	"embed"
	"io/fs"
)

// uiDist is the product's web UI, embedded at build time — only when the
// binary is built with -tags embedui (task build:agent-jk, after task
// build:ui). A fresh checkout's go test compiles without a UI build; the
// shipped binary carries it.
//
//go:embed all:ui/dist
var uiDist embed.FS

// embeddedUI is the SPA's build root (the directory holding index.html)
// as the daemon's MountUI takes it. //go:embed keeps the directive's
// ui/dist prefix; distFS strips it. No error path: the directive names
// the directory, so the prefix is a constant, not a lookup.
func embeddedUI() fs.FS { return distFS{inner: uiDist} }

// distFS serves ui/dist/ as the root. The embed is a NAMED field, never
// an embedded one: an embedded embed.FS would promote ReadFile/Stat with
// the raw (prefixed) root past these methods, and fs.ReadFile, fs.Stat and
// the file server each take whichever the interface promotes — the first
// cut served nothing that way.
type distFS struct{ inner embed.FS }

const distPrefix = "ui/dist"

// at maps a root-relative name onto the embed's canonical path space:
// embed.FS rejects "." and "" under a prefix (ui/dist/. is not a file it
// knows), while the file server opens the root as "." — so the root maps
// to the directory itself, and anything else must be a valid path.
func (d distFS) at(name string) (string, error) {
	if name == "." || name == "" {
		return distPrefix, nil
	}
	if !fs.ValidPath(name) {
		return "", &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return distPrefix + "/" + name, nil
}

func (d distFS) Open(name string) (fs.File, error) {
	p, err := d.at(name)
	if err != nil {
		return nil, err
	}
	return d.inner.Open(p)
}

func (d distFS) Stat(name string) (fs.FileInfo, error) {
	f, err := d.Open(name)
	if err != nil {
		return nil, err
	}
	return f.Stat()
}

func (d distFS) ReadFile(name string) ([]byte, error) {
	p, err := d.at(name)
	if err != nil {
		return nil, err
	}
	return d.inner.ReadFile(p)
}

func (d distFS) ReadDir(name string) ([]fs.DirEntry, error) {
	p, err := d.at(name)
	if err != nil {
		return nil, err
	}
	return d.inner.ReadDir(p)
}
