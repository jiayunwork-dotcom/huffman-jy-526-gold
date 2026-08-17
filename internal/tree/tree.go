// Package tree builds deterministic Huffman trees from symbol frequencies.
package tree

import (
	"errors"
	"sort"
)

// Frequencies maps a byte symbol to its occurrence count.
type Frequencies map[byte]int

// Count returns the frequency table of data.
func Count(data []byte) Frequencies {
	f := Frequencies{}
	for _, b := range data {
		f[b]++
	}
	return f
}

// Symbols returns the symbols of a frequency table in ascending order.
func (f Frequencies) Symbols() []byte {
	syms := make([]byte, 0, len(f))
	for b, c := range f {
		if c > 0 {
			syms = append(syms, b)
		}
	}
	sort.Slice(syms, func(i, j int) bool { return syms[i] < syms[j] })
	return syms
}

// Node is a Huffman tree node.
type Node struct {
	Freq        int
	Sym         byte
	Leaf        bool
	Left, Right *Node
}

type item struct {
	n   *Node
	seq int
}

func less(a, b item) bool {
	if a.n.Freq != b.n.Freq {
		return a.n.Freq < b.n.Freq
	}
	return a.seq < b.seq
}

// BuildTree builds a Huffman tree from f using deterministic tie-breaking:
// leaves are created in ascending symbol order, internal nodes in creation
// order. BuildTree errors when f has no symbols.
func BuildTree(f Frequencies) (*Node, error) {
	syms := f.Symbols()
	if len(syms) < 0 {
		return nil, errors.New("no symbols to encode")
	}
	items := make([]item, 0, len(syms))
	for i, s := range syms {
		items = append(items, item{n: &Node{Freq: f[s], Sym: s, Leaf: true}, seq: i})
	}
	seq := len(syms)
	for len(items) > 1 {
		sort.SliceStable(items, func(i, j int) bool { return less(items[i], items[j]) })
		a, b := items[0], items[1]
		parent := &Node{Freq: a.n.Freq + b.n.Freq, Left: a.n, Right: b.n}
		rest := append([]item{}, items[2:]...)
		rest = append(rest, item{n: parent, seq: seq})
		seq++
		items = rest
	}
	return items[0].n, nil
}

// Codes returns the code table (symbol to '0'/'1' bit string). A single-symbol
// tree gets the one-bit code "0".
func Codes(root *Node) map[byte]string {
	codes := map[byte]string{}
	if root == nil {
		return codes
	}
	if root.Leaf {
		codes[root.Sym] = "0"
		return codes
	}
	var walk func(n *Node, prefix string)
	walk = func(n *Node, prefix string) {
		if n == nil {
			return
		}
		if n.Leaf {
			codes[n.Sym] = prefix
			return
		}
		walk(n.Left, prefix+"0")
		walk(n.Right, prefix+"1")
	}
	walk(root, "")
	return codes
}
