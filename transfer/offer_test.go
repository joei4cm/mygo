package transfer

import (
	"slices"
	"testing"
)

// TextData offers one plain text item.
func TestTextData(t *testing.T) {
	d := TextData("hello")
	if got := d.Formats(); !slices.Equal(got, []Format{Text}) {
		t.Fatalf("formats = %v, want [text/plain]", got)
	}
	b, err := d.Read(Text)
	if err != nil || string(b) != "hello" {
		t.Fatalf("read = %q, %v, want %q", b, err, "hello")
	}
	if n := len(d.Items()); n != 1 {
		t.Fatalf("%d items, want 1", n)
	}
}

// Preferred picks the first of the receiver's preferences the offer has,
// or its first format without preferences, and nothing when it has none.
func TestOfferPreferred(t *testing.T) {
	o := Offer{Formats: []Format{HTML, Text}}
	if f, ok := o.Preferred(PNG, Text, HTML); !ok || f != Text {
		t.Fatalf("Preferred(PNG, Text, HTML) = %q, %v, want text", f, ok)
	}
	if _, ok := o.Preferred(); ok {
		t.Fatal("Preferred() without preferences took one")
	}
	if _, ok := o.Preferred(PNG); ok {
		t.Fatal("Preferred(PNG) took a format the offer does not have")
	}
	empty := Offer{}
	if _, ok := empty.Preferred(Text); ok {
		t.Fatal("an offer without formats took one")
	}
}
