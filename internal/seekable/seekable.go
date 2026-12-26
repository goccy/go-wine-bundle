// Package seekable reads files in zstd's seekable format: independent frames,
// with a table of their sizes at the end. Any part is read by decompressing
// the frames that have it, in memory.
package seekable

import (
	"container/list"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sort"
	"sync"

	"github.com/klauspost/compress/zstd"
)

const (
	skippableMagic = 0x184D2A5E
	seekableMagic  = 0x8F92EAB1
	headerSize     = 8 // of the table: the skippable frame's magic and size
	footerSize     = 9 // of the table: frames, descriptor, magic

	// maxFrame bounds what a frame makes a Reader allocate.
	maxFrame = 64 << 20

	// cachedFrames is how many decompressed frames a Reader keeps: files are
	// read in pieces much smaller than a frame.
	cachedFrames = 16
)

// Reader reads the decompressed file. It may be used by several goroutines at
// once.
type Reader struct {
	size    int64
	frames  []frame
	decoder *zstd.Decoder

	mu sync.Mutex
	// cache has the frames used last, of type *cachedFrame, the latest
	// first, and cached the place of each in it by its number.
	cache  *list.List
	cached map[int]*list.Element
}

type frame struct {
	compressed  []byte
	start, size int64 // of its content in the decompressed file
}

// cachedFrame is a frame of the cache. load returns its content, which the
// first call decompresses.
type cachedFrame struct {
	number int
	load   func() ([]byte, error)
}

// Open returns the decompressed file of data, which must not change.
func Open(data []byte) (*io.SectionReader, error) {
	reader, err := NewReader(data)
	if err != nil {
		return nil, err
	}
	return io.NewSectionReader(reader, 0, reader.Size()), nil
}

// NewReader returns a Reader of data, which must not change.
func NewReader(data []byte) (*Reader, error) {
	if len(data) < headerSize+footerSize ||
		binary.LittleEndian.Uint32(data[len(data)-4:]) != seekableMagic {
		return nil, errors.New("seekable: not a file of zstd's seekable format")
	}
	footer := data[len(data)-footerSize:]
	if footer[4] != 0 {
		return nil, fmt.Errorf("seekable: a table with the descriptor %#x, which is not supported", footer[4])
	}
	count := int64(binary.LittleEndian.Uint32(footer))
	tableSize := headerSize + 8*count + footerSize
	if tableSize > int64(len(data)) {
		return nil, errors.New("seekable: the table is cut short")
	}
	rest, table := data[:int64(len(data))-tableSize], data[int64(len(data))-tableSize:]
	if binary.LittleEndian.Uint32(table) != skippableMagic ||
		int64(binary.LittleEndian.Uint32(table[4:])) != tableSize-headerSize {
		return nil, errors.New("seekable: the table does not begin where its size says")
	}

	r := &Reader{frames: make([]frame, count), cache: list.New(), cached: map[int]*list.Element{}}
	for i := range r.frames {
		entry := table[headerSize+8*i:]
		compressed, size := int64(binary.LittleEndian.Uint32(entry)), int64(binary.LittleEndian.Uint32(entry[4:]))
		if compressed > int64(len(rest)) || size > maxFrame {
			return nil, fmt.Errorf("seekable: frame %d of %d bytes, %d decompressed", i, compressed, size)
		}
		r.frames[i] = frame{compressed: rest[:compressed], start: r.size, size: size}
		rest = rest[compressed:]
		r.size += size
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("seekable: %d bytes that are in no frame", len(rest))
	}
	var err error
	r.decoder, err = zstd.NewReader(nil, zstd.WithDecoderMaxMemory(maxFrame))
	if err != nil {
		return nil, fmt.Errorf("seekable: %w", err)
	}
	return r, nil
}

// Size is the size of the decompressed file in bytes.
func (r *Reader) Size() int64 { return r.size }

// ReadAt implements io.ReaderAt.
func (r *Reader) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("seekable: a negative offset")
	}
	n := 0
	// The first frame that ends after off.
	number := sort.Search(len(r.frames), func(i int) bool { return r.frames[i].start+r.frames[i].size > off })
	for ; n < len(p) && number < len(r.frames); number++ {
		content, err := r.content(number)
		if err != nil {
			return n, err
		}
		n += copy(p[n:], content[off+int64(n)-r.frames[number].start:])
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// content returns a frame's content: from the cache, or decompressed once for
// all who ask for it meanwhile, without keeping others waiting.
func (r *Reader) content(number int) ([]byte, error) {
	r.mu.Lock()
	element, ok := r.cached[number]
	if ok {
		r.cache.MoveToFront(element)
	} else {
		element = r.cache.PushFront(&cachedFrame{number: number, load: sync.OnceValues(func() ([]byte, error) {
			f := r.frames[number]
			content, err := r.decoder.DecodeAll(f.compressed, make([]byte, 0, f.size))
			if err == nil && int64(len(content)) != f.size {
				err = fmt.Errorf("%d bytes, and %d in the table", len(content), f.size)
			}
			if err != nil {
				return nil, fmt.Errorf("seekable: frame %d: %w", number, err)
			}
			return content, nil
		})})
		r.cached[number] = element
		if r.cache.Len() > cachedFrames {
			delete(r.cached, r.cache.Remove(r.cache.Back()).(*cachedFrame).number)
		}
	}
	load := element.Value.(*cachedFrame).load
	r.mu.Unlock()
	return load()
}
