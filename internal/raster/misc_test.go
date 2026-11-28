package raster

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// TestQuadBounds checks the pixels a quad may draw: the bounds of its
// corners under the transform, with a few to spare for antialiasing.
func TestQuadBounds(t *testing.T) {
	r := quadBounds(scene.Affine{}, scene.Rect{X: 10, Y: 10, W: 20, H: 20})
	if r != image.Rect(6, 6, 34, 34) {
		t.Errorf("a quad's bounds are %v", r)
	}
	r = quadBounds(scene.Scaling(2, 2), scene.Rect{X: 10, Y: 10, W: 20, H: 20})
	if r != image.Rect(16, 16, 64, 64) {
		t.Errorf("a doubled quad's bounds are %v", r)
	}
	r = quadBounds(scene.Translation(5.4, -2.1), scene.Rect{X: 10, Y: 10, W: 20, H: 20})
	if r != image.Rect(11, 3, 40, 32) {
		t.Errorf("a moved quad's bounds are %v", r)
	}
	// A rotated quad's bounds hold its corners.
	r = quadBounds(scene.Rotation(90), scene.Rect{X: 10, Y: 10, W: 20, H: 20})
	if r != image.Rect(-34, 6, -6, 34) {
		t.Errorf("a turned quad's bounds are %v", r)
	}
}

// TestUnpremul checks the straight color of a premultiplied one: the
// channels divided by the alpha, and black where there is none.
func TestUnpremul(t *testing.T) {
	if got := unpremul([4]float32{0.5, 0.25, 0.75, 0.5}); got != [3]float32{1, 0.5, 1.5} {
		t.Errorf("unpremul %v", got)
	}
	if got := unpremul([4]float32{0.5, 0.5, 0.5, 0}); got != [3]float32{} {
		t.Errorf("a color of no alpha unpremultiplies to %v", got)
	}
	if got := unpremul([4]float32{0.2, 0.4, 0.6, 1}); got != [3]float32{0.2, 0.4, 0.6} {
		t.Errorf("an opaque color unpremultiplies to %v", got)
	}
}

// TestToLinear checks sRGB channels made linear: the low end straight
// through 12.92, the rest through the curve of sRGB.
func TestToLinear(t *testing.T) {
	for _, c := range []struct {
		v, want float32
	}{
		{0, 0},
		{0.04045, 0.04045 / 12.92},
		{0.5, 0.21404114},
		{1, 1},
	} {
		if got := toLinear(c.v); math.Abs(float64(got-c.want)) > 1e-6 {
			t.Errorf("toLinear(%v) = %v, want %v", c.v, got, c.want)
		}
	}
	// Below the knee the function runs straight through 12.92.
	if got := toLinear(0.02); math.Abs(float64(got-0.02/12.92)) > 1e-9 {
		t.Errorf("toLinear(0.02) = %v", got)
	}
	// toSRGB is its inverse above the knee.
	for _, v := range []float32{0.05, 0.2, 0.5, 0.8, 1.0} {
		if got := toSRGB(toLinear(v)); math.Abs(float64(got-v)) > 1e-6 {
			t.Errorf("toSRGB(toLinear(%v)) = %v", v, got)
		}
	}
	// And back over the table it serves.
	for _, v := range []float32{0.0, 0.3, 0.7, 1.0} {
		if got := toLinear(toSRGB(v)); math.Abs(float64(got-v)) > 1e-5 {
			t.Errorf("toLinear(toSRGB(%v)) = %v", v, got)
		}
	}
	// srgb's table is toSRGB sampled at the steps, ends included.
	_ = srgb(0.5)
	// The table it builds maps the sRGBSteps of linear light, ending at
	// white, which light above it clamps to.
	if srgbTable == nil || srgbTable[0] != 0 || math.Abs(float64(srgbTable[srgbSteps]-1)) > 1e-5 {
		t.Errorf("the table holds %v, %v, want 0 and 1", srgbTable[0], srgbTable[srgbSteps])
	}
	if !slices.IsSorted(srgbTable[:]) {
		t.Error("the table's entries do not ascend")
	}
}
