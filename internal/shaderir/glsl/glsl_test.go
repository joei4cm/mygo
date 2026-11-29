package glsl_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/internal/shaderir"
	"github.com/egoist/mygo/internal/shaderir/glsl"
)

func compile(t *testing.T, src string) *shaderir.Program {
	t.Helper()
	p, err := shader.CompileFragment([]byte(src))
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return p
}

func compileVF(t *testing.T, src string, textureCount int) *shaderir.Program {
	t.Helper()
	p, err := shader.Compile([]byte(src), "Vertex", "Fragment", textureCount)
	if err != nil {
		t.Fatalf("compile: %v", err)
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

func TestPreludes(t *testing.T) {
	containsAll(t, "vertex default", glsl.VertexPrelude(glsl.GLSLVersionDefault),
		"#version 150",
		"int modInt(int x, int y)",
		"ivec4 modInt(ivec4 x, ivec4 y)")
	containsAll(t, "vertex es300", glsl.VertexPrelude(glsl.GLSLVersionES300),
		"#version 300 es")
	containsNone(t, "vertex es300", glsl.VertexPrelude(glsl.GLSLVersionES300),
		"modInt")

	containsAll(t, "fragment default", glsl.FragmentPrelude(glsl.GLSLVersionDefault),
		"#version 150",
		"out vec4 fragColor;",
		"int modInt(int x, int y)")
	containsAll(t, "fragment es300", glsl.FragmentPrelude(glsl.GLSLVersionES300),
		"#version 300 es",
		"out vec4 fragColor;")
	containsNone(t, "fragment es300", glsl.FragmentPrelude(glsl.GLSLVersionES300),
		"modInt")
}

func TestFragmentOptions(t *testing.T) {
	p := compile(t, `package main

var Frame float
var Pos vec2

func helper(v vec2) vec2 {
	return v * 2.0
}

func Fragment(dst vec4, position vec2) vec4 {
	f := Frame
	return vec4(f, length(Pos), position.x, position.y) + vec4(helper(position), 0.0, 0.0)
}
`)

	// Default options: every uniform declared separately, no block or instance.
	got := glsl.Fragment(p, "shaderFragment", glsl.Options{})
	containsAll(t, "default", got,
		"uniform float U8;",
		"uniform vec2 U9;",
		"vec2 F0(in vec2 l0);",
		"vec4 F22(in vec4 l0, in vec2 l1);",
		"l2 = U8;",
		"vec4 shaderFragment(vec4 position, vec2 v0) {",
		"return F22(position, v0);")
	containsNone(t, "default", got,
		"layout(std140)",
		"shaderInstance",
		"flipRows")

	// With a uniform block and an instance variable, the instance uniform keeps
	// its slot in the block but the body reads the global variable instead.
	got = glsl.Fragment(p, "shaderFragment", glsl.Options{Block: "Params", Instance: "Frame"})
	containsAll(t, "block+instance", got,
		"layout(std140) uniform Params {",
		"	float U8;",
		"	vec2 U9;",
		"};",
		"float shaderInstance;",
		"l2 = shaderInstance;")

	// FlipRows adds a helper and flips texture reads when a texture row goes up.
	pTex := compile(t, `package main

var Frame float

func helper(position vec2) vec4 {
	return __texelAt(__t0, position)
}

func Fragment(dst vec4, position vec2) vec4 {
	_ = Frame
	return helper(position)
}
`)
	got = glsl.Fragment(pTex, "shaderFragment", glsl.Options{FlipRows: "R"})
	containsAll(t, "flipRows", got,
		"uniform ivec4 R;",
		"ivec2 flipRows(ivec2 p, int h) {",
		"return h > 0 ? ivec2(p.x, h - 1 - p.y) : p;",
		"texelFetch(T0, flipRows(ivec2(floor(l0)), R[0]), 0)")

	// flipY negates dFdy only where the window y counts up.
	pDfdy := compile(t, `package main

var Frame float

func Fragment(dst vec4, position vec2) vec4 {
	_ = Frame
	return vec4(dfdx(position.x), dfdy(position.y), 0.0, 0.0)
}
`)
	got = glsl.Fragment(pDfdy, "shaderFragment", glsl.Options{FlipY: "flipped"})
	containsAll(t, "flipY", got,
		"(dFdy((l1).y) * ((flipped) ? -1.0 : 1.0))",
		"dFdx((l1).x)")

	// An empty library (no fragment function) produces no shader.
	if got := glsl.Fragment(&shaderir.Program{}, "shaderFragment", glsl.Options{}); got != "" {
		t.Errorf("Fragment with no entry = %q, want \"\"", got)
	}
}

func TestFragmentLibraryFeatures(t *testing.T) {
	p := compile(t, `package main

var Frame float

func helper(v vec2) vec2 {
	return v * 2.0
}

func Fragment(dst vec4, position vec2) vec4 {
	if frontfacing() {
		return vec4(0.0)
	}
	_ = Frame
	return vec4(helper(position), position.x, position.y)
}
`)
	got := glsl.Fragment(p, "shaderFragment", glsl.Options{})
	containsAll(t, "library", got,
		"vec2 F0(in vec2 l0);",
		"vec4 shaderFragment(vec4 position, vec2 v0) {",
		"return F22(position, v0);")
	// A fragment library folds frontfacing to true.
	if !strings.Contains(got, "if (true)") {
		t.Errorf("frontfacing not folded to true:\n%s", got)
	}
	containsNone(t, "library", got, "gl_FrontFacing")
}

func TestCompileVertexAndFragment(t *testing.T) {
	src := `package main

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	return position
}
`
	p := compileVF(t, src, 1)
	vs, fs := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "vertex", vs,
		"#version 300 es",
		"in vec2 A0;",
		"in vec2 A1;",
		"out vec2 V0;",
		"void main(void) {",
		"gl_Position = vec4(A0, 0.0, 1.0);",
		"V0 = A1;")
	containsAll(t, "fragment", fs,
		"#version 300 es",
		"out vec4 fragColor;",
		"in vec2 V0;",
		"void main(void) {",
		"fragColor = F0(gl_FragCoord, V0);")
}

func TestCompileAttributesAndForLoop(t *testing.T) {
	src := `package main

var Frame float

func helper() {
}

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	position = position + vec2(1.0)
	helper()
	v := 0.0
	for i := 0; i < 4; i++ {
		v += float(i)
	}
	return vec4(position + v, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	_ = Frame
	var sum int
	for i := 0; i < 10; i += 2 {
		sum += i
	}
	for i := 10; i > 0; i -= 2 {
		if i == 6 {
			continue
		}
		if i < 4 {
			break
		}
		sum += i
	}
	for i := 4; i > 0; i-- {
		sum += i
	}
	if position.x < 0.0 {
		discard()
	}
	return vec4(min(1.0, 2.0, 3.0), max(1.0, 2.0, 3.0), atan2(position.y, position.x), float(sum))
}
`
	p := compileVF(t, src, 0)
	vs, fs := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "vertex", vs,
		"void F0(void);",
		"vec2 a0 = A0;",
		"a0 = (a0) + (vec2(1.0));",
		"F0();",
		"for (int l1 = 0; l1 < 4; l1++) {",
		"void main(void) {")
	containsAll(t, "fragment", fs,
		"for (int l3 = 0; l3 < 10; l3 += 2) {",
		"for (int l4 = 10; l4 > 0; l4 -= 2) {",
		"continue;",
		"break;",
		"for (int l5 = 4; l5 > 0; l5--) {",
		"discard;",
		"return vec4(0.0);",
		"min(min(1.0, 2.0), 3.0)",
		"max(max(1.0, 2.0), 3.0)",
		"atan((l0).y, (l0).x)")
}

