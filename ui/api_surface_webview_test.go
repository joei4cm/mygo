package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/internal/viewhost"
)

// trackedView closes as a view, and notes itself as closed.
type trackedView struct {
	platform.WebView
	closed *[]platform.WebView
}

func (t trackedView) Close() {
	t.WebView.Close()
	*t.closed = append(*t.closed, t)
}

// SurfaceWebView stands a platform view for the surface to host: the
// view already hosted for that surface again, a new one when the
// surface changes, nothing once the view is gone, and nothing where no
// one hosts views.
func TestSurfaceWebViewAPI(t *testing.T) {
	b := fake.New()
	w, err := b.NewWindow(&platform.WindowOptions{Surface: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sp := w.(*fake.Window).FakeSurface()
	conn := &surface.Conn{Surface: sp}
	conn2 := &surface.Conn{Surface: sp}
	pv := &platformView{h: 42}

	// Where no one hosts views, nothing stands for it.
	saved := viewhost.Embed
	viewhost.Embed = nil
	if v := pv.SurfaceWebView(conn); v != nil {
		t.Fatalf("without a host, gave %v", v)
	}

	// A host makes one, once: the same surface stands for the same view,
	// a new surface closes the old view for a new one.
	made := 0
	var closed []platform.WebView
	viewhost.Embed = func(s platform.Surface, view uintptr, gone func()) platform.WebView {
		made++
		w, err := sp.NewWebView(&platform.WindowOptions{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return trackedView{w, &closed}
	}
	t.Cleanup(func() { viewhost.Embed = saved })

	first := pv.SurfaceWebView(conn)
	if first == nil {
		t.Fatal("the host made nothing")
	}
	if again := pv.SurfaceWebView(conn); again != first || made != 1 {
		t.Fatalf("the same surface made view %d of %v, want the first again", made, again)
	}
	second := pv.SurfaceWebView(conn2)
	if second == nil || second == first || made != 2 {
		t.Fatalf("the new surface gave %v of %d, want a new view", second, made)
	}
	if len(closed) != 1 || closed[0] != first {
		t.Fatalf("the views closed: %v, want the first", closed)
	}

	// A view that is gone stands for nothing, whatever the host makes of
	// it.
	pv.gone = true
	if v := pv.SurfaceWebView(conn2); v != nil {
		t.Fatalf("a gone view gave %v", v)
	}
	pv.gone = false

	// A host that takes no views leaves nothing standing for it.
	viewhost.Embed = func(s platform.Surface, view uintptr, gone func()) platform.WebView { return nil }
	refused := &platformView{h: 43}
	if v := refused.SurfaceWebView(conn); v != nil {
		t.Fatalf("a refusing host gave %v", v)
	}

	// Gone, it stands for nothing and closes what it held.
	pv.leave()
	if v := pv.SurfaceWebView(conn2); v != nil {
		t.Fatalf("a view let go gave %v", v)
	}
	if len(closed) != 2 || closed[1] != second {
		t.Fatalf("leaving closed %v, want the second", closed)
	}
}
