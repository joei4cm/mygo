package markdown

import (
	"bytes"
	"errors"
	"image"
	pngenc "image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// countText counts the texts of the last frame that are exactly s.
func countText(tt *ui.Tester, s string) int {
	n := 0
	for _, t := range tt.Texts() {
		if t == s {
			n++
		}
	}
	return n
}

// loaded reports whether the images with these descriptions have loaded:
// while they load, each shows its description as text as well.
func loaded(tt *ui.Tester, names ...string) bool {
	for _, n := range names {
		if countText(tt, n) != 1 {
			return false
		}
	}
	return true
}

// A paragraph of images alone shows each image once it loads; until
// then, its description.
func TestViewImageLoads(t *testing.T) {
	var loads atomic.Int32
	release := make(chan struct{})
	load := func(url string) (ui.ImageSource, error) {
		loads.Add(1)
		if url != "pic.png" {
			t.Errorf("loaded %q", url)
		}
		<-release
		return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 10, 10))), nil
	}
	o := &Options{LoadImage: load}
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, "![a cat](pic.png)", o)
	}, 400, 300)
	tt.Frame()
	wait.Until(t, "the load", func() bool { return loads.Load() == 1 })
	// While it loads, the description stands in.
	if !tt.HasText("a cat") {
		t.Errorf("no placeholder: %q", tt.Texts())
	}
	close(release)
	// The load finishes on its own goroutine; the view draws again.
	wait.Until(t, "the image", func() bool {
		tt.Frame()
		return loaded(tt, "a cat")
	})
	if loads.Load() != 1 {
		t.Fatalf("loaded %d times", loads.Load())
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "a cat"); !ok {
		t.Fatalf("no image for the description: %+v", tt.AccessAll())
	}
}

// Without a LoadImage, for an image with no address, or for an image
// with no description, the placeholder shows.
func TestViewImageNoLoader(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, "![alt](pic.png)\n\n![](pic.png)", nil)
	}, 400, 300)
	tt.Frame()
	if !tt.HasText("alt") {
		t.Errorf("no placeholder: %q", tt.Texts())
	}
	// No description: the view's word for an image.
	if !tt.HasText("Image") {
		t.Errorf("no image placeholder: %q", tt.Texts())
	}
	// An image with no address never loads.
	var loads atomic.Int32
	o2 := &Options{LoadImage: func(url string) (ui.ImageSource, error) {
		loads.Add(1)
		return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 10, 10))), nil
	}}
	tt2 := ui.NewTester(func(c *ui.Context) {
		View(c, "![]( )", o2)
	}, 400, 300)
	tt2.Frame()
	if !tt2.HasText("Image") {
		t.Errorf("no image placeholder: %q", tt2.Texts())
	}
	if _, ok := o2.images.Load(""); ok {
		t.Error("started loading an empty address")
	}
}

// An SVG's size and a bitmap's pixels both give the image its aspect.
func TestViewImageSources(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="20"></svg>`
	load := func(url string) (ui.ImageSource, error) {
		if url == "tall.svg" {
			return ui.ParseSVG([]byte(svg))
		}
		return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 20, 10))), nil
	}
	for _, c := range []struct {
		src, alt      string
		width, height float32
	}{
		{"![tall](tall.svg)", "tall", 10, 20},
		{"![wide](wide.png)", "wide", 20, 10},
	} {
		o := &Options{LoadImage: load}
		tt := ui.NewTester(func(ctx *ui.Context) {
			View(ctx, c.src, o)
		}, 400, 300)
		tt.Frame()
		wait.Until(t, "the image", func() bool {
			tt.Frame()
			return loaded(tt, c.alt)
		})
		a, ok := tt.AccessByRole(ui.RoleImage, c.alt)
		if !ok || a.Bounds.W != c.width || a.Bounds.H != c.height {
			t.Errorf("%s: image bounds %v, want %v × %v", c.alt, a.Bounds, c.width, c.height)
		}
	}
}

// An image with a title shows it as a tip once the pointer rests on it.
func TestViewImageTitle(t *testing.T) {
	load := func(url string) (ui.ImageSource, error) {
		return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 40, 20))), nil
	}
	o := &Options{LoadImage: load}
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, `![a cat](pic.png "A title")`, o)
	}, 400, 300)
	tt.Frame()
	// The description stands in until the image is there.
	if !tt.HasText("a cat") {
		t.Fatalf("no placeholder: %q", tt.Texts())
	}
	wait.Until(t, "the image", func() bool {
		tt.Frame()
		return loaded(tt, "a cat")
	})
	a, ok := tt.AccessByRole(ui.RoleImage, "a cat")
	if !ok {
		t.Fatalf("no image for the description: %+v", tt.AccessAll())
	}
	// The pointer rests on it, and the tip shows.
	tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("A title") {
		t.Errorf("no tip: %q", tt.Texts())
	}
}

// Two images with a line between them show both.
func TestViewImageRow(t *testing.T) {
	load := func(url string) (ui.ImageSource, error) {
		return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 10, 10))), nil
	}
	o := &Options{LoadImage: load}
	tt := ui.NewTester(func(c *ui.Context) {
		View(c, "![one](one.png)\n![two](two.png)", o)
	}, 400, 300)
	tt.Frame()
	wait.Until(t, "the images", func() bool {
		tt.Frame()
		return loaded(tt, "one", "two")
	})
}

// The images of a directory load from it, and the addresses that name
// no file do not.
func TestFileImages(t *testing.T) {
	dir := t.TempDir()
	var png bytes.Buffer
	if err := pngenc.Encode(&png, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.png"), png.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="20"></svg>`)
	if err := os.WriteFile(filepath.Join(dir, "a.svg"), svg, 0o600); err != nil {
		t.Fatal(err)
	}
	f := FileImages(dir)
	if _, err := f("a.png"); err != nil {
		t.Errorf("a.png: %v", err)
	}
	if _, err := f("a.svg"); err != nil {
		t.Errorf("a.svg: %v", err)
	}
	if _, err := f("file:a.png"); err != nil {
		t.Errorf("file:a.png: %v", err)
	}
	if _, err := f(filepath.Join(dir, "a.png")); err != nil {
		t.Errorf("the path itself: %v", err)
	}
	if _, err := f("missing.png"); err == nil {
		t.Error("missing.png loaded")
	}
	if _, err := f("https://example.com/a.png"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an address loaded: %v", err)
	}
	if _, err := f("data:image/png;base64,AAAA"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("data loaded: %v", err)
	}
}
