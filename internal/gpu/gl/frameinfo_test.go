//go:build linux && !android && (amd64 || arm64)

package gl

import (
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// sceneBlue fills the whole frame blue.
var sceneBlue = &scene.Scene{Width: 8, Height: 8, Clear: scene.Color{B: 255, A: 255}, Ops: []scene.Op{
	{Kind: scene.OpFill, Rect: scene.Rect{X: 0, Y: 0, W: 8, H: 8}, Color: scene.Color{B: 255, A: 255}},
}}

// sceneRed fills the whole frame red.
var sceneRed = &scene.Scene{Width: 8, Height: 8, Clear: scene.Color{R: 255, A: 255}, Ops: []scene.Op{
	{Kind: scene.OpFill, Rect: scene.Rect{X: 0, Y: 0, W: 8, H: 8}, Color: scene.Color{R: 255, A: 255}},
}}

// TestFrameInfo checks what a renderer tells of its last frame: what it
// drew, whether it drew nothing, and whether it draws on the CPU.
func TestFrameInfo(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	o, err := NewOffscreen(false, 8, 8)
	if err != nil {
		t.Skipf("no offscreen context: %v", err)
	}
	defer o.Release()
	if _, err := o.Render(sceneBlue); err != nil {
		t.Fatal(err)
	}
	if info := o.r.FrameInfo(); info == "" || info == "unchanged" {
		t.Errorf("after drawing, FrameInfo is %q", info)
	}
	// A frame the same as the last one drawn draws nothing.
	o.r.Partial, o.r.Unchanged = true, true
	empty := &scene.Scene{Width: 8, Height: 8}
	if _, err := o.Render(empty); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Render(empty); err != nil {
		t.Fatal(err)
	}
	if info := o.r.FrameInfo(); info != "unchanged" {
		t.Errorf("after an unchanged frame, FrameInfo is %q", info)
	}
	if got, want := o.r.Software(), softwareRenderer(rendererString()); got != want {
		t.Errorf("Software() %v, want %v for %q", got, want, o.Info())
	}

	// A small change of a remembered frame redraws its part.
	box := &scene.Scene{Width: 8, Height: 8, Clear: scene.Color{R: 255, A: 255}, Ops: []scene.Op{
		{Kind: scene.OpFill, Rect: scene.Rect{X: 1, Y: 1, W: 2, H: 2}, Color: scene.Color{G: 255, A: 255}},
	}}
	o.r.Partial = true
	if _, err := o.Render(box); err != nil {
		t.Fatal(err)
	}
	box.Ops[0].Rect.X++
	if _, err := o.Render(box); err != nil {
		t.Fatal(err)
	}
	if info := o.r.FrameInfo(); !strings.HasPrefix(info, "redrew ") {
		t.Errorf("after a small change, FrameInfo is %q", info)
	} else {
		t.Logf("partial: %q", info)
	}
}

// TestOffscreenDrawRead checks a frame drawn without reading it back,
// and the framebuffer read on demand: the pixels are the CPU renderer's,
// premultiplied BGRA from the top.
func TestOffscreenDrawRead(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	o, err := NewOffscreen(false, 8, 8)
	if err != nil {
		t.Skipf("no offscreen context: %v", err)
	}
	defer o.Release()
	if _, err := o.Render(sceneBlue); err != nil {
		t.Fatal(err)
	}
	// Draw without reading, then read: blue again.
	if err := o.Draw(sceneBlue); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4*8*8)
	if err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	// Premultiplied BGRA: blue is B=255, R=G=0, A=255.
	px := [4]byte{buf[0], buf[1], buf[2], buf[3]}
	if px != [4]byte{255, 0, 0, 255} {
		t.Errorf("the first pixel is %v, want blue", px)
	}
	if err := o.Read(make([]byte, 4)); err == nil {
		t.Error("reading into a small buffer gave no error")
	}
	// A fresh offscreen draws with a renderer it makes on the spot.
	o2, err := NewOffscreen(false, 8, 8)
	if err != nil {
		t.Skipf("no second offscreen context: %v", err)
	}
	defer o2.Release()
	if err := o2.Draw(sceneBlue); err != nil {
		t.Fatal(err)
	}
	if buf2 := make([]byte, 4*8*8); o2.Read(buf2) != nil {
		t.Error("reading the fresh offscreen failed")
	}
	// Drawing something else reads differently.
	if err := o.Draw(sceneRed); err != nil {
		t.Fatal(err)
	}
	if err := o.Read(buf); err != nil {
		t.Fatal(err)
	}
	px = [4]byte{buf[0], buf[1], buf[2], buf[3]}
	if px != [4]byte{0, 0, 255, 255} {
		t.Errorf("after red, the first pixel is %v, want red", px)
	}
}
