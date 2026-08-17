// Package codec implements the huffman archive format: a magic header, the
// symbol frequency table and the packed bitstream.
package codec

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"huffman/internal/bitio"
	"huffman/internal/tree"
)

var magic = []byte("HUF1")

// Encode compresses data into the archive format.
func Encode(data []byte) ([]byte, error) {
	f := tree.Count(data)
	var out []byte
	out = append(out, magic...)
	out = binary.AppendUvarint(out, uint64(len(f)))
	syms := f.Symbols()
	for _, s := range syms {
		out = append(out, s)
		out = binary.AppendUvarint(out, uint64(f[s]))
	}
	out = binary.AppendUvarint(out, uint64(len(data)))

	if len(data) == 0 {
		return out, nil
	}
	root, err := tree.BuildTree(f)
	if err != nil {
		return nil, err
	}
	codes := tree.Codes(root)
	w := &bitio.Writer{}
	for _, b := range data {
		if err := w.WriteBits(codes[b]); err != nil {
			return nil, err
		}
	}
	out = binary.AppendUvarint(out, uint64(w.BitLen()))
	return append(out, w.Bytes()...), nil
}

// Decode restores the original bytes from an archive produced by Encode.
func Decode(arc []byte) ([]byte, error) {
	if len(arc) < len(magic) || string(arc[:4]) != string(magic) {
		return nil, errors.New("not a huffman archive (bad magic)")
	}
	pos := 4
	readUvarint := func() (uint64, error) {
		v, n := binary.Uvarint(arc[pos:])
		if n <= 0 {
			return 0, errors.New("corrupt header: bad varint")
		}
		pos += n
		return v, nil
	}
	nsyms, err := readUvarint()
	if err != nil {
		return nil, err
	}
	if nsyms > 256 {
		return nil, fmt.Errorf("corrupt header: %d symbols", nsyms)
	}
	f := tree.Frequencies{}
	for i := uint64(0); i < nsyms; i++ {
		if pos >= len(arc) {
			return nil, errors.New("corrupt header: truncated symbol table")
		}
		sym := arc[pos]
		pos++
		cnt, err := readUvarint()
		if err != nil {
			return nil, err
		}
		if cnt == 0 {
			return nil, errors.New("corrupt header: zero frequency")
		}
		f[sym] = int(cnt)
	}
	origLen, err := readUvarint()
	if err != nil {
		return nil, err
	}
	if origLen == 0 {
		if pos != len(arc) {
			return nil, errors.New("trailing bytes after empty payload")
		}
		return []byte{}, nil
	}
	bitLen, err := readUvarint()
	if err != nil {
		return nil, err
	}
	payload := arc[pos:]
	r, err := bitio.NewReader(payload, int(bitLen))
	if err != nil {
		return nil, err
	}
	root, err := tree.BuildTree(f)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, origLen)
	if root.Leaf {
		// Single-symbol archive: every "0" bit stands for one symbol.
		for i := uint64(0); i < origLen; i++ {
			if _, err := r.ReadBit(); err != nil {
				return nil, fmt.Errorf("payload exhausted after %d of %d bytes: %w", i, origLen, io.ErrUnexpectedEOF)
			}
			out = append(out, root.Sym)
		}
	} else {
		for uint64(len(out)) < origLen {
			node := root
			for !node.Leaf {
				b, err := r.ReadBit()
				if err != nil {
					return nil, fmt.Errorf("payload exhausted after %d of %d bytes: %w", len(out), origLen, io.ErrUnexpectedEOF)
				}
				if b == 0 {
					node = node.Left
				} else {
					node = node.Right
				}
			}
			out = append(out, node.Sym)
		}
	}
	if r.Remaining() != 0 {
		return nil, errors.New("corrupt payload: trailing bits")
	}
	return out, nil
}
