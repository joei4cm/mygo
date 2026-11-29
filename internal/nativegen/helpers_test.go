package nativegen

import (
	"bytes"
	"go/ast"
	"go/parser"
	"path/filepath"
	"testing"

	"os"
)

func parseFuncType(t *testing.T, src string) *ast.FuncType {
	t.Helper()
	e, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatal(err)
	}
	return e.(*ast.FuncType)
}

// A method that closes takes no parameters and returns only an error.
func TestIsCloseSig(t *testing.T) {
	for _, c := range []struct {
		src  string
		want bool
	}{
		{"func() error", true},
		{"func() int", false},
		{"func(x int) error", false},
		{"func() (error, int)", false},
		{"func() (int, error)", false},
	} {
		if got := isCloseSig(parseFuncType(t, c.src)); got != c.want {
			t.Errorf("isCloseSig(%s) = %v, want %v", c.src, got, c.want)
		}
	}
}

// A struct tag is a list of name:"value" pairs; the values may quote.
func TestReflectTag(t *testing.T) {
	for _, c := range []struct {
		tag  string
		key  string
		want string
		ok   bool
	}{
		{`json:"x"`, "json", "x", true},
		{`json:"x" other:"y"`, "other", "y", true},
		{`other:"y" json:"x"`, "json", "x", true},
		{`json:"a\"b"`, "json", `a"b`, true},
		{`json:"x"`, "xml", "", false},
		{"", "json", "", false},
		{`json`, "json", "", false},
		{`json:`, "json", "", false},
		{`json:"unclosed`, "json", "", false},
		{`  json:"x"`, "json", "x", true},
	} {
		v, ok := reflectTag(c.tag, c.key)
		if ok != c.ok || v != c.want {
			t.Errorf("reflectTag(%q, %q) = %q, %v; want %q, %v", c.tag, c.key, v, ok, c.want, c.ok)
		}
	}
}

// The class and namespace Android names a module by are its Kotlin
// package, and that package with .MygoModule.
func TestKotlinClassNames(t *testing.T) {
	if got, want := KotlinClass("example.org/mod"), "org.example.mod.MygoModule"; got != want {
		t.Errorf("KotlinClass = %q, want %q", got, want)
	}
	if got, want := KotlinNamespace("example.org/mod"), "org.example.mod"; got != want {
		t.Errorf("KotlinNamespace = %q, want %q", got, want)
	}
	if got, want := KotlinClass("github.com/acme/go-battery"), "com.github.acme.go_battery.MygoModule"; got != want {
		t.Errorf("KotlinClass = %q, want %q", got, want)
	}
}

func TestRustDerives(t *testing.T) {
	mod := &Module{Package: "battery", Structs: []*Struct{
		{Name: "Plain", Fields: []*Field{
			{Name: "A", Type: &Type{Kind: Int, Bits: 64}},
		}},
		{Name: "Buf", Fields: []*Field{
			{Name: "A", Type: &Type{Kind: Int, Bits: 64}},
			{Name: "B", Type: &Type{Kind: Buffer}},
		}},
	}}
	plain := ref{&Type{Kind: StructType, Name: "Plain"}, mod}
	buf := ref{&Type{Kind: StructType, Name: "Buf"}, mod}
	for _, c := range []struct {
		name          string
		r             ref
		comparableIn  bool
		defaultableIn bool
	}{
		{"buffer", ref{&Type{Kind: Buffer}, mod}, false, false},
		{"time", ref{&Type{Kind: Time}, mod}, true, false},
		{"slice", ref{&Type{Kind: Slice, Elem: &Type{Kind: Int, Bits: 8}}, mod}, true, true},
		{"map", ref{&Type{Kind: Map, Elem: &Type{Kind: Buffer}}, mod}, false, true},
		{"pointer", ref{&Type{Kind: Pointer, Elem: &Type{Kind: Buffer}}, mod}, false, true},
		{"pointer-int", ref{&Type{Kind: Pointer, Elem: &Type{Kind: Int, Bits: 8}}, mod}, true, true},
		{"struct-plain", plain, true, true},
		{"struct-buf", buf, false, false},
		{"func", ref{&Type{Kind: Func}, mod}, false, false},
		{"iface", ref{&Type{Kind: InterfaceType}, mod}, false, false},
		{"bool", ref{&Type{Kind: Bool}, mod}, true, true},
	} {
		if got := comparable(c.r); got != c.comparableIn {
			t.Errorf("comparable(%s) = %v, want %v", c.name, got, c.comparableIn)
		}
		if got := defaultable(c.r); got != c.defaultableIn {
			t.Errorf("defaultable(%s) = %v, want %v", c.name, got, c.defaultableIn)
		}
	}
}

