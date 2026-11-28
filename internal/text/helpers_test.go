package text

import (
	"hash/maphash"
	"slices"
	"testing"
)

// TestUTF16Text checks the UTF-16 a typesetter shapes and the rune each
// unit came from: BMP runes one unit each, astral ones a surrogate pair
// of the same rune, bad ones an error.
func TestUTF16Text(t *testing.T) {
	text, index := utf16Text([]rune{'a', '👍', 'b', 0xD800})
	want := []uint16{'a', 0xD83D, 0xDC4D, 'b', 0xFFFD}
	if !slices.Equal(text, want) {
		t.Errorf("text %v, want %v", text, want)
	}
	wantIndex := []int{0, 1, 1, 2, 3, 4}
	if !slices.Equal(index, wantIndex) {
		t.Errorf("index %v, want %v", index, wantIndex)
	}

	// Appending keeps the units and indexes the appended runes from 0,
	// as a run's own text.
	text2, index2 := appendUTF16(text, index, []rune{'c'})
	if !slices.Equal(text2, append(want, 'c')) || !slices.Equal(index2, append(wantIndex, 0, 1)) {
		t.Errorf("appended %v of %v", text2, index2)
	}
}

// TestBreakAt checks where a line may break in UTF-16 units: not within
// a surrogate pair, only where the runes break.
func TestBreakAt(t *testing.T) {
	// a 👍 b: units a,(hi,lo),b, breaks after a and b.
	breaks := []bool{false, true, false, false, true}
	index := []int{0, 1, 1, 2, 3}
	if breakAt(breaks, index, 1) != true {
		t.Error("a line may not break after a")
	}
	if breakAt(breaks, index, 2) != false {
		t.Error("a line breaks within the surrogate pair")
	}
	if breakAt(breaks, index, 3) != false {
		t.Error("a line breaks where its rune does not")
	}
}

// TestPlainLatin checks the text that breaks as ASCII does: letters of
// Latin-1, and no control, tab or mark apart.
func TestPlainLatin(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"hello, world 9!", true},
		{"café naïve", true},
		{"\ttab", false},
		{"line\nbreak", false},
		{"中", false},
		{"emoji 👍", false},
		{"del\x7f", false},
	} {
		if got := plainLatin([]rune(c.s)); got != c.want {
			t.Errorf("plainLatin(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// TestPlainWord checks the lines that can only break before or after a
// word: letters and digits, an apostrophe among them, opened and closed
// by quotes, brackets and punctuation.
func TestPlainWord(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"don't", true},
		{"(quote)", true},
		{"\"9\"", true},
		{"end.", true},
		{"", false},
		{"''", false},
		{"semi;colon", false},
	} {
		if got := plainWord([]rune(c.s)); got != c.want {
			t.Errorf("plainWord(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// TestRuneIndex checks the identity index a BMP text keeps.
func TestRuneIndex(t *testing.T) {
	got := runeIndex(nil, 3)
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("index %v, want 0..3", got)
	}
	// Growing past a reused index remakes it.
	if got := runeIndex(make([]int, 8, 8), 3); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("reused index %v, want 0..3", got)
	}
}

// TestGrowTo checks the room a wrap asks for: at least n, reusing what
// fits.
func TestGrowTo(t *testing.T) {
	s := growTo(make([]int, 2, 2), 4)
	if len(s) != 4 || cap(s) < 4 {
		t.Errorf("grew to %d of %d", len(s), cap(s))
	}
	s = growTo(make([]int, 6, 6), 4)
	if len(s) != 4 || cap(s) < 6 {
		t.Errorf("cut to %d of %d", len(s), cap(s))
	}
}

// TestTextHash checks what a text comes to in a key: the same text the
// same, another text another.
func TestTextHash(t *testing.T) {
	seed := maphash.MakeSeed()
	if textHash(seed, []rune("abc")) != textHash(seed, []rune("abc")) {
		t.Error("the same text hashed apart")
	}
	if textHash(seed, []rune("abc")) == textHash(seed, []rune("abd")) {
		t.Error("another text hashed together")
	}
}
