package text

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// rasterEngine is an engine whose glyphs are one bitmap of the test's,
// drawn at the positions its positions tells.
type rasterEngine struct {
	stubEngine
	b     bitmap
	n     int
	round bool
	dxs   []float32 // the dx of each glyph drawn
}

func (e *rasterEngine) glyph(f *Font, id uint32, scale, dx float32, _ Shade, _ bool) bitmap {
	e.dxs = append(e.dxs, dx)
	return e.b
}

func (e *rasterEngine) positions(*Font, float32, bool) (int, bool) { return e.n, e.round }

func pixSquare(pix ...byte) bitmap {
	return bitmap{left: 1, top: -3, w: 2, h: 2, pix: pix}
}

// TestShadowGlyph checks a glyph's shadow: the coverage blurred by sigma
// pixels each way, three standard deviations past the glyph, and sharp
// where sigma asks no blur.
func TestShadowGlyph(t *testing.T) {
	s := newSystem()
	e := &rasterEngine{b: bitmap{left: 1, top: -3, w: 6, h: 6, pix: make([]byte, 36)}}
	for i := range e.b.pix {
		e.b.pix[i] = 255
	}
	s.start(e)
	f := &Font{Size: 16}
	g := s.ShadowGlyph(f, 1, 1, 0, 0, false, 2)
	// pad is three sigma and a pixel: 6 + 2·7 = 20.
	if !g.OK || g.W != 20 || g.H != 20 || g.Left != -6 || g.Top != -10 {
		t.Fatalf("the shadow is %v", g)
	}
	sum, center, corner := 0, 0, 0
	for y := range int(g.H) {
		for x := range int(g.W) {
			v := int(s.MaskAtlas.Pix[(int(g.Y)+y)*s.MaskAtlas.W+int(g.X)+x])
			sum += v
			if x == 10 && y == 10 {
				center = v
			}
			if x == 0 && y == 0 {
				corner = v
			}
		}
	}
	if want := 36 * 255; sum < want*95/100 || sum > want {
		t.Errorf("the blur sums %d, the square %d", sum, want)
	}
	// A square of 255 stays a plateau: near all its coverage at the
	// center, nothing three sigmas past its corner.
	if center < 180 || corner != 0 {
		t.Errorf("the blur shades the center %d, the corner %d", center, corner)
	}
	// No blur leaves the glyph as it is.
	if sh := s.ShadowGlyph(f, 1, 1, 0, 0, false, 0); !sh.OK || sh.W != 6 || sh.H != 6 ||
		sh.Left != 1 || sh.Top != -3 {
		t.Errorf("the sharp shadow is %v", sh)
	}
	if g := s.ShadowGlyph(nil, 1, 1, 0, 0, false, 2); g.OK {
		t.Error("a glyph of no font has no shadow")
	}
	// A glyph without pixels, and one whose blur grows past the largest
	// the atlas keeps, have no shadow.
	e.b = bitmap{}
	if g := s.ShadowGlyph(f, 2, 1, 0, 0, false, 2); g.OK {
		t.Error("a glyph without pixels has a shadow")
	}
	e.b = bitmap{w: 2048, h: 1, pix: make([]byte, 2048)}
	if g := s.ShadowGlyph(f, 3, 1, 0, 0, false, 2); g.OK {
		t.Error("a shadow wider than the atlas keeps is drawn")
	}
	e.b = bitmap{left: 1, top: -3, w: 6, h: 6, pix: make([]byte, 36)}
	for i := range e.b.pix {
		e.b.pix[i] = 255
	}
	sh := s.ShadowGlyph(f, 1, 1, 0, 0, false, 0)
	for y := range 6 {
		for x := range 6 {
			if v := s.MaskAtlas.Pix[(int(sh.Y)+y)*s.MaskAtlas.W+int(sh.X)+x]; v != 255 {
				t.Fatalf("a shadow without a blur keeps %d at (%d, %d)", v, x, y)
			}
		}
	}
	// A shadow the atlas has no room for is not drawn.
	s.MaskAtlas = scene.NewAtlas(1, 8, 8)
	s.MaskAtlas.Put(0, 0, 1, 1, []byte{255}, 1) // no longer the first
	if g := s.ShadowGlyph(f, 4, 1, 0, 0, false, 2); g.OK {
		t.Error("a shadow the atlas cannot hold is drawn")
	}
}

