package text

import (
	"testing"
)

// fakeNum is the font every fake shaper's glyphs come from.
var fakeNum = &Font{}

// shaper shapes every character alone on the pen, each advance wide, as
// the system would a number the engine may put together. off and kern
// spoil it: off moves the glyphs of a pair apart past the tolerance, and
// kern gives the first pair of characters an advance of its own that the
// pieces disagree with.
func shaper(advance float32, off float32, kern map[[2]rune]float32) shapeOne {
	return func(text []rune, _ Style) []shapedLine {
		x := float32(0)
		glyphs := make([]Glyph, len(text))
		for i, r := range text {
			a := x
			if i > 0 && off != 0 && len(text) == 2 {
				a += off
			}
			glyphs[i] = Glyph{Font: fakeNum, ID: uint32(r), X: a, Advance: advance, Cluster: i}
			x += advance
		}
		if len(text) == 2 {
			if k, ok := kern[[2]rune{text[0], text[1]}]; ok {
				glyphs[0].Advance = k
				glyphs[1].X = k
			}
		}
		return []shapedLine{{runs: []shapedRun{{font: fakeNum, start: 0, end: len(text), glyphs: glyphs}}}}
	}
}

// TestMayBeNumber checks the numbers an engine may put together: of the
// number characters alone, one run of one style, untainted by spacing,
// features, tabs or a language that shapes.
func TestMayBeNumber(t *testing.T) {
	style := Style{Size: 12}
	if !mayBeNumber([]rune("12.50+-$%"), style, nil, false) {
		t.Error("12.50+ -$% may be put together")
	}
	for _, c := range []struct {
		name  string
		text  []rune
		style Style
		spans []Span
		rtl   bool
	}{
		{"none", nil, style, nil, false},
		{"long", []rune("1234567890123456789012345678901234567"), style, nil, false},
		{"letters", []rune("12a"), style, nil, false},
		{"rtl", []rune("12.5"), style, nil, true},
		{"spans", []rune("12.5"), style, []Span{{}}, false},
		{"spacing", []rune("12.5"), Style{Size: 12, LetterSpacing: 1}, nil, false},
		{"features", []rune("12.5"), Style{Size: 12, Features: "tnum"}, nil, false},
		{"tab", []rune("12.5"), Style{Size: 12, tabStop: 8}, nil, false},
		{"turkish", []rune("12.5"), Style{Size: 12, Lang: "tr"}, nil, false},
	} {
		if mayBeNumber(c.text, c.style, c.spans, c.rtl) {
			t.Errorf("%s may be put together", c.name)
		}
	}
}

// TestNumberMeasure checks what a numberFont measures: the font its
// glyphs all come from, a fit within the width, and nothing where the
// pieces disagree.
func TestNumberMeasure(t *testing.T) {
	f := &numberFont{}
	if font, ok := f.measure([]rune("12.5"), Style{}, 0, shaper(10, 0, nil)); !ok || font != fakeNum {
		t.Errorf("measured %v, %v", font, ok)
	}
	// The measure is remembered: shaping once per character and pair.
	calls := 0
	counting := func(text []rune, _ Style) []shapedLine {
		calls++
		return shaper(10, 0, nil)(text, Style{})
	}
	if _, ok := (&numberFont{}).measure([]rune("12.5"), Style{}, 0, counting); !ok {
		t.Error("12.5 does not fit")
	}
	if want := 4 + 3; calls != want {
		t.Errorf("%d shapes for 4 characters and 3 pairs, want %d", calls, want)
	}
	// Too narrow a width wraps.
	if font, ok := (&numberFont{}).measure([]rune("12.5"), Style{}, 35, shaper(10, 0, nil)); ok || font != nil {
		t.Errorf("35 fits 40 of advance")
	}
	// A pair the system draws apart leaves the number to the system.
	if font, ok := (&numberFont{}).measure([]rune("12"), Style{}, 0, shaper(10, 0.5, nil)); ok || font != nil {
		t.Error("a pair drawn apart put together")
	}
	// A character the system shapes as no glyph of its own leaves the
	// number to it, and so does a font two characters disagree on.
	noGlyph := func(text []rune, _ Style) []shapedLine {
		out := shaper(10, 0, nil)(text, Style{})
		if len(text) == 1 && text[0] == '2' {
			out[0].runs[0].glyphs = nil
		}
		return out
	}
	if font, ok := (&numberFont{}).measure([]rune("2"), Style{}, 0, noGlyph); ok || font != nil {
		t.Error("a character of no glyph put together")
	}
	otherFont := func(text []rune, _ Style) []shapedLine {
		fnt := fakeNum
		if len(text) == 1 && text[0] == '2' {
			fnt = &Font{}
		}
		one := shaper(10, 0, nil)(text, Style{})
		for i := range one[0].runs[0].glyphs {
			one[0].runs[0].glyphs[i].Font = fnt
		}
		return one
	}
	if font, ok := (&numberFont{}).measure([]rune("1.25"), Style{}, 0, otherFont); ok || font != nil {
		t.Error("fonts apart put together")
	}
	// A font that disagreed once never puts together again.
	f.disagreed = true
	if _, ok := f.measure([]rune("1"), Style{}, 0, shaper(10, 0, nil)); ok {
		t.Error("a font that disagreed measured again")
	}
}

