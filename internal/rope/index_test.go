package rope

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf16"
)

// ByteOfRune and RuneOfUnit are how selections count: the editor holds
// them in runes and in UTF-16 units, and finds the bytes they are at.
func TestByteOfRuneAndRuneOfUnit(t *testing.T) {
	for _, s := range []string{"", "one line, no rune outside the BMP", sample()} {
		t.Run(fmt.Sprintf("%d bytes", len(s)), func(t *testing.T) {
			checkByteOfRuneAndRuneOfUnit(t, s)
		})
	}
}

func checkByteOfRuneAndRuneOfUnit(t *testing.T, s string) {
	t.Helper()
	n := New(s).Root()
	// The byte each rune starts at, the rune each UTF-16 unit is in, and
	// the runes and units there are.
	starts, holding, units := []int{}, []int{}, 0
	for i, r := range s {
		starts = append(starts, i)
		for range utf16.RuneLen(r) {
			holding = append(holding, len(starts)-1)
		}
		units += utf16.RuneLen(r)
	}
	starts = append(starts, len(s))
	runes := len(starts) - 1
	for index := range len(starts) {
		if got := ByteOfRune(n, index); got != starts[index] {
			t.Fatalf("ByteOfRune(%d) = %d, want %d", index, got, starts[index])
		}
	}
	// Past the last unit, the rune after the text.
	for index := range units + 2 {
		want := runes
		if index < len(holding) {
			want = holding[index]
		}
		if got := RuneOfUnit(n, index); got != want {
			t.Fatalf("RuneOfUnit(%d) = %d, want %d", index, got, want)
		}
	}
	// Clamped at both ends.
	for _, index := range []int{-5, -1} {
		if got := ByteOfRune(n, index); got != 0 {
			t.Errorf("ByteOfRune(%d) of the %d-byte text = %d, want 0", index, len(s), got)
		}
	}
	if got := ByteOfRune(n, len(starts)+5); got != len(s) {
		t.Errorf("ByteOfRune past the end of the %d-byte text = %d, want %d", len(s), got, len(s))
	}
	// The empty text holds no unit.
	if got := RuneOfUnit(nil, 0); got != 0 {
		t.Errorf("RuneOfUnit of the empty text = %d", got)
	}
}

// Replace counts runes, not bytes, as the selections of a text buffer do.
func TestReplaceByRunes(t *testing.T) {
	text := New(sample())
	s := text.String()
	runes := []rune(s)
	r := rand.New(rand.NewPCG(7, 8))
	for _, in := range []string{"", "é", "😀", "世界\n", strings.Repeat("x", 2*ChunkBytes)} {
		for range 50 {
			a := r.IntN(len(runes) + 1)
			b := a + r.IntN(min(len(runes)-a, 3000)+1)
			text = TextOf(Replace(text.Root(), a, b, in))
			runes = append(runes[:a:b], append([]rune(in), runes[b:]...)...)
			s = string(runes)
			if err := Check(text.Root()); err != nil {
				t.Fatalf("%v", err)
			}
			if text.String() != s || text.Len() != len(s) {
				t.Fatalf("replacing runes %d to %d by %d: the text differs", a, b, len([]rune(in)))
			}
			if got := Sum(text.Root()).Runes; got != len(runes) {
				t.Fatalf("Runes = %d, want %d", got, len(runes))
			}
		}
	}
	// An inverted range is the same as the other way round, and the ends
	// are clamped.
	one, two := TextOf(Replace(text.Root(), 20, 30, "x")), TextOf(Replace(text.Root(), 30, 20, "x"))
	want := string(runes[:20]) + "x" + string(runes[30:])
	if one.String() != two.String() || one.String() != want {
		t.Errorf("an inverted range replaced %q", one.String())
	}
	if got, want := TextOf(Replace(text.Root(), -3, 1, "y")).String(), "y"+string(runes[1:]); got != want {
		t.Errorf("a clamped range replaced %q", got)
	}
	// The tree of a text is its own.
	if !TextOf(text.Root()).Same(text) || TextOf(nil).Len() != 0 {
		t.Error("TextOf is not the text of the tree")
	}
}
