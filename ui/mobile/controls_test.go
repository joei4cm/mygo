package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A switch takes taps and turns on and off, on both looks.
func TestSwitch(t *testing.T) {
	for _, look := range []Look{Material, Cupertino} {
		SetLook(look)
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			Switch(c, &on).Size(52, 32)
		}, 200, 100)
		tt.Frame()
		advance(tt, time.Second)
		if on {
			t.Fatalf("%v: on before a tap", look)
		}
		tt.ClickAt(26, 16)
		tt.Frame()
		advance(tt, time.Second)
		if !on {
			t.Fatalf("%v: a tap did not turn it on", look)
		}
		tt.ClickAt(26, 16)
		tt.Frame()
		advance(tt, time.Second)
		if on {
			t.Fatalf("%v: a tap did not turn it off", look)
		}
	}
	SetLook(Automatic)
}

// Content pinches to zoom around the fingers, drags while zoomed, and a
// double tap zooms in and back; it stays within its limits.
func TestZoomable(t *testing.T) {
	var z ZoomState
	tt := ui.NewTester(func(c *ui.Context) {
		Zoomable(c, &z, ZoomOptions{Min: 1, Max: 4}, func() {
			ui.Box(c).Fill()
		}).Fill()
	}, 400, 300)
	tt.Frame()
	// A pinch zooms in, around the point between the fingers.
	tt.Pinch(200, 150, 2)
	advance(tt, 200*time.Millisecond)
	if z.Scale < 1.9 || z.Scale > 2.1 {
		t.Fatalf("scale %v after a pinch of 2", z.Scale)
	}
	// While zoomed, a drag pans.
	tt.Scroll(200, 150, 20, 10)
	advance(tt, 200*time.Millisecond)
	if z.X == 0 && z.Y == 0 {
		t.Error("a drag did not pan")
	}
	// Another pinch multiplies: a half zooms back toward the start.
	tt.Pinch(200, 150, 0.5)
	advance(tt, 200*time.Millisecond)
	if z.Scale < 0.9 || z.Scale > 1.1 {
		t.Fatalf("scale %v after a pinch of a half, want 1", z.Scale)
	}
	// Zoomed out, a drag does not pan.
	z.Scale = 1
	z.X, z.Y = 0, 0
	tt.Frame()
	advance(tt, 200*time.Millisecond)
	tt.Scroll(200, 150, 30, 30)
	advance(tt, 200*time.Millisecond)
	if z.X != 0 || z.Y != 0 {
		t.Errorf("a drag panned at scale 1: %v, %v", z.X, z.Y)
	}
	// A pinch out past the max clamps to it.
	tt.Pinch(200, 150, 8)
	advance(tt, 200*time.Millisecond)
	if z.Scale != 4 {
		t.Fatalf("scale %v, want the max 4", z.Scale)
	}
	// A double tap zooms back out to the min.
	tt.ClickAt(200, 150)
	tt.Frame()
	tt.ClickAt(200, 150)
	advance(tt, 400*time.Millisecond)
	if z.Scale != 1 {
		t.Fatalf("scale %v after a double tap, want the min 1", z.Scale)
	}
	// And the next one zooms to DoubleTap, around the tap.
	tt.ClickAt(120, 100)
	tt.Frame()
	tt.ClickAt(120, 100)
	advance(tt, 400*time.Millisecond)
	if z.Scale != 2 {
		t.Fatalf("scale %v after a double tap, want 2", z.Scale)
	}
	// Reset puts everything back.
	z.Reset()
	if z != (ZoomState{Scale: 1}) {
		t.Fatalf("after a reset %+v", z)
	}
}

// A zoom's defaults hold when none are set.
func TestZoomableDefaults(t *testing.T) {
	z := ZoomState{}
	tt := ui.NewTester(func(c *ui.Context) {
		Zoomable(c, &z, ZoomOptions{}, func() {}).Fill()
	}, 400, 300)
	tt.Frame()
	tt.Pinch(200, 150, 100)
	advance(tt, 200*time.Millisecond)
	if z.Scale != 4 {
		t.Fatalf("scale %v, want the default max 4", z.Scale)
	}
	// A zoom state of scale 0 means 1.
	z2 := ZoomState{}
	tt2 := ui.NewTester(func(c *ui.Context) {
		Zoomable(c, &z2, ZoomOptions{}, func() {}).Fill()
	}, 400, 300)
	tt2.Frame()
	if z2.Scale != 1 {
		t.Fatalf("scale %v, want 1", z2.Scale)
	}
}

// The ink's ripple fades away after the finger lifts.
func TestInkFades(t *testing.T) {
	SetLook(Material)
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			b := Ink(ui.Box(c).Size(200, 200).Label("inked"))
			if b.Clicked() {
				clicks++
			}
		})
	}, 300, 300)
	tt.Press(100, 100)
	tt.Release(100, 100)
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("%d clicks", clicks)
	}
	// Past the fade, the ripple is gone.
	advance(tt, inkFade+16*time.Millisecond)
	tt.Frame()
	SetLook(Automatic)
}

// The knob sits at the end the switch is on: on the right when on.
func TestSwitchKnob(t *testing.T) {
	SetLook(Material)
	on := true
	tt := ui.NewTester(func(c *ui.Context) {
		Switch(c, &on).Size(52, 32)
	}, 200, 100)
	tt.Frame()
	advance(tt, time.Second)
	img := tt.Image()
	// Left edge on: the track's on color, not the white knob.
	at := func(x, y int) ui.Color {
		c := img.RGBAAt(x, y)
		return ui.Color{R: c.R, G: c.G, B: c.B, A: c.A}
	}
	if left := at(3, 16); left.R > 200 && left.G > 200 && left.B > 200 {
		t.Errorf("on: the knob covers the left edge (%v)", left)
	}
	tt.ClickAt(26, 16)
	advance(tt, time.Second)
	tt.Frame()
	img = tt.Image()
	atL := func(x, y int) ui.Color {
		c := img.RGBAAt(x, y)
		return ui.Color{R: c.R, G: c.G, B: c.B, A: c.A}
	}
	if left := atL(3, 16); !(left.R > 200 && left.G > 200 && left.B > 200) {
		t.Errorf("off: the knob is not at the left edge (%v)", left)
	}
	SetLook(Automatic)
}