// TestOrigin checks where a glyph's origin goes: at the position within a
// pixel the engine draws at, on the pixel the pen is in or the next.
func TestOrigin(t *testing.T) {
	s := newSystem()
	e := &rasterEngine{n: 1, round: true}
	s.start(e)
	// A font of its own for each placement, which the system keeps.
	f := &Font{Size: 16}
	if got := s.Origin(f, 1, 3.4, false); got != 3 {
		t.Errorf("the origin of 3.4 is %v", got)
	}
	if got := s.Origin(f, 1, 3.6, false); got != 4 {
		t.Errorf("the origin of 3.6 is %v", got)
	}
	// Four positions within a pixel, taken without rounding.
	e.n, e.round = 4, false
	if got := s.Origin(&Font{Size: 16}, 1, 3.6, false); got != 3.5 {
		t.Errorf("the fourth of 3.6 is %v", got)
	}
	// The pen at a pixel's edge goes to the next pixel.
	e.n, e.round = 1, true
	if got := s.Origin(&Font{Size: 16}, 1, 3.9, false); got != 4 {
		t.Errorf("the origin of 3.9 is %v", got)
	}
	if got := s.Origin(nil, 1, 3.6, false); got != 3.6 {
		t.Errorf("the origin of no font is %v", got)
	}
	// The engine itself is told the position within the pixel, never a
	// whole one past it.
	e.n, e.round = 1, true
	s.Glyph(&Font{Size: 16}, 5, 1, 3.6, 0, false)
	if dx := e.dxs[len(e.dxs)-1]; dx != 0 {
		t.Errorf("the engine drew at dx %v, want the pixel's left", dx)
	}
}

// TestGlyphBitmap checks the coverage a glyph keeps for drawing on the
// CPU: its own, the alpha of a color one, the widest channel of a subpixel
// one, and the stroke along an outline.
func TestGlyphBitmap(t *testing.T) {
	s := newSystem()
	e := &rasterEngine{b: pixSquare(255, 128, 64, 32)}
	s.start(e)
	f := &Font{Size: 16}
	left, top, w, h, pix := s.GlyphBitmap(f, 1, 1, 0, 0)
	if left != 1 || top != -3 || w != 2 || h != 2 || !slices.Equal(pix, e.b.pix) {
		t.Fatalf("the bitmap is %dx%d at (%d, %d): %v", w, h, left, top, pix)
	}
	// A copy: the engine's memory stays the engine's.
	e.b.pix[0] = 9
	if pix[0] != 255 {
		t.Error("the bitmap shares the engine's memory")
	}
	e.b = bitmap{w: 1, h: 1, color: true, pix: []byte{10, 200, 100, 70}}
	if _, _, _, _, pix := s.GlyphBitmap(f, 1, 1, 0, 0); !slices.Equal(pix, []byte{70}) {
		t.Errorf("a color glyph keeps %v, want its alpha", pix)
	}
	e.b = bitmap{w: 1, h: 1, subpixel: true, pix: []byte{10, 200, 100, 0}}
	if _, _, _, _, pix := s.GlyphBitmap(f, 1, 1, 0, 0); !slices.Equal(pix, []byte{200}) {
		t.Errorf("a subpixel glyph keeps %v, want its widest channel", pix)
	}
	e.b = pixSquare(255, 255, 255, 255)
	if _, _, w, h, pix := s.GlyphBitmap(f, 1, 1, 0, 2); w != 6 || h != 6 || len(pix) != 36 || pix[0] != 0 {
		t.Fatalf("the stroke is %dx%d: %d bytes", w, h, len(pix))
	}
	e.b = bitmap{}
	if _, _, w, _, pix := s.GlyphBitmap(f, 1, 1, 0, 0); w != 0 || pix != nil {
		t.Error("a glyph without pixels kept some")
	}
	if left, _, w, _, pix := s.GlyphBitmap(nil, 1, 1, 0, 0); left != 0 || w != 0 || pix != nil {
		t.Error("a glyph of no font kept some")
	}
}
