package hlsl_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/internal/shaderir"
	"github.com/egoist/mygo/internal/shaderir/hlsl"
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

func TestFragmentLibraryAndOptions(t *testing.T) {
	if got := hlsl.Fragment(&shaderir.Program{}, "shaderFragment", 0, 0, ""); got != "" {
		t.Errorf("Fragment on empty program = %q, want empty", got)
	}

	p := compileFragment(t, `package main

var Gain float
var Tint vec4

func sample0(p vec2) vec4 {
	return __texelAt(__t0, p)
}

func Fragment(dst vec4, pos vec2) vec4 {
	if frontfacing() {
		return sample0(pos)*Gain + Tint
	}
	return vec4(0.0)
}
`)

	// Custom cbuffer and texture base registers, no instance shadowing.
	got := hlsl.Fragment(p, "shaderFragment", 2, 3, "")
	containsAll(t, "fragment default", got,
		"#define mod(x, y)",
		"#define modInt(x, y)",
		"cbuffer Uniforms : register(b2) {",
		"float U8 : packoffset(",
		"float4 U9 : packoffset(",
		"Texture2D T0 : register(t3);",
		"Texture2D T1 : register(t4);",
		"T0.Load(int3(int2(floor(l0)), 0))",
		"if ((true)) {",
		"float4 shaderFragment(float4 position, float2 v0) {",
		"return F22(position, v0);")
	containsNone(t, "fragment default", got,
		hlsl.InstanceVariable,
		"SV_IsFrontFace")

	// With instance shadowing, U8 is omitted from the cbuffer, U9 keeps its packoffset,
	// and the function body reads static shaderInstance instead.
	u9Line := ""
	for line := range strings.SplitSeq(got, "\n") {
		if strings.Contains(line, "float4 U9 : packoffset(") {
			u9Line = strings.TrimSpace(line)
			break
		}
	}
	if u9Line == "" {
		t.Fatalf("could not find U9 packoffset line in:\n%s", got)
	}

	inst := hlsl.Fragment(p, "shaderFragment", 1, 0, "Gain")
	containsAll(t, "fragment instance", inst,
		"cbuffer Uniforms : register(b1) {",
		u9Line,
		"static float shaderInstance;",
		"shaderInstance")
	containsNone(t, "fragment instance", inst,
		"float U8 : packoffset(",
		"(U8)")
}

func TestCompileVertexAndPixel(t *testing.T) {
	src := `package main

var Mat mat2
var Scale float
var Offset vec2

func helper() {
}

func Vertex(pos vec2, tex vec2, col vec4, extra vec4) (vec4, vec2, vec4, vec4) {
	helper()
	return vec4(pos*Scale+Offset, 0.0, 1.0), tex, col, extra
}

func Fragment(pos vec4, tex vec2, col vec4, extra vec4) vec4 {
	v := Mat * tex
	if frontfacing() {
		return vec4(v, 0.0, 1.0) + col + extra
	}
	return vec4(0.0)
}
`
	p := compileVF(t, src, 2)
	vs, ps, vp, pp := hlsl.Compile(p)

	containsAll(t, "vertex prelude", vp,
		"struct Varyings {",
		"float4 Position : SV_POSITION;",
		"float2 M0 : TEXCOORD;",
		"float4 M1 : COLOR0;",
		"float4 M2 : COLOR1;")
	containsNone(t, "vertex prelude", vp, "SV_IsFrontFace")
	containsAll(t, "pixel prelude", pp,
		"bool FrontFacing : SV_IsFrontFace;")

	containsAll(t, "vertex shader", vs,
		"cbuffer Uniforms : register(b0) {",
		"float2x2 U0 : packoffset(c0);",
		"float U1 : packoffset(c1.z);",
		"float2 U2 : packoffset(c2);",
		"Texture2D T0 : register(t0);",
		"Texture2D T1 : register(t1);",
		"void F0(void);",
		"Varyings VSMain(float2 A0 : POSITION, float2 A1 : TEXCOORD, float4 A2 : COLOR0, float4 A3 : COLOR1) {",
		"Varyings varyings;",
		"F0();",
		"varyings.Position =",
		"varyings.M0 = A1;",
		"varyings.M1 = A2;",
		"varyings.M2 = A3;",
		"return varyings;")

	containsAll(t, "pixel shader", ps,
		"float4 PSMain(Varyings varyings) : SV_TARGET {",
		// HLSL reverses matrix multiplication order because matrices are row-major.
		"mul(varyings.M0, U0)",
		"if (varyings.FrontFacing) {")
}

