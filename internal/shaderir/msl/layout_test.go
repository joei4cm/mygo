package msl

import (
	"go/constant"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/shaderir"
)

// Metal lays the struct Uniforms out: a vector of 3 takes the room of 4,
// a matrix is its columns of vectors, and an array's elements are as far
// apart as their alignment makes them.
func TestUniformLayout(t *testing.T) {
	for _, c := range []struct {
		name     string
		uniforms []shaderir.Type
		offsets  []int
		size     int
	}{
		{"bool", []shaderir.Type{{Main: shaderir.Bool}}, []int{0}, 1},
		{"vec3", []shaderir.Type{{Main: shaderir.Vec3}}, []int{0}, 16},
		{"mat2", []shaderir.Type{{Main: shaderir.Mat2}}, []int{0}, 16},
		{"mat4", []shaderir.Type{{Main: shaderir.Mat4}}, []int{0}, 64},
		{"array", []shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 2}}, []int{0}, 8},
		{"mixed", []shaderir.Type{{Main: shaderir.Vec3}, {Main: shaderir.Bool}}, []int{0, 16}, 32},
	} {
		offsets, size := UniformLayout(&shaderir.Program{Uniforms: c.uniforms})
		if !slices.Equal(offsets, c.offsets) || size != c.size {
			t.Errorf("%s: offsets %v, size %d; want %v, %d", c.name, offsets, size, c.offsets, c.size)
		}
	}
}

func TestUniformLanes(t *testing.T) {
	lanes, size := UniformLanes(&shaderir.Program{Uniforms: []shaderir.Type{
		{Main: shaderir.Float},
		{Main: shaderir.Vec2},
		{Main: shaderir.Mat4},
		{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 2},
		{Main: shaderir.Bool},
	}})
	want := []int{0, 8, 12, 16, 20, 24, 28, 32, 36, 40, 44, 48, 52, 56, 60, 64, 68, 72, 76, 80, 84, 88}
	if !slices.Equal(lanes, want) || size != 96 {
		t.Errorf("lanes %v, size %d; want %v, 96", lanes, size, want)
	}
}

func TestTypeLanes(t *testing.T) {
	for _, c := range []struct {
		name string
		ty   shaderir.Type
		want []int
	}{
		{"float", shaderir.Type{Main: shaderir.Float}, []int{0}},
		{"vec3", shaderir.Type{Main: shaderir.Vec3}, []int{0, 4, 8}},
		{"mat2", shaderir.Type{Main: shaderir.Mat2}, []int{0, 4, 8, 12}},
		{"mat3", shaderir.Type{Main: shaderir.Mat3}, []int{0, 4, 8, 16, 20, 24, 32, 36, 40}},
		{"array-mat2", shaderir.Type{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat2}}, Length: 2}, []int{0, 4, 8, 12, 16, 20, 24, 28}},
		{"bool", shaderir.Type{Main: shaderir.Bool}, []int{0}},
	} {
		if got := typeLanes(&c.ty); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// sizeAlign sizes and aligns a type as Metal lays it out.
func TestSizeAlign(t *testing.T) {
	for _, c := range []struct {
		ty          shaderir.Type
		size, align int
	}{
		{shaderir.Type{Main: shaderir.Bool}, 1, 1},
		{shaderir.Type{Main: shaderir.Int}, 4, 4},
		{shaderir.Type{Main: shaderir.Vec2}, 8, 8},
		{shaderir.Type{Main: shaderir.IVec3}, 16, 16},
		{shaderir.Type{Main: shaderir.UVec4}, 16, 16},
		{shaderir.Type{Main: shaderir.Mat2}, 16, 8},
		{shaderir.Type{Main: shaderir.Mat3}, 48, 16},
		{shaderir.Type{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Vec2}}, Length: 3}, 24, 8},
	} {
		sz, a := sizeAlign(&c.ty)
		if sz != c.size || a != c.align {
			t.Errorf("sizeAlign(%s) = %d, %d; want %d, %d", &c.ty, sz, a, c.size, c.align)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a struct did not panic")
		}
	}()
	sizeAlign(&shaderir.Type{Main: shaderir.Struct})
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
