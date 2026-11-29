package richtext

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Format changes the attributes of the selection as one step of undo, or
// the typing attributes at a caret.
func TestDocumentFormat(t *testing.T) {
	d := NewDocument(NewText("ab\ncd"))
	d.SetSelection(1, 3)
	var changed bool
	d.Format(func(a *Attributes) { a.Italic = true; changed = true })
	if !changed || d.Text().AttributesAt(1).Italic != true || !d.Text().AttributesAt(2).Italic {
		t.Error("the selection was not formatted")
	}
	if d.Text().AttributesAt(0).Italic || d.Text().AttributesAt(3).Italic {
		t.Error("formatting leaked past the selection")
	}
	if a, c := d.Selection(); a != 1 || c != 3 {
		t.Errorf("the selection moved to %d, %d", a, c)
	}
	d.Undo()
	if d.Text().AttributesAt(1).Italic {
		t.Error("the format did not undo")
	}

	// At a caret, the typing attributes take it.
	d.SetSelection(2, 2)
	d.Format(func(a *Attributes) { a.Weight = 700 })
	if !d.TypingAttributes().Bold() {
		t.Error("the typing attributes did not take the format")
	}
}

// The toggles turn a format on for the selection unless all of it has it.
func TestToggleStrikethroughAndCode(t *testing.T) {
	d := NewDocument(NewText("abc"))
	d.SetSelection(0, 3)
	d.ToggleStrikethrough()
	if d.Formatting().Strikethrough != FormatOn {
		t.Fatal("not struck through")
	}
	d.ToggleStrikethrough()
	if d.Formatting().Strikethrough != FormatOff {
		t.Fatal("still struck through")
	}
	d.ToggleCode()
	if d.Formatting().Code != FormatOn {
		t.Fatal("not code")
	}
	d.ToggleCode()
	if d.Formatting().Code != FormatOff {
		t.Fatal("still code")
	}
}

// ToggleCodeBlock turns the whole selection's paragraphs into a code
// block, clearing the other styles, and back.
func TestToggleCodeBlock(t *testing.T) {
	d := NewDocument(TextOf(Paragraph{Runs: []Run{{Text: "code"}}}, Paragraph{Runs: []Run{{Text: "list"}}, Style: ParagraphStyle{List: Numbers}}))
	d.SetSelection(0, 8)
	d.ToggleCodeBlock()
	if st := d.Text().ParagraphStyleAt(0); !st.CodeBlock {
		t.Fatalf("the first paragraph is %+v", st)
	}
	if st := d.Text().ParagraphStyleAt(5); !st.CodeBlock || st.List != NoList || st.Heading != 0 {
		t.Fatalf("the list paragraph is %+v", st)
	}
	d.ToggleCodeBlock()
	if st := d.Text().ParagraphStyleAt(0); st.CodeBlock {
		t.Fatalf("the first paragraph is %+v", st)
	}
}

// InsertAttachment replaces the selection with an object replacement
// character carrying the attachment.
func TestInsertAttachment(t *testing.T) {
	d := NewDocument(NewText("abc"))
	d.SetSelection(0, 3)
	d.InsertAttachment(&Attachment{Name: "f.png"})
	tx := d.Text()
	if tx.Len() != 1 || tx.String() != string(ObjectReplacement) {
		t.Fatalf("text %q", tx.String())
	}
	if a := tx.AttributesAt(0).Attachment; a == nil || a.Name != "f.png" {
		t.Fatalf("attachment %+v", a)
	}
	if a, c := d.Selection(); a != 1 || c != 1 {
		t.Errorf("the caret is %d, %d", a, c)
	}
}

// The typing attributes hold until the caret moves.
func TestSetTypingAttributes(t *testing.T) {
	d := NewDocument(NewText("ab"))
	d.SetSelection(1, 1)
	d.SetTypingAttributes(Attributes{Italic: true})
	if !d.TypingAttributes().Italic {
		t.Fatal("the typing attributes did not take")
	}
	d.SetSelection(0, 0)
	if d.TypingAttributes().Italic {
		t.Fatal("the typing attributes held past the caret's move")
	}
}

// CanRedo reports whether there is a step undone to take again.
func TestCanRedo(t *testing.T) {
	d := NewDocument(NewText("ab"))
	if d.CanRedo() {
		t.Fatal("nothing done, but a redo offered")
	}
	d.InsertText("c")
	d.Undo()
	if !d.CanRedo() {
		t.Fatal("nothing undone to take again")
	}
	d.Redo()
	if d.CanRedo() {
		t.Fatal("a redo after it was taken")
	}
}

