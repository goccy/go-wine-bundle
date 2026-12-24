package seekable_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/goccy/go-wine-bundle/internal/seekable"
)

const frameSize = 64 << 10

// content is of more frames than a Reader keeps, the last one shorter.
func content() []byte {
	random := rand.New(rand.NewPCG(3, 4))
	data := make([]byte, 40*frameSize+1234)
	for i := range data {
		data[i] = byte(random.IntN(16))
	}
	return data
}

// compressed is data in the seekable format.
func compressed(t *testing.T, data []byte) []byte {
	t.Helper()
	encoder, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer encoder.Close()
	var out, entries []byte
	frames := uint32(0)
	for ; len(data) > 0; frames++ {
		part := data[:min(frameSize, len(data))]
		data = data[len(part):]
		before := len(out)
		out = encoder.EncodeAll(part, out)
		entries = binary.LittleEndian.AppendUint32(entries, uint32(len(out)-before))
		entries = binary.LittleEndian.AppendUint32(entries, uint32(len(part)))
	}
	out = binary.LittleEndian.AppendUint32(out, 0x184D2A5E)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(entries)+9))
	out = append(out, entries...)
	out = binary.LittleEndian.AppendUint32(out, frames)
	out = append(out, 0)
	return binary.LittleEndian.AppendUint32(out, 0x8F92EAB1)
}

func TestReaderReadsTheFile(t *testing.T) {
	data := content()
	for _, size := range []int{0, 1, frameSize, frameSize + 1, len(data)} {
		r, err := seekable.NewReader(compressed(t, data[:size]))
		if err != nil {
			t.Fatalf("%d bytes: %v", size, err)
		}
		if r.Size() != int64(size) {
			t.Errorf("%d bytes: the size is %d", size, r.Size())
		}
		got, err := io.ReadAll(io.NewSectionReader(r, 0, r.Size()+1))
		if err != nil || !bytes.Equal(got, data[:size]) {
			t.Errorf("%d bytes: read %d others, %v", size, len(got), err)
		}
	}
}

func TestReaderIsReadByManyAtOnce(t *testing.T) {
	data := content()
	r, err := seekable.NewReader(compressed(t, data))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for seed := range uint64(8) {
		wg.Go(func() {
			random := rand.New(rand.NewPCG(seed, 5))
			for range 300 {
				off := random.IntN(len(data) + 10)
				p := make([]byte, random.IntN(3*frameSize))
				var want []byte
				if off < len(data) {
					want = data[off:min(off+len(p), len(data))]
				}
				n, err := r.ReadAt(p, int64(off))
				if !bytes.Equal(p[:n], want) || (n < len(p)) != errors.Is(err, io.EOF) || (n == len(p) && err != nil) {
					t.Errorf("%d bytes at %d: read %d, want %d, %v", len(p), off, n, len(want), err)
				}
			}
		})
	}
	wg.Wait()
}

func TestReaderRefusesADamagedFile(t *testing.T) {
	good := compressed(t, content()[:3*frameSize])
	table := len(good) - 9 - 3*8 - 8
	changed := func(at int) []byte {
		data := bytes.Clone(good)
		data[at] ^= 0x40
		return data
	}
	for name, data := range map[string][]byte{
		"empty":                  nil,
		"cut short":              good[:len(good)-1],
		"only a table":           good[table:],
		"followed":               append(bytes.Clone(good), 0),
		"preceded":               append([]byte{0}, good...),
		"other magic":            changed(len(good) - 1),
		"checksums in the table": changed(len(good) - 5),
		"more frames":            changed(len(good) - 9),
		"other table size":       changed(table + 4),
		"other compressed size":  changed(table + 8),
		"huge frame":             changed(table + 8 + 7),
	} {
		if _, err := seekable.NewReader(data); err == nil {
			t.Errorf("%s: no error", name)
		}
	}

	// A frame is read, and found damaged, when it is needed. Each has a
	// checksum of its content.
	r, err := seekable.NewReader(changed(table / 2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, io.NewSectionReader(r, 0, r.Size())); err == nil {
		t.Error("a damaged frame was read")
	}
}
