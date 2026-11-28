package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/text"
)

// TextSystem returns the window's text system: a Tester's own, kept apart
// from the other windows' systems.
func TestTextSystemAPI(t *testing.T) {
	var first, again *text.System
	tt := NewTester(func(c *Context) {
		if first == nil {
			first = c.TextSystem()
		}
		again = c.TextSystem()
		Text(c, "Hi")
	}, 200, 100)
	defer tt.rt.close()

	if first == nil {
		t.Fatal("TextSystem returned nil")
	}
	if first != again {
		t.Error("TextSystem is not the same from call to call")
	}
	if first != tt.rt.text {
		t.Error("TextSystem is not the window's text system")
	}

	// Another window's Tester has a system of its own.
	var other *text.System
	tt2 := NewTester(func(c *Context) {
		other = c.TextSystem()
		Text(c, "Ho")
	}, 200, 100)
	defer tt2.rt.close()
	if other == nil {
		t.Fatal("the other window's TextSystem returned nil")
	}
	if other == first {
		t.Error("two windows share a text system")
	}
}
