package interp_test

import (
	"go/constant"
	"math"
	"testing"

	"github.com/egoist/mygo/internal/shaderir"
	"github.com/egoist/mygo/internal/shaderir/interp"
)

func assertNear4(t *testing.T, name string, got, want [4]float32, tol float64) {
	t.Helper()
	for i := range got {
		if math.Abs(float64(got[i]-want[i])) > tol {
			t.Errorf("%s[%d] = %v, want %v (got=%v want=%v)", name, i, got[i], want[i], got, want)
		}
	}
}

// Vector geometry built-ins: dot, length, distance, cross, normalize,
// faceforward, reflect, refract (both refracted and total internal
// reflection), and frontfacing.
func TestVectorGeometryBuiltins(t *testing.T) {
	p, prog := compile(t, `package main

var A vec3
var B vec3
var Eta float

func Fragment(dst vec4, pos vec2) vec4 {
	c := cross(A, B)
	n := normalize(A)
	ff1 := faceforward(vec2(1, 2), vec2(1, 0), vec2(1, 0))
	ff2 := faceforward(vec2(1, 2), vec2(1, 0), vec2(-1, 0))
	r := reflect(vec2(1, -1), vec2(0, 1))
	rf := refract(vec2(0, -1), vec2(0, 1), Eta)
	tir := refract(vec2(1, 0), vec2(0, 1), 2.0)
	ff := 0.0
	if frontfacing() {
		ff = 1.0
	}
	return vec4(
		dot(A, B)+length(A)+distance(A, B),
		c.x+c.y*10+c.z*100+n.x,
		ff1.x+ff2.x*10+r.x*100+r.y*1000,
		rf.y+tir.x+tir.y+ff*10,
	)
}
`)
	in := &interp.Inputs{Uniforms: uniforms(p, map[string][]uint32{
		"A":   f(3, 4, 0),
		"B":   f(0, 4, 3),
		"Eta": f(0.5),
	})}
	got, ok := prog.Color(in, [4]float32{}, 0, 0)
	if !ok {
		t.Fatal("fragment discarded unexpectedly")
	}
	// dot(A,B) = 16, length(A) = 5, distance(A,B) = sqrt(9+0+9) = sqrt(18)
	want0 := float32(16 + 5 + math.Sqrt(18))
	// cross((3,4,0),(0,4,3)) = (12, -9, 12); normalize(A).x = 3/5 = 0.6
	want1 := float32(12 - 90 + 1200 + 0.6)
	// ff1 = (-1,-2) since dot(ref,i)=1>=0; ff2 = (1,2) since dot=-1<0
	// reflect((1,-1),(0,1)) = (1,1)
	want2 := float32(-1 + 10 + 100 + 1000)
	// refract((0,-1),(0,1),0.5): d=-1, q=1-0.25*(1-1)=1, y = 0.5*(-1) - (0.5*(-1)+1)*1 = -1
	// tir: d=0, q=1-4=-3 < 0 => (0,0); frontfacing() == true => ff = 1
	want3 := float32(-1 + 10)
	assertNear4(t, "geometry", got, [4]float32{want0, want1, want2, want3}, 1e-4)
}

// Matrix multiplication (mat*mat), transpose, and scalar-diagonal matrix
// construction.
func TestMatrixOps(t *testing.T) {
	p, prog := compile(t, `package main

var A mat2
var B mat2

func Fragment(dst vec4, pos vec2) vec4 {
	m := A * B
	tr := transpose(A)
	diag := mat2(3.0)
	v := diag * vec2(2, 5)
	return vec4(m[0][0], m[1][1], tr[0][1]+tr[1][0]*10, v.x+v.y*10)
}
`)
	// A = [[1, 3], [2, 4]] (col 0 = (1,2), col 1 = (3,4))
	// B = [[5, 7], [6, 8]] (col 0 = (5,6), col 1 = (7,8))
	// A*B = [[23, 31], [34, 46]] => m[0][0]=23, m[1][1]=46
	// transpose(A) col 0 = (1,3), col 1 = (2,4) => tr[0][1]=3, tr[1][0]=2
	// diag * (2,5) = (6, 15)
	in := &interp.Inputs{Uniforms: uniforms(p, map[string][]uint32{
		"A": f(1, 2, 3, 4),
		"B": f(5, 6, 7, 8),
	})}
	got, ok := prog.Color(in, [4]float32{}, 0, 0)
	if !ok {
		t.Fatal("fragment discarded unexpectedly")
	}
	assertNear4(t, "matrix", got, [4]float32{23, 46, 3 + 20, 6 + 150}, 1e-5)
}

