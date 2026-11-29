package svg

import (
	"image"
	"math"
	"testing"
)

// ParsePath reads path data into its segments: a move and a line one
// point, a curve three, a close none; quadratics and arcs become cubics.
func TestParsePath(t *testing.T) {
	ops, pts, err := ParsePath("M1 2 L3 4 Q5 6 7 8 T9 10 A1 1 0 0 1 11 12 Z")
	if err != nil {
		t.Fatalf("ParsePath: %v", err)
	}
	// move(1,2) line(3,4) quad→cubic(3 pts) smooth-quad→cubic(2) arc→cubics close.
	if ops[0] != PathMove || ops[1] != PathLine {
		t.Fatalf("ops start %v %v", ops[0], ops[1])
	}
	if ops[len(ops)-1] != PathClose {
		t.Fatalf("last op %v, want close", ops[len(ops)-1])
	}
	// Every cubic takes three points, a move and a line one.
	want := 0
	for _, op := range ops {
		switch op {
		case PathMove, PathLine:
			want++
		case PathCubic:
			want += 3
		}
	}
	if len(pts) != want {
		t.Fatalf("%d points for %v ops, want %d", len(pts), ops, want)
	}
	// The quadratic's control points, as the cubic it is: from
	// (3,4) through (5,6) to (7,8).
	for i, want := range [][2]float64{{13.0 / 3, 16.0 / 3}, {17.0 / 3, 20.0 / 3}} {
		if got := pts[2+i]; math.Abs(got[0]-want[0]) > 1e-9 || math.Abs(got[1]-want[1]) > 1e-9 {
			t.Errorf("quad control %d = %v, want %v", i, got, want)
		}
	}
	// Errors name where the data failed.
	if _, _, err := ParsePath("M0 0 X"); err == nil {
		t.Error("no error for X")
	}
	if _, _, err := ParsePath("M0"); err == nil {
		t.Error("no error for a missing coordinate")
	}
}

// strokeFirst reads paint-order: stroke before fill, fill before
// stroke, and the default.
func TestStrokeFirst(t *testing.T) {
	for _, c := range []struct {
		v    string
		want bool
	}{
		{"stroke", true}, {"stroke fill", true}, {"fill stroke", false}, {"fill", false}, {"", false}, {"markers", false},
	} {
		if got := strokeFirst(c.v); got != c.want {
			t.Errorf("strokeFirst(%q) = %v, want %v", c.v, got, c.want)
		}
	}
}

// DrawRotated turns the document around the center of its box.
func TestDrawRotated(t *testing.T) {
	d, err := Parse([]byte(`<svg viewBox="0 0 10 10"><rect x="5" y="0" width="5" height="10" fill="#f00"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 20, 20))
	d.DrawRotated(img, Options{Current: red}, 10, 10, 90)
	// Turned a quarter around the center, the rect's right half is the
	// bottom half: it covers where the top half did not, and not where
	// it did.
	if c := img.RGBAAt(10, 12); c.A == 0 {
		t.Error("nothing at the turned rect's place")
	}
	if c := img.RGBAAt(15, 5); c.A != 0 {
		t.Error("the rect's old place still shows")
	}
}
