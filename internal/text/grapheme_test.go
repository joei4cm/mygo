package text

import (
	"slices"
	"testing"
)

// TestIsCombiningMark checks what Backspace takes alone: combining marks,
// Sara am, and no variation selector, which goes unseen in an emoji
// sequence.
func TestIsCombiningMark(t *testing.T) {
	for _, c := range []struct {
		r    rune
		want bool
	}{
		{'a', false}, {'ำ', true}, {'ຳ', true},
		{0x0301, true}, {0x0327, true}, {0x0E31, true}, {0x3099, true},
		{0xFE0F, false}, {0xFE0E, false},
	} {
		if got := IsCombiningMark(c.r); got != c.want {
			t.Errorf("IsCombiningMark(%#x) = %v, want %v", c.r, got, c.want)
		}
	}
}

// starts returns where every grapheme of s starts, and the text's end.
func starts(s string) []int {
	var b Boundaries
	b.Reset([]rune(s))
	var out []int
	for i := 0; i < len(b.runes); {
		out = append(out, i)
		i = b.NextGrapheme(i)
	}
	return append(out, len(b.runes))
}

// TestGraphemeMovement checks where the graphemes of texts of combining
// marks and emoji start, and how a caret walks them from either end.
func TestGraphemeMovement(t *testing.T) {
	for _, c := range []struct {
		s string
		// next is where each grapheme ends, walking from the start, and
		// prev where the one before starts, walking from the end.
		next, prev, at []int
	}{
		{"abc", []int{1, 2, 3}, []int{2, 1, 0}, []int{0, 1, 2, 3}},
		{"café", []int{1, 2, 3, 5}, []int{3, 2, 1, 0}, []int{0, 1, 2, 3, 5}},
		{"a👍b", []int{1, 2, 3}, []int{2, 1, 0}, []int{0, 1, 2, 3}},
		// A family of two joins no further than the person and its
		// modifiers: the segmenter keeps the emoji apart.
		{"a\U0001F468\u200D\U0001F469", []int{1, 4}, []int{1, 0}, []int{0, 1, 4}},
	} {
		var b Boundaries
		runes := []rune(c.s)
		b.Reset(runes)
		var got []int
		for i := 0; ; {
			j := b.NextGrapheme(i)
			if j == i {
				break
			}
			got, i = append(got, j), j
		}
		if !slices.Equal(got, c.next) {
			t.Errorf("%q NextGrapheme walks %v, want %v", c.s, got, c.next)
		}
		got = got[:0]
		for i := len(runes); ; {
			j := b.PrevGrapheme(i)
			if j == i {
				break
			}
			got, i = append(got, j), j
		}
		if !slices.Equal(got, c.prev) {
			t.Errorf("%q PrevGrapheme walks %v, want %v", c.s, got, c.prev)
		}
		if at := starts(c.s); !slices.Equal(at, c.at) {
			t.Errorf("%q starts at %v, want %v", c.s, at, c.at)
		}
	}

	// Past the text, a caret's next is its end, and its previous
	// stays at the text's end.
	var b Boundaries
	b.Reset([]rune("ab"))
	if got := b.NextGrapheme(2); got != 2 {
		t.Errorf("NextGrapheme(2) = %d, want 2", got)
	}
	if got := b.PrevGrapheme(5); got != 2 {
		t.Errorf("PrevGrapheme(5) = %d, want 2", got)
	}
}
