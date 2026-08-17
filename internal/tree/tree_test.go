package tree

import "testing"

func TestCountFrequencies(t *testing.T) {
	f := Count([]byte("aab"))
	if f['a'] != 2 || f['b'] != 1 || len(f) != 2 {
		t.Errorf("Count = %v", f)
	}
	if got := f.Symbols(); len(got) != 2 || got[0] != 'a' || got[1] != 'b' {
		t.Errorf("Symbols = %q", got)
	}
}

func TestBuildTreeErrors(t *testing.T) {
	if _, err := BuildTree(Frequencies{}); err == nil {
		t.Error("expected error for empty frequencies")
	}
	if _, err := BuildTree(Frequencies{'x': 0, 'y': 3}); err != nil {
		t.Errorf("zero counts should be ignored, got %v", err)
	}
}

func TestBuildTreeSingleSymbol(t *testing.T) {
	root, err := BuildTree(Frequencies{'z': 5})
	if err != nil {
		t.Fatal(err)
	}
	if !root.Leaf || root.Sym != 'z' {
		t.Errorf("single-symbol tree should be a leaf, got %+v", root)
	}
	codes := Codes(root)
	if codes['z'] != "0" {
		t.Errorf("single symbol code = %q, want 0", codes['z'])
	}
}

func TestCodesPrefixFree(t *testing.T) {
	root, err := BuildTree(Count([]byte("mississippi river")))
	if err != nil {
		t.Fatal(err)
	}
	codes := Codes(root)
	for a, ca := range codes {
		for b, cb := range codes {
			if a != b && len(ca) <= len(cb) && ca == cb[:len(ca)] {
				t.Errorf("code of %q (%q) is a prefix of code of %q (%q)", a, ca, b, cb)
			}
		}
	}
	// More frequent symbols never get longer codes than rare ones.
	if len(codes['i']) > len(codes['v']) {
		t.Errorf("frequent 'i' code %q longer than rare 'v' code %q", codes['i'], codes['v'])
	}
}

func TestBuildTreeDeterministic(t *testing.T) {
	data := []byte("determinism test: aabbbccc dd ee")
	r1, err := BuildTree(Count(data))
	if err != nil {
		t.Fatal(err)
	}
	r2, err := BuildTree(Count(data))
	if err != nil {
		t.Fatal(err)
	}
	c1, c2 := Codes(r1), Codes(r2)
	if len(c1) != len(c2) {
		t.Fatalf("code table sizes differ")
	}
	for k, v := range c1 {
		if c2[k] != v {
			t.Errorf("code for %q differs: %q vs %q", k, v, c2[k])
		}
	}
}