// Integer abs, sign, min, max, float sign (negative, zero, positive),
// and float min/max with NaN.
func TestAbsSignMinMax(t *testing.T) {
	p, prog := compile(t, `package main

var Neg int
var Pos int
var Zero int
var FNeg float
var FZero float
var FPos float
var NaNVal float

func Fragment(dst vec4, pos vec2) vec4 {
	ia := abs(Neg) + abs(Pos)
	is := sign(Neg) + sign(Zero)*10 + sign(Pos)*100
	im := min(Pos, Neg) + max(Neg, Pos)*10
	fs := sign(FNeg) + sign(FZero)*10 + sign(FPos)*100
	fn := min(NaNVal, 5.0) + max(NaNVal, 7.0)*10 + min(3.0, NaNVal)*100
	return vec4(float(ia), float(is), float(im), fs+fn*1000)
}
`)
	neg := int32(-4)
	in := &interp.Inputs{Uniforms: uniforms(p, map[string][]uint32{
		"Neg":    {uint32(neg)},
		"Pos":    {uint32(int32(6))},
		"Zero":   {0},
		"FNeg":   f(-2.5),
		"FZero":  f(0),
		"FPos":   f(3.5),
		"NaNVal": {math.Float32bits(float32(math.NaN()))},
	})}
	got, ok := prog.Color(in, [4]float32{}, 0, 0)
	if !ok {
		t.Fatal("fragment discarded unexpectedly")
	}
	// ia = 4 + 6 = 10
	// is = -1 + 0 + 100 = 99
	// im = -4 + 60 = 56
	// fs = -1 + 0 + 100 = 99; fn = 5 + 70 + 300 = 375
	assertNear4(t, "absSignMinMax", got, [4]float32{10, 99, 56, 99 + 375000}, 1e-3)
}

// StructMember lvalues and expressions resolve field offsets by summing
// preceding field lane counts.
func TestStructMemberAccess(t *testing.T) {
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub: []shaderir.Type{
			{Main: shaderir.Vec2},
			{Main: shaderir.Float},
			{Main: shaderir.Vec3},
		},
	}
	// Local 0 is dstPos (vec4), local 1 is the struct variable.
	structVar := shaderir.Expr{Type: shaderir.LocalVariable, Index: 1}
	field := func(idx int) shaderir.Expr {
		return shaderir.Expr{
			Type: shaderir.FieldSelector,
			Exprs: []shaderir.Expr{
				structVar,
				{Type: shaderir.StructMember, Index: idx},
			},
		}
	}
	fconst := func(v float64) shaderir.Expr {
		return shaderir.Expr{Type: shaderir.NumberExpr, Const: constant.MakeFloat64(v)}
	}
	vec2Expr := shaderir.Expr{
		Type: shaderir.Call,
		Exprs: []shaderir.Expr{
			{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec2F},
			fconst(1), fconst(2),
		},
	}
	vec3Expr := shaderir.Expr{
		Type: shaderir.Call,
		Exprs: []shaderir.Expr{
			{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec3F},
			fconst(4), fconst(5), fconst(6),
		},
	}
	// Return vec4(s.f0.x, s.f1, s.f2.z, s.f0.y) = (1, 3, 6, 2)
	swiz := func(base shaderir.Expr, sw string) shaderir.Expr {
		return shaderir.Expr{
			Type: shaderir.FieldSelector,
			Exprs: []shaderir.Expr{
				base,
				{Type: shaderir.SwizzlingExpr, Swizzling: sw},
			},
		}
	}
	ret := shaderir.Expr{
		Type: shaderir.Call,
		Exprs: []shaderir.Expr{
			{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F},
			swiz(field(0), "x"),
			field(1),
			swiz(field(2), "z"),
			swiz(field(0), "y"),
		},
	}
	p := &shaderir.Program{
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				LocalVars:           []shaderir.Type{st},
				LocalVarIndexOffset: 1,
				Stmts: []shaderir.Stmt{
					{Type: shaderir.Assign, Exprs: []shaderir.Expr{field(0), vec2Expr}},
					{Type: shaderir.Assign, Exprs: []shaderir.Expr{field(1), fconst(3)}},
					{Type: shaderir.Assign, Exprs: []shaderir.Expr{field(2), vec3Expr}},
					{Type: shaderir.Return, Exprs: []shaderir.Expr{ret}},
				},
			},
		},
	}
	prog, err := interp.New(p)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := prog.Color(&interp.Inputs{}, [4]float32{})
	if !ok {
		t.Fatal("fragment discarded unexpectedly")
	}
	assertNear4(t, "struct", got, [4]float32{1, 3, 6, 2}, 1e-6)
}
