package netimage

import (
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The cache every picture goes through: its public API reaches the
// cache the app shares.
func TestSharedAPI(t *testing.T) {
	data := picture(t, 8, 8)
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Cache-Control", "max-age=3600")
		w.Write(data)
	}))
	defer s.Close()

	m, _ := testCache(t)
	old := shared
	shared = m
	t.Cleanup(func() { shared = old })

	// The client requests go through.
	custom := &http.Client{}
	SetClient(custom)
	m.mu.Lock()
	client := m.client
	m.mu.Unlock()
	if client != custom {
		t.Errorf("client = %v, want the one set", client)
	}

	// Preload brings a picture to disk without holding it.
	Preload(s.URL)
	idle(t, m)
	if hits.Load() != 1 {
		t.Fatalf("downloaded %d times", hits.Load())
	}
	body, meta := m.paths(s.URL)
	if _, err := os.Stat(body); err != nil {
		t.Fatalf("no file on disk: %v", err)
	}
	if _, err := os.Stat(meta); err != nil {
		t.Fatalf("no metadata on disk: %v", err)
	}

	// Showing it keeps it in memory.
	get(t, m, s.URL, 100)
	m.mu.Lock()
	held, n := m.held, len(m.entries)
	m.mu.Unlock()
	if held == 0 || n != 1 {
		t.Fatalf("held %d bytes, %d entries", held, n)
	}

	// Forgetting it takes it out of memory and off the disk.
	Forget(s.URL)
	m.mu.Lock()
	held, n = m.held, len(m.entries)
	m.mu.Unlock()
	if held != 0 || n != 0 {
		t.Errorf("forget held %d bytes, %d entries", held, n)
	}
	for _, p := range []string{body, meta} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s still on disk", p)
		}
	}

	// Asking for it again downloads again.
	get(t, m, s.URL, 100)
	if hits.Load() != 2 {
		t.Errorf("downloaded %d times", hits.Load())
	}

	// Clearing empties memory and removes the directory.
	Clear()
	m.mu.Lock()
	held, n = m.held, len(m.entries)
	m.mu.Unlock()
	if held != 0 || n != 0 {
		t.Errorf("clear held %d bytes, %d entries", held, n)
	}
	if _, err := os.Stat(m.dir); !os.IsNotExist(err) {
		t.Errorf("the directory remains: %v", err)
	}
}

// A new cache starts empty, on the app's clock, with the usual limit.
func TestNewCache(t *testing.T) {
	m := newCache()
	if m.entries == nil || len(m.entries) != 0 {
		t.Errorf("entries = %v", m.entries)
	}
	if m.limit != memoryLimit {
		t.Errorf("limit = %d, want %d", m.limit, memoryLimit)
	}
	if m.now == nil {
		t.Error("no clock")
	}
}

// A PNG header, or SVG text, is a picture; other bytes are not.
func TestIsPicture(t *testing.T) {
	if !isPicture(picture(t, 4, 4)) {
		t.Error("a PNG is no picture")
	}
	if !isPicture([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`)) {
		t.Error("an SVG is no picture")
	}
	// Its signature may come after a prolog.
	deep := strings.Repeat(" ", 200) + `<svg width="4" height="4"></svg>`
	if !isPicture([]byte(deep)) {
		t.Error("an indented SVG is no picture")
	}
	if isPicture([]byte("not a picture")) {
		t.Error("text is a picture")
	}
	if isPicture(nil) {
		t.Error("nothing is a picture")
	}
}

// no-store keeps a picture off the disk; other directives do not.
func TestNoStore(t *testing.T) {
	res := &http.Response{Header: http.Header{"Cache-Control": {"max-age=3600"}}}
	if noStore(res) {
		t.Error("max-age is no-store")
	}
	res = &http.Response{Header: http.Header{"Cache-Control": {"no-store"}}}
	if !noStore(res) {
		t.Error("no-store stored")
	}
	res = &http.Response{Header: http.Header{"Cache-Control": {"public", "no-store"}}}
	if !noStore(res) {
		t.Error("a no-store line stored")
	}
}

// Over the memory limit, the oldest three quarters go; what showed last
// stays.
func TestDropMemory(t *testing.T) {
	m := newCache()
	src := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	base := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
	for i, u := range []string{"a", "b", "c", "d"} {
		m.entries[key{url: u, side: 0}] = &entry{
			key:  key{url: u, side: 0},
			src:  src,
			size: 25,
			used: base.Add(time.Duration(i) * time.Second),
		}
		m.held += 25
	}
	m.dropMemory()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.held != 25 || len(m.entries) != 1 {
		t.Fatalf("held %d bytes, %d entries", m.held, len(m.entries))
	}
	if _, ok := m.entries[key{url: "d", side: 0}]; !ok {
		var ks []string
		for k := range m.entries {
			ks = append(ks, k.url)
		}
		t.Errorf("the newest was dropped; kept %v", ks)
	}
}
