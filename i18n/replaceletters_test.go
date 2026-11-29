package i18n

import "testing"

// replaceLetters writes the pattern's fields in another letter, as a
// quarter's "QQQQ" becomes "MMMM" for a month: the letters inside
// quoted text stay.
func TestReplaceLetters(t *testing.T) {
	for _, c := range []struct {
		p, want string
	}{
		{"Q QQQQ", "M MMMM"},
		{"h:mm a", "h:mm a"},
		{"'Q'Q", "'Q'M"},
		{"''Q", "''M"}, // two quotes toggle twice, the Q is out
		{"a''b'X'c", "a''b'X'c"},
	} {
		r := map[byte]byte{'Q': 'M', 'X': 'Y'}
		if got := replaceLetters(c.p, r); got != c.want {
			t.Errorf("replaceLetters(%q) = %q, want %q", c.p, got, c.want)
		}
	}
	// No letters to replace: the pattern as it is.
	if got := replaceLetters("h:mm", nil); got != "h:mm" {
		t.Errorf("replaceLetters nil = %q", got)
	}
}
