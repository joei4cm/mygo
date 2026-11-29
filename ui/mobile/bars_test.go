package mobile

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TopBar shows its title in a bar; Large puts it large under the bar.
var barColor = ui.RGB(240, 240, 240)

func TestTopBar(t *testing.T) {
	for _, look := range []Look{Cupertino, Material} {
		SetLook(look)
		var called int
		var height float32
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Children(func() {
				bar := TopBar(c, TopBarOptions{
					Title: "Inbox",
					Leading: func() {
						ui.Text(c, "back")
					},
					Trailing: func() {
						called++
						ui.Text(c, "edit")
					},
				}).FillWidth()
				height = bar.Bounds().H
			})
		}, 400, 300)
		tt.Frame()
		if !tt.HasText("Inbox") {
			t.Errorf("%v: no title", look)
		}
		if called == 0 {
			t.Errorf("%v: trailing never built", look)
		}
		// The bar's own height, 44 on Cupertino and 56 on Material.
		want := float32(44)
		if look == Material {
			want = 56
		}
		if height != want {
			t.Errorf("%v: the bar is %v high, want %v", look, height, want)
		}

		tt2 := ui.NewTester(func(c *ui.Context) {
			TopBar(c, TopBarOptions{Title: "Mail", Large: true, Background: &barColor}).FillWidth()
		}, 400, 300)
		tt2.Frame()
		if !tt2.HasText("Mail") {
			t.Errorf("%v: no large title", look)
		}
	}
	SetLook(Automatic)
}

// A tap on a bottom bar's button chooses it.
func TestBottomBar(t *testing.T) {
	for _, look := range []Look{Cupertino, Material} {
		SetLook(look)
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Children(func() {
				ui.Box(c).Grow(1)
				BottomBar(c, &selected,
					BarButton{Label: "Mail", Icon: func(p *ui.Painter, r ui.Rect, color ui.Color) {
						p.Line(r.X+4, r.Y+r.H/2, r.X+r.W-4, r.Y+r.H/2, 2, color)
					}},
					BarButton{Label: "Search", Badge: "3"},
				).FillWidth()
			})
		}, 400, 300)
		tt.Frame()
		if selected != 0 {
			t.Fatalf("%v: selected %d before a tap", look, selected)
		}
		if err := tt.Click("Search"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if selected != 1 {
			t.Fatalf("%v: a tap left selected at %d", look, selected)
		}
		// Tapping the chosen one again leaves it.
		if err := tt.Click("Search"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if selected != 1 {
			t.Fatalf("%v: selected moved to %d", look, selected)
		}
	}
	SetLook(Automatic)
}

// With a keyboard up (a tall bottom inset), the bar hides.
func TestBottomBarKeyboard(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		BottomBar(c, &selected, BarButton{Label: "Mail"}).FillWidth()
	}, 400, 300)
	tt.SetInsets(0, 0, 200, 0)
	tt.Frame()
	if slices.Contains(tt.Texts(), "Mail") {
		t.Errorf("the bar shows under the keyboard: %v", tt.Texts())
	}
}

// A drawer slides in while open, and a tap outside closes it.
func TestDrawer(t *testing.T) {
	open := true
	var shown bool
	tt := ui.NewTester(func(c *ui.Context) {
		Drawer(c, &open, DrawerOptions{}, func() {
			shown = true
			ui.Box(c).Size(280, 200)
		})
	}, 400, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	if !shown || !open {
		t.Fatalf("open %v, shown %v", open, shown)
	}
	// A tap outside closes it.
	tt.ClickAt(380, 150)
	tt.Frame()
	advance(tt, 2*time.Second)
	if open {
		t.Error("a tap outside left it open")
	}
	// And so does Escape.
	tt.Frame()
	advance(tt, 2*time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	advance(tt, 2*time.Second)
	if open {
		t.Error("escape left it open")
	}
	// And it goes away.
	shown = false
	tt.Frame()
	if shown {
		t.Error("the drawer stayed after closing")
	}
}

// Dragging a drawer away closes it too.
func TestDrawerDragAway(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		Drawer(c, &open, DrawerOptions{}, func() {})
	}, 400, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	// The panel is 300 wide at the start: a finger takes it off screen.
	tt.FingerDown(150, 150)
	for x := float32(140); x >= -310; x -= 30 {
		tt.FingerMove(x, 150)
		advance(tt, 16*time.Millisecond)
	}
	tt.FingerUp(-310, 150)
	tt.Frame()
	advance(tt, 2*time.Second)
	if open {
		t.Error("dragged away, it stays open")
	}
}

// A drawer at its end side slides from the right.
func TestDrawerEnd(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		Drawer(c, &open, DrawerOptions{End: true}, func() {})
	}, 400, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	if !open {
		t.Fatal("it did not open")
	}
	tt.ClickAt(10, 150)
	tt.Frame()
	advance(tt, 2*time.Second)
	if open {
		t.Error("a tap outside left it open")
	}
}

// A floating button takes taps, with or without an icon, round on
// Cupertino.
func TestFloatingButton(t *testing.T) {
	for _, look := range []Look{Material, Cupertino} {
		for _, icon := range []bool{true, false} {
			SetLook(look)
			clicks := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Children(func() {
					var draw func(p *ui.Painter, r ui.Rect, color ui.Color)
					if icon {
						draw = func(p *ui.Painter, r ui.Rect, color ui.Color) {}
					}
					b := FloatingButton(c, "Compose", draw)
					if b.Clicked() {
						clicks++
					}
				})
			}, 400, 300)
			tt.Frame()
			if err := tt.Click("Compose"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if clicks != 1 {
				t.Fatalf("%v, icon %v: %d clicks", look, icon, clicks)
			}
		}
	}
	SetLook(Automatic)
}
