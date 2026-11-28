package richtext

import (
	"testing"
)

// linkOf returns the link of the run at index i of t.
func linkOf(t Text, i int) string {
	for j, r := range t.Runs(0, t.Len()) {
		if i >= j && i < j+len([]rune(r.Text)) {
			return r.Attributes.Link
		}
	}
	return ""
}

// TestLinkSelectedURL checks ⌘K on a selection: a selection that is a URL
// links itself, and one that is no URL — with spaces, or of another
// scheme — links nothing.
func TestLinkSelectedURL(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		start, end       int
	}{
		{"https", "see https://x.org/a now", "https://x.org/a", 4, 19},
		{"http", "go http://a.b/c end", "http://a.b/c", 3, 15},
		{"www", "at www.example.com end", "www.example.com", 3, 18},
		{"mailto", "write mailto:a@b.c end", "mailto:a@b.c", 6, 18},
		{"spaces", "see not a url now", "", 4, 13},
		{"space-in-url", "go https://a b end", "", 3, 14},
		{"ftp", "get ftp://x.y/z end", "", 4, 15},
		{"plain", "nothing here end", "", 0, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := NewDocument(NewText(tc.text))
			tt, _ := richTester(t, doc)
			doc.SetSelection(tc.start, tc.end)
			tt.Frame()
			tt.Command("link")
			if got := linkOf(doc.Text(), tc.start); got != tc.want {
				t.Errorf("link of %q: %q, want %q", tc.text[tc.start:tc.end], got, tc.want)
			}
		})
	}
}

// TestLinkEmptySelection checks ⌘K with nothing selected links nothing.
func TestLinkEmptySelection(t *testing.T) {
	doc := NewDocument(NewText("https://x.org"))
	tt, _ := richTester(t, doc)
	doc.SetSelection(4, 4)
	tt.Frame()
	tt.Command("link")
	if got := linkOf(doc.Text(), 4); got != "" {
		t.Errorf("an empty selection linked %q", got)
	}
}
