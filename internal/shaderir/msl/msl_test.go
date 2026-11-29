package msl_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/internal/shaderir"
	"github.com/egoist/mygo/internal/shaderir/msl"
)

func compileFragment(t *testing.T, src string) *shaderir.Program {
	t.Helper()
	p, err := shader.CompileFragment([]byte(src))
	if err != nil {
		t.Fatalf("CompileFragment: %v", err)
	}
	return p
}

func compileVF(t *testing.T, src string, textureCount int) *shaderir.Program {
	t.Helper()
	p, err := shader.Compile([]byte(src), "Vertex", "Fragment", textureCount)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return p
}

func containsAll(t *testing.T, name, got string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if !strings.Contains(got, s) {
			t.Errorf("%s missing %q\n--- got ---\n%s", name, s, got)
		}
	}
}

func containsNone(t *testing.T, name, got string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if strings.Contains(got, s) {
			t.Errorf("%s unexpectedly contains %q\n--- got ---\n%s", name, s, got)
		}
	}
}

func TestPrelude(t *testing.T) {
	p := msl.Prelude()
	containsAll(t, "prelude", p,
		"#include <metal_stdlib>",
		"using namespace metal;",
		"constexpr sampler __texelSampler(coord::pixel, filter::nearest, address::clamp_to_zero);",
		"T mod(T x, U y)",
		"int sign(int x)",
		"int4 sign(int4 x)")
}

func TestFragmentLibraryAndInstance(t *testing.T) {
	if got := msl.Fragment(&shaderir.Program{}, "shaderFragment", ""); got != "" {
		t.Errorf("Fragment on empty program = %q, want empty", got)
	}

	p := compileFragment(t, `package main

var Gain float
var Tint vec4

func sample0(p vec2) vec4 {
	return __texelAt(__t0, p) * Gain
}

func Fragment(dst vec4, pos vec2) vec4 {
	if frontfacing() {
		return sample0(pos) + Tint
	}
	return vec4(0.0)
}
`)

	// Default fragment library: uniforms struct, texture params, no front_facing param,
	// frontfacing() folded to (true), no shaderInstance.
	got := msl.Fragment(p, "shaderFragment", "")
	containsAll(t, "fragment default", got,
		"struct Uniforms {",
		"\tfloat U8;",
		"\tfloat4 U9;",
		"T0.sample(__texelSampler, floor(l0))",
		"uniforms.U8",
		"if ((true)) {",
		"float4 shaderFragment(constant Uniforms& uniforms, texture2d<float> T0, texture2d<float> T1, texture2d<float> T2, texture2d<float> T3, float4 position, float2 v0) {",
		"return F22(uniforms, T0, T1, T2, T3, position, v0);")
	containsNone(t, "fragment default", got,
		msl.InstanceVariable,
		"front_facing")

	// With instance set, Uniforms keeps its slot for U8, every function receives
	// thread const float& shaderInstance after the textures, and helper calls forward it.
	inst := msl.Fragment(p, "shaderFragment", "Gain")
	containsAll(t, "fragment instance", inst,
		"\tfloat U8;",
		"thread const float& shaderInstance",
		"(shaderInstance)",
		"F0(uniforms, T0, T1, T2, T3, shaderInstance, l1)",
		"float4 shaderFragment(constant Uniforms& uniforms, texture2d<float> T0, texture2d<float> T1, texture2d<float> T2, texture2d<float> T3, thread const float& shaderInstance, float4 position, float2 v0) {",
		"return F22(uniforms, T0, T1, T2, T3, shaderInstance, position, v0);")
	containsNone(t, "fragment instance", inst, "uniforms.U8")

	// When a program has no uniforms or textures, Fragment omits those parameters.
	bare := compileVF(t, `package main

func Vertex(pos vec2, tex vec2) (vec4, vec2) {
	return vec4(pos, 0.0, 1.0), tex
}

func Fragment(pos vec4, tex vec2) vec4 {
	return pos
}
`, 0)
	bareOut := msl.Fragment(bare, "bareFrag", "")
	containsAll(t, "bare fragment", bareOut,
		"float4 bareFrag(float4 position, float2 v0) {",
		"return F0(position, v0);")
	containsNone(t, "bare fragment", bareOut,
		"struct Uniforms",
		"constant Uniforms&")
}

