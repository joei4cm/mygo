package richtext

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDocumentSelection(t *testing.T) {
	d := NewDocument(NewText("hello"))
	d.SetSelection(5, 2)
	if a, c := d.Selection(); a != 5 || c != 2 {
		t.Fatalf("selection = (%d, %d), want (5, 2)", a, c)
	}
	d.Undo()
	if a, c := d.Selection(); a != 5 || c != 2 {
		t.Fatalf("selection after undo = (%d, %d), want (5, 2)", a, c)
	}
}

func TestEditSelection(t *testing.T) {
	d := NewDocument(NewText("hello"))
	d.SetSelection(1, 4)
	var anchor, caret int
	d.Edit(func(e *Edit) {
		anchor, caret = e.Selection()
	})
	if anchor != 1 || caret != 4 {
		t.Fatalf("inside Edit, Selection = (%d, %d), want (1, 4)", anchor, caret)
	}
}

func TestDocumentTypingAttributes(t *testing.T) {
	d := NewDocument(NewText("ab"))
	d.SetSelection(1, 1)
	d.SetTypingAttributes(Attributes{Weight: 700, Italic: true, Attachment: &Attachment{Name: "a"}})
	if got := d.TypingAttributes(); !got.Bold() || !got.Italic || got.Attachment != nil {
		t.Fatalf("typing attributes = %+v", got)
	}
	// Moving the caret clears them.
	d.SetSelection(0, 0)
	if got := d.TypingAttributes(); got.Bold() || got.Italic {
		t.Fatalf("moving the caret did not clear typing attributes: %+v", got)
	}
	// Typing after SetTypingAttributes takes them.
	d.SetSelection(2, 2)
	d.SetTypingAttributes(Attributes{Weight: 700})
	d.InsertText("c")
	if !d.Text().AttributesAt(2).Bold() {
		t.Fatal("typed text did not take the typing attributes")
	}
}

func TestDocumentCanRedo(t *testing.T) {
	d := NewDocument(NewText(""))
	d.InsertText("x")
	if d.CanRedo() {
		t.Fatal("no undo yet, but CanRedo")
	}
	d.Undo()
	if !d.CanRedo() {
		t.Fatal("undo did not make a step to redo")
	}
	d.InsertText("y")
	if d.CanRedo() {
		t.Fatal("editing after undo did not clear redo")
	}
	d.Undo()
	if !d.CanRedo() {
		t.Fatal("undo after editing did not make a step to redo")
	}
	d.Redo()
	if d.CanRedo() {
		t.Fatal("redo left a step to redo")
	}
	if got := d.Text().String(); got != "y" {
		t.Fatalf("text = %q, want %q", got, "y")
	}
}

func TestDocumentBreakUndoCoalescing(t *testing.T) {
	doc := NewDocument(NewText(""))
	tt, _ := richTester(t, doc)
	typeRunes(tt, "ab")
	if got := len(doc.undo); got != 1 {
		t.Fatalf("typing ab made %d undo steps, want 1", got)
	}
	doc.BreakUndoCoalescing()
	typeRunes(tt, "c")
	if got := len(doc.undo); got != 2 {
		t.Fatalf("after BreakUndoCoalescing, typing c made %d undo steps, want 2", got)
	}
	doc.Undo()
	if got := doc.Text().String(); got != "ab" {
		t.Fatalf("undo after break left %q, want %q", got, "ab")
	}
	doc.Undo()
	if got := doc.Text().String(); got != "" {
		t.Fatalf("second undo left %q, want %q", got, "")
	}
}

func TestViewTextForRange(t *testing.T) {
	doc := NewDocument(NewText("hello world"))
	richTester(t, doc)
	v := doc.shownIn.Value()

	s, actual := v.TextForRange(ui.TextInputRange{Start: 0, End: 5})
	if s != "hello" || actual != (ui.TextInputRange{Start: 0, End: 5}) {
		t.Fatalf("TextForRange(0,5) = %q, %v", s, actual)
	}
	// A range whose start is after its end is taken the other way.
	s, actual = v.TextForRange(ui.TextInputRange{Start: 5, End: 0})
	if s != "hello" || actual != (ui.TextInputRange{Start: 0, End: 5}) {
		t.Fatalf("TextForRange(5,0) = %q, %v", s, actual)
	}
}

func TestViewTextForRangeComposition(t *testing.T) {
	doc := NewDocument(NewText("ab"))
	tt, _ := richTester(t, doc)
	doc.SetSelection(1, 1)
	tt.Frame()
	v := doc.shownIn.Value()
	v.SetMarkedText(nil, "ni", ui.TextInputRange{Start: 2, End: 2})

	// The text with the composition is "anib".
	s, actual := v.TextForRange(ui.TextInputRange{Start: 0, End: 4})
	if s != "anib" || actual != (ui.TextInputRange{Start: 0, End: 4}) {
		t.Fatalf("TextForRange(0,4) with composition = %q, %v", s, actual)
	}
	// A range inside the composition gives only its runes.
	s, actual = v.TextForRange(ui.TextInputRange{Start: 1, End: 3})
	if s != "ni" || actual != (ui.TextInputRange{Start: 1, End: 3}) {
		t.Fatalf("TextForRange(1,3) inside composition = %q, %v", s, actual)
	}
	// A range after the composition gives the runes after it.
	s, actual = v.TextForRange(ui.TextInputRange{Start: 3, End: 4})
	if s != "b" || actual != (ui.TextInputRange{Start: 3, End: 4}) {
		t.Fatalf("TextForRange(3,4) after composition = %q, %v", s, actual)
	}
}

func TestViewIndexForPoint(t *testing.T) {
	doc := NewDocument(NewText("hello"))
	richTester(t, doc)
	v := doc.shownIn.Value()

	i, ok := v.IndexForPoint(ui.Point{X: 0, Y: 0})
	if !ok {
		t.Fatal("IndexForPoint at the origin is not ok")
	}
	// The first rune starts at the origin.
	if i != 0 {
		t.Errorf("IndexForPoint(0,0) = %d, want 0", i)
	}
	// A point inside the first line gives the rune under it, not 0.
	i2, ok := v.IndexForPoint(ui.Point{X: 40, Y: 10})
	if !ok {
		t.Fatal("IndexForPoint inside the first line is not ok")
	}
	if i2 < 1 || i2 > 5 {
		t.Errorf("IndexForPoint(40,10) = %d, want 1..5", i2)
	}
	// A point off the text to the left clamps to the start of the line.
	i3, ok := v.IndexForPoint(ui.Point{X: -5, Y: 10})
	if !ok {
		t.Fatal("IndexForPoint left of the text is not ok")
	}
	if i3 != 0 {
		t.Errorf("IndexForPoint(-5,10) = %d, want 0", i3)
	}
}

func TestTextInsert(t *testing.T) {
	at := NewText("helloworld")
	got := at.Insert(5, NewText(" "))
	if s := got.String(); s != "hello world" {
		t.Fatalf("Insert gave %q, want %q", s, "hello world")
	}
	// The original is unchanged.
	if s := at.String(); s != "helloworld" {
		t.Fatalf("original changed to %q", s)
	}
	// Insert at the start and end.
	if s := at.Insert(0, NewText("x")).String(); s != "xhelloworld" {
		t.Fatalf("Insert(0) gave %q", s)
	}
	if s := at.Insert(at.Len(), NewText("!")).String(); s != "helloworld!" {
		t.Fatalf("Insert at end gave %q", s)
	}
}