// TestNumberPut checks the glyphs a number is put together into: each on
// the pen of the advances before it, its pair's advance, its cluster.
func TestNumberPut(t *testing.T) {
	f := &numberFont{}
	text := []rune("12.")
	// '1' kerns with '2': its pair advance is 8.
	if _, ok := f.measure(text, Style{}, 0, shaper(10, 0, map[[2]rune]float32{{'1', '2'}: 8})); !ok {
		t.Fatal("12. does not fit")
	}
	glyphs := make([]Glyph, len(text))
	f.put(text, glyphs)
	for i, g := range glyphs {
		advance := float32(10)
		if i == 0 {
			advance = 8 // its kerned pair
		}
		want := float32(0)
		if i == 1 {
			want = 8 // after the kerned pair
		} else if i == 2 {
			want = 18
		}
		if g.Font != fakeNum || g.ID != uint32(text[i]) || g.X != want || g.Advance != advance || g.Cluster != i {
			t.Errorf("glyph %d is %+v, want X %v advance %v", i, g, want, advance)
		}
	}
}

// TestNumberCheck checks the numbers a font's put together get shaped by
// the system: the first of a font, one in every few hundred after them,
// and none once the two disagree.
func TestNumberCheck(t *testing.T) {
	f := &numberFont{}
	text := []rune("12.5")
	whole := shaper(10, 0, nil)(text, Style{})
	for range numbersCheckedFirst {
		if out := f.check(whole, text, Style{}, 0, func() []shapedLine { return whole }); out != nil {
			t.Fatal("an agreeing number came back from the system")
		}
	}
	// The next unchecked, until one in every few hundred comes.
	shapes := 0
	count := func() []shapedLine { shapes++; return whole }
	f.lines, f.checked = numbersCheckedEvery-1, numbersCheckedFirst
	if out := f.check(whole, text, Style{}, 0, count); out != nil {
		t.Fatal("the number in every few hundred came back")
	}
	if shapes != 1 {
		t.Errorf("%d shapes of the one in every few hundred", shapes)
	}
	// The ones between go unchecked.
	shapes = 0
	f.lines, f.checked = numbersCheckedEvery, numbersCheckedFirst+1
	if out := f.check(whole, text, Style{}, 0, count); out != nil {
		t.Fatal("a number between came back")
	}
	if shapes != 0 {
		t.Errorf("%d shapes of a number between", shapes)
	}
	// The system's own way, when the two differ, comes back, and the
	// font is left to the system.
	f.lines, f.checked = 2*numbersCheckedEvery-1, numbersCheckedFirst+1
	system := shaper(11, 0, nil)(text, Style{})
	if out := f.check(whole, text, Style{}, 0, func() []shapedLine { return system }); out == nil {
		t.Error("a disagreeing number came back as nothing")
	}
	if !f.disagreed {
		t.Error("the font was not left to the system")
	}
}