// In the module a foreign module's types are declared in, a type of the
// generated module is spelled with its package.
func TestRustTypFor(t *testing.T) {
	m := &Module{Package: "battery", Structs: []*Struct{{Name: "Cell"}}}
	other := &Module{Package: "clock", Structs: []*Struct{{Name: "Tick"}}}
	g := &rustGen{m: m, b: &bytes.Buffer{}}

	// A type is spelled as it reads in the file of the module its owner
	// declares it for: that module's own types are bare, another's take
	// their package.
	own := ref{&Type{Kind: StructType, Name: "Cell"}, m}
	foreign := ref{&Type{Kind: StructType, Name: "Tick", Pkg: other}, other}
	if got := g.typFor(own); got != "Cell" {
		t.Errorf("typFor(own) = %q, want Cell", got)
	}
	if got := g.typFor(foreign); got != "Tick" {
		t.Errorf("typFor(foreign) = %q, want Tick", got)
	}
	// In a foreign module's file the generated module's type is a
	// sibling's, and a third module's takes its own package.
	g2 := &rustGen{m: other, b: &bytes.Buffer{}}
	if got := g2.typFor(own); got != "Cell" {
		t.Errorf("typFor(sibling) = %q, want Cell", got)
	}
	radio := &Module{Package: "radio"}
	sig := ref{&Type{Kind: StructType, Name: "Signal", Pkg: radio}, other}
	if got := g2.typFor(sig); got != "radio::Signal" {
		t.Errorf("typFor(third module) = %q, want radio::Signal", got)
	}
}

func TestRustDecls(t *testing.T) {
	m := &Module{Package: "battery", Name: "Battery"}
	g := &rustGen{m: m, b: &bytes.Buffer{}}

	plain := &Struct{Name: "Plain", Fields: []*Field{{Name: "A", Type: &Type{Kind: Int, Bits: 64}}}}
	buf := &Struct{Name: "Buf", Fields: []*Field{{Name: "B", Type: &Type{Kind: Buffer}}}}
	m.Structs = []*Struct{plain, buf}
	g.structDecl(plain, m)
	s := g.b.String()
	for _, want := range []string{"#[derive(Debug, Clone, PartialEq, Default)]", "pub struct Plain", "pub a: i64,"} {
		if !bytes.Contains(g.b.Bytes(), []byte(want)) {
			t.Errorf("the declaration of Plain has no %q:\n%s", want, s)
		}
	}

	// A struct with a buffer is neither comparable nor defaultable.
	g.b.Reset()
	g.structDecl(buf, m)
	if !bytes.Contains(g.b.Bytes(), []byte("#[derive(Debug, Clone)]")) {
		t.Errorf("the declaration of Buf:\n%s", g.b.String())
	}

	// A string enum's values are strings, a numeric one's i64s.
	g.b.Reset()
	g.enumDecl(&Enum{Name: "Charge", String: true, Cases: []*EnumCase{
		{Name: "Fast", Value: "\"fast\""},
		{Name: "Slow", Value: "\"slow\""},
	}})
	s = g.b.String()
	for _, want := range []string{"pub enum Charge", "#[default]\n    Fast,", `pub fn value(&self) -> &'static str`, `pub fn from_value(v: &str)`} {
		if !bytes.Contains(g.b.Bytes(), []byte(want)) {
			t.Errorf("the declaration of Charge has no %q:\n%s", want, s)
		}
	}
	g.b.Reset()
	g.enumDecl(&Enum{Name: "Level", Basic: "int", Cases: []*EnumCase{
		{Name: "Low", Value: "0"},
		{Name: "High", Value: "3"},
	}})
	if !bytes.Contains(g.b.Bytes(), []byte("pub fn value(&self) -> i64")) {
		t.Errorf("the declaration of Level:\n%s", g.b.String())
	}
	if !bytes.Contains(g.b.Bytes(), []byte("pub fn from_value(v: i64)")) {
		t.Errorf("the declaration of Level has no i64 argument:\n%s", g.b.String())
	}
}

