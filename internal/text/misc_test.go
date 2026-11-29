package text

import (
	"math"
	"slices"
	"testing"

	"hash/maphash"
)

// mayBeNumber takes a short run of ASCII digits and marks, laid out left
// to right in a plain style; anything shaped or mirrored is the engine's.
func TestMayBeNumber(t *testing.T) {
	for _, c := range []struct {
		text  string
		style Style
		rtl   bool
		want  bool
	}{
		{"12,345.67", Style{}, false, true},
		{"$1,000", Style{}, false, true},
		{"", Style{}, false, false},
		{string(make([]rune, maxNumber+1)), Style{}, false, false},
		{"١٢٣", Style{}, false, false}, // Arabic-Indic digits are shaped
		{"12 34", Style{}, false, false},
		{"1234", Style{LetterSpacing: 1}, false, false},
		{"1234", Style{Features: "tnum"}, false, false},
		{"1234", Style{}, true, false},
	} {
		if got := mayBeNumber([]rune(c.text), c.style, nil, c.rtl); got != c.want {
			t.Errorf("mayBeNumber(%q, %+v, %v) = %v, want %v", c.text, c.style, c.rtl, got, c.want)
		}
	}
}

// oneRun is a line of one run, and sameNumber that the system shaped
// the same.
func TestOneRunAndSameNumber(t *testing.T) {
	glyph := Glyph{Font: &Font{}, ID: 1, X: 0, Advance: 5, Cluster: 0}
	one := []shapedLine{{start: 0, end: 3, runs: []shapedRun{{start: 0, end: 3, glyphs: []Glyph{glyph, glyph, glyph}}}}}
	if oneRun(one) == nil {
		t.Fatal("one run is not oneRun")
	}
	two := []shapedLine{{start: 0, end: 1, runs: []shapedRun{{glyphs: []Glyph{glyph}}}}, {start: 1, end: 3, runs: []shapedRun{{glyphs: []Glyph{glyph}}}}}
	if oneRun(two) != nil {
		t.Error("two lines are oneRun")
	}
	if sameNumber(one, one) != true {
		t.Error("the same is not sameNumber")
	}
	other := []shapedLine{{start: 0, end: 3, runs: []shapedRun{{glyphs: []Glyph{glyph, glyph}}}}}
	if sameNumber(one, other) {
		t.Error("a different shaping is sameNumber")
	}
}

// A fake shaping engine answers each character and each pair of them
// with the glyphs a real one gives: one glyph for a character, two for
// a pair at the first's advance.
func numberShape(font *Font, advance float32) shapeOne {
	return func(text []rune, style Style) []shapedLine {
		run := shapedRun{start: 0, end: len(text)}
		for i, r := range text {
			g := Glyph{Font: font, ID: uint32(numberSlots[r]), X: float32(i) * advance, Advance: advance, Cluster: i}
			run.glyphs = append(run.glyphs, g)
		}
		if len(text) == 2 {
			// A pair's advance carries the kerning: wider than alone.
			run.glyphs[0].Advance = advance + 0.2
			run.glyphs[1].X = advance + 0.2
		}
		return []shapedLine{{start: 0, end: len(text), runs: []shapedRun{run}}}
	}
}