func TestCompileBuiltinsOperatorsAndControlFlow(t *testing.T) {
	src := `package main

var Arr [2]float

func Vertex(pos vec2, tex vec2) (vec4, vec2) {
	return vec4(pos, 0.0, 1.0), tex
}

func Fragment(pos vec4, tex vec2) vec4 {
	m2 := mat2(2.0)
	m3 := mat3(3.0)
	m4 := mat4(4.0)
	v4 := vec4(1.0)
	eq := tex == vec2(1.0, 2.0)
	neq := tex != vec2(3.0, 4.0)

	si := int(pos.x) % 5
	ui := uint(pos.y) % 3
	cleared := ui &^ 1

	var sum int
	for i := 0; i < 6; i += 2 {
		sum += i
	}
	for i := 6; i > 0; i -= 2 {
		if i == 4 {
			continue
		}
		if i < 2 {
			break
		}
		sum += i
	}
	for i := 3; i > 0; i-- {
		sum += i
	}

	loc := Arr
	loc[0] = 1.5

	if pos.x < 0.0 {
		discard()
	}

	a := inversesqrt(pos.x) + fract(pos.y) + mix(0.0, 1.0, 0.5)
	b := dfdx(pos.x) + dfdy(pos.y) + min(1.0, 2.0, 3.0) + max(1.0, 2.0, 3.0)
	if eq && neq {
		return v4 + vec4(m2[0][0]+m3[0][0]+m4[0][0], a, b, float(si)+float(cleared)+float(sum)+loc[0])
	}
	return vec4(0.0)
}
`
	p := compileVF(t, src, 0)
	_, ps, _, _ := hlsl.Compile(p)

	containsAll(t, "hlsl lowering", ps,
		"float2x2FromScalar(2.0)",
		"float3x3FromScalar(3.0)",
		"float4x4FromScalar(4.0)",
		"(float4)(1.0)",
		"all((varyings.M0) == (float2(1.0, 2.0)))",
		"!all((varyings.M0) == (float2(3.0, 4.0)))",
		"modInt((int((varyings.Position).x)), (5))",
		"(uint((varyings.Position).y)) % (3u)",
		"& ~(1u)",
		"for (int ",
		"+= 2)",
		"-= 2)",
		"--)",
		"continue;",
		"break;",
		"float l",
		"[2];",
		"[0] = U0[0];",
		"[1] = U0[1];",
		"discard;",
		"return float4(0.0, 0.0, 0.0, 0.0);",
		"rsqrt(",
		"frac(",
		"lerp(",
		"ddx(",
		"ddy(",
		"min(min(1.0, 2.0), 3.0)",
		"max(max(1.0, 2.0), 3.0)")
}

func TestCompileStructFunction(t *testing.T) {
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
	vs, ps, _, _ := hlsl.Compile(p)
	for _, out := range []string{vs, ps} {
		containsAll(t, "struct", out,
			"struct S0 {",
			"\tfloat M0;",
			"\tfloat3 M1;",
			"};",
			"float F0(in S0 l0);",
			"return (l0).M0;")
	}
}

func TestUniformOffsetsAndLanes(t *testing.T) {
	p := &shaderir.Program{
		Uniforms: []shaderir.Type{
			{Main: shaderir.Bool},   // dword 0 (size 1)
			{Main: shaderir.Float},  // dword 1 (size 1)
			{Main: shaderir.Vec2},   // dword 2 (fits in c0.zw, size 2) -> head 4
			{Main: shaderir.Int},    // dword 4 (size 1)
			{Main: shaderir.Vec3},   // dword 5 (fits in c1.yzw, size 3) -> head 8
			{Main: shaderir.Uint},   // dword 8 (size 1)
			{Main: shaderir.Uint},   // dword 9 (size 1)
			{Main: shaderir.Vec3},   // head%4==2 -> aligns to dword 12 (size 3) -> head 15
			{Main: shaderir.Vec2},   // head%4==3 -> aligns to dword 16 (size 2) -> head 18
			{Main: shaderir.Vec4},   // head%4==2 -> aligns to dword 20 (size 4) -> head 24
			{Main: shaderir.Mat2},   // dword 24 (size 6) -> head 30
			{Main: shaderir.Mat3},   // aligns to dword 32 (size 11) -> head 43
			{Main: shaderir.Mat4},   // aligns to dword 44 (size 16) -> head 60
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 3}, // dword 60: elems at 60,64,68 (tail 69)
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat2}}, Length: 2},  // aligns to dword 72: elems at 72,80 (tail 86)
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat3}}, Length: 2},  // aligns to dword 88: elems at 88,100 (tail 111)
		},
	}

	gotOffsets := hlsl.UniformVariableOffsetsInDwords(p)
	wantOffsets := []int{0, 1, 2, 4, 5, 8, 9, 12, 16, 20, 24, 32, 44, 60, 72, 88}
	if !slices.Equal(gotOffsets, wantOffsets) {
		t.Fatalf("UniformVariableOffsetsInDwords = %v, want %v", gotOffsets, wantOffsets)
	}

	// Verify UniformLanes on a focused program covering scalars, vectors,
	// transposed matrix lanes, and arrays of scalars/matrices.
	pLanes := &shaderir.Program{
		Uniforms: []shaderir.Type{
			{Main: shaderir.Float}, // dword 0 -> byte 0
			{Main: shaderir.Vec2},  // dword 1 -> bytes 4, 8
			{Main: shaderir.Mat2},  // dword 4 -> col0=(4,8)*4=(16,32), col1=(5,9)*4=(20,36)
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 2}, // dword 12, 16 -> bytes 48, 64
			{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Mat3}}, Length: 2},  // dword 20, 32
		},
	}
	lanes, size := hlsl.UniformLanes(pLanes)
	var wantLanes []int
	wantLanes = append(wantLanes,
		0,          // float at c0.x
		4, 8,       // vec2 at c0.yz
		16, 32,     // mat2 col 0: (row0,col0)=dword 4, (row1,col0)=dword 8
		20, 36,     // mat2 col 1: (row0,col1)=dword 5, (row1,col1)=dword 9
		48, 64,     // float[2] at c3.x, c4.x
	)
	for _, base := range []int{20, 32} {
		for col := range 3 {
			for row := range 3 {
				wantLanes = append(wantLanes, 4*(base+row*4+col))
			}
		}
	}
	// Last lane is 4*(32 + 2*4 + 2) = 168, end byte 172 -> rounded up to 176.
	wantSize := 176

	if !slices.Equal(lanes, wantLanes) {
		t.Fatalf("UniformLanes = %v, want %v", lanes, wantLanes)
	}
	if size != wantSize {
		t.Errorf("UniformLanes size = %d, want %d", size, wantSize)
	}
}
