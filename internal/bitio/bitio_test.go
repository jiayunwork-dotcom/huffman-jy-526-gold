package bitio

import "testing"

func TestWriterReaderRoundTrip(t *testing.T) {
	w := &Writer{}
	if err := w.WriteBits("101100101"); err != nil {
		t.Fatal(err)
	}
	if w.BitLen() != 9 {
		t.Fatalf("BitLen = %d, want 9", w.BitLen())
	}
	r, err := NewReader(w.Bytes(), w.BitLen())
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for {
		b, err := r.ReadBit()
		if err != nil {
			break
		}
		if b == 0 {
			got += "0"
		} else {
			got += "1"
		}
	}
	if got != "101100101" {
		t.Errorf("round trip = %q, want 101100101", got)
	}
	if r.Remaining() != 0 {
		t.Errorf("Remaining = %d, want 0", r.Remaining())
	}
}

func TestWriterRejectsBadBits(t *testing.T) {
	w := &Writer{}
	if err := w.WriteBits("10x"); err == nil {
		t.Error("expected error for non-bit character")
	}
	if w.BitLen() != 2 {
		t.Errorf("two valid bits should be kept, got %d", w.BitLen())
	}
}

func TestReaderEOF(t *testing.T) {
	r, err := NewReader([]byte{0xFF}, 8)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		if _, err := r.ReadBit(); err != nil {
			t.Fatalf("bit %d: %v", i, err)
		}
	}
	if _, err := r.ReadBit(); err == nil {
		t.Error("expected error at end of stream")
	}
}

func TestReaderRejectsBadLengths(t *testing.T) {
	if _, err := NewReader(nil, -1); err == nil {
		t.Error("expected error for negative nbits")
	}
	if _, err := NewReader([]byte{0x00}, 9); err == nil {
		t.Error("expected error when nbits exceeds data")
	}
}
