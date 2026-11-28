package markdown

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestInlineHTML checks the inline HTML tags formatting language models
// write: the ones known applied and nested, closing tags matching the
// innermost open, and others left as text.
func TestInlineHTML(t *testing.T) {
	th := DefaultTheme(ui.LightTheme())
	newBuilder := func() *spanBuilder {
		return &spanBuilder{th: th, p: &para{}, style: spanStyle{weight: 400}}
	}

	// A break is a newline of its own, not a tag kept open.
	sb := newBuilder()
	if !sb.inlineHTML("<br>") {
		t.Fatal("a break was left as text")
	}
	if len(sb.p.pieces) != 1 || sb.p.pieces[0].link != -1 || len(sb.p.text()) != 1 {
		t.Fatalf("a break made %+v", sb.p.pieces)
	}
	if sb.htmlStyle(sb.style).weight != 400 {
		t.Error("a break styled the text")
	}

	// A tag kept open styles the text until it closes.
	sb = newBuilder()
	for _, tag := range []string{"<b>", "<s>", "<EM>"} {
		if !sb.inlineHTML(tag) {
			t.Fatalf("%s was left as text", tag)
		}
	}
	s := sb.htmlStyle(sb.style)
	if s.weight != th.StrongWeight || !s.italic || !s.strike {
		t.Errorf("the open tags styled %v", s)
	}
	// Closing the innermost leaves the others open.
	if !sb.inlineHTML("</em>") {
		t.Fatal("a closing tag was left as text")
	}
	s = sb.htmlStyle(sb.style)
	if s.weight != th.StrongWeight || s.italic || !s.strike {
		t.Errorf("closing the innermost styled %v", s)
	}
	// A tag closes under the name it opened, not an alias.
	if !sb.inlineHTML("</b>") || !sb.inlineHTML("</s>") {
		t.Fatal("a closing tag was left as text")
	}
	s = sb.htmlStyle(sb.style)
	if s.weight == th.StrongWeight || s.strike {
		t.Errorf("all closed, the text still %v", s)
	}

	// Self-closing tags open nothing.
	sb = newBuilder()
	if !sb.inlineHTML("<b/>") || len(sb.html) != 0 {
		t.Fatalf("a self-closing tag opened %v", sb.html)
	}

	// Whitespace and attributes do not hide the tag.
	sb = newBuilder()
	if sb.inlineHTML("<span class=x>") {
		t.Error("a span styled the text")
	}
	sb = newBuilder()
	if !sb.inlineHTML("<B >") || len(sb.html) != 1 {
		t.Fatalf("an upper-case tag with a space gave %v", sb.html)
	}

	// A closing tag without its open applies, and opens nothing.
	sb = newBuilder()
	if !sb.inlineHTML("</b>") || len(sb.html) != 0 {
		t.Error("a closing tag without an open was not applied")
	}
	sb = newBuilder()
	if sb.inlineHTML("<blink>") {
		t.Error("an unknown tag styled the text")
	}
}

// text returns the text a paragraph's pieces keep.
func (p *para) text() string {
	s := ""
	for i := range p.pieces {
		for _, sp := range p.pieces[i].spans {
			s += sp.Text
		}
	}
	return s
}
