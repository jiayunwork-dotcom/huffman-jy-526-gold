// Package bitio provides bit-level writing and reading over byte slices.
package bitio

import (
	"errors"
	"fmt"
)

// Writer accumulates bits and hands back packed bytes.
type Writer struct {
	buf   []byte
	nbits int
}

// WriteBits appends a string of '0'/'1' characters.
func (w *Writer) WriteBits(s string) error {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '0':
			w.writeBit(0)
		case '1':
			w.writeBit(1)
		default:
			return fmt.Errorf("invalid bit character %q at index %d", s[i], i)
		}
	}
	return nil
}

func (w *Writer) writeBit(b int) {
	if w.nbits%8 == 0 {
		w.buf = append(w.buf, 0)
	}
	if b == 1 {
		w.buf[w.nbits/8] |= 1 << (7 - uint(w.nbits%8))
	}
	w.nbits++
}

// Bytes returns the packed bytes written so far.
func (w *Writer) Bytes() []byte {
	out := make([]byte, len(w.buf))
	copy(out, w.buf)
	return out
}

// BitLen returns the number of bits written.
func (w *Writer) BitLen() int { return w.nbits }

// Reader walks a packed bit stream of nbits bits.
type Reader struct {
	data  []byte
	nbits int
	pos   int
}

// NewReader wraps data containing nbits valid bits (starting at the MSB of
// data[0]). It errors when nbits exceeds the capacity of data.
func NewReader(data []byte, nbits int) (*Reader, error) {
	if nbits < 0 {
		return nil, errors.New("negative bit count")
	}
	if nbits > len(data)*8 {
		return nil, fmt.Errorf("nbits %d exceeds %d bits of data", nbits, len(data)*8)
	}
	return &Reader{data: data, nbits: nbits}, nil
}

// ReadBit returns the next bit (0 or 1) or an error at end of stream.
func (r *Reader) ReadBit() (int, error) {
	if r.pos >= r.nbits {
		return 0, errors.New("end of bit stream")
	}
	b := int(r.data[r.pos/8]>>(7-uint(r.pos%8))) & 1
	r.pos++
	return b, nil
}

// Remaining reports how many bits are left.
func (r *Reader) Remaining() int { return r.nbits - r.pos }