func TestCompileOperatorsAndArrays(t *testing.T) {
	src := `package main

var A [2]float

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	x := 1
	x += 2
	x -= 1
	b := x > 1 && x < 10
	u := uint(2)
	b = b || (u%2 == 0)
	a := -x
	n := u ^ 0xffffffff
	arr := A
	arr[0] = 1.0
	return vec4(position.x+float(a)+float(n)+arr[0], float(u&3), float(u|1), position.y)
}
`
	p := compileVF(t, src, 0)
	_, fs := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "ops+arrays", fs,
		"int l2 = 0;",
		"bool l3 = false;",
		"uint l4 = 0u;",
		"float l7[2];",
		"l7[0] = float(0);",
		"l7[1] = float(0);",
		"l7[0] = U0[0];",
		"l7[1] = U0[1];",
		"(l7)[0] = 1.0;",
		"-(l2)",
		"(l4) ^ (4294967295u)",
		"(l4) & (3u)",
		"(l4) | (1u)",
		"&&",
		"||")
}

func TestCompileModulo(t *testing.T) {
	src := `package main

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	return vec4(float(int(position.x) % 4), 0.0, 0.0, 0.0)
}
`
	p := compileVF(t, src, 0)
	// GLSL ES 3.00 has %, the desktop profile does not.
	_, fsES := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "es300 mod", fsES, "(int((l0).x)) % (4)")
	_, fsDef := glsl.Compile(p, glsl.GLSLVersionDefault, -1)
	containsAll(t, "default mod", fsDef,
		"int modInt(int x, int y)",
		"modInt((int((l0).x)), (4))")
}

