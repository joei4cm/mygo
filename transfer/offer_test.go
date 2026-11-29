package transfer

import (
	"testing"
)

// Preferred picks the first wanted format the drag offers, in the
// caller's order, not the offer's.
func TestOfferPreferred(t *testing.T) {
	o := Offer{Formats: []Format{HTML, PNG, Text}}
	for _, c := range []struct {
		want []Format
		got  Format
		ok   bool
	}{
		{[]Format{Text, HTML}, Text, true},
		{[]Format{PNG}, PNG, true},
		{[]Format{URIList, FileList}, "", false},
		{nil, "", false},
	} {
		f, ok := o.Preferred(c.want...)
		if f != c.got || ok != c.ok {
			t.Errorf("Preferred(%v) = %v, %v, want %v, %v", c.want, f, ok, c.got, c.ok)
		}
	}
	// Nothing offered: nothing preferred.
	o = Offer{}
	if f, ok := o.Preferred(Text); ok || f != "" {
		t.Errorf("an empty offer preferred %v, %v", f, ok)
	}
}

// TextData offers one plain text item.
func TestTextData(t *testing.T) {
	d := TextData("drop me")
	if got := d.Formats(); len(got) != 1 || got[0] != Text {
		t.Fatalf("formats %v", got)
	}
	b, err := d.Read(Text)
	if err != nil || string(b) != "drop me" {
		t.Fatalf("read %q, %v", b, err)
	}
}