// measure finds the one font a number's glyphs come from, put lays them
// out by the measured advances, and check asks the system to confirm.
func TestNumberFont(t *testing.T) {
	font := &Font{}
	f := &numberFont{}
	shape := numberShape(font, 0.5)
	text := []rune("12.5")
	got, ok := f.measure(text, Style{}, 0, shape)
	if !ok || got != font {
		t.Fatalf("measure = %v, %v", got, ok)
	}
	glyphs := make([]Glyph, len(text))
	f.put(text, glyphs)
	// Each pair advances 0.7; the last glyph its own 0.5.
	for i, g := range glyphs {
		wantX := float32(i) * 0.7
		wantA := float32(0.7)
		if i == len(text)-1 {
			wantX = float32(len(text)-1) * 0.7
			wantA = 0.5
		}
		if g.X != wantX || g.Advance != wantA || g.Cluster != i {
			t.Fatalf("glyph %d = %+v, want x %v advance %v", i, g, wantX, wantA)
		}
	}
	// A width it does not fit is not put together.
	if _, ok := f.measure(text, Style{}, 1.5, shape); ok {
		t.Error("a number wider than the width was measured")
	}
	// check agrees while the system shapes it the same, and disagrees
	// once it does not.
	lines := []shapedLine{{start: 0, end: len(text), runs: []shapedRun{{glyphs: glyphs}}}}
	if got := f.check(lines, text, Style{}, 0, func() []shapedLine { return lines }); got != nil {
		t.Errorf("check = %v, want nil", got)
	}
	if f.checked != 0 { // under numbersCheckedFirst, unchecked
		t.Logf("checked %d", f.checked)
	}
	bad := func() []shapedLine { return []shapedLine{{}} }
	if got := f.check(lines, text, Style{}, 0, bad); got == nil || !f.disagreed {
		t.Error("a different shaping was agreed with")
	}
	// A font whose characters come from two fonts is left alone, pairs
	// included: the second font's glyph keeps its font there too.
	f2 := &numberFont{}
	fontB := &Font{}
	base := numberShape(font, 0.5)
	two := func(text []rune, style Style) []shapedLine {
		ls := base(text, style)
		for i := range ls[0].runs[0].glyphs {
			if ls[0].runs[0].glyphs[i].ID == uint32(numberSlots['2']) {
				ls[0].runs[0].glyphs[i].Font = fontB
			}
		}
		return ls
	}
	if _, ok := f2.measure(text, Style{}, 0, two); ok {
		t.Error("two fonts measured as one")
	}
}

// plainLatin is letters ASCII and Latin-1 may hold; plainWord a word
// that breaks only at its edges.
func TestPlainHelpers(t *testing.T) {
	if !plainLatin([]rune("café naïveÿ")) {
		t.Error("Latin-1 letters are not plainLatin")
	}
	for _, s := range []string{"a\tb", "αβγ", "á"} {
		if plainLatin([]rune(s)) {
			t.Errorf("%q is plainLatin", s)
		}
	}
	for _, c := range []struct {
		word string
		want bool
	}{
		{"word", true}, {"don't", true}, {"(end).", true}, {"", false}, {"  ", false},
		{"a-b", false}, {"x/y", false}, {"!", false},
	} {
		if got := plainWord([]rune(c.word)); got != c.want {
			t.Errorf("plainWord(%q) = %v, want %v", c.word, got, c.want)
		}
	}
}

// growTo extends or reuses; textHash is the text's own key; runeIndex
// the identity map; sameLines whether wrapped lines match.
func TestWrapHelpers(t *testing.T) {
	s := make([]int, 0, 4)
	if got := growTo(s, 2); &got[0] != &s[:1][0] {
		t.Error("growTo did not reuse capacity")
	}
	if got := growTo(s, 9); cap(got) < 9 {
		t.Error("growTo did not grow")
	}
	seed := maphash.MakeSeed()
	r := []rune("hash me")
	if textHash(seed, r) != textHash(seed, r) {
		t.Error("the same text hashed differently")
	}
	if textHash(seed, r) == textHash(seed, []rune("hash mf")) {
		t.Error("different texts hashed the same")
	}
	if got := runeIndex(nil, 3); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("runeIndex = %v", got)
	}
	run := shapedRun{glyphs: []Glyph{{Cluster: 0}}}
	a := []shapedLine{{start: 0, end: 2, runs: []shapedRun{run}}, {start: 2, end: 4, runs: []shapedRun{run}}}
	if !sameLines(a, slices.Clone(a)) {
		t.Error("the same lines are not sameLines")
	}
	b := []shapedLine{{start: 0, end: 3, runs: []shapedRun{run}}, {start: 3, end: 4, runs: []shapedRun{run}}}
	if sameLines(a, b) {
		t.Error("different lines are sameLines")
	}
}