func TestCompileVertexFragmentAndFrontFacing(t *testing.T) {
	src := `package main

var Scale float

func sharedHelper(v vec2) vec2 {
	return v * Scale
}

func fragOnlyHelper(v vec2) vec4 {
	return vec4(v, 0.0, 1.0)
}

func Vertex(pos vec2, tex vec2) (vec4, vec2) {
	pos = sharedHelper(pos)
	return vec4(pos, 0.0, 1.0), tex
}

func Fragment(pos vec4, tex vec2) vec4 {
	t := __texelAt(__t0, tex)
	if frontfacing() {
		return t + fragOnlyHelper(sharedHelper(tex))
	}
	return vec4(0.0)
}
`
	p := compileVF(t, src, 1)
	out := msl.Compile(p)

	containsAll(t, "compile", out,
		"struct Uniforms {\n\tfloat U0;\n};",
		"struct Attributes {\n\tfloat2 M0;\n\tfloat2 M1;\n};",
		"struct Varyings {\n\tfloat4 Position [[position]];\n\tfloat2 M0;\n};",
		// sharedHelper is reachable from Vertex, so it takes NO front_facing parameter.
		"float2 F0(constant Uniforms& uniforms, texture2d<float> T0, float2 l0);",
		// fragOnlyHelper is only reachable from Fragment, so it takes bool front_facing.
		"float4 F1(constant Uniforms& uniforms, texture2d<float> T0, bool front_facing, float2 l0);",
		"if ((front_facing)) {",
		"vertex Varyings Vertex(",
		"const device Attributes* attributes [[buffer(0)]],",
		"constant Uniforms& uniforms [[buffer(1)]],",
		"texture2d<float> T0 [[texture(0)]]) {",
		// Assigned attribute A0 is copied into local a0.
		"float2 a0 = attributes[vid].M0;",
		"a0 = F0(uniforms, T0, a0);",
		"varyings.Position = float4(a0, 0.0, 1.0);",
		"varyings.M0 = attributes[vid].M1;",
		"return varyings;",
		"fragment float4 Fragment(",
		"Varyings varyings [[stage_in]],",
		"constant Uniforms& uniforms [[buffer(0)]],",
		"texture2d<float> T0 [[texture(0)]],",
		"bool front_facing [[front_facing]]) {",
		"T0.sample(__texelSampler, floor(varyings.M0))",
		"F1(uniforms, T0, front_facing, F0(uniforms, T0, varyings.M0))")
}

func TestCompileBuiltinsOperatorsAndControlFlow(t *testing.T) {
	src := `package main

var Arr [2]float

func swap(a, b float) (float, float) {
	return b, a
}

func Vertex(pos vec2, tex vec2) (vec4, vec2) {
	return vec4(pos, 0.0, 1.0), tex
}

func Fragment(pos vec4, tex vec2) vec4 {
	x, y := swap(pos.x, pos.y)
	eq := tex == vec2(1.0, 2.0)
	neq := tex != vec2(3.0, 4.0)
	i := int(x)
	u := uint(y)
	cleared := u &^ 1
	flag := i > 0

	var sum int
	for k := 0; k < 6; k += 2 {
		sum += k
	}
	for k := 6; k > 0; k -= 2 {
		if k == 4 {
			continue
		}
		if k < 2 {
			break
		}
		sum += k
	}
	for k := 3; k > 0; k-- {
		sum += k
	}

	loc := Arr
	loc[0] = 1.5

	if pos.x < 0.0 {
		discard()
	}

	r := inversesqrt(pos.x) + min(1.0, 2.0, 3.0) + max(1.0, 2.0, 3.0)
	if eq && neq && flag {
		return vec4(r, float(cleared), float(sum), loc[0])
	}
	return vec4(0.0)
}
`
	p := compileVF(t, src, 0)
	out := msl.Compile(p)

	containsAll(t, "msl lowering", out,
		"array<float, 2> U0;",
		"thread float& l2, thread float& l3",
		"all((varyings.M0) == (float2(1.0, 2.0)))",
		"!all((varyings.M0) == (float2(3.0, 4.0)))",
		"static_cast<int>(",
		"static_cast<uint>(",
		"static_cast<float>(",
		"& ~(1u)",
		"for (int ",
		"+= 2)",
		"-= 2)",
		"--)",
		"continue;",
		"break;",
		"array<float, 2> l",
		"= {};",
		"discard_fragment();",
		"return float4(0.0);",
		"rsqrt(",
		"min(min(1.0, 2.0), 3.0)",
		"max(max(1.0, 2.0), 3.0)")
}

