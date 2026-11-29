package i18n

import (
	"testing"
)

// The letters of a pattern's fields, outside its quoted text.
func TestReplaceLetters(t *testing.T) {
	for _, c := range []struct {
		p    string
		r    map[byte]byte
		want string
	}{
		{"h:mm", map[byte]byte{'h': 'H'}, "H:mm"},
		{"h:mm 'at' y", map[byte]byte{'h': 'H', 'y': 'Y'}, "H:mm 'at' Y"},
		// An apostrophe in free text reopens the quote: the y stays.
		{"h:mm 'o'clock' y", map[byte]byte{'h': 'H', 'y': 'Y'}, "H:mm 'o'clock' y"},
		{"y", map[byte]byte{}, "y"},
		{"y'' h", map[byte]byte{'h': 'H'}, "y'' H"},
	} {
		if got := replaceLetters(c.p, c.r); got != c.want {
			t.Errorf("replaceLetters(%q) = %q, want %q", c.p, got, c.want)
		}
	}
}

// A message's syntax error names its offset in the message.
func TestSyntaxError(t *testing.T) {
	e := &SyntaxError{Message: "hi {", Offset: 4, Err: "unclosed brace"}
	if got, want := e.Error(), `i18n: unclosed brace at offset 4 of "hi {"`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
