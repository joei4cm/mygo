package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func parseFuncs(t *testing.T, src string) (*token.FileSet, []*ast.FuncDecl) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "in.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out []*ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			out = append(out, fn)
		}
	}
	return fs, out
}

func formatGenerated(t *testing.T, body string) string {
	t.Helper()
	src := "package ui\n\n" + body
	got, err := format.Source([]byte(src))
	if err != nil {
		t.Fatalf("generated code does not format: %v\n%s", err, src)
	}
	return strings.TrimSpace(strings.TrimPrefix(string(got), "package ui\n\n"))
}

func TestPublicTypeAndZero(t *testing.T) {
	for _, tc := range []struct {
		expr     string
		wantType string
		wantZero string
	}{
		{"*context", "*Context", "nil"},
		{"*node", "Element", "Element{}"},
		{"*selectParts[T]", "SelectParts[T]", "SelectParts[T]{}"},
		{"tabsParts", "TabsParts", "TabsParts{}"},
		{"*Painter", "*Painter", "nil"},
		{"box[int, *node]", "box[int,Element]", "*new(box[int,Element])"},
		{"[]string", "[]string", "nil"},
		{"func(*context, *node) (int, bool)", "func(arg0 *Context,arg1 Element) (int,bool)", "nil"},
		{"bool", "bool", "false"},
		{"string", "string", `""`},
		{"time.Duration", "time.Duration", "0"},
		{"Rect", "Rect", "*new(Rect)"},
		{"...*node", "...Element", "*new(...Element)"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			fs := token.NewFileSet()
			// Wrap in a function parameter so ellipsis parses cleanly.
			fnExpr, err := parser.ParseExprFrom(fs, "", "func(x "+tc.expr+")", 0)
			if err != nil {
				t.Fatalf("parse %q: %v", tc.expr, err)
			}
			typ := fnExpr.(*ast.FuncType).Params.List[0].Type
			if got := publicType(fs, typ, false); got != tc.wantType {
				t.Errorf("publicType(%q) = %q, want %q", tc.expr, got, tc.wantType)
			}
			if got := zero(fs, typ); got != tc.wantZero {
				t.Errorf("zero(%q) = %q, want %q", tc.expr, got, tc.wantZero)
			}
		})
	}
}

func TestTypeHelpers(t *testing.T) {
	fs := token.NewFileSet()
	parseExpr := func(s string) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "", s, 0)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		return e
	}

	if got := baseName(parseExpr("*selectParts[K, V]")); got != "selectParts" {
		t.Errorf("baseName(index list) = %q, want selectParts", got)
	}
	if got := baseName(parseExpr("*tabsParts[K]")); got != "tabsParts" {
		t.Errorf("baseName(index) = %q, want tabsParts", got)
	}
	if got := baseName(parseExpr("[]int")); got != "" {
		t.Errorf("baseName(slice) = %q, want empty", got)
	}
	if got := genericTypeArguments(fs, parseExpr("*tabsParts[K]")); got != "[K]" {
		t.Errorf("genericTypeArguments(single) = %q, want [K]", got)
	}
	if got := genericTypeArguments(fs, parseExpr("*pair[K, V]")); got != "[K,V]" {
		t.Errorf("genericTypeArguments(multi) = %q, want [K,V]", got)
	}
	if got := genericTypeArguments(fs, parseExpr("plain")); got != "" {
		t.Errorf("genericTypeArguments(plain) = %q, want empty", got)
	}

	// builderCallback rejects callbacks with results or forbidden types.
	for _, tc := range []struct {
		sig  string
		want bool
	}{
		{"func()", true},
		{"func(c *context)", true},
		{"func() bool", false},
		{"func(p *Painter)", false},
		{"func(m *Menu)", false},
		{"func(ev InputEvent)", false},
		{"func(err error)", false},
	} {
		ft := parseExpr(tc.sig).(*ast.FuncType)
		if got := builderCallback(ft); got != tc.want {
			t.Errorf("builderCallback(%s) = %v, want %v", tc.sig, got, tc.want)
		}
	}

	// zeroReturn, results, fieldsCount on multi-name and void signatures.
	_, fns := parseFuncs(t, `package ui
func voidFn() {}
func oneRes() int { return 0 }
func groupedRes() (a, b int, ok bool) { return 0, 0, false }
`)
	if got := zeroReturn(fs, fns[0].Type.Results); got != "return" {
		t.Errorf("zeroReturn(void) = %q, want return", got)
	}
	if got := fieldsCount(fns[0].Type.Results); got != 0 {
		t.Errorf("fieldsCount(void) = %d, want 0", got)
	}
	if got := results(fs, fns[1].Type.Results, false); got != " int" {
		t.Errorf("results(one) = %q, want \" int\"", got)
	}
	if got := zeroReturn(fs, fns[2].Type.Results); got != "return 0,0,false" {
		t.Errorf("zeroReturn(grouped) = %q, want \"return 0,0,false\"", got)
	}
	if got := fieldsCount(fns[2].Type.Results); got != 3 {
		t.Errorf("fieldsCount(grouped) = %d, want 3", got)
	}
	if got := results(fs, fns[2].Type.Results, false); got != " (int,int,bool)" {
		t.Errorf("results(grouped) = %q, want \" (int,int,bool)\"", got)
	}
}

