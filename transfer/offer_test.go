package transfer

import (
	"slices"
	"testing"
)

// A plain-text offer reads as the text it was given.
func TestTextData(t *testing.T) {
	d := TextData("hello\nworld")
	if got := d.Formats(); !slices.Equal(got, []Format{Text}) {
		t.Errorf("formats %v, want [text/plain]", got)
	}
	b, err := d.Read(Text)
	if err != nil || string(b) != "hello\nworld" {
		t.Errorf("read %q, %v", b, err)
	}
}

// The offered formats in the caller's order, or none.
func TestOfferPreferred(t *testing.T) {
	o := Offer{Formats: []Format{URIList, Text}}
	for _, c := range []struct {
		preferred []Format
		want      Format
		ok        bool
	}{
		{[]Format{Text}, Text, true},
		{[]Format{Text, URIList}, Text, true},
		{[]Format{URIList, Text}, URIList, true},
		{[]Format{FileList}, "", false},
		{nil, "", false},
	} {
		f, ok := o.Preferred(c.preferred...)
		if f != c.want || ok != c.ok {
			t.Errorf("Preferred(%v) = %q, %v; want %q, %v", c.preferred, f, ok, c.want, c.ok)
		}
	}
}