func TestCompileStruct(t *testing.T) {
	// Structs are not exposed in Kage syntax; verify struct emission via raw IR.
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub:  []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Vec3}},
	}
	p := &shaderir.Program{
		Funcs: []shaderir.Func{{
			Index:    0,
			InParams: []shaderir.Type{st},
			Return:   shaderir.Type{Main: shaderir.Float},
			Block: &shaderir.Block{
				LocalVars:           []shaderir.Type{st},
				LocalVarIndexOffset: 1,
				Stmts: []shaderir.Stmt{{
					Type: shaderir.Return,
					Exprs: []shaderir.Expr{{
						Type: shaderir.FieldSelector,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 0},
							{Type: shaderir.StructMember, Index: 0},
						},
					}},
				}},
			},
		}},
	}
	out := msl.Compile(p)
	containsAll(t, "struct", out,
		"struct S0 {",
		"\tfloat M0;",
		"\tfloat3 M1;",
		"};",
		"float F0(bool front_facing, S0 l0);",
		"S0 l1 = {};",
		"return (l0).M0;")
}

func TestUniformLayoutAndLanes(t *testing.T) {
	p := &shaderir.Program{
		Uniforms: []shaderir.Type{
			{Main: shaderir.Bool},   // offset 0, size 1, align 1 -> next 1
			{Main: shaderir.Float},  // align 4 -> offset 4, size 4 -> next 8
			{Main: shaderir.Mat2},   // align 8 (not 16) -> offset 8, size 16 (2 cols x 8B) -> next 24
			{Main: shaderir.Vec2},   // align 8 -> offset 24, size 8 -> next 32
			{Main: shaderir.IVec3},  // align 16, size 16 (not 12) -> offset 32 -> next 48
			{Main: shaderir.Float},  // align 4 -> offset 48 (proves IVec3 occupies 16B, not 12B) -> next 52
			{Main: shaderir.Mat3},   // align 16 -> offset 64, size 48 (3 cols x 16B) -> next 112
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 3}, // align 4 -> offset 112, size 12 (packed 4B stride) -> next 124
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Vec3}}, Length: 2},  // align 16 -> offset 128, size 32 -> next 160
			{Main: shaderir.Bool},   // align 1 -> offset 160, size 1 -> struct size rounded to max align (16) = 176
		},
	}

	offsets, size := msl.UniformLayout(p)
	wantOffsets := []int{0, 4, 8, 24, 32, 48, 64, 112, 128, 160}
	if !slices.Equal(offsets, wantOffsets) {
		t.Fatalf("UniformLayout offsets = %v, want %v", offsets, wantOffsets)
	}
	if size != 176 {
		t.Fatalf("UniformLayout size = %d, want 176", size)
	}

	lanes, laneSize := msl.UniformLanes(p)
	wantLanes := []int{
		0,             // bool
		4,             // float
		8, 12, 16, 20, // mat2 (cols at +0, +8; 8B align & stride in Metal)
		24, 28,        // vec2
		32, 36, 40,    // ivec3 (3 lanes, 16B slot)
		48,            // float after ivec3
		64, 68, 72, 80, 84, 88, 96, 100, 104, // mat3 (cols at +0, +16, +32)
		112, 116, 120, // float[3] (4B stride in Metal)
		128, 132, 136, 144, 148, 152, // vec3[2] (16B stride)
		160, // trailing bool
	}
	if !slices.Equal(lanes, wantLanes) {
		t.Fatalf("UniformLanes lanes = %v, want %v", lanes, wantLanes)
	}
	if laneSize != 176 {
		t.Errorf("UniformLanes size = %d, want 176", laneSize)
	}
}