// TestNumberGlyphPair checks the measures a numberFont keeps of the
// characters alone and side by side, kept once known, and the pairs it
// leaves to the system.
func TestNumberGlyphPair(t *testing.T) {
	f := &numberFont{}
	shapes := 0
	once := func(text []rune, _ Style) []shapedLine {
		shapes++
		return shaper(10, 0, nil)(text, Style{})
	}
	g := f.glyph(0, Style{}, once) // '0'
	if !g.usable || g.font != fakeNum || g.id != '0' || g.advance != 10 {
		t.Fatalf("'0' measured as %+v", g)
	}
	f.glyph(0, Style{}, once)
	if shapes != 1 {
		t.Errorf("%d shapes of one character, want it measured once", shapes)
	}
	p := f.pair(0, 1, Style{}, once) // '01'
	if !p.usable || p.advance != 10 {
		t.Fatalf("'01' measured as %+v", p)
	}
	if shapes != 3 { // '0', '1', '01'
		t.Errorf("%d shapes of two characters and a pair, want three", shapes)
	}
	// A pair the system draws apart stands not together.
	if p := (&numberFont{}).pair(0, 1, Style{}, shaper(10, 0.5, nil)); p.usable {
		t.Error("a pair the system drew apart went together")
	}
	// A kerned pair takes the system's advance.
	if p := (&numberFont{}).pair(0, 1, Style{}, shaper(10, 0, map[[2]rune]float32{{'0', '1'}: 8})); !p.usable || p.advance != 8 {
		t.Errorf("a kerned pair measured %+v, want 8", p)
	}
	// A pair the system shapes as more than its two glyphs stands to
	// itself alone, and the measure of a pair is kept once known.
	paired := (&numberFont{}).pair(0, 1, Style{}, func(text []rune, _ Style) []shapedLine {
		out := shaper(10, 0, nil)(text, Style{})
		if len(text) == 2 {
			out[0].runs[0].glyphs = nil
		}
		return out
	})
	if paired.usable {
		t.Error("a pair of more than two glyphs went together")
	}
	if again := f.pair(0, 1, Style{}, once); again.advance != 10 || !again.usable {
		t.Errorf("the known pair measured %+v again", again)
	}

	// A character of no glyph of its own spoils its pairs.
	if p := (&numberFont{}).pair(0, 1, Style{}, func(text []rune, _ Style) []shapedLine {
		out := shaper(10, 0, nil)(text, Style{})
		if len(text) == 1 {
			out[0].runs[0].glyphs = nil
		}
		return out
	}); p.usable {
		t.Error("a character of no glyph paired")
	}
}

// TestOneRunSameNumber checks what stands for one run, and whether a
// number put together is what the system shaped.
func TestOneRunSameNumber(t *testing.T) {
	if oneRun(nil) != nil || oneRun([]shapedLine{{runs: []shapedRun{{}, {}}}}) != nil {
		t.Error("two runs stand for one")
	}
	a := shaper(10, 0, nil)([]rune("1.5"), Style{})
	b := shaper(10, 0, nil)([]rune("1.5"), Style{})
	if !sameNumber(a, b) {
		t.Error("the same number twice differs")
	}
	// Advances and positions within the tolerance agree.
	c := shaper(10+5e-4, 0, nil)([]rune("1.5"), Style{})
	if !sameNumber(a, c) {
		t.Error("a number within the tolerance differs")
	}
	// Another advance, font or cluster does not.
	for i, spoil := range []func() []shapedLine{
		func() []shapedLine { return shaper(11, 0, nil)([]rune("1.5"), Style{}) },
		func() []shapedLine {
			out := shaper(10, 0, nil)([]rune("1.5"), Style{})
			out[0].runs[0].font = &Font{}
			return out
		},
		func() []shapedLine {
			out := shaper(10, 0, nil)([]rune("1.5"), Style{})
			out[0].runs[0].glyphs[1].Cluster = 2
			return out
		},
	} {
		if sameNumber(a, spoil()) {
			t.Errorf("spoilage %d agreed", i)
		}
	}
}
