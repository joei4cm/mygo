package rope

import (
	"strings"
	"testing"
)

// nodeText reads a tree back as a string.
func nodeText(n *Node) string {
	var b strings.Builder
	Chunks(n, 0, Sum(n).Bytes, func(s string) bool {
		b.WriteString(s)
		return true
	})
	return b.String()
}

// Replace works in runes, not bytes, and clamps its range to the text.
func TestReplaceRunes(t *testing.T) {
	s := strings.Repeat("ab", 3000) + "héllo 世界"
	n := Build(s)
	// "héllo" starts at rune 6000.
	got := nodeText(Replace(n, 6000, 6005, "X"))
	if want := strings.Repeat("ab", 3000) + "X 世界"; got != want {
		t.Fatalf("replace = %q…", got[len(got)-20:])
	}
	// A range asked backwards is the range between them.
	small := Build("abcdef")
	if got := nodeText(Replace(small, 4, 1, "-")); got != "a-ef" {
		t.Fatalf("backwards replace = %q", got)
	}
	// Past the end and before the start clamp.
	got = nodeText(Replace(n, -3, 100000, "tail"))
	if got != "tail" {
		t.Fatalf("clamped replace = %q", got)
	}
	// An empty range inserts.
	if got := nodeText(Replace(Build("ab"), 1, 1, "-")); got != "a-b" {
		t.Fatalf("insert = %q", got)
	}
}

// ByteOfRune is the byte a rune index starts at, clamped.
func TestByteOfRune(t *testing.T) {
	s := strings.Repeat("ab", 3000) + "héllo 世界"
	n := Build(s)
	// 'h' is rune 6000 at byte 6000; '世' is rune 6006 at byte 6007,
	// 'h' 'é'(two) 'l' 'l' 'o' ' ' before it.
	if got := ByteOfRune(n, 6000); got != 6000 {
		t.Fatalf("ByteOfRune(6000) = %d", got)
	}
	if got := ByteOfRune(n, 6006); got != 6007 {
		t.Fatalf("ByteOfRune(6006) = %d, want 6007", got)
	}
	if got := ByteOfRune(n, -1); got != 0 {
		t.Fatalf("ByteOfRune(-1) = %d", got)
	}
	total := Sum(n).Runes
	if got := ByteOfRune(n, total+10); got != Sum(n).Bytes {
		t.Fatalf("ByteOfRune(past) = %d, want %d", got, Sum(n).Bytes)
	}
	// A tree of one leaf and none.
	if got := ByteOfRune(Build("hé"), 1); got != 1 {
		t.Fatalf("ByteOfRune leaf = %d", got)
	}
	if got := ByteOfRune(nil, 3); got != 0 {
		t.Fatalf("ByteOfRune nil = %d", got)
	}
}

// RuneOfUnit is the rune a UTF-16 unit index falls in.
func TestRuneOfUnit(t *testing.T) {
	s := strings.Repeat("ab", 3000) + "a😀b"
	n := Build(s)
	// The emoji is two UTF-16 units; unit of 'b' is after them.
	total := Sum(n).Runes
	if got := RuneOfUnit(n, Sum(n).Units-1); got != total-1 {
		t.Fatalf("RuneOfUnit(last) = %d, want %d", got, total-1)
	}
	// 'a' before the emoji: rune 6000; the emoji's first unit is 6001,
	// its second 6002 — both the emoji's rune, 6001.
	for _, u := range []int{6000, 6001, 6002, 6003} {
		got := RuneOfUnit(n, u)
		want := u
		if u >= 6002 {
			want = u - 1 // the emoji takes two units
		}
		if got != want {
			t.Fatalf("RuneOfUnit(%d) = %d, want %d", u, got, want)
		}
	}
	// Past the end is the rune count.
	if got := RuneOfUnit(n, Sum(n).Units+5); got != total {
		t.Fatalf("RuneOfUnit(past) = %d, want %d", got, total)
	}
}

// TextOf is the text wrapper of a tree.
func TestTextOf(t *testing.T) {
	n := Build("héllo")
	tt := TextOf(n)
	if tt.Root() != n || tt.String() != "héllo" || tt.Len() != len("héllo") {
		t.Fatalf("TextOf = %q, root %v", tt.String(), tt.Root() == n)
	}
}

// RuneOfUnit on text whose runes and units agree, and on none.
func TestRuneOfUnitEdges(t *testing.T) {
	if got := RuneOfUnit(Build("abc"), 2); got != 2 {
		t.Fatalf("RuneOfUnit ascii = %d", got)
	}
	if got := RuneOfUnit(Build(strings.Repeat("ab", 3000)+"x"), 5999); got != 5999 {
		t.Fatalf("RuneOfUnit branched ascii = %d", got)
	}
	if got := RuneOfUnit(nil, 5); got != 0 {
		t.Fatalf("RuneOfUnit nil = %d", got)
	}
	// Into the left of a branched tree, and past its left into the right.
	big := Build(strings.Repeat("ab", 3000) + "a😀b")
	if got := RuneOfUnit(big, 100); got != 100 {
		t.Fatalf("RuneOfUnit left = %d", got)
	}
	if got := RuneOfUnit(big, 4097); got != 4097 {
		t.Fatalf("RuneOfUnit right of left = %d", got)
	}
}
