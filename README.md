# huffman

Huffman coding file compressor, standard library only. Encodes a compact
header (symbol frequency table) plus the bitstream so the decoder can rebuild
the exact same deterministic tree.

## Build & Test

```sh
go build ./...
go test ./...
```

## Usage

```sh
huffman compress   <input> <output>
huffman decompress <input> <output>
huffman info       <archive>
```

## Packages

- `internal/tree` — frequency counting, deterministic tree building, code tables
- `internal/bitio` — bit-level writer/reader
- `internal/codec` — archive format (header + bitstream), encode/decode

Deterministic tie-breaking: leaves are seeded in ascending symbol order and
internal nodes in creation order, so encoder and decoder always agree.

## Example

`example/sample.txt` can be round-tripped:

```sh
huffman compress example/sample.txt /tmp/sample.huf
huffman decompress /tmp/sample.huf /tmp/sample.out
diff example/sample.txt /tmp/sample.out
```
