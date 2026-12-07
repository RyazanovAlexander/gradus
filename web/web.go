// Package web is the interface of gradus as the browser gets it: the build of web/ that Vite
// writes into web/dist/ (`just ci-build`), embedded into the binary. The binary is built from that
// build, so a Go build or check before it fails: the folder is not in the repository.
package web

import (
	"embed"
	"io/fs"
)

// The whole build: all: takes in the files whose names begin with _ or ., which a plain pattern
// leaves out, and Vite may name a chunk so.
//
//go:embed all:dist
var dist embed.FS

// Dist is the build: index.html at its root and the files it loads under assets/.
func Dist() fs.FS {
	// fs.Sub fails only on a name that is not a valid path, and "dist" is one.
	files, _ := fs.Sub(dist, "dist")
	return files
}
