//go:build !darwin

package sfsymbols

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestNoSymbols checks a system without SF Symbols: none to draw, none by
// name, and no symbol an Image asks for.
func TestNoSymbols(t *testing.T) {
	if Available() {
		t.Error("a system without SF Symbols has them")
	}
	if names := Names(); len(names) != 0 {
		t.Errorf("a system without SF Symbols names %v", names)
	}
	if src, ok := Image("gearshape", 16, ui.RGB(0, 0, 0), Options{}); ok || src != nil {
		t.Errorf("a system without SF Symbols drew %v", src)
	}
}