func TestCompileProjectionAndTextures(t *testing.T) {
	src := `package main

var P mat4

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	_ = P
	return vec4(position.x, position.y, 0.0, 0.0)
}
`
	p := compileVF(t, src, 1)
	vs, fs := glsl.Compile(p, glsl.GLSLVersionES300, 0)
	containsAll(t, "projection", fs,
		"gl_FragCoord",
		"floor(0.5 + 2.0 / abs(U0[1][1]))",
		"(U0[1][1] < 0.0)",
		"uniform sampler2D T0;")
	containsAll(t, "vertex uniforms", vs, "uniform mat4 U0;")
}

func TestCompileStruct(t *testing.T) {
	// Structs cannot be written in Kage source; build the program directly.
	p := &shaderir.Program{
		Uniforms: []shaderir.Type{{
			Main: shaderir.Struct,
			Sub:  []shaderir.Type{{Main: shaderir.Float}, {Main: shaderir.Vec2}},
		}},
	}
	vs, fs := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	for _, got := range []string{vs, fs} {
		containsAll(t, "struct", got,
			"struct S0 {",
			"	float M0;",
			"	vec2 M1;",
			"};",
			"uniform S0 U0;")
	}
}

func TestCompileAssignsAndSwizzles(t *testing.T) {
	src := `package main

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	v := vec2(1.0, 2.0)
	v.x = position.x
	v.y += v.x
	return vec4(v, v.x, v.y)
}
`
	p := compileVF(t, src, 0)
	_, fs := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "assign", fs,
		"vec2 l2 = vec2(0);",
		"l2 = vec2(1.0, 2.0);",
		"(l2).x = (l0).x;",
		"(l2).y = ((l2).y) + ((l2).x);")
}

func TestCompileTouchUniforms(t *testing.T) {
	src := `package main

var A [2]vec4
var M [2]mat2

func Vertex(position vec2, texCoord vec2) (vec4, vec2) {
	return vec4(position, 0.0, 1.0), texCoord
}
func Fragment(position vec4, texCoord vec2) vec4 {
	return vec4(A[0].x, M[0][0][0], 0.0, 0.0)
}
`
	p := compileVF(t, src, 0)
	vs, _ := glsl.Compile(p, glsl.GLSLVersionES300, -1)
	containsAll(t, "touchUniforms", vs,
		"float touchUniforms() {",
		"return float(U0[1].x) + float(U1[1][0][0]);",
		"touchUniforms();")
}

func TestUniformLanes(t *testing.T) {
	p := compile(t, `package main

func Fragment(dst vec4, position vec2) vec4 {
	return dst
}
`)
	p.Uniforms = []shaderir.Type{
		{Main: shaderir.Bool},
		{Main: shaderir.Int},
		{Main: shaderir.Uint},
		{Main: shaderir.Float},
		{Main: shaderir.Vec2},
		{Main: shaderir.IVec3},
		{Main: shaderir.Vec4},
		{Main: shaderir.Mat3},
		{Main: shaderir.Array, Sub: []shaderir.Type{{Main: shaderir.Float}}, Length: 3},
	}
	lanes, size := glsl.UniformLanes(p)

	// std140: vec3 takes the alignment of vec4; array elements and matrix
	// columns are at least 16 bytes apart.
	wantLanes := []int{
		0,  // bool
		4,  // int
		8,  // uint
		12, // float
		16, 20, // vec2 (aligned to 8)
		32, 36, 40, // ivec3 (aligned to 16, same room as vec4)
		48, 52, 56, 60, // vec4
		64, 68, 72, 80, 84, 88, 96, 100, 104, // mat3 (3 columns of 16 bytes)
		112, 128, 144, // float[3] (each element padded to 16)
	}
	wantSize := 160

	if len(lanes) != len(wantLanes) {
		t.Fatalf("UniformLanes lanes = %v (len %d), want %v (len %d)", lanes, len(lanes), wantLanes, len(wantLanes))
	}
	for i := range wantLanes {
		if lanes[i] != wantLanes[i] {
			t.Fatalf("UniformLanes lanes = %v, want %v", lanes, wantLanes)
		}
	}
	if size != wantSize {
		t.Errorf("UniformLanes size = %d, want %d", size, wantSize)
	}
}
