package ui

import (
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
)

// forwardEvents hands a surface's events to the content, as a window does,
// leaving the rest of the window's side alone.
type forwardEvents struct {
	platform.WindowHandler
	event func(platform.SurfaceEvent) bool
}

func (f forwardEvents) SurfaceEvent(ev platform.SurfaceEvent) bool { return f.event(ev) }

// attached makes a window with a surface running content, as NewWindow
// does, ready for its first frame.
func attached(t *testing.T, content *Content, conn *surface.Conn) *fake.Surface {
	t.Helper()
	b := fake.New()
	w, err := b.NewWindow(&platform.WindowOptions{Surface: true, Width: 200, Height: 100}, nil)
	if err != nil {
		t.Fatal(err)
	}
	fw := w.(*fake.Window)
	sp := fw.FakeSurface()
	conn.Surface = sp
	content.AttachContent(conn)
	fw.H = forwardEvents{event: conn.Event}
	return sp
}

// TestAttachContentAPI checks what connecting a content to a window wires:
// the hooks a window leans on fall to the content, the first frame builds
// the view and tells the window it is ready to show, the tools toggle
// nothing where they are off, and detaching ends what a frame asked for.
func TestAttachContentAPI(t *testing.T) {
	var mu sync.Mutex
	ready := false
	conn := &surface.Conn{
		Ready: func() {
			mu.Lock()
			ready = true
			mu.Unlock()
		},
		Post: func(fn func()) { fn() },
	}
	drew := 0
	sp := attached(t, View(func(c *Context) {
		drew++
		Text(c, "hi")
	}), conn)

	for name, fn := range map[string]any{
		"Event":           conn.Event,
		"ThemeChanged":    conn.ThemeChanged,
		"TitleBarChanged": conn.TitleBarChanged,
		"ActiveChanged":   conn.ActiveChanged,
		"Changed":         conn.Changed,
		"LocaleChanged":   conn.LocaleChanged,
		"Capture":         conn.Capture,
		"ToggleDevTools":  conn.ToggleDevTools,
		"Detach":          conn.Detach,
	} {
		if fn == nil {
			t.Fatalf("%s fell to no one", name)
		}
	}
	if conn.Fit != nil {
		t.Fatal("a window that takes no content's size was given a Fit")
	}
	if !sp.Frame() {
		t.Fatal("connecting asked for no frame")
	}
	if drew != 1 {
		t.Fatalf("the view built %d frames, want one", drew)
	}
	mu.Lock()
	shown := ready
	mu.Unlock()
	if !shown {
		t.Fatal("the window was never told ready to show")
	}

	// A change of theme builds the frame anew.
	conn.ThemeChanged()
	if !sp.Frame() {
		t.Fatal("a theme change asked for no frame")
	}
	if drew != 2 {
		t.Fatalf("the view built %d frames, want two", drew)
	}

	// So does a change of locale.
	conn.LocaleChanged()
	if !sp.Frame() {
		t.Fatal("a locale change asked for no frame")
	}
	if drew != 3 {
		t.Fatalf("the view built %d frames, want three", drew)
	}

	// The tools toggle nothing where they are off.
	if sp.Frame() {
		t.Fatal("a frame waits that nothing asked for")
	}
	conn.ToggleDevTools()
	if sp.Frame() {
		t.Fatal("toggling tools with none on asked for a frame")
	}

	// Detaching ends it: a frame asked for before draws nothing after.
	conn.Changed()
	conn.Detach()
	if !sp.Frame() {
		t.Fatal("the change asked for no frame")
	}
	if drew != 3 {
		t.Fatalf("a detached window built %d more frames", drew-3)
	}
}

// TestAttachContentFitAPI checks connecting to a window that takes its
// content's size: it hears the size each frame measures, and Fit builds the
// frame that waits for the window to show — none before the first — while
// the window's developer tools open the content's inspector.
func TestAttachContentFitAPI(t *testing.T) {
	var got [2]float64
	told := 0
	conn := &surface.Conn{
		ContentSize: func(width, height float64) {
			got, told = [2]float64{width, height}, told+1
		},
		FitWidth: func() (float64, float64) { return 0, 200 },
		DevTools: true,
	}
	sp := attached(t, View(func(c *Context) {
		Box(c).Width(120).Height(30)
	}), conn)

	if conn.Fit == nil {
		t.Fatal("a window that takes its content's size got no Fit")
	}
	if conn.Fit() {
		t.Fatal("Fit built a frame before the window drew one")
	}
	if !sp.Frame() {
		t.Fatal("connecting asked for no frame")
	}
	if told != 1 || got != [2]float64{120, 30} {
		t.Fatalf("the window heard %v of %d, want 120x30 once", got, told)
	}

	// The frame that waits builds on demand, and asks the surface to
	// show it.
	conn.Changed()
	if !conn.Fit() {
		t.Fatal("Fit built no waiting frame")
	}
	if !sp.Frame() {
		t.Fatal("the waiting frame asked for no show")
	}

	// The inspector opens on the window's developer tools.
	conn.ToggleDevTools()
	if !sp.Frame() {
		t.Fatal("the inspector asked for no frame")
	}
}
