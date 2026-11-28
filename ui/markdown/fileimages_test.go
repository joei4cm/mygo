package markdown

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// FileImages loads the files of a directory by paths relative to it: the
// images formats decode, a .svg parses, and addresses with a scheme or
// no such file do not load.
func TestFileImages(t *testing.T) {
	dir := t.TempDir()
	data := pngBytes(t, 8, 4)
	if err := os.WriteFile(filepath.Join(dir, "icon.png"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "art"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "art", "logo.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="#f00"/></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}

	load := FileImages(dir)

	src, err := load("icon.png")
	if err != nil {
		t.Fatalf("icon.png: %v", err)
	}
	if w, h := ui.ImageSize(src); w != 8 || h != 4 {
		t.Fatalf("icon.png = %v×%v, want 8×4", w, h)
	}
	src, err = load("art/logo.svg")
	if err != nil {
		t.Fatalf("art/logo.svg: %v", err)
	}
	if w, h := ui.ImageSize(src); w != 10 || h != 10 {
		t.Fatalf("art/logo.svg = %v×%v, want 10×10", w, h)
	}
	// An absolute path loads as well.
	src, err = load(filepath.Join(dir, "icon.png"))
	if err != nil {
		t.Fatalf("an absolute path: %v", err)
	}
	if w, h := ui.ImageSize(src); w != 8 || h != 4 {
		t.Fatalf("the absolute path = %v×%v, want 8×4", w, h)
	}
	// A file: URL loads the file it names.
	if _, err := load("file:icon.png"); err != nil {
		t.Errorf("file:icon.png: %v", err)
	}
	// Other addresses and files that are not there do not load.
	for _, url := range []string{"https://example.com/icon.png", "data:image/png;base64,AA", "missing.png"} {
		if _, err := load(url); err == nil {
			t.Errorf("%q loaded", url)
		}
	}
	// An address with a scheme does not reach the files at all: the error
	// is ErrNotExist, not a file system's PathError.
	for _, url := range []string{"https://example.com/icon.png", "data:image/png;base64,AA"} {
		err := func() error { _, err := load(url); return err }()
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%q gave %v, want ErrNotExist", url, err)
		}
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			t.Errorf("%q reached the file system: %v", url, err)
		}
	}
	// A file that is no image does not load either.
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := load("note.txt"); err == nil {
		t.Error("a text file loaded")
	}
}
