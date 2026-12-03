package ordering

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBetween(t *testing.T) {
	// Cases from the fractional-indexing reference test suite.
	want := []struct{ lo, hi, key string }{
		{"", "", "a0"}, {"", "a0", "Zz"}, {"", "Zz", "Zy"}, {"a0", "", "a1"}, {"a1", "", "a2"},
		{"a0", "a1", "a0V"}, {"a1", "a2", "a1V"}, {"a0V", "a1", "a0l"}, {"Zz", "a0", "ZzV"},
		{"Zz", "a1", "a0"}, {"", "Y00", "Xzzz"}, {"bzz", "", "c000"}, {"a0", "a0V", "a0G"},
		{"a0", "a0G", "a08"}, {"b125", "b129", "b127"}, {"a0", "a1V", "a1"}, {"Zz", "a01", "a0"},
		{"", "a0V", "a0"}, {"", "b999", "b99"},
	}
	for _, tt := range want {
		got, err := Between(tt.lo, tt.hi)
		if err != nil || got != tt.key {
			t.Errorf("Between(%q, %q) = %q, %v; want %q", tt.lo, tt.hi, got, err, tt.key)
		}
	}
	tests := []struct{ lo, hi string }{{"a0", "a0V"}, {"Zz", "a0"}, {"a5", ""}, {"", "a5"}}
	for _, tt := range tests {
		k, err := Between(tt.lo, tt.hi)
		if err != nil {
			t.Fatalf("Between(%q, %q): %v", tt.lo, tt.hi, err)
		}
		if k <= tt.lo || (tt.hi != "" && k >= tt.hi) {
			t.Errorf("Between(%q, %q) = %q, not strictly between", tt.lo, tt.hi, k)
		}
	}
}

func TestBetweenRejectsBadInput(t *testing.T) {
	for _, tt := range []struct{ lo, hi string }{{"a1", "a0"}, {"a0", "a0"}, {"a0-", ""}, {"a00", ""}, {"0", ""}} {
		if _, err := Between(tt.lo, tt.hi); err == nil {
			t.Errorf("Between(%q, %q) should fail", tt.lo, tt.hi)
		}
	}
}

// TestRandomInserts keeps inserting at random spots, as people dragging cards
// around would, and checks the keys stay distinct, ordered and short.
func TestRandomInserts(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	keys := []string{After("")}
	for range 5000 {
		i := r.IntN(len(keys) + 1)
		lo, hi := "", ""
		if i > 0 {
			lo = keys[i-1]
		}
		if i < len(keys) {
			hi = keys[i]
		}
		k, err := Between(lo, hi)
		if err != nil {
			t.Fatal(err)
		}
		keys = slices.Insert(keys, i, k)
	}
	if !slices.IsSorted(keys) {
		t.Fatal("keys out of order")
	}
	for i := 1; i < len(keys); i++ {
		if keys[i] == keys[i-1] {
			t.Fatalf("duplicate key %q", keys[i])
		}
	}
	longest := 0
	for _, k := range keys {
		longest = max(longest, len(k))
	}
	if longest > 20 {
		t.Errorf("longest key after 5000 random inserts = %d chars", longest)
	}
}

// TestAppendingStaysShort covers the common case: adding cards to the end.
func TestAppendingStaysShort(t *testing.T) {
	k := ""
	for range 1000 {
		k = After(k)
	}
	if len(k) > 4 {
		t.Errorf("1000 appends gave a %d-char key %q", len(k), k)
	}
}