// BreakUndoCoalescing ends the step typing adds to.
func TestBreakUndoCoalescing(t *testing.T) {
	d := NewDocument(NewText(""))
	d.InsertText("ab")
	d.BreakUndoCoalescing()
	d.InsertText("c")
	if !d.CanUndo() {
		t.Fatal("nothing to undo")
	}
	d.Undo()
	if d.Text().String() != "ab" {
		t.Fatalf("undid too far: %q", d.Text().String())
	}
	d.Undo()
	if d.Text().String() != "" {
		t.Fatalf("undid too far: %q", d.Text().String())
	}
}

func TestLooksLikeURL(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"https://mygo.dev", true},
		{"http://mygo.dev", true},
		{"mailto:a@b.c", true},
		{"www.mygo.dev", true},
		{"mygo.dev", false},
		{"https://mygo.dev/x y", false},
		{"mygo.dev/x\ty", false},
		{"", false},
	} {
		if got := looksLikeURL(c.s); got != c.want {
			t.Errorf("looksLikeURL(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// A pasted picture decodes only under maxImagePixels.
func TestSmallImage(t *testing.T) {
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	if !smallImage(small.Bytes()) {
		t.Error("a small picture refused")
	}
	// A header that claims a giant size decodes nothing: the dimensions
	// of its IHDR alone go over the limit.
	ihdr := func(w, h uint32) []byte {
		var b bytes.Buffer
		b.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
		hdr := make([]byte, 25)
		binary.BigEndian.PutUint32(hdr[0:4], 13)
		copy(hdr[4:8], "IHDR")
		binary.BigEndian.PutUint32(hdr[8:12], w)
		binary.BigEndian.PutUint32(hdr[12:16], h)
		hdr[16] = 8
		binary.BigEndian.PutUint32(hdr[21:], crc32.ChecksumIEEE(hdr[4:21]))
		b.Write(hdr)
		if _, err := png.DecodeConfig(bytes.NewReader(b.Bytes())); err != nil {
			t.Fatalf("invalid test PNG header: %v", err)
		}
		return b.Bytes()
	}
	if smallImage(ihdr(1<<16, 1<<16)) {
		t.Error("a picture claiming a giant size accepted")
	}
	if smallImage([]byte("not an image")) {
		t.Error("garbage accepted")
	}
}

func TestCSS(t *testing.T) {
	for _, c := range []struct {
		col  ui.Color
		want string
	}{
		{ui.Color{R: 0x12, G: 0x34, B: 0x56, A: 255}, "#123456"},
		{ui.Color{R: 0x12, G: 0x34, B: 0x56, A: 128}, "rgba(18,52,86,0.502)"},
		{ui.Color{A: 0}, "rgba(0,0,0,0)"},
	} {
		if got := cssColor(c.col); got != c.want {
			t.Errorf("cssColor(%v) = %q, want %q", c.col, got, c.want)
		}
	}
	for _, c := range []struct{ in, want string }{
		{"sans", "sans"},
		{"Helvetica Neue", "'Helvetica Neue'"},
		{"A,B", "'A,B'"},
		{"O'Neill", "O'Neill"},
	} {
		if got := cssFamily(c.in); got != c.want {
			t.Errorf("cssFamily(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Insert returns the text with another inserted at a rune.
func TestTextInsert(t *testing.T) {
	tx := NewText("ac")
	tx = tx.Insert(1, NewText("b"))
	if tx.String() != "abc" {
		t.Errorf("inserted %q", tx.String())
	}
	tx = tx.Insert(0, NewText("z"))
	if tx.String() != "zabc" {
		t.Errorf("inserted %q", tx.String())
	}
}

// seqSet returns the sequence with one item replaced, and no other.
func TestSeqSet(t *testing.T) {
	s := seqBuild([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	s2 := seqSet(s, 5, 55)
	for i := range 10 {
		want := i
		if i == 5 {
			want = 55
		}
		if got := *seqAt(s2, i); got != want {
			t.Fatalf("item %d = %d, want %d", i, got, want)
		}
	}
	// The sequence it came from holds the old item.
	if got := *seqAt(s, 5); got != 5 {
		t.Errorf("the original's item 5 is %d", got)
	}
	// A branch's left and right set too: a bigger sequence splits it.
	big := seqBuild(make([]int, 300))
	big = seqSet(big, 10, -1)
	big = seqSet(big, 250, -2)
	if *seqAt(big, 10) != -1 || *seqAt(big, 250) != -2 || *seqAt(big, 0) != 0 {
		t.Error("a branch's items did not set")
	}
}

func TestRomanNumber(t *testing.T) {
	for _, c := range []struct {
		n    int
		want string
	}{
		{1, "i"}, {4, "iv"}, {9, "ix"}, {40, "xl"}, {90, "xc"}, {400, "cd"},
		{900, "cm"}, {1984, "mcmlxxxiv"}, {3999, "mmmcmxcix"},
		{0, "0"}, {4000, "4000"}, {-5, "-5"},
	} {
		if got := romanNumber(c.n); got != c.want {
			t.Errorf("romanNumber(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
