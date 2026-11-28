package shader

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/gpu"
	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/ui"
)

// A color outside sRGB sets its uniform in extended sRGB for a wide
// gamut, beside the nearest sRGB color; one inside sets it once.
func TestWideColors(t *testing.T) {
	s := MustCompile("package main\nvar Tint vec4\nfunc Fragment() vec4 { return Tint }\n")
	tint := s.Uniform("Tint")
	vivid := ui.Oklch(0.7, 0.3, 30) // beyond sRGB's reds
	var narrow, wide ui.ShaderInput
	view := func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			narrow = s.input(p, r, r, Options{Values: s.NewValues().Color(tint, ui.RGB(255, 0, 0))}, ui.Point{})
			wide = s.input(p, r, r, Options{Uniforms: map[string]any{"Tint": vivid}}, ui.Point{})
		})
	}
	ui.NewTester(view, 10, 10).Image()
	if narrow.WideUniforms != nil {
		t.Errorf("an sRGB color has wide words")
	}
	if wide.WideUniforms == nil {
		t.Fatalf("a color outside sRGB has no wide words")
	}
	w := tint.u.word
	srgbRed := math.Float32frombits(wide.Uniforms[w])
	wideRed, wideGreen := math.Float32frombits(wide.WideUniforms[w]), math.Float32frombits(wide.WideUniforms[w+1])
	if srgbRed > 1 || wideRed <= 1 && wideGreen >= 0 {
		t.Errorf("red %v in sRGB, %v %v in extended sRGB: want the latter outside 0 to 1", srgbRed, wideRed, wideGreen)
	}
	for i := range wide.Uniforms {
		if (i < w || i >= w+4) && wide.Uniforms[i] != wide.WideUniforms[i] {
			t.Errorf("word %d differs for a wide gamut", i)
		}
	}
}

// The renderers bind the backdrop where the bridge reads it.
func TestBackdropImage(t *testing.T) {
	if gpu.BackdropImage != shader.BackdropImage {
		t.Fatalf("renderers bind the backdrop as image %d, shaders read image %d", gpu.BackdropImage, shader.BackdropImage)
	}
}

// Vec2, Vec3, Int, Uint and Uints write their uniform words and check
// the uniform's type and size.
func TestValuesTypes(t *testing.T) {
	s := MustCompile(`package main

var Pair vec2
var RGB vec3
var Signed int
var Unsigned uint
var Counts [2]uint

func Fragment() vec4 {
	if Signed == -3 && Unsigned == 7 && Counts[0] == 2 && Counts[1] == 5 {
		return vec4(RGB.x+Pair.x, RGB.y+Pair.y, RGB.z, 1)
	}
	return vec4(0, 0, 0, 1)
}
`)
	pair := s.Uniform("Pair")
	rgb := s.Uniform("RGB")
	signed := s.Uniform("Signed")
	unsigned := s.Uniform("Unsigned")
	counts := s.Uniform("Counts")

	v := s.NewValues().
		Vec2(pair, 0.25, 0.5).
		Vec3(rgb, 0.75, 0.5, 1.0).
		Int(signed, -3).
		Uint(unsigned, 7).
		Uints(counts, 2, 5)

	img := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			s.Draw(p, r, Options{Values: v})
		})
	}, 16, 16).Image()
	o := img.PixOffset(8, 8)
	got := [4]uint8(img.Pix[o : o+4])
	want := [4]uint8{255, 255, 255, 255}
	if got != want {
		t.Fatalf("rendered pixel = %v, want %v", got, want)
	}

	// Changing any of the five values changes the output.
	v.Int(signed, -2)
	img2 := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			s.Draw(p, r, Options{Values: v})
		})
	}, 16, 16).Image()
	o2 := img2.PixOffset(8, 8)
	if got2 := [4]uint8(img2.Pix[o2 : o2+4]); got2 != ([4]uint8{0, 0, 0, 255}) {
		t.Fatalf("after changing Signed, pixel = %v, want black", got2)
	}

	// Verify distinct channels from Vec2 and Vec3.
	v.Int(signed, -3).Vec2(pair, 0, 0).Vec3(rgb, 1, 0, 0)
	img3 := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			s.Draw(p, r, Options{Values: v})
		})
	}, 16, 16).Image()
	o3 := img3.PixOffset(8, 8)
	if got3 := [4]uint8(img3.Pix[o3 : o3+4]); got3 != ([4]uint8{255, 0, 0, 255}) {
		t.Fatalf("Vec3(1,0,0) pixel = %v, want red", got3)
	}

	mustPanic := func(name, want string, fn func()) {
		t.Helper()
		defer func() {
			r := recover()
			if r == nil || !strings.Contains(fmt.Sprint(r), want) {
				t.Errorf("%s: panicked with %v, want %q", name, r, want)
			}
		}()
		fn()
	}
	mustPanic("Vec2 wrong type", "not a vec2", func() { v.Vec2(rgb, 1, 2) })
	mustPanic("Vec3 wrong type", "not a vec3", func() { v.Vec3(pair, 1, 2, 3) })
	mustPanic("Int wrong type", "not an int", func() { v.Int(unsigned, 1) })
	mustPanic("Uint wrong type", "not a uint", func() { v.Uint(signed, 1) })
	mustPanic("Uints wrong type", "not of uints", func() { v.Uints(pair, 1, 2) })
	mustPanic("Uints too many", "3 numbers", func() { v.Uints(counts, 1, 2, 3) })
}
