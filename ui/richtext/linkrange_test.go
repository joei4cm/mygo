package richtext

import (
	"testing"
)

// TestLinkRange checks the runes around one that link as it does: the
// whole run of one URL, the rune alone where none links, and never past
// the paragraph's end.
func TestLinkRange(t *testing.T) {
	const a, b = "https://a.example", "https://b.example"
	t1 := TextOf(Paragraph{Runs: []Run{
		{Text: "see "},
		{Text: "here", Attributes: Attributes{Link: a}},
		{Text: " and", Attributes: Attributes{Link: a}},
		{Text: " now"},
	}})
	for _, c := range []struct {
		i    int
		s, e int
	}{{0, 0, 0}, {2, 2, 2}, {3, 3, 3}, {4, 4, 12}, {8, 4, 12}, {11, 4, 12}, {12, 12, 12}} {
		if s, e := t1.linkRange(c.i); s != c.s || e != c.e {
			t.Errorf("linkRange(%d) = %d, %d, want %d, %d", c.i, s, e, c.s, c.e)
		}
	}

	// Another paragraph's link does not reach across.
	t2 := TextOf(
		Paragraph{Runs: []Run{{Text: "one", Attributes: Attributes{Link: a}}}},
		Paragraph{Runs: []Run{{Text: "two", Attributes: Attributes{Link: a}}}},
	)
	if s, e := t2.linkRange(1); s != 0 || e != 3 {
		t.Errorf("the first paragraph's link ran %d, %d", s, e)
	}
	if s, e := t2.linkRange(4); s != 4 || e != 7 {
		t.Errorf("the second paragraph's link ran %d, %d", s, e)
	}

	// Two links beside each other stay apart.
	t3 := TextOf(Paragraph{Runs: []Run{
		{Text: "ab", Attributes: Attributes{Link: a}},
		{Text: "cd", Attributes: Attributes{Link: b}},
	}})
	if s, e := t3.linkRange(1); s != 0 || e != 2 {
		t.Errorf("the first link ran %d, %d", s, e)
	}
	if s, e := t3.linkRange(2); s != 2 || e != 4 {
		t.Errorf("the second link ran %d, %d", s, e)
	}

	// Past the text's end there is nothing to link.
	if s, e := t1.linkRange(t1.Len()); s != t1.Len() || e != t1.Len() {
		t.Errorf("past the end the link ran %d, %d", s, e)
	}
}
