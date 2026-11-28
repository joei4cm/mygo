package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// EffectBackdrop says where an effect's backdrop lies: its points map the
// box, as moved by the inset, to the frame, and its area holds the box.
func TestEffectBackdropAPI(t *testing.T) {
	var bk EffectBackdrop
	tt := NewTester(func(c *Context) {
		Box(c).Absolute().Left(10).Top(6).Size(40, 20).Draw(func(p *Painter, r Rect) {
			bk = p.EffectBackdrop(r, 0, Point{X: 3, Y: 3})
		})
	}, 80, 40)
	defer tt.rt.close()

	if bk.ToFrame[0] != [3]float32{1, 0, 13} || bk.ToFrame[1] != [3]float32{0, 1, 9} {
		t.Errorf("ToFrame = %v, want the box's corner by the inset, {1,0,13}, {0,1,9}", bk.ToFrame)
	}
	if bk.Down != 1 {
		t.Errorf("without a blur, the backdrop steps down %v", bk.Down)
	}
	if bk.W < 40 || bk.H < 20 {
		t.Errorf("the backdrop is %d×%d, at least the box 40×20", bk.W, bk.H)
	}
	if bk.Origin[0] > 10 || bk.Origin[1] > 6 {
		t.Errorf("the backdrop starts at %v, not before the box at {10, 6}", bk.Origin)
	}

	// A turned element's backdrop maps through its transform: its points
	// still read the frame, and the backdrop still holds the box.
	var turned EffectBackdrop
	tt2 := NewTester(func(c *Context) {
		Box(c).Absolute().Left(10).Top(6).Size(40, 20).Rotate(45).Draw(func(p *Painter, r Rect) {
			turned = p.EffectBackdrop(r, 0, Point{X: 0, Y: 0})
		})
	}, 120, 120)
	defer tt2.rt.close()
	if turned.Down != 1 || turned.W < 1 || turned.H < 1 {
		t.Errorf("the turned box's backdrop steps down %v of %d×%d", turned.Down, turned.W, turned.H)
	}
	if turned.ToFrame[0][0] == 1 && turned.ToFrame[0][1] == 0 && turned.ToFrame[1][0] == 0 && turned.ToFrame[1][1] == 1 {
		t.Errorf("the turned box's ToFrame is identity: %v", turned.ToFrame)
	}
}

// ShaderFill paints what fn draws with a shader's effect: the glyphs
// become an effect op reading them, from the box's corner, and the
// colors among them keep theirs. Nothing paints without an effect or a
// painter.
func TestShaderFillAPI(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Box(c).Size(60, 30).Draw(func(p *Painter, r Rect) {
			fx := &scene.Effect{Name: "test"}
			box := Rect{X: r.X + 2, Y: r.Y + 2, W: 20, H: 10}
			start := len(p.s.Ops)
			p.ShaderFill(fx, box, ShaderInput{Uniforms: []uint32{7}}, func() {
				p.Text(r.X+4, r.Y+14, "hi", 12, RGB(0, 0, 0))
			})
			ops := p.s.Ops[start:]
			if len(ops) != 1 || ops[0].Kind != scene.OpEffect {
				t.Fatalf("ShaderFill left %d ops, want one effect op", len(ops))
			}
			if len(p.s.Effects) == 0 {
				t.Fatal("no effect painted")
			}
			fop := p.s.Effects[len(p.s.Effects)-1]
			if fop.Effect != fx || fop.Uniforms == nil || fop.Uniforms[0] != 7 {
				t.Errorf("the effect holds %v with uniforms %v, want the shader and 7", fop.Effect, fop.Uniforms)
			}
			if fop.Glyphs[1] <= fop.Glyphs[0] {
				t.Errorf("the effect reads glyphs %v, want a range", fop.Glyphs)
			}
			if fop.Origin != [2]float32{box.X, box.Y} {
				t.Errorf("the glyphs start at %v, want the box's corner %v", fop.Origin, [2]float32{box.X, box.Y})
			}

			// No effect, or nothing to paint, paints nothing.
			p.ShaderFill(nil, box, ShaderInput{}, func() { p.Text(r.X+4, r.Y+14, "x", 12, RGB(0, 0, 0)) })
			p.ShaderFill(fx, box, ShaderInput{}, nil)
			if n := len(p.s.Ops) - start; n != 1 {
				t.Errorf("empty fills left %d ops beside the one, want none", n-1)
			}

			// A glyph of color keeps its color: its op stays as it is.
			mark := len(p.s.Ops)
			p.ShaderFill(fx, box, ShaderInput{}, func() {
				p.Text(r.X+4, r.Y+24, "😀", 12, RGB(0, 0, 0))
			})
			colorOps := p.s.Ops[mark:]
			if len(colorOps) != 1 || colorOps[0].Kind == scene.OpEffect {
				t.Errorf("a glyph of color left %d ops, want its own", len(colorOps))
			}

			// What fn paints besides glyphs paints as it would.
			mark = len(p.s.Ops)
			p.ShaderFill(fx, box, ShaderInput{}, func() {
				p.Fill(Rect{X: r.X + 4, Y: r.Y + 4, W: 8, H: 4}, RGB(0, 0, 0), 0)
			})
			rectOps := p.s.Ops[mark:]
			if len(rectOps) != 1 || rectOps[0].Kind == scene.OpEffect {
				t.Errorf("a rectangle left %d ops, want its own", len(rectOps))
			}

			// Glyphs of color beside ones of ink paint both.
			mark = len(p.s.Ops)
			markEffects := len(p.s.Effects)
			p.ShaderFill(fx, box, ShaderInput{}, func() {
				p.Text(r.X+4, r.Y+4, "h\U0001F600", 12, RGB(0, 0, 0))
			})
			ops2 := p.s.Ops[mark:]
			if len(ops2) < 2 || ops2[0].Kind != scene.OpEffect || ops2[len(ops2)-1].Kind == scene.OpEffect {
				t.Errorf("mixed glyphs left %d ops, want the effect and the color", len(ops2))
			}
			if len(p.s.Effects) == markEffects {
				t.Error("no effect for the ink beside the color")
			}
		})
	}, 80, 40)
	defer tt.rt.close()
	tt.Frame()
}
