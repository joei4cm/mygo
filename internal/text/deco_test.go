package text

import (
	"slices"
	"testing"
)

// TestCaretLine checks the line a caret sits on: with Upstream affinity at
// a soft line break, the line that ends there.
func TestCaretLine(t *testing.T) {
	l := &Layout{Runes: []rune("abcdef"), Lines: []Line{
		{Start: 0, End: 3}, {Start: 3, End: 6},
	}}
	for _, c := range []struct {
		p    CaretPosition
		want int
	}{
		{CaretPosition{0, Downstream}, 0},
		{CaretPosition{1, Upstream}, 0},
		{CaretPosition{3, Downstream}, 1},
		{CaretPosition{3, Upstream}, 0},
		{CaretPosition{5, Downstream}, 1},
	} {
		if got := l.CaretLine(c.p); got != c.want {
			t.Errorf("CaretLine(%+v) = %d, want %d", c.p, got, c.want)
		}
	}
}

// TestDecoRune checks the rune a glyph starts, and none for a glyph of no
// rune.
func TestDecoRune(t *testing.T) {
	runes := []rune("ab")
	l := &Layout{Runes: runes, Lines: []Line{{Start: 0, End: 2, Glyphs: []Glyph{
		{Cluster: 0, Runes: 1}, {Cluster: -1},
	}}}}
	r := decoRange{l: l, line: &l.Lines[0], y: 2, shift: 1}
	l.Lines[0].Baseline = 12
	if got := r.baseline(); got != 13 {
		t.Errorf("baseline %v, want 13", got)
	}
	if got := r.rune(0); got != 'a' {
		t.Errorf("glyph 0 starts %q, want \"a\"", got)
	}
	if got := r.rune(1); got != 0 {
		t.Errorf("a glyph of no rune starts %q", got)
	}
}

// TestCut checks the intervals left of a cut: the pieces longer than the
// least, the cuts sorted and joined, and nothing beyond the interval.
func TestCut(t *testing.T) {
	got := cut(0, 100, [][2]float32{{50, 55}, {10, 15}, {30, 40}}, 5)
	want := [][2]float32{{0, 10}, {15, 30}, {40, 50}, {55, 100}}
	if !slices.Equal(got, want) {
		t.Errorf("cut %v, want %v", got, want)
	}
	// Cuts given out of order are sorted first.
	if got := cut(0, 100, [][2]float32{{90, 95}, {70, 75}, {50, 55}, {30, 35}, {10, 15}}, 5); !slices.Equal(got,
		[][2]float32{{0, 10}, {15, 30}, {35, 50}, {55, 70}, {75, 90}}) {
		t.Errorf("cut %v, want the pieces in order", got)
	}
	// Many cuts, given in reverse, are sorted before they are taken.
	many := make([][2]float32, 0, 20)
	for i := 20; i > 0; i-- {
		many = append(many, [2]float32{float32(i * 20), float32(i*20 + 2)})
	}
	got = cut(0, 400, many, 1)
	if len(got) != 20 || got[0] != [2]float32{0, 20} || got[19] != [2]float32{382, 400} {
		t.Errorf("cut %v, want twenty pieces in order", got)
	}
	// Cuts that start alike join, and leave one piece.
	if got := cut(0, 100, [][2]float32{{30, 40}, {30, 45}}, 5); !slices.Equal(got, [][2]float32{{0, 30}, {45, 100}}) {
		t.Errorf("cut %v, want [[0 30] [45 100]]", got)
	}
	// A piece no longer than the least goes.
	if got := cut(0, 100, [][2]float32{{3, 90}}, 5); !slices.Equal(got, [][2]float32{{90, 100}}) {
		t.Errorf("cut %v, want [[90 100]]", got)
	}
	// Cuts past the interval leave it whole.
	if got := cut(0, 10, [][2]float32{{20, 30}}, 1); !slices.Equal(got, [][2]float32{{0, 10}}) {
		t.Errorf("cut %v, want [[0 10]]", got)
	}
	// Cuts that touch leave nothing cut between them.
	if got := cut(0, 10, [][2]float32{{2, 5}, {5, 8}}, 1); !slices.Equal(got, [][2]float32{{0, 2}, {8, 10}}) {
		t.Errorf("cut %v, want [[0 2] [8 10]]", got)
	}
}

// TestSkipsInk checks the runes an underline skips: not the CJK, whose
// glyphs sit low.
func TestSkipsInk(t *testing.T) {
	for _, r := range "abc9" {
		if !skipsInk(r) {
			t.Errorf("%q skips no ink", r)
		}
	}
	for _, r := range "中日かな한" {
		if skipsInk(r) {
			t.Errorf("%q cuts the underline", r)
		}
	}
	if skipsInk(' ') {
		t.Error("a space is no ink to skip")
	}
}

// TestBandX checks the left and right of segments within a band of y:
// horizontal segments in it, sloped ones where they cross.
func TestBandX(t *testing.T) {
	segments := [][4]float64{
		{0, 10, 40, 10},  // horizontal, in the band
		{50, 0, 60, 20},  // sloped, crossing it
		{70, 30, 80, 40}, // below it
		{20, 20, 30, 0},  // sloped down, crossing it
	}
	a, b, ok := bandX(segments, 10, 15)
	if !ok || a != 0 || b != 57.5 {
		t.Errorf("band %v..%v ok %v, want 0..57.5", a, b, ok)
	}
	// Nothing in the band.
	if _, _, ok := bandX(segments, 100, 110); ok {
		t.Error("a band of nothing held something")
	}
	// A segment that slopes down across the band is held at what it crosses.
	if a, b, ok := bandX([][4]float64{{40, 20, 60, 0}}, 10, 15); !ok || a != 45 || b != 50 {
		t.Errorf("a slope held %v..%v, want 45..50", a, b)
	}
	// A sloped segment that only touches the band's edge holds a point.
	if a, b, ok := bandX([][4]float64{{0, 0, 10, 10}}, 10, 20); !ok || a != 10 || b != 10 {
		t.Errorf("an edge held %v..%v, want a point at 10", a, b)
	}
}
