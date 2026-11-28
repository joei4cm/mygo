package text

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// joinEngine is an engine with glyphs to draw: each id a square of
// coverage, which a System joins into the atlas GlyphRun paints from.
type joinEngine struct {
	stubEngine
	joins    bool
	subpixel bool
	opaque   byte
}

func (e *joinEngine) join() bool { return e.joins }

func (e *joinEngine) glyph(f *Font, id uint32, scale, dx float32, _ Shade, sub bool) bitmap {
	if id == 0 {
		return bitmap{}
	}
	v := e.opaque
	if v == 0 {
		v = 255
	}
	b := bitmap{w: 4, h: 4}
	if sub && e.subpixel {
		b.subpixel = true
		b.pix = make([]byte, 4*16)
		for i := 0; i < len(b.pix); i += 4 {
			b.pix[i], b.pix[i+1], b.pix[i+2] = v, v, v
		}
		return b
	}
	b.pix = make([]byte, 16)
	for i := range b.pix {
		b.pix[i] = v
	}
	return b
}

func (e *joinEngine) positions(*Font, float32, bool) (int, bool) { return 1, true }

func (e *joinEngine) textParams() (scene.TextParams, bool) {
	return scene.TextParams{}, e.subpixel
}

// TestJoinsGlyphs checks whether a System's engine joins the glyphs of a
// run: the engine says so.
func TestJoinsGlyphs(t *testing.T) {
	s := newSystem()
	s.start(&stubEngine{})
	if s.JoinsGlyphs() {
		t.Error("the engine without fonts joins nothing")
	}
	e := &joinEngine{joins: true}
	s.start(e)
	if !s.JoinsGlyphs() {
		t.Error("the engine's join went unheard")
	}
}

// TestShares checks whether two glyphs cover one pixel: where their
// bitmaps' rectangles meet, the coverage of each at it.
func TestShares(t *testing.T) {
	s := newSystem()
	s.start(&joinEngine{})
	a := GlyphImage{OK: true, X: 0, Y: 0, W: 4, H: 4}
	b := GlyphImage{OK: true, X: 4, Y: 0, W: 4, H: 4}
	s.MaskAtlas.Pix[2] = 255 // a's pixel (2, 0)
	s.MaskAtlas.Pix[7] = 255 // b's pixel (3, 0), past a's edge where b sits
	if s.Shares(a, 0, 0, b, 1, 0) {
		t.Error("glyphs apart share nothing")
	}
	s.MaskAtlas.Pix[5] = 255 // b's pixel (1, 0): the same square as a's
	if !s.Shares(a, 0, 0, b, 1, 0) {
		t.Error("glyphs on one pixel share it")
	}
	if s.Shares(a, 0, 0, b, 2, 0) {
		t.Error("glyphs that only meet share nothing")
	}
	if s.Shares(a, 0, 0, b, 5, 0) {
		t.Error("glyphs apart share nothing")
	}
	if s.Shares(GlyphImage{}, 0, 0, b, 0, 0) || s.Shares(a, 0, 0, GlyphImage{}, 0, 0) {
		t.Error("a glyph without pixels shares none")
	}
	colored := a
	colored.Colored = true
	if s.Shares(colored, 0, 0, b, 1, 0) {
		t.Error("a color glyph is not read in the mask atlas")
	}
	sub := b
	sub.Subpixel = true
	if s.Shares(a, 0, 0, sub, 1, 0) {
		t.Error("a subpixel glyph shares with a mask one only through its own")
	}

	// Subpixel glyphs share through the color atlas, four bytes a pixel.
	s.ColorAtlas = scene.NewAtlas(4, 256, 256)
	a = GlyphImage{OK: true, Subpixel: true, X: 0, Y: 0, W: 4, H: 4}
	b = GlyphImage{OK: true, Subpixel: true, X: 4, Y: 0, W: 4, H: 4}
	s.ColorAtlas.Pix[4*3+0] = 255 // a's pixel (3, 0)
	s.ColorAtlas.Pix[4*6+1] = 255 // b's pixel (2, 0): the same square
	if !s.Shares(a, 0, 0, b, 1, 0) {
		t.Error("subpixel glyphs on one pixel share it")
	}
	s.ColorAtlas.Pix[4*6+1] = 0
	if s.Shares(a, 0, 0, b, 1, 0) {
		t.Error("a subpixel coverage read the wrong atlas")
	}
}