// The Go import of another module a module uses is its qualifier; one it
// uses through another's structs is imported under an underscore name.
func TestWireQual(t *testing.T) {
	dep := &Module{Package: "clock"}
	nested := &Module{Package: "temp", Deps: map[string]*Module{"mods/temp/dep": dep}}
	m := &Module{
		Package: "battery",
		Deps:    map[string]*Module{"mods/battery/dep": dep},
		Quals:   map[string]string{"mods/battery/dep": "clockqual"},
	}
	w := &wire{m: m, extra: map[string]*Module{}}
	if got := w.qual(dep); got != "clockqual" {
		t.Errorf("qual(direct dep) = %q, want clockqual", got)
	}
	// Reached through a module it uses, the dep is an extra import named
	// for its package.
	w2 := &wire{m: &Module{Package: "battery", Deps: map[string]*Module{"mods/battery/temp": nested}}, extra: map[string]*Module{}}
	if got := w2.qual(dep); got != "_clock" {
		t.Errorf("qual(nested dep) = %q, want _clock", got)
	}
	if w2.extra["mods/temp/dep"] != dep {
		t.Errorf("the extra imports are %v", w2.extra)
	}
	// With no path to it the name is the same but nothing is imported.
	w3 := &wire{m: &Module{Package: "battery"}, extra: map[string]*Module{}}
	if got := w3.qual(dep); got != "_clock" || len(w3.extra) != 0 {
		t.Errorf("qual(unrelated) = %q, extras %v", got, w3.extra)
	}
	// A cycle among the modules is not a path.
	cyclic := &Module{Package: "cyc"}
	cyclic.Deps = map[string]*Module{"mods/cyc": cyclic}
	w4 := &wire{m: &Module{Package: "battery", Deps: map[string]*Module{"mods/battery/cyc": cyclic}}, extra: map[string]*Module{}}
	if got := w4.qual(dep); got != "_clock" || len(w4.extra) != 0 {
		t.Errorf("qual(cyclic) = %q, extras %v", got, w4.extra)
	}
}

// The directory of a module's Rust sources is its package's rust/src.
func TestRustDir(t *testing.T) {
	if got, want := RustDir(&Module{Dir: "/app/modules/battery"}), "/app/modules/battery/rust/src"; got != want {
		t.Errorf("RustDir = %q, want %q", got, want)
	}
}

