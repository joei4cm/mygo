package shaderir_test

import (
	"go/constant"
	"testing"

	"github.com/egoist/mygo/internal/shaderir"
)

type stubEnv struct {
	locals   map[int]shaderir.Type
	uniforms map[int]shaderir.Type
	returns  map[int]shaderir.Type
}

func (e stubEnv) LocalType(i int) shaderir.Type   { return e.locals[i] }
func (e stubEnv) UniformType(i int) shaderir.Type { return e.uniforms[i] }
func (e stubEnv) FuncReturn(i int) shaderir.Type  { return e.returns[i] }

// TypeOf reports the type of every expression form the compiler emits:
// constants, variables, unary, binary, selection, calls, field selectors,
// and indexing.
func TestTypeOf(t *testing.T) {
	tBool := shaderir.Type{Main: shaderir.Bool}
	tInt := shaderir.Type{Main: shaderir.Int}
	tUint := shaderir.Type{Main: shaderir.Uint}
	tFloat := shaderir.Type{Main: shaderir.Float}
	tVec2 := shaderir.Type{Main: shaderir.Vec2}
	tVec3 := shaderir.Type{Main: shaderir.Vec3}
	tVec4 := shaderir.Type{Main: shaderir.Vec4}
	tIVec2 := shaderir.Type{Main: shaderir.IVec2}
	tIVec3 := shaderir.Type{Main: shaderir.IVec3}
	tIVec4 := shaderir.Type{Main: shaderir.IVec4}
	tUVec2 := shaderir.Type{Main: shaderir.UVec2}
	tUVec3 := shaderir.Type{Main: shaderir.UVec3}
	tUVec4 := shaderir.Type{Main: shaderir.UVec4}
	tMat2 := shaderir.Type{Main: shaderir.Mat2}
	tMat3 := shaderir.Type{Main: shaderir.Mat3}
	tMat4 := shaderir.Type{Main: shaderir.Mat4}
	tTex := shaderir.Type{Main: shaderir.Texture}
	tArr := shaderir.Type{Main: shaderir.Array, Length: 4, Sub: []shaderir.Type{tVec3}}
	tStruct := shaderir.Type{Main: shaderir.Struct, Sub: []shaderir.Type{tFloat, tVec2}}

	env := stubEnv{
		locals: map[int]shaderir.Type{
			0: tFloat,
			1: tVec3,
			2: tMat3,
			3: tArr,
			4: tStruct,
			5: tInt,
			6: tUint,
			7: tBool,
			8: tIVec2,
		},
		uniforms: map[int]shaderir.Type{
			0: tVec4,
		},
		returns: map[int]shaderir.Type{
			0: tVec2,
		},
	}

	numBool := shaderir.Expr{Type: shaderir.NumberExpr, Const: constant.MakeBool(true)}
	numFloat := shaderir.Expr{Type: shaderir.NumberExpr, Const: constant.MakeFloat64(1.5)}
	numInt := shaderir.Expr{Type: shaderir.NumberExpr, Const: constant.MakeInt64(7)}
	numUint := shaderir.Expr{Type: shaderir.NumberExpr, Const: constant.MakeInt64(7), Unsigned: true}
	locFloat := shaderir.Expr{Type: shaderir.LocalVariable, Index: 0}
	locVec3 := shaderir.Expr{Type: shaderir.LocalVariable, Index: 1}
	locMat3 := shaderir.Expr{Type: shaderir.LocalVariable, Index: 2}
	locArr := shaderir.Expr{Type: shaderir.LocalVariable, Index: 3}
	locStruct := shaderir.Expr{Type: shaderir.LocalVariable, Index: 4}
	locInt := shaderir.Expr{Type: shaderir.LocalVariable, Index: 5}
	locUint := shaderir.Expr{Type: shaderir.LocalVariable, Index: 6}
	locBool := shaderir.Expr{Type: shaderir.LocalVariable, Index: 7}
	locIVec2 := shaderir.Expr{Type: shaderir.LocalVariable, Index: 8}

	call := func(fn shaderir.BuiltinFunc, args ...shaderir.Expr) shaderir.Expr {
		return shaderir.Expr{
			Type:  shaderir.Call,
			Exprs: append([]shaderir.Expr{{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: fn}}, args...),
		}
	}

	cases := []struct {
		name string
		expr shaderir.Expr
		want shaderir.Type
	}{
		// Constants and variables.
		{"const bool", numBool, tBool},
		{"const float", numFloat, tFloat},
		{"const int", numInt, tInt},
		{"const uint", numUint, tUint},
		{"uniform", shaderir.Expr{Type: shaderir.UniformVariable, Index: 0}, tVec4},
		{"texture", shaderir.Expr{Type: shaderir.TextureVariable, Index: 0}, tTex},
		{"local", locVec3, tVec3},
		{"unknown", shaderir.Expr{Type: shaderir.Blank}, shaderir.Type{}},

		// Unary.
		{"not", shaderir.Expr{Type: shaderir.Unary, Op: shaderir.NotOp, Exprs: []shaderir.Expr{locBool}}, tBool},
		{"neg vec3", shaderir.Expr{Type: shaderir.Unary, Op: shaderir.Sub, Exprs: []shaderir.Expr{locVec3}}, tVec3},

		// Binary: comparisons, shifts, matrix products, scalar/vector and constant promotion.
		{"compare", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.LessThanOp, Exprs: []shaderir.Expr{locFloat, numFloat}}, tBool},
		{"andand", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.AndAnd, Exprs: []shaderir.Expr{locBool, numBool}}, tBool},
		{"lshift", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.LeftShift, Exprs: []shaderir.Expr{locInt, locUint}}, tInt},
		{"rshift", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.RightShift, Exprs: []shaderir.Expr{locUint, locInt}}, tUint},
		{"mat*mat", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.MatrixMul, Exprs: []shaderir.Expr{locMat3, locMat3}}, tMat3},
		{"mat*vec", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.MatrixMul, Exprs: []shaderir.Expr{locMat3, locVec3}}, tVec3},
		{"vec*mat", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.MatrixMul, Exprs: []shaderir.Expr{locVec3, locMat3}}, tVec3},
		{"scalar*mat", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.MatrixMul, Exprs: []shaderir.Expr{locFloat, locMat3}}, tMat3},
		{"mat*scalar", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.MatrixMul, Exprs: []shaderir.Expr{locMat3, locFloat}}, tMat3},
		{"scalar+vec", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.Add, Exprs: []shaderir.Expr{locFloat, locVec3}}, tVec3},
		{"vec+scalar", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.Add, Exprs: []shaderir.Expr{locVec3, locFloat}}, tVec3},
		{"const+local", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.Add, Exprs: []shaderir.Expr{numInt, locFloat}}, tFloat},
		{"local+const", shaderir.Expr{Type: shaderir.Binary, Op: shaderir.Add, Exprs: []shaderir.Expr{locFloat, numInt}}, tFloat},

		// Selection (operandType picks the non-constant branch, or the first constant).
		{"select const and local", shaderir.Expr{Type: shaderir.Selection, Exprs: []shaderir.Expr{locBool, numInt, locFloat}}, tFloat},
		{"select all const", shaderir.Expr{Type: shaderir.Selection, Exprs: []shaderir.Expr{locBool, numFloat, numInt}}, tFloat},
		{"select empty", shaderir.Expr{Type: shaderir.Selection, Exprs: []shaderir.Expr{locBool}}, shaderir.Type{}},

		// FieldSelector and Index.
		{"swizzle vec", shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{locVec3, {Type: shaderir.SwizzlingExpr, Swizzling: "xy"}}}, tVec2},
		{"swizzle ivec", shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{locIVec2, {Type: shaderir.SwizzlingExpr, Swizzling: "x"}}}, tInt},
		{"struct member", shaderir.Expr{Type: shaderir.FieldSelector, Exprs: []shaderir.Expr{locStruct, {Type: shaderir.StructMember, Index: 1}}}, tVec2},
		{"index array", shaderir.Expr{Type: shaderir.Index, Exprs: []shaderir.Expr{locArr, numInt}}, tVec3},
		{"index mat", shaderir.Expr{Type: shaderir.Index, Exprs: []shaderir.Expr{locMat3, numInt}}, tVec3},
		{"index vec", shaderir.Expr{Type: shaderir.Index, Exprs: []shaderir.Expr{locIVec2, numInt}}, tInt},

		// Calls: user function and built-ins.
		{"user func", shaderir.Expr{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.FunctionExpr, Index: 0}}}, tVec2},
		{"bool()", call(shaderir.BoolF, locInt), tBool},
		{"int()", call(shaderir.IntF, locFloat), tInt},
		{"uint()", call(shaderir.UintF, locFloat), tUint},
		{"float()", call(shaderir.FloatF, locInt), tFloat},
		{"dot", call(shaderir.Dot, locVec3, locVec3), tFloat},
		{"vec2()", call(shaderir.Vec2F, locFloat), tVec2},
		{"vec3()", call(shaderir.Vec3F, locFloat), tVec3},
		{"cross", call(shaderir.Cross, locVec3, locVec3), tVec3},
		{"vec4()", call(shaderir.Vec4F, locFloat), tVec4},
		{"texelAt", call(shaderir.TexelAt), tVec4},
		{"ivec2()", call(shaderir.IVec2F, locInt), tIVec2},
		{"ivec3()", call(shaderir.IVec3F, locInt), tIVec3},
		{"ivec4()", call(shaderir.IVec4F, locInt), tIVec4},
		{"uvec2()", call(shaderir.UVec2F, locUint), tUVec2},
		{"uvec3()", call(shaderir.UVec3F, locUint), tUVec3},
		{"uvec4()", call(shaderir.UVec4F, locUint), tUVec4},
		{"mat2()", call(shaderir.Mat2F, locFloat), tMat2},
		{"mat3()", call(shaderir.Mat3F, locFloat), tMat3},
		{"mat4()", call(shaderir.Mat4F, locFloat), tMat4},
		{"step", call(shaderir.Step, locFloat, locVec3), tVec3},
		{"smoothstep", call(shaderir.Smoothstep, locFloat, locFloat, locVec3), tVec3},
		{"min", call(shaderir.Min, locVec3, locFloat), tVec3},
		{"sin(const)", call(shaderir.Sin, numFloat), tFloat},
		{"mix(const, vec3, float)", call(shaderir.Mix, numFloat, locVec3, locFloat), tVec3},
	}

	for _, c := range cases {
		got := shaderir.TypeOf(&c.expr, env)
		if !got.Equal(&c.want) {
			t.Errorf("%s: TypeOf = %v, want %v", c.name, got, c.want)
		}
	}
}