func TestComputeStateReaders(t *testing.T) {
	_, fns := parseFuncs(t, `package ui

func (n *node) DirectSt() bool { return n.st.active }
func (n *node) DirectID() uint64 { return n.id }
func (n *node) Aliased() bool {
	alias := n
	return alias.st.active
}
func (n *node) DeferredOnly() {
	_ = func() bool { return n.st.active }
}
func (n *node) CallsMethod() bool { return n.DirectSt() }
func (n *node) CallsHelper() bool { return readHelper(n) }
func readHelper(e *node) bool { return deeperHelper(e) }
func deeperHelper(x *node) bool { return x.st.active }

// Skipped methods must neither be marked nor taint callers.
func (n *node) disabled() bool { return n.st.disabled }
func (n *node) CallsSkipped() bool { return n.disabled() }

// Unrelated receivers, bodyless decls, and non-node helpers are ignored.
func (c *context) Other() bool { return c.st.active }
func pureHelper(x int) int { return x }
func (n *node) Extern()
`)
	got := computeStateReaders(fns)

	wantTrue := []string{
		"node.markStateRead",
		"node.DirectSt",
		"node.DirectID",
		"node.Aliased",
		"node.CallsMethod",
		"node.CallsHelper",
		"readHelper",
		"deeperHelper",
	}
	for _, k := range wantTrue {
		if !got[k] {
			t.Errorf("computeStateReaders missing %q (got %v)", k, got)
		}
	}

	wantFalse := []string{
		"node.DeferredOnly",
		"node.disabled",
		"node.CallsSkipped",
		"Other",
		"context.Other",
		"pureHelper",
		"node.Extern",
	}
	for _, k := range wantFalse {
		if got[k] {
			t.Errorf("computeStateReaders unexpectedly marked %q", k)
		}
	}
}