// TestGlyphRun checks a run joined from glyphs placed alone: their
// coverage added and clamped where they share pixels, and the run kept
// once drawn.
func TestGlyphRun(t *testing.T) {
	s := newSystem()
	s.start(&joinEngine{})
	f := &Font{Size: 16}
	if g := s.GlyphRun(f, nil, nil, 1, 0, false); g.OK {
		t.Error("no glyphs made a run")
	}
	if g := s.GlyphRun(f, []uint32{1, 2}, []float32{0}, 1, 0, false); g.OK {
		t.Error("mismatched pens made a run")
	}
	g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6}, 1, 0, false)
	if !g.OK || g.W != 10 || g.H != 4 || g.Left != 0 || g.Top != 0 || g.Subpixel {
		t.Errorf("the run is %v", g)
	}
	i := func(x, y int) int { return (int(g.Y)+y)*s.MaskAtlas.W + int(g.X) + x }
	if v := s.MaskAtlas.Pix[i(3, 0)]; v != 255 {
		t.Errorf("a glyph's pixel is %d", v)
	}
	if v := s.MaskAtlas.Pix[i(5, 0)]; v != 0 {
		t.Errorf("the gap between them is %d", v)
	}
	if v := s.MaskAtlas.Pix[i(9, 0)]; v != 255 {
		t.Errorf("the second glyph's pixel is %d", v)
	}
	if g2 := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6}, 1, 0, false); g2 != g {
		t.Error("a run drawn before is drawn again")
	}
	if g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6000}, 2, 0, false); g.OK {
		t.Error("a run wider than the atlas keeps is drawn anyway")
	}
	// A run of a glyph that draws nothing stays nothing.
	if g := s.GlyphRun(f, []uint32{0, 1}, []float32{0, 6}, 1, 0, false); !g.OK || g.W != 4 || g.Left != 6 {
		t.Errorf("the run of a drawn and a blank glyph is %v", g)
	}

	// Overlapping coverage adds, clamped at opaque: a font of its own,
	// as the glyphs placed alone are kept by it.
	e := &joinEngine{opaque: 200}
	s.start(e)
	f2 := &Font{Size: 16}
	g = s.GlyphRun(f2, []uint32{3, 4}, []float32{0, 2}, 1, 0, false)
	if !g.OK || g.W != 6 {
		t.Fatalf("the overlap run is %v", g)
	}
	i = func(x, y int) int { return (int(g.Y)+y)*s.MaskAtlas.W + int(g.X) + x }
	if v := s.MaskAtlas.Pix[i(2, 0)]; v != 255 {
		t.Errorf("the shared pixel clamps %d, want 255", v)
	}
	if v := s.MaskAtlas.Pix[i(0, 0)]; v != 200 {
		t.Errorf("the first glyph's own pixel is %d", v)
	}
	// A run the atlas has no room for is not drawn, once or again.
	s.MaskAtlas = scene.NewAtlas(1, 8, 8)
	s.MaskAtlas.Put(0, 0, 1, 1, []byte{255}, 1) // no longer the first
	if g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6}, 3, 0, false); g.OK {
		t.Error("a run the atlas cannot hold is drawn")
	}
	if g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6}, 3, 0, false); g.OK {
		t.Error("a run the atlas refused is drawn again")
	}
}

// TestGlyphRunSubpixel checks a run of subpixel glyphs joined into the
// color atlas, four bytes a pixel, once the system's settings ask for
// subpixel antialiasing.
func TestGlyphRunSubpixel(t *testing.T) {
	s := newSystem()
	e := &joinEngine{opaque: 100, subpixel: true}
	s.start(e)
	s.TextParams()                             // the system's settings, which ask for subpixels
	s.ColorAtlas = scene.NewAtlas(4, 256, 256) // room for more than one glyph
	f := &Font{Size: 16}
	g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 2}, 1, 0, true)
	if !g.OK || !g.Subpixel || g.W != 6 {
		t.Fatalf("the subpixel run is %v", g)
	}
	i := func(x, y int) int { return 4 * ((int(g.Y)+y)*s.ColorAtlas.W + int(g.X) + x) }
	p := s.ColorAtlas.Pix[i(2, 0):]
	if v := p[0] | p[1] | p[2]; v != 200 {
		t.Errorf("the shared pixel sums %d, want 200", v)
	}
	// Without an opaque background the same pens draw a mask run.
	g2 := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 2}, 1, 0, false)
	if g2.Subpixel {
		t.Error("a run on no background took the color atlas")
	}
}

// TestGlyphRunWithoutGlyphs checks that a run whose glyphs draw nothing
// stays nothing: their coverage leaves an empty bitmap.
func TestGlyphRunWithoutGlyphs(t *testing.T) {
	s := newSystem()
	s.start(&stubEngine{})
	f := &Font{Size: 16}
	if g := s.GlyphRun(f, []uint32{1, 2}, []float32{0, 6}, 1, 0, false); g.OK {
		t.Error("the engine without fonts made a run")
	}
}

