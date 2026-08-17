package codec

import (
	"bytes"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	inputs := [][]byte{
		[]byte("the quick brown fox jumps over the lazy dog"),
		[]byte("aaaaaaaaaaaaaaaaaaaaaaaaaaa"),
		{0x00, 0xFF, 0x00, 0x55, 0xAA, 0x55, 0x00, 0xFF},
		bytes.Repeat([]byte("abcabcabcXYZ"), 40),
	}
	for _, in := range inputs {
		arc, err := Encode(in)
		if err != nil {
			t.Fatalf("Encode: %v", err)
		}
		out, err := Decode(arc)
		if err != nil {
			t.Fatalf("Decode: %v", err)
		}
		if !bytes.Equal(in, out) {
			t.Errorf("round trip mismatch for %q", in)
		}
	}
}

func TestEncodeEmptyInput(t *testing.T) {
	arc, err := Encode(nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decode(arc)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Errorf("expected empty output, got %q", out)
	}
}

func TestEncodeSingleSymbol(t *testing.T) {
	arc, err := Encode(bytes.Repeat([]byte("q"), 100))
	if err != nil {
		t.Fatal(err)
	}
	if len(arc) >= 100 {
		t.Errorf("single-symbol archive should be small, got %d bytes", len(arc))
	}
	out, err := Decode(arc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, bytes.Repeat([]byte("q"), 100)) {
		t.Error("single symbol round trip failed")
	}
}

func TestEncodeCompressesSkewedData(t *testing.T) {
	in := bytes.Repeat([]byte("aaaaab"), 500) // heavily skewed
	arc, err := Encode(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(arc) >= len(in) {
		t.Errorf("expected compression on skewed data: in=%d arc=%d", len(in), len(arc))
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	cases := [][]byte{
		nil,
		[]byte("nope"),
		[]byte("HUF1\xff\xff\xff\xff"),
	}
	for i, arc := range cases {
		if _, err := Decode(arc); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestDecodeRejectsTruncatedPayload(t *testing.T) {
	arc, err := Encode([]byte("hello huffman world, hello again"))
	if err != nil {
		t.Fatal(err)
	}
	// Cut the payload in half.
	cut := arc[:len(arc)-4]
	if _, err := Decode(cut); err == nil {
		t.Error("expected error for truncated archive")
	}
}
