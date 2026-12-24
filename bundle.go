// Package winebundle has Wine in the program: the Linux image of
// github.com/goccy/wine-image, which runs 64-bit Windows programs, as an EROFS
// file system.
//
// The image is compressed. What is read of it is decompressed in memory when
// it is read; no file is written.
package winebundle

import (
	_ "embed"
	"io"

	"github.com/goccy/go-wine-bundle/internal/seekable"
)

// The file of a release of wine-image as it is, so that the release's
// attestation is of it: see the Makefile.
//
//go:embed wine.erofs.zst
var file []byte

// Open returns the file system. Its ReadAt may be called by several goroutines
// at once. It keeps up to 64 MiB of the file system decompressed.
func Open() (*io.SectionReader, error) {
	reader, err := seekable.NewReader(file)
	if err != nil {
		return nil, err
	}
	return io.NewSectionReader(reader, 0, reader.Size()), nil
}
