package sfsymbols

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// box is an SVG square filling its view box, for a fallback that shows.
var box = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))

// TestSymbolElement checks that a Symbol is named for assistive technology
// and sized as asked, at the theme's font size by default.
func TestSymbolElement(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Children(func() {
			Symbol(c, "gearshape")
			Symbol(c, "trash").Size(32).Color(ui.RGB(255, 0, 0)).Weight(Bold).Fill()
		})
	}, 200, 100)
	r, ok := tt.Find("gearshape")
	if !ok || r.W != r.H || r.W <= 0 {
		t.Errorf("gearshape: found %v at %v, want a square", ok, r)
	}
	if r, ok := tt.Find("trash"); !ok || r.W != 32 || r.H != 32 {
		t.Errorf("trash: found %v at %v, want 32 square", ok, r)
	}
}

// TestSymbolFallback checks that a name no system has draws the fallback,
// in the symbol's color.
func TestSymbolFallback(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() {
			Symbol(c, "no.such.symbol").Size(20).Color(ui.RGB(255, 0, 0)).Fallback(box)
		})
	}, 40, 40)
	tt.Frame()
	r, ok := tt.Find("no.such.symbol")
	if !ok {
		t.Fatal("no.such.symbol not found")
	}
	img := tt.Image()
	s := img.Rect.Dx() / 40
	px := img.RGBAAt(int(r.X+r.W/2)*s, int(r.Y+r.H/2)*s)
	if px.R < 200 || px.G > 60 || px.B > 60 {
		t.Errorf("the fallback's middle is %v, want red", px)
	}
}

// TestSymbolNatural checks the flag the Natural modifier sets, and that
// the modifiers of an element built of nothing touch nothing.
func TestSymbolNatural(t *testing.T) {
	var el SymbolElement
	tt := ui.NewTester(func(c *ui.Context) {
		el = Symbol(c, "gearshape").Natural()
	}, 40, 40)
	if _, ok := tt.Find("gearshape"); !ok {
		t.Fatal("gearshape not found")
	}
	if el.s == nil || !el.s.natural {
		t.Error("Natural set nothing")
	}
	var empty SymbolElement
	for _, e := range []SymbolElement{
		empty.Color(ui.RGB(0, 0, 0)), empty.Weight(Bold), empty.Fill(), empty.Natural(), empty.Fallback(box),
	} {
		if e.s != nil {
			t.Error("the modifiers of an element built of nothing made a symbol")
		}
	}
}

// TestWeightFontOrder checks the weights' ordering as AppKit's font weights:
// strictly heavier, with the zero weight regular and an unnamed weight
// regular too.
func TestWeightFontOrder(t *testing.T) {
	prev := UltraLight.fontWeight()
	for w := Thin; w <= Black; w++ {
		v := w.fontWeight()
		if v <= prev {
			t.Errorf("weight %d has %v, no heavier than %v", w, v, prev)
		}
		prev = v
	}
	if got := Weight(9).fontWeight(); got != 0 {
		t.Errorf("an unnamed weight is %v, want regular", got)
	}
}