func TestGenerateFunctions(t *testing.T) {
	src := `package ui

// Special methods and functions must be skipped.
func (n *node) Children(fn func()) {}
func coreList(c *context) *node { return nil }

// Rows renames to GridRows and rewrites *Element and tabsParts in docs.
// Returns *Element inside tabsParts.
func (n *node) Rows(spec string) *node { return n }

// Clicked is both a state reader and an input query.
func (n *node) Clicked() bool { return n.st.clicked }

// Shortcut on context flushes pending inputs.
func (c *context) Shortcut(mods Modifiers, key Key) bool { return false }

// coreBox is a top-level constructor that builds a node.
func coreBox(c *context, items ...*node) *node { return nil }

// coreSelect is a generic constructor returning a pointer part.
func coreSelect[T comparable](c *context, val *T) *selectParts[T] { return nil }

// Item on a part builds a child node inside beginBuild/endBuild.
func (p *selectParts[T]) Item(v T) *node { return nil }

// coreLocal takes a node without a context and marks state read when its body reads state.
func coreLocal[T any](e *node, init func() T) *T { _ = e.id; return nil }

// Page on Route uses router.rtContext.
func (r Route) Page(fn func(*context)) *node { return nil }

// Shortcut on ListState keeps its receiver type and flushes inputs.
func (l *ListState) Shortcut(c *context) bool { return false }

// Value receiver on node and void method with no state read.
func (n node) Clear() {}
`
	fs, fns := parseFuncs(t, src)
	readers := computeStateReaders(fns)

	var buf bytes.Buffer
	for _, fn := range fns {
		generate(&buf, fs, fn, readers)
	}
	code := formatGenerated(t, buf.String())

	// Skipped specials must not appear.
	if strings.Contains(code, "func (_handle Element) Children(") {
		t.Errorf("special Element.Children should be skipped:\n%s", code)
	}
	if strings.Contains(code, "func List(") {
		t.Errorf("special List should be skipped:\n%s", code)
	}

	// Verify key generated behaviors.
	for _, want := range []string{
		"// Returns Element inside TabsParts.",
		"func (_handle Element) GridRows(spec string) Element",
		"return wrapElement(_node.Rows(spec))",
		"func (_handle Element) Clicked() bool",
		"_node.markStateRead()",
		"_ctx.rt.applyInputs()",
		"func (_handle *Context) Shortcut(mods Modifiers, key Key) bool",
		"func Box(c *Context, items ...Element) Element",
		"_ctx.rt.beginBuild()",
		"_e := coreBox(_ctx, items...)",
		"_ctx.rt.endBuild()",
		"func Select[T comparable](c *Context, val *T) SelectParts[T]",
		"_p := coreSelect[T](_ctx, val)",
		"return wrapSelectParts[T](_p)",
		"func (_handle SelectParts[T]) Item(v T) Element",
		"_parts := _handle.resolve()",
		"_e := _parts.Item(v)",
		"func Local[T any](e Element, init func() T) *T",
		"_node := e.node()",
		"return coreLocal[T](e.nodeFor(_ctx.rt), init)",
		"func (_handle Route) Page(fn func(arg0 *Context)) Element",
		"_ctx := _handle.router.rtContext()",
		"func(a0 *context) { fn(makeContext(a0)) }",
		"func (_handle *ListState) Shortcut(c *Context) bool",
		"func (_handle Element) Clear()",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("generated code missing %q\n--- got ---\n%s", want, code)
		}
	}
}

func TestGeneratePart(t *testing.T) {
	src := `package ui

type tabsParts[K comparable] struct {
	c       *context
	Root    *node
	Content *node
	hidden  int
}

type selectParts[T comparable] struct {
	c       *context
	Trigger *node
	Menu    *node
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "parts.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range gd.Specs {
			if ts, ok := sp.(*ast.TypeSpec); ok {
				generatePart(&buf, fs, ts)
			}
		}
	}
	code := formatGenerated(t, buf.String())

	// Value part (tabsParts): takes by value, stores &p, no nil check on p, skips unexported fields.
	for _, want := range []string{
		"type TabsParts[K comparable] struct {",
		"Root    Element",
		"Content Element",
		"part    uint32",
		"func wrapTabsParts[K comparable](p tabsParts[K]) TabsParts[K]",
		"_slot := c.rt.keepPart(&p)",
		"Root: wrapElement(p.Root), Content: wrapElement(p.Content)",
		"func (p TabsParts[K]) resolve() *tabsParts[K]",
		"n := p.Root.node()",
		"return n.c.rt.parts[p.part].(*tabsParts[K])",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("value part missing %q\n--- got ---\n%s", want, code)
		}
	}
	if strings.Contains(code, "hidden") {
		t.Errorf("unexported field leaked into generated part:\n%s", code)
	}

	// Pointer part (selectParts): takes *selectParts[T], checks p == nil, stores p directly.
	for _, want := range []string{
		"type SelectParts[T comparable] struct {",
		"func wrapSelectParts[T comparable](p *selectParts[T]) SelectParts[T]",
		"if p == nil {",
		"return SelectParts[T]{}",
		"_slot := c.rt.keepPart(p)",
		"func (p SelectParts[T]) resolve() *selectParts[T]",
		"n := p.Trigger.node()",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("pointer part missing %q\n--- got ---\n%s", want, code)
		}
	}
}