// The Swift stub of a module names every interface and says each method
// is unimplemented; the Kotlin one does it under the module's package.
func TestStubs(t *testing.T) {
	m := &Module{
		Package:    "battery",
		Name:       "Battery",
		ImportPath: "example.org/battery",
		Interfaces: []*Interface{
			{Name: "Gauge", Methods: []*Method{
				{Name: "Close", Close: true},
				{Name: "Reading", Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Reset"},
				{Name: "Check", Result: &Type{Kind: Int, Bits: 64}, Err: true},
				{Name: "Watch", Stream: 1, Result: &Type{Kind: Float, Bits: 64}},
				{Name: "Stop", Err: true},
			}},
			{Name: "Sink", ByGo: true, Methods: []*Method{{Name: "Put"}}},
			{Name: "Panel", Entry: true, MainThread: true, View: true, Methods: []*Method{
				{Name: "Close", Close: true},
				{Name: "Folds", Stream: 2, Result: &Type{Kind: String}},
				{Name: "Hold", Closer: true},
				{Name: "Stop", Err: true},
			}},
		},
	}
	sw := string(stubSwift(m))
	for _, want := range []string{
		"import Foundation",
		"final class NativeGauge: Gauge {",
		"func close() throws",
		`fatalError("Gauge.Reading is not implemented")`,
		"AsyncStream { $0.finish() }",
		"throw NativeError.unsupported",
		"@MainActor final class NativePanel: NativeView, Panel {",
		"func makePanel() throws -> any Panel { NativePanel() }",
		"AsyncThrowingStream { $0.finish(throwing: NativeError.unsupported) }",
		"NativeCloser {}",
	} {
		if !bytes.Contains([]byte(sw), []byte(want)) {
			t.Errorf("the Swift stub has no %q:\n%s", want, sw)
		}
	}
	if bytes.Contains([]byte(sw), []byte("NativeSink")) {
		t.Error("the Swift stub implements an interface Go implements")
	}

	kt := string(stubKotlin(m))
	for _, want := range []string{
		"package org.example.battery",
		"private class AndroidGauge : Gauge {",
		"override fun close() {}",
		"emptyFlow()",
		"TODO(\"Gauge.Reading is not implemented\")",
		"= throw NativeUnsupportedException()",
		"fun makePanel(): Panel = AndroidPanel(Native.activity ?: Native.context)",
		"private class AndroidPanel(context: android.content.Context) : android.view.View(context), Panel {",
		"flow { throw NativeUnsupportedException() }",
		"NativeCloser {}",
	} {
		if !bytes.Contains([]byte(kt), []byte(want)) {
			t.Errorf("the Kotlin stub has no %q:\n%s", want, kt)
		}
	}
	if bytes.Contains([]byte(kt), []byte("AndroidSink")) {
		t.Error("the Kotlin stub implements an interface Go implements")
	}
}

// The platforms of a Swift package are those its Package.swift names;
// with none it is macOS's.
func TestMinMacOS(t *testing.T) {
	dir := t.TempDir()
	write := func(src string) {
		if err := os.MkdirAll(filepath.Join(dir, "swift"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "swift", "Package.swift"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`platforms: [.macOS(.v14_2)]`)
	if got := MinMacOS(dir); got != "14.2" {
		t.Errorf("v14_2: %q", got)
	}
	write(`platforms: [.macOS("13.0")]`)
	if got := MinMacOS(dir); got != "13.0" {
		t.Errorf(`"13.0": %q`, got)
	}
	write(`platforms: [.macOS(.v12)]`)
	if got := MinMacOS(dir); got != "12" {
		t.Errorf("v12: %q", got)
	}
	write(`// no platforms`)
	if got := MinMacOS(dir); got != "" {
		t.Errorf("no platforms: %q", got)
	}
	if got := MinMacOS(filepath.Join(dir, "missing")); got != "" {
		t.Errorf("no file: %q", got)
	}
}

// The direct call of a method of numbers marshals its parameters and
// result through registers.
func TestDirect(t *testing.T) {
	m := &Module{Package: "battery", Name: "Battery"}
	g := &swiftGen{m: m, b: &bytes.Buffer{}}
	it := &Interface{Name: "Math"}
	mk := &Method{
		Name: "Add",
		Params: []*Param{
			{Name: "ok", Type: &Type{Kind: Bool}},
			{Name: "f", Type: &Type{Kind: Float, Bits: 32}},
			{Name: "d", Type: &Type{Kind: Float, Bits: 64}},
			{Name: "n", Type: &Type{Kind: Int, Bits: 64}},
		},
		Result: &Type{Kind: Bool},
	}
	g.direct(it, mk)
	s := g.b.String()
	for _, want := range []string{
		`@_cdecl("mygo_battery_Math_Add_direct")`,
		"public func _mygo_Math_Add_direct(_ obj: UInt64, _ _p0: UInt64, _ _p1: UInt64, _ _p2: UInt64, _ _p3: UInt64) -> UInt64",
		"let _o: any Math = _mygoObject(obj)",
		"_o.add(ok: _p0 != 0, f: Float(Double(bitPattern: _p1)), d: Double(bitPattern: _p2), n: Int64(truncatingIfNeeded: _p3))",
		"? 1 : 0",
	} {
		if !bytes.Contains([]byte(s), []byte(want)) {
			t.Errorf("the direct call has no %q:\n%s", want, s)
		}
	}

	// The result kinds marshal by the register's width.
	for _, c := range []struct {
		mname  string
		result *Type
		want   string
	}{
		{"Now", nil, "    _o.now()\n    return 0\n"},
		{"Half", &Type{Kind: Float, Bits: 32}, "Double(_o.half()).bitPattern"},
		{"Full", &Type{Kind: Float, Bits: 64}, "_o.full().bitPattern"},
		{"Count", &Type{Kind: Int, Bits: 64}, "UInt64(truncatingIfNeeded: _o.count())"},
	} {
		g.b.Reset()
		g.direct(it, &Method{Name: c.mname, Result: c.result})
		if !bytes.Contains(g.b.Bytes(), []byte(c.want)) {
			t.Errorf("result of %s: no %q:\n%s", c.mname, c.want, g.b.String())
		}
	}
}
