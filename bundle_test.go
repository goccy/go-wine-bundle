package winebundle_test

import (
	"encoding/binary"
	"io"
	"testing"

	winebundle "github.com/goccy/go-wine-bundle"
)

// TestOpenReadsTheFileSystem reads all of the embedded image. Each frame of it
// has a checksum, which is verified when the frame is decompressed.
func TestOpenReadsTheFileSystem(t *testing.T) {
	image, err := winebundle.Open()
	if err != nil {
		t.Fatal(err)
	}
	magic := make([]byte, 4)
	if _, err := image.ReadAt(magic, 1024); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(magic); got != 0xE0F5E1E2 {
		t.Errorf("the superblock begins with %#x, not as one of EROFS", got)
	}
	n, err := io.Copy(io.Discard, image)
	if err != nil || n != image.Size() {
		t.Errorf("read %d bytes of %d: %v", n, image.Size(), err)
	}
}
