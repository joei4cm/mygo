package uivet

import (
	"go/parser"
	"go/token"
	"testing"
)

// A diagnostic says where and what.
func TestDiagnosticString(t *testing.T) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "app.go", "package app\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	d := Diagnostic{Position: fs.Position(f.Package), Message: "a per-pass value"}
	if got, want := d.String(), "app.go:1:1: a per-pass value"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