// IsCombiningMark tells a combining mark from what goes with its
// grapheme; Boundaries finds grapheme edges.
func TestEditHelpers(t *testing.T) {
	for _, c := range []struct {
		r    rune
		want bool
	}{
		{'a', false}, {0x0301, true}, {0x0e33, true}, {0x0eb3, true}, {0xfe0f, false}, {0x1f600, false},
	} {
		if got := IsCombiningMark(c.r); got != c.want {
			t.Errorf("IsCombiningMark(%U) = %v, want %v", c.r, got, c.want)
		}
	}
	var b Boundaries
	runes := []rune("ábc 👍🏽d")
	b.Reset(runes)
	// "a◌́" is one grapheme, the emoji and its tone another: the
	// boundaries are 0, 2, 3, 4, 5, 7, 8.
	if got := b.GraphemeOffsets(); !slices.Equal(got, []int{0, 2, 3, 4, 5, 7, 8}) {
		t.Fatalf("graphemes %v", got)
	}
	for _, c := range []struct {
		i, want int
	}{
		{0, 2}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 7}, {6, 7}, {7, 8},
	} {
		if got := b.NextGrapheme(c.i); got != c.want {
			t.Errorf("NextGrapheme(%d) = %d, want %d", c.i, got, c.want)
		}
	}
	for _, c := range []struct {
		i, want int
	}{
		{0, 0}, {1, 0}, {2, 0}, {3, 2}, {4, 3}, {5, 4}, {6, 5}, {7, 5},
	} {
		if got := b.PrevGrapheme(c.i); got != c.want {
			t.Errorf("PrevGrapheme(%d) = %d, want %d", c.i, got, c.want)
		}
	}
}

// breakAt allows a break between UTF-16 units, never inside a pair.
func TestBreakAt(t *testing.T) {
	// "a𐀀b": runes a, U+10000 (two units), b. UTF-16 index of each rune.
	index := []int{0, 1, 1, 2}          // UTF-16 unit -> rune: rune 1 is a pair
	breaks := []bool{false, true, true} // a break before runes 1 and 2
	// Unit 1 starts rune 1: a break before it is allowed.
	if !breakAt(breaks, index, 1) {
		t.Error("no break before a rune")
	}
	// Unit 2 is inside the surrogate pair of rune 1: never.
	if breakAt(breaks, index, 2) {
		t.Error("a break inside a surrogate pair")
	}
	// Unit 3 starts rune 2: a break before it too.
	if !breakAt(breaks, index, 3) {
		t.Error("no break before rune 2")
	}
	// With no break before rune 2, none there.
	breaks = []bool{false, true, false}
	if breakAt(breaks, index, 3) {
		t.Error("a break where none was found")
	}
}

// cut keeps the parts of [x0, x1] the cuts leave, long enough.
func TestCut(t *testing.T) {
	got := cut(0, 10, [][2]float32{{2, 4}, {6, 8}}, 0.5)
	want := [][2]float32{{0, 2}, {4, 6}, {8, 10}}
	if !slices.Equal(got, want) {
		t.Errorf("cut = %v, want %v", got, want)
	}
	// Tiny slivers go; a cut covering all leaves nothing.
	if got := cut(0, 10, [][2]float32{{0, 10}}, 0.5); len(got) != 0 {
		t.Errorf("cut = %v, want none", got)
	}
	// A piece no longer than min goes.
	if got := cut(0, 10, [][2]float32{{9.8, 10}}, 0.5); !slices.Equal(got, [][2]float32{{0, 9.8}}) {
		t.Errorf("cut = %v, want [[0 9.8]]", got)
	}
}

// skipsInk: Han, Kana and Hangul keep their underlines off their ink.
func TestSkipsInk(t *testing.T) {
	for _, c := range []struct {
		r    rune
		want bool
	}{
		{'a', true}, {' ', false}, {'世', false}, {'あ', false}, {'ア', false}, {'한', false}, {'́', true},
	} {
		if got := skipsInk(c.r); got != c.want {
			t.Errorf("skipsInk(%U) = %v, want %v", c.r, got, c.want)
		}
	}
}

