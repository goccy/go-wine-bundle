// Package arm64 has Wine for arm64 in the program: the arm64 Linux image of
// github.com/goccy/wine-image, which runs Windows programs for arm64, and those
// for x64 through FEX, as an EROFS file system.
//
// The image is compressed. What is read of it is decompressed in memory when
// it is read; no file is written.
package arm64

import (
	_ "embed"
	"io"

	"github.com/goccy/go-wine-bundle/internal/seekable"
)

// The file of a release of wine-image as it is, so that the release's
// attestation is of it: see the Makefile.
//
//go:embed wine-arm64.erofs.zst
var file []byte

// Open returns the file system. Its ReadAt may be called by several goroutines
// at once. It keeps up to 64 MiB of the file system decompressed.
func Open() (*io.SectionReader, error) { return seekable.Open(file) }
