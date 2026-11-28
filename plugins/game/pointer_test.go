package game

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// pointerGame records what a step sees of the pointer, the buttons, the
// wheel and the view's size.
type pointerGame struct {
	x, y float32
	over bool
	// buttons beyond the three a pointer has report nothing.
	beyond bool
	down   [3]bool
	// pressed and released are the steps whose button was pressed or
	// released since the step before, as [button]step-from, or -1.
	pressed, released [3]int
	wheelX, wheelY    float32
	w, h              float32
	steps             int
}

func (p *pointerGame) Update(in *Input) {
	p.steps++
	p.x, p.y, p.over = in.Pointer()
	for b := -1; b <= 3; b++ {
		d, pr, rl := in.PointerDown(b), in.PointerPressed(b), in.PointerReleased(b)
		switch {
		case b >= 0 && b < 3:
			p.down[b] = d
			if pr {
				p.pressed[b] = p.steps
			}
			if rl {
				p.released[b] = p.steps
			}
		case d || pr || rl:
			p.beyond = true
		}
	}
	p.wheelX, p.wheelY = in.Wheel()
	p.w, p.h = in.Size()
}

func (p *pointerGame) Draw(_ *ui.Painter, _ ui.Rect, _ float64) {}

// TestPointerInput checks the pointer a step sees: where it is and whether
// over the view, the buttons held and those pressed and released since the
// step before, a wheel's scroll of the step alone, and the view's size —
// with no button but the three a pointer has.
func TestPointerInput(t *testing.T) {
	g := &pointerGame{}
	for b := range g.pressed {
		g.pressed[b], g.released[b] = -1, -1
	}
	now := time.Unix(1000, 0)
	tt := gameTester(t, g, &now)

	// The pointer moves over the view, telling the view's size.
	tt.Move(30, 40)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.x != 30 || g.y != 40 || !g.over {
		t.Fatalf("pointer at %v,%v over %v, want 30,40 over the view", g.x, g.y, g.over)
	}
	if g.w != 200 || g.h != 100 {
		t.Fatalf("view %vx%v, want 200x100", g.w, g.h)
	}

	// Held, the pointer keeps telling where it is off the view, and its
	// button lets go there.
	tt.PressButton(0, 30, 40)
	tt.Move(-30, 10)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.x != -30 || g.y != 10 || g.over {
		t.Fatalf("pointer held at %v,%v over %v, want -30,10 off the view", g.x, g.y, g.over)
	}
	tt.ReleaseButton(0, -30, 10)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.down[0] || g.released[0] != g.steps {
		t.Fatalf("button 0 down %v released %v of step %d, want let go off the view", g.down[0], g.released[0], g.steps)
	}

	// Two buttons held: down in every step, pressed in the first only.
	tt.Move(30, 40)
	tt.PressButton(1, 30, 40)
	tt.PressButton(2, 30, 40)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if !g.down[1] || !g.down[2] || g.pressed[1] != g.steps || g.pressed[2] != g.steps {
		t.Fatalf("buttons 1,2 held %v pressed %v of step %d", g.down, g.pressed, g.steps)
	}
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if !g.down[1] || !g.down[2] || g.pressed[1] == g.steps || g.pressed[2] == g.steps {
		t.Fatalf("buttons held %v pressed %v of step %d, want held with no new press", g.down, g.pressed, g.steps)
	}

	// Letting one go: released in that step, held no more, the other held.
	tt.ReleaseButton(1, 30, 40)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.down[1] || g.released[1] != g.steps || !g.down[2] || g.released[2] != -1 {
		t.Fatalf("button 1 down %v released %v, button 2 down %v released %v of step %d", g.down[1], g.released[1], g.down[2], g.released[2], g.steps)
	}

	// The wheel scrolls by what came since the step before, once.
	tt.Wheel(30, 40, 3, 5)
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.wheelX != 3 || g.wheelY != 5 {
		t.Fatalf("wheel %v,%v, want 3,5", g.wheelX, g.wheelY)
	}
	now = now.Add(20 * time.Millisecond)
	tt.Frame()
	if g.wheelX != 0 || g.wheelY != 0 {
		t.Fatalf("wheel %v,%v of the step after, want none", g.wheelX, g.wheelY)
	}

	// Buttons a pointer has none of, and none pressed, report nothing.
	if g.beyond {
		t.Error("a button beyond the three a pointer has reported something")
	}
}