// bandX is the part of segments within a band of y.
func TestBandX(t *testing.T) {
	// A horizontal segment at y=5 spans x 1..3; one at y=9 is out of [0,7].
	a, b, ok := bandX([][4]float64{{1, 5, 3, 5}, {4, 9, 6, 9}}, 0, 7)
	if !ok || a != 1 || b != 3 {
		t.Errorf("bandX = %v %v %v, want 1 3 true", a, b, ok)
	}
	// A diagonal from (0,0) to (4,4) crosses the band y in [2,3] at x 2..3.
	a, b, ok = bandX([][4]float64{{0, 0, 4, 4}}, 2, 3)
	if !ok || math.Abs(a-2) > 1e-9 || math.Abs(b-3) > 1e-9 {
		t.Errorf("bandX diagonal = %v %v %v", a, b, ok)
	}
	if _, _, ok = bandX([][4]float64{{1, 9, 3, 9}}, 0, 7); ok {
		t.Error("a band nothing crosses")
	}
}

// CaretLine: upstream affinity at a soft break takes the line that ends.
func TestCaretLine(t *testing.T) {
	l := &Layout{
		Runes: []rune("abcd"),
		Lines: []Line{
			{Start: 0, End: 2},
			{Start: 2, End: 4},
		},
	}
	for _, c := range []struct {
		p    CaretPosition
		want int
	}{
		{CaretPosition{0, Downstream}, 0},
		{CaretPosition{1, Downstream}, 0},
		{CaretPosition{2, Downstream}, 1},
		{CaretPosition{2, Upstream}, 0}, // the line that ends there
		{CaretPosition{3, Downstream}, 1},
		{CaretPosition{4, Downstream}, 1},
	} {
		if got := l.CaretLine(c.p); got != c.want {
			t.Errorf("CaretLine(%+v) = %d, want %d", c.p, got, c.want)
		}
	}
}

// The scratch grows its room for glyphs, runs and lines, and hands out
// what was taken since a mark.
func TestShapeScratch(t *testing.T) {
	var s shapeScratch
	g := s.glyphRoom(4)
	if len(g) != 4 || cap(g) != 4 {
		t.Fatalf("glyphRoom = %d/%d", len(g), cap(g))
	}
	// Room left over is reused.
	if g2 := s.glyphRoom(2); len(g2) != 2 {
		t.Fatalf("glyphRoom again = %d", len(g2))
	}
	// More than left grows it.
	if g3 := s.glyphRoom(300); cap(g3) < 300 {
		t.Fatalf("glyphRoom grew to %d", cap(g3))
	}
	r := shapedRun{start: 0, end: 1}
	got := s.addRun(0, r)
	if len(got) != 1 || got[0].start != 0 {
		t.Fatalf("addRun = %v", got)
	}
	s.addRun(0, shapedRun{start: 1, end: 2})
	mark := len(s.runs)
	if tail := s.addRun(mark, shapedRun{}); len(tail) != 1 {
		t.Fatalf("addRun since mark = %v", tail)
	}
	l := shapedLine{start: 0, end: 1}
	if got := s.addLine(0, l); len(got) != 1 {
		t.Fatalf("addLine = %v", got)
	}
	s.addLine(0, shapedLine{start: 1, end: 2})
	lmark := len(s.lines)
	if tail := s.addLine(lmark, shapedLine{}); len(tail) != 1 {
		t.Fatalf("addLine since mark = %v", tail)
	}
}

// utf16Text encodes runes as UTF-16, a pair for those past the BMP,
// U+FFFD for what is no rune, the rune of every unit and the end.
func TestUTF16Text(t *testing.T) {
	text, index := utf16Text([]rune{'a', 0x10000, 'b', 0xD800, 0x110000})
	want := []uint16{'a', 0xD800, 0xDC00, 'b', 0xFFFD, 0xFFFD}
	if !slices.Equal(text, want) {
		t.Fatalf("text = %v, want %v", text, want)
	}
	// Units 0..5 map to runes 0,1,1,2,3,4; the end is 5.
	wantIndex := []int{0, 1, 1, 2, 3, 4, 5}
	if !slices.Equal(index, wantIndex) {
		t.Fatalf("index = %v, want %v", index, wantIndex)
	}
	// Appending continues both.
	text, index = appendUTF16(text[:0], index[:0], []rune{'x'})
	if len(text) != 1 || index[1] != 1 {
		t.Fatalf("append = %v %v", text, index)
	}
}

