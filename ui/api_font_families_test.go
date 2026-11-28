package ui

import (
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"
)

// FontFamilies lists the families text can use: the registered ones
// first, then the system's, each once, sorted without regard to case.
func TestFontFamiliesAPI(t *testing.T) {
	const family = "MyGo Test Families Mono"
	if err := RegisterFont(gomono.TTF, family); err != nil {
		t.Fatal(err)
	}
	fs := FontFamilies()

	// Each once, named; each section, the registered and the system's,
	// sorted without regard to case.
	seen := map[string]bool{}
	prevReg, prev := false, ""
	for i, f := range fs {
		if f.Name == "" {
			t.Fatalf("family %d has no name", i)
		}
		key := strings.ToLower(f.Name)
		if seen[key] {
			t.Fatalf("family %q is listed twice", f.Name)
		}
		seen[key] = true
		if i > 0 && f.Registered == prevReg && key < strings.ToLower(prev) {
			t.Fatalf("family %q is out of order after %q", f.Name, prev)
		}
		prevReg, prev = f.Registered, f.Name
	}

	// The registered family is listed, under the name the app gave,
	// monospaced, ahead of the system's.
	at := -1
	for i, f := range fs {
		if f.Name == family {
			at = i
			if !f.Registered {
				t.Error("the registered family is not marked as one")
			}
			if !f.Monospaced {
				t.Error("Go Mono is not marked monospaced")
			}
			break
		}
	}
	if at < 0 {
		t.Fatalf("the registered family %q is not listed", family)
	}
	system := false
	for _, f := range fs {
		if !f.Registered {
			system = true
		} else if system {
			t.Fatalf("the registered family %q comes after the system's", f.Name)
		}
	}
	if !system {
		t.Error("no system family is listed")
	}
}
