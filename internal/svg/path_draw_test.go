package svg

import (
	"image"
	"image/color"
	"slices"
	"testing"
)

// TestParsePath checks path data parsed into segments: moves, lines,
// cubic curves and closes, quadratic curves and arcs becoming cubic
// ones, and an error ending the path as SVG draws it so.
func TestParsePath(t *testing.T) {
	ops, pts, err := ParsePath("M1 2 L3 4 C5 6 7 8 9 10 Z")
	if err != nil {
		t.Fatalf("ParsePath: %v", err)
	}
	if !slices.Equal(ops, []PathOp{PathMove, PathLine, PathCubic, PathClose}) {
		t.Fatalf("ops %v", ops)
	}
	want := [][2]float64{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9, 10}}
	if !slices.Equal(pts, want) {
		t.Errorf("pts %v", pts)
	}

	// A quadratic curve is the cubic curve it is: control points a third
	// of the way from each end to the quadratic's own.
	ops, pts, err = ParsePath("M0 0 Q6 0 6 6")
	if err != nil {
		t.Fatalf("ParsePath: %v", err)
	}
	if !slices.Equal(ops, []PathOp{PathMove, PathCubic}) {
		t.Fatalf("ops %v", ops)
	}
	want = [][2]float64{{0, 0}, {4, 0}, {6, 2}, {6, 6}}
	if !slices.Equal(pts, want) {
		t.Errorf("a quadratic curve became %v", pts)
	}

	// Relative moves, lines and curves move each point by the last.
	ops, pts, err = ParsePath("M1 2 m2 0 l2 0 c1 0 1 1 0 1")
	if err != nil {
		t.Fatalf("ParsePath: %v", err)
	}
	want = [][2]float64{{1, 2}, {3, 2}, {5, 2}, {6, 2}, {6, 3}, {5, 3}}
	if !slices.Equal(ops, []PathOp{PathMove, PathMove, PathLine, PathCubic}) || !slices.Equal(pts, want) {
		t.Errorf("relative commands gave %v %v", ops, pts)
	}

	// An error ends the path before it, which still draws.
	ops, pts, err = ParsePath("M1 2 L3")
	if err == nil || len(ops) != 1 || len(pts) != 1 {
		t.Errorf("an unfinished line gave %v %v, err %v", ops, pts, err)
	}
	ops, pts, err = ParsePath("M1 2 X")
	if err == nil || len(ops) != 1 || len(pts) != 1 {
		t.Errorf("an unknown command gave %v %v, err %v", ops, pts, err)
	}
}

// TestStrokeFirst checks paint-order: the stroke before the fill, as
// "stroke fill" paints it, and after it where fill comes first.
func TestStrokeFirst(t *testing.T) {
	for _, c := range []struct {
		v    string
		want bool
	}{
		{"stroke fill", true},
		{"stroke", true},
		{"markers stroke fill", true},
		{"fill stroke", false},
		{"", false},
		{"normal", false},
	} {
		if got := strokeFirst(c.v); got != c.want {
			t.Errorf("strokeFirst(%q) = %v", c.v, got)
		}
	}
}

// TestDrawRotated checks a document drawn turned in its box: a 90° turn
// takes the left half to the top, and none leaves it as Draw draws it.
func TestDrawRotated(t *testing.T) {
	src := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" width="10" height="10">` +
		`<rect x="0" y="0" width="5" height="10" fill="red"/></svg>`
	d, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	d.DrawRotated(img, Options{}, 10, 10, 90)
	red := color.RGBA{255, 0, 0, 255}
	at := func(x, y int) color.RGBA { return img.RGBAAt(x, y) }
	if c := at(2, 2); c != red {
		t.Errorf("a quarter turn left the top-left %v", c)
	}
	if c := at(2, 8); c != (color.RGBA{}) {
		t.Errorf("a quarter turn left the bottom-left %v", c)
	}
	// With no turn the box's own axes are the document's.
	img2 := image.NewRGBA(image.Rect(0, 0, 10, 10))
	d.DrawRotated(img2, Options{}, 10, 10, 0)
	at2 := func(x, y int) color.RGBA { return img2.RGBAAt(x, y) }
	if c := at2(2, 8); c != red {
		t.Errorf("no turn left the bottom-left %v", c)
	}
	if c := at2(8, 8); c != (color.RGBA{}) {
		t.Errorf("no turn left the bottom-right %v", c)
	}
}