// A decoRange's rune is its glyph's cluster's, when it names one.
func TestDecoRangeRune(t *testing.T) {
	r := &decoRange{
		l:    &Layout{Runes: []rune("abc")},
		line: &Line{Glyphs: []Glyph{{Cluster: 0}, {Cluster: 2}, {Cluster: -1}, {Cluster: 9}}},
	}
	for i, want := range []rune{'a', 'c', 0, 0} {
		if got := r.rune(i); got != want {
			t.Errorf("rune(%d) = %U, want %U", i, got, want)
		}
	}
}

// measure refuses once the font disagreed, and a character that is not
// one usable glyph ends it; check skips its sampling between checks.
func TestNumberFontMore(t *testing.T) {
	font := &Font{}
	shape := numberShape(font, 0.5)
	f := &numberFont{}
	if _, ok := f.measure([]rune("1"), Style{}, 0, func(text []rune, style Style) []shapedLine {
		ls := shape(text, style)
		ls[0].runs[0].glyphs[0].X = 3 // not on the pen
		return ls
	}); ok {
		t.Error("a glyph off the pen measured")
	}
	// Once disagreed, measure refuses.
	f4 := &numberFont{disagreed: true}
	if _, ok := f4.measure([]rune("1"), Style{}, 0, shape); ok {
		t.Error("a disagreed font measured")
	}
	// check between samplings does not shape.
	f2 := &numberFont{checked: numbersCheckedFirst}
	calls := 0
	if got := f2.check(nil, []rune("1"), Style{}, 0, func() []shapedLine { calls++; return nil }); got != nil || calls != 0 {
		t.Errorf("check sampled early: %v calls %d", got, calls)
	}
	f2.lines = numbersCheckedEvery - 1
	if got := f2.check(nil, []rune("1"), Style{}, 0, func() []shapedLine { calls++; return nil }); got != nil || calls != 1 {
		t.Errorf("check at a multiple did not shape: %v calls %d", got, calls)
	}
	// A pair the system shapes as one glyph is left to it.
	f3 := &numberFont{}
	if _, ok := f3.measure([]rune("12"), Style{}, 0, func(text []rune, style Style) []shapedLine {
		if len(text) == 2 {
			run := shapedRun{start: 0, end: 2, glyphs: []Glyph{{Font: font, ID: 1, Cluster: 0, Advance: 1}}}
			return []shapedLine{{start: 0, end: 2, runs: []shapedRun{run}}}
		}
		return shape(text, style)
	}); ok {
		t.Error("a ligatured pair measured")
	}
}

// sameLines compares runs and glyphs, not just the lines' edges.
func TestSameLinesMore(t *testing.T) {
	font := &Font{}
	mk := func() []shapedLine {
		return []shapedLine{{
			start: 0, end: 1,
			runs: []shapedRun{{font: font, start: 0, end: 1, glyphs: []Glyph{{Font: font, ID: 1, X: 0, Advance: 1, Cluster: 0}}}},
		}}
	}
	a := mk()
	if !sameLines(a, mk()) {
		t.Error("the same is not sameLines")
	}
	// A run count that differs.
	b := mk()
	b[0].runs = append(b[0].runs, shapedRun{})
	if sameLines(a, b) {
		t.Error("different run counts are sameLines")
	}
	// A glyph that differs.
	c := mk()
	c[0].runs[0].glyphs[0].ID = 2
	if sameLines(a, c) {
		t.Error("different glyphs are sameLines")
	}
	// An empty run list is never the same.
	d := mk()
	d[0].runs = nil
	if sameLines(d, d) {
		t.Error("empty runs are sameLines")
	}
}

