package main

import (
	"fmt"
	"os"
	"strings"

	"huffman/internal/codec"
)

func usage() {
	fmt.Fprintln(os.Stderr, `usage: huffman <command> <args>

commands:
  compress   <input> <output>   compress a file
  decompress <input> <output>   restore a file
  info       <archive>          show original vs compressed size`)
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" && a != "--" {
			flags = append(flags, a)
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := reorderFlags(os.Args[2:])
	switch cmd {
	case "compress":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: huffman compress <input> <output>")
			os.Exit(2)
		}
		in, err := os.ReadFile(args[0])
		fail(err)
		arc, err := codec.Encode(in)
		fail(err)
		fail(os.WriteFile(args[1], arc, 0o644))
		fmt.Printf("compressed %d -> %d bytes\n", len(in), len(arc))
	case "decompress":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "usage: huffman decompress <input> <output>")
			os.Exit(2)
		}
		arc, err := os.ReadFile(args[0])
		fail(err)
		out, err := codec.Decode(arc)
		fail(err)
		fail(os.WriteFile(args[1], out, 0o644))
		fmt.Printf("decompressed %d -> %d bytes\n", len(arc), len(out))
	case "info":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "usage: huffman info <archive>")
			os.Exit(2)
		}
		arc, err := os.ReadFile(args[0])
		fail(err)
		out, err := codec.Decode(arc) // validates the archive fully
		fail(err)
		pct := 100.0
		if len(arc) > 0 {
			pct = float64(len(arc)) / float64(len(out)) * 100
		}
		fmt.Printf("archive %d bytes, original %d bytes (%.1f%%)\n", len(arc), len(out), pct)
	case "help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
}
