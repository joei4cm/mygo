package hlsl

import (
	"go/constant"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/shaderir"
)

// The cbuffer of Fragment: each variable's offset in DWORDs, and each
// lane's byte offset, with matrices transposed (a row of HLSL is a
// column of GLSL).
func TestUniformLanes(t *testing.T) {
	for _, c := range []struct {
		name     string
		uniforms []shaderir.Type
		lanes    []int
		size     int
	}{
		{"float", []shaderir.Type{{Main: shaderir.Float}}, []int{0}, 16},
		{"bool", []shaderir.Type{{Main: shaderir.Bool}}, []int{0}, 16},
		{"vec3", []shaderir.Type{{Main: shaderir.Vec3}}, []int{0, 4, 8}, 16},
		// A matrix's rows start a register each: its columns' lanes run
		// 4 bytes apart as the backend keeps it transposed.
		{"mat2", []shaderir.Type{{Main: shaderir.Mat2}}, []int{0, 16, 4, 20}, 32},
		{"array-float", []shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 2}}, []int{0, 16}, 32},
		{
			"array-mat2",
			[]shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat2}}, Length: 2}},
			[]int{0, 16, 4, 20, 32, 48, 36, 52},
			64,
		},
		{
			"array-mat3",
			[]shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat3}}, Length: 2}},
			[]int{0, 16, 32, 4, 20, 36, 8, 24, 40, 48, 64, 80, 52, 68, 84, 56, 72, 88},
			96,
		},
		{
			"array-mat4",
			[]shaderir.Type{{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat4}}, Length: 2}},
			[]int{0, 16, 32, 48, 4, 20, 36, 52, 8, 24, 40, 56, 12, 28, 44, 60, 64, 80, 96, 112, 68, 84, 100, 116, 72, 88, 104, 120, 76, 92, 108, 124},
			128,
		},
		{"two-floats", []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Float}}, []int{0, 4}, 16},
		{"float-vec3", []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Vec3}}, []int{0, 4, 8, 12}, 16},
	} {
		lanes, size := UniformLanes(&shaderir.Program{Uniforms: c.uniforms})
		if !slices.Equal(lanes, c.lanes) || size != c.size {
			t.Errorf("%s: lanes %v, size %d; want %v, %d", c.name, lanes, size, c.lanes, c.size)
		}
	}
}

// Every other kind of uniform takes its offset by the packing rules,
// vectors only at the registers they fit.
func TestUniformOffsets(t *testing.T) {
	p := &shaderir.Program{Uniforms: []shaderir.Type{
		{Main: shaderir.Int}, {Main: shaderir.Uint}, {Main: shaderir.Vec2},
		{Main: shaderir.Vec4}, {Main: shaderir.IVec2}, {Main: shaderir.UVec4},
		{Main: shaderir.Mat3}, {Main: shaderir.Mat4},
		// The vectors land at odd heads, so they move to a register's
		// start; a one-element array pads like a longer one.
		{Main: shaderir.Int}, {Main: shaderir.Int}, {Main: shaderir.Int},
		{Main: shaderir.Vec2}, {Main: shaderir.Vec3}, {Main: shaderir.Vec4},
		{Main: shaderir.Int},
		{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 1},
	}}
	want := []int{0, 1, 2, 4, 8, 12, 16, 28, 44, 45, 46, 48, 52, 56, 60, 64}
	if got := UniformVariableOffsetsInDwords(p); !slices.Equal(got, want) {
		t.Errorf("offsets %v, want %v", got, want)
	}
	for _, c := range []struct {
		name string
		ty   shaderir.Type
	}{
		{"struct", shaderir.Type{Main: shaderir.Struct}},
		{"texture", shaderir.Type{Main: shaderir.Texture}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("a %s uniform did not panic", c.name)
				}
			}()
			UniformVariableOffsetsInDwords(&shaderir.Program{Uniforms: []shaderir.Type{c.ty}})
		}()
	}
}

// A struct's type names itself as numbered, in the order the code first
// spells it.
func TestStructName(t *testing.T) {
	c := &compileContext{}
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
