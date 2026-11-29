package glsl

import (
	"go/constant"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/shaderir"
)

// The std140 layout of a uniform block: scalars pack, a vector of 3
// takes the room of 4, and an array's elements are a register apart.
func TestUniformLanes(t *testing.T) {
	for _, c := range []struct {
		name     string
		uniforms []shaderir.Type
		lanes    []int
		size     int
	}{
		{"scalar", []shaderir.Type{{Main: shaderir.Float}}, []int{0}, 16},
		{"vec3", []shaderir.Type{{Main: shaderir.Vec3}}, []int{0, 4, 8}, 16},
		{"vec4", []shaderir.Type{{Main: shaderir.Vec4}}, []int{0, 4, 8, 12}, 16},
		{"mat2", []shaderir.Type{{Main: shaderir.Mat2}}, []int{0, 4, 16, 20}, 32},
		{"mat4", []shaderir.Type{{Main: shaderir.Mat4}}, []int{0, 4, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 48, 52, 56, 60}, 64},
		{"array", []shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 2}}, []int{0, 16}, 32},
		{
			// The scalar after the vector of 3 starts past its room, and
			// the block rounds to 16.
			"mixed",
			[]shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Vec3}, {Main: shaderir.Bool}},
			[]int{0, 16, 20, 24, 28},
			32,
		},
		{"none", nil, nil, 0},
	} {
		lanes, size := UniformLanes(&shaderir.Program{Uniforms: c.uniforms})
		if !slices.Equal(lanes, c.lanes) || size != c.size {
			t.Errorf("%s: lanes %v, size %d; want %v, %d", c.name, lanes, size, c.lanes, c.size)
		}
	}
}

// std140 sizes and aligns a type as a std140 block would.
func TestStd140(t *testing.T) {
	for _, c := range []struct {
		ty          shaderir.Type
		size, align int
	}{
		{shaderir.Type{Main: shaderir.Bool}, 4, 4},
		{shaderir.Type{Main: shaderir.Int}, 4, 4},
		{shaderir.Type{Main: shaderir.Uint}, 4, 4},
		{shaderir.Type{Main: shaderir.Vec2}, 8, 8},
		{shaderir.Type{Main: shaderir.IVec3}, 12, 16},
		{shaderir.Type{Main: shaderir.UVec4}, 16, 16},
		{shaderir.Type{Main: shaderir.Mat3}, 48, 16},
		{shaderir.Type{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Vec2}}, Length: 2}, 32, 16},
	} {
		sz, a := std140(&c.ty)
		if sz != c.size || a != c.align {
			t.Errorf("std140(%s) = %d, %d; want %d, %d", &c.ty, sz, a, c.size, c.align)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a struct did not panic")
		}
	}()
	std140(&shaderir.Type{Main: shaderir.Struct})
}

// roundUp rounds to a multiple of the alignment.
func TestRoundUp(t *testing.T) {
	for _, c := range []struct{ x, a, want int }{
		{0, 4, 0}, {3, 4, 4}, {4, 4, 4}, {5, 4, 8}, {12, 16, 16}, {17, 16, 32},
	} {
		if got := roundUp(c.x, c.a); got != c.want {
			t.Errorf("roundUp(%d, %d) = %d, want %d", c.x, c.a, got, c.want)
		}
	}
}

// A struct's type names itself as numbered, in the order the code first
// spells it.
func TestStructName(t *testing.T) {
	c := &compileContext{structNames: map[string]string{}}
	s := &shaderir.Type{Main: shaderir.Struct, Sub: []shaderir.Type{{Main: shaderir.Float}}}
	if got := c.structName(nil, s); got != "S0" {
		t.Errorf("first name %q, want S0", got)
	}
	if got := c.structName(nil, s); got != "S0" {
		t.Errorf("the same struct named %q", got)
	}
	other := &shaderir.Type{Main: shaderir.Struct, Sub: []shaderir.Type{{Main: shaderir.Vec2}}}
	if got := c.structName(nil, other); got != "S1" {
		t.Errorf("the next struct named %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("a non-struct did not panic")
		}
	}()
	c.structName(nil, &shaderir.Type{Main: shaderir.Float})
}

func TestConstantToNumberLiteral(t *testing.T) {
	for _, c := range []struct {
		v    constant.Value
		want string
	}{
		{constant.MakeBool(true), "true"},
		{constant.MakeBool(false), "false"},
		{constant.MakeInt64(3), "3"},
		{constant.MakeFloat64(0.5), "5.0000000000e-01"},
		{constant.MakeFloat64(2.0), "2.0"},
		{constant.MakeString("x"), "?(unexpected literal: \"x\")"},
	} {
		if got := constantToNumberLiteral(c.v); got != c.want {
			t.Errorf("constantToNumberLiteral(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// The window's y counts up when the projection matrix's Y scale is
// negative.
func TestWindowYFlipped(t *testing.T) {
	c := &compileContext{projectionMatrixUniformIndex: 3}
	if got := c.windowYFlipped(); got != "(U3[1][1] < 0.0)" {
		t.Errorf("windowYFlipped = %q", got)
	}
}