// TestSameLines checks whether two sets of lines are those the system
// shaped: the same runes, runs and glyphs, within the wrap tolerance.
func TestSameLines(t *testing.T) {
	f := &Font{Size: 16}
	line := func(end int, x float32) shapedLine {
		return shapedLine{end: end, runs: []shapedRun{{font: f, end: end, glyphs: []Glyph{
			{Font: f, ID: 1, X: x, Advance: 8, Cluster: 0},
		}}}}
	}
	a := []shapedLine{line(5, 0)}
	b := []shapedLine{line(5, 0)}
	if !sameLines(a, b) {
		t.Error("the same lines differ")
	}
	for _, c := range []struct {
		name string
		b    []shapedLine
	}{
		{"another line", []shapedLine{line(5, 0), line(9, 0)}},
		{"other runes", []shapedLine{line(6, 0)}},
		{"no run", []shapedLine{{end: 5}}},
		{"other run", []shapedLine{{end: 5, runs: []shapedRun{{font: f, end: 4, glyphs: []Glyph{{Font: f, ID: 1, Cluster: 0}}}}}}},
		{"other glyph", []shapedLine{{end: 5, runs: []shapedRun{{font: f, end: 5, glyphs: []Glyph{
			{Font: f, ID: 2, Advance: 8, Cluster: 0},
		}}}}}},
		{"repositioned", []shapedLine{line(5, 0.1)}},
		{"rtl", []shapedLine{{end: 5, runs: []shapedRun{{font: f, end: 5, glyphs: []Glyph{
			{Font: f, ID: 1, Advance: 8, Cluster: 0, RTL: true},
		}}}}}},
	} {
		if sameLines(a, c.b) {
			t.Errorf("%s stand for the same lines", c.name)
		}
	}
	if !sameLines(a, []shapedLine{line(5, 5e-4)}) {
		t.Error("a nudge within the tolerance makes another line")
	}
}

// TestLanguageShapes checks the languages an engine must hear of: the
// Turkic languages' letters apart, and the marks of the languages writing
// Han beyond ASCII.
func TestLanguageShapes(t *testing.T) {
	for _, c := range []struct {
		text, lang string
		want       bool
	}{
		{"café", "", false},
		{"café", "tr", true},
		{"café", "tr-TR", true},
		{"café", "en", false},
		{"aĀ", "en", true},
		{"cafe", "en", false},
		{"aé", "zh-Hans", true},
		{"cafe", "zh", false},
	} {
		if got := languageShapes([]rune(c.text), c.lang); got != c.want {
			t.Errorf("languageShapes(%q, %q) = %v, want %v", c.text, c.lang, got, c.want)
		}
	}
}

// TestGlyphRoom checks the room a shape scratch keeps for an engine's
// glyphs: taken in runs, until the next layout, and freed when its room
// grew past the least it keeps.
func TestGlyphRoom(t *testing.T) {
	var s shapeScratch
	g := s.glyphRoom(3)
	if len(g) != 3 {
		t.Fatalf("room for %d glyphs", len(g))
	}
	g[0].ID = 7
	if s.glyphs[0].ID != 7 {
		t.Error("the room is not the scratch's own")
	}
	if g := s.glyphRoom(2); len(g) != 2 || &s.glyphs[3] != &g[0] {
		t.Errorf("the next room is %d", len(g))
	}
	// A want past the room there is takes a new one.
	old := &s.glyphs[0]
	s.glyphRoom(10000)
	if &s.glyphs[0] == old {
		t.Error("the room grew in place")
	}
	r := s.addRun(0, shapedRun{})
	if len(r) != 1 {
		t.Errorf("the run is %d", len(r))
	}
	l := s.addLine(0, shapedLine{})
	if len(l) != 1 {
		t.Errorf("the line is %d", len(l))
	}
	s.resetScratch()
	if len(s.glyphs) != 0 || cap(s.glyphs) != 0 {
		t.Error("the scratch kept its room")
	}
	s.glyphRoom(6000)
	s.dropScratch()
	if s.glyphs != nil {
		t.Error("the dropped scratch kept room")
	}
}

// TestStubWithoutFonts checks the engine for a system with no text stack
// MyGo can use: every rune takes half an em, draws nothing, and registers
// no fonts.
func TestStubWithoutFonts(t *testing.T) {
	s := newSystem()
	s.start(&stubEngine{})
	l := s.Layout(Params{Text: "ab", Style: Style{Size: 10}})
	if l == nil || len(l.Lines) != 1 || len(l.Lines[0].Glyphs) != 2 {
		t.Fatalf("the stub laid out %v", l)
	}
	if g := l.Lines[0].Glyphs[1]; g.X != 5 || g.Advance != 5 {
		t.Errorf("the second rune sits at %v by %v", g.X, g.Advance)
	}
	if g := s.Glyph(l.Lines[0].Glyphs[0].Font, 1, 1, 0, 0, false); g.OK {
		t.Error("the stub drew a glyph")
	}
	if b := s.Baseline(3.6); b != 4 {
		t.Errorf("the stub's baseline is %v", b)
	}
	if p := s.TextParams(); p != (scene.TextParams{}) {
		t.Errorf("the stub's text params are %v", p)
	}
	if err := s.RegisterFont([]byte{1, 2, 3}, "family"); err == nil {
		t.Error("the stub registered a font")
	}
	if st := s.Decorate(l, 0, 0, 1, 0, 0, 1, Underline, LineStyle{}); len(st) != 0 {
		t.Errorf("the stub's decoration is %v", st)
	}
	if fs := s.FontFamilies(); len(fs) != 0 {
		t.Errorf("the stub's families are %v", fs)
	}
}
