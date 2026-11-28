package ui

import "testing"

// Vibrancy tells whether the window shows a material where the view
// draws no background; SetVibrancy sets it, and the view is drawn again
// as it changes.
func TestVibrancyAPI(t *testing.T) {
	var got []bool
	tt := NewTester(func(c *Context) {
		got = append(got, c.Vibrancy())
	}, 200, 100)
	defer tt.rt.close()

	if got[len(got)-1] {
		t.Fatalf("vibrancy starts %v, want false", got)
	}
	tt.SetVibrancy(true)
	if !got[len(got)-1] {
		t.Fatalf("SetVibrancy(true) did not reach the view (saw %v)", got)
	}
	tt.SetVibrancy(false)
	if got[len(got)-1] {
		t.Fatalf("SetVibrancy(false) did not reach the view (saw %v)", got)
	}
	// An absent context says no material.
	var absent *Context
	if absent.Vibrancy() {
		t.Error("an absent context shows a material")
	}
}
