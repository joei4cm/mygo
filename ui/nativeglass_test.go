package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// Hole leaves a rounded hole in the frame: an op of its own, and the
// place where what is under the window shows. An empty hole, or one in
// what paints nothing, leaves nothing.
func TestHoleAPI(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Box(c).Absolute().Left(20).Top(10).Size(40, 20).Draw(func(p *Painter, r Rect) {
			p.Hole(Rect{X: r.X + 2, Y: r.Y + 2, W: 30, H: 12}, [4]float32{8, 8, 2, 2})
			if len(p.s.Ops) == 0 || p.s.Ops[len(p.s.Ops)-1].Kind != scene.OpHole {
				t.Fatalf("the hole left %d ops, want one of its own", len(p.s.Ops))
			}
			op := p.s.Ops[len(p.s.Ops)-1]
			if op.Rect != (scene.Rect{X: 22, Y: 12, W: 30, H: 12}) {
				t.Errorf("the hole is %+v, want the box at {22, 12}", op.Rect)
			}
			if op.Radii != [4]float32{8, 8, 2, 2} {
				t.Errorf("the hole's radii are %v, want 8, 8, 2, 2", op.Radii)
			}
			if len(p.holes) != 1 || p.holes[0] != (Rect{X: 22, Y: 12, W: 30, H: 12}) {
				t.Errorf("the window shows through %v, want the hole", p.holes)
			}

			// An empty hole leaves nothing, nor one in what paints
			// nothing.
			p.Hole(Rect{}, [4]float32{})
			p.Hole(Rect{X: 0, Y: 0, W: 40, H: 0}, [4]float32{})
			saved := p.opacity
			p.opacity = 0
			p.Hole(Rect{X: 0, Y: 0, W: 40, H: 20}, [4]float32{})
			p.opacity = saved
			for _, op := range p.s.Ops {
				if op.Kind == scene.OpHole && op.Rect != (scene.Rect{X: 22, Y: 12, W: 30, H: 12}) {
					t.Fatalf("an empty hole left an op: %+v", op)
				}
			}
		})
	}, 80, 40)
	defer tt.rt.close()
	tt.Frame()
}

// NativeGlassSupported reports whether the surface draws the system's
// glass, which a Tester's window does not.
func TestNativeGlassSupportedAPI(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Box(c).Size(40, 20).Draw(func(p *Painter, r Rect) {
			if p.NativeGlassSupported() {
				t.Error("a Tester's window draws the system's glass")
			}
		})
	}, 60, 40)
	defer tt.rt.close()
}