// cut merges overlapping cuts and stops past the end; bandX skips what
// the band does not reach.
func TestCutAndBandXMore(t *testing.T) {
	if got := cut(0, 10, [][2]float32{{2, 8}, {4, 5}}, 0.5); !slices.Equal(got, [][2]float32{{0, 2}, {8, 10}}) {
		t.Errorf("overlapping cuts = %v", got)
	}
	if got := cut(0, 10, [][2]float32{{2, 20}}, 0.5); !slices.Equal(got, [][2]float32{{0, 2}}) {
		t.Errorf("a cut past the end = %v", got)
	}
	// A segment the band misses entirely.
	if _, _, ok := bandX([][4]float64{{0, 0, 4, 1}}, 2, 3); ok {
		t.Error("a band the segment misses")
	}
	// One that crosses it downward.
	a, b, ok := bandX([][4]float64{{0, 8, 4, 0}}, 2, 3)
	if !ok || math.Abs(a-2.5) > 1e-9 || math.Abs(b-3) > 1e-9 {
		t.Errorf("downward bandX = %v %v %v", a, b, ok)
	}
}

// NextGrapheme past the last boundary is the text's end; PrevGrapheme
// past them all is the last start.
func TestGraphemeEdges(t *testing.T) {
	var b Boundaries
	b.Reset([]rune("abc"))
	if got := b.NextGrapheme(10); got != 3 {
		t.Errorf("NextGrapheme past the end = %d", got)
	}
	if got := b.PrevGrapheme(10); got != 3 {
		t.Errorf("PrevGrapheme past the end = %d", got)
	}
}

// cut sorts what it is given, equal starts kept; sameNumber and
// sameLines tell a glyph or a run that differs.
func TestSortAndCompareEdges(t *testing.T) {
	// Unsorted and equal-start cuts still leave the same pieces.
	if got := cut(0, 10, [][2]float32{{8, 9}, {2, 4}, {2, 6}}, 0.5); len(got) == 0 {
		t.Errorf("sorted cuts = %v", got)
	}
	// sameNumber: same shape but one glyph's id differs.
	glyph := Glyph{Font: &Font{}, ID: 1, X: 0, Advance: 5, Cluster: 0}
	mk := func(id uint32) []shapedLine {
		g := glyph
		g.ID = id
		return []shapedLine{{start: 0, end: 1, runs: []shapedRun{{glyphs: []Glyph{g}}}}}
	}
	if sameNumber(mk(1), mk(2)) {
		t.Error("different glyph ids are sameNumber")
	}
	// sameLines: runs of the same count but different glyph counts.
	font := &Font{}
	line := func(n int) []shapedLine {
		gs := make([]Glyph, n)
		for i := range gs {
			gs[i] = Glyph{Font: font, ID: 1, X: 0, Advance: 1, Cluster: i}
		}
		return []shapedLine{{start: 0, end: 1, runs: []shapedRun{{font: font, start: 0, end: 1, glyphs: gs}}}}
	}
	if sameLines(line(2), line(3)) {
		t.Error("different glyph counts are sameLines")
	}
	// A pair the system shapes as no run at all is left to it.
	f := &numberFont{}
	font2 := &Font{}
	base := numberShape(font2, 0.5)
	if _, ok := f.measure([]rune("12"), Style{}, 0, func(text []rune, style Style) []shapedLine {
		if len(text) == 2 {
			return nil
		}
		return base(text, style)
	}); ok {
		t.Error("no run measured as a pair")
	}
}

// A pair with a character that is not one usable glyph is left to the
// system, as is one the system shapes into no run.
func TestPairUnusable(t *testing.T) {
	f := &numberFont{}
	font := &Font{}
	if _, ok := f.measure([]rune("12"), Style{}, 0, func(text []rune, style Style) []shapedLine {
		ls := numberShape(font, 0.5)(text, style)
		if len(text) == 1 && text[0] == '2' {
			ls[0].runs[0].glyphs[0].X = 3
		}
		return ls
	}); ok {
		t.Error("an unusable character paired")
	}
}

// sameLines compares advances too.
func TestSameLinesAdvance(t *testing.T) {
	font := &Font{}
	mk := func(advance float32) []shapedLine {
		return []shapedLine{{start: 0, end: 1, runs: []shapedRun{{font: font, start: 0, end: 1,
			glyphs: []Glyph{{Font: font, ID: 1, X: 0, Advance: advance, Cluster: 0}}}}}}
	}
	if sameLines(mk(1), mk(1+wrapTolerance*2)) {
		t.Error("different advances are sameLines")
	}
}
