package shaderir_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/shader"
	"github.com/egoist/mygo/internal/shaderir"
)

// FragmentLibrary turns the fragment entry point into an ordinary function
// taking the fragment's position and the varyings, clears both entry
// points, and returns only the functions reachable from it, entry last.
func TestFragmentLibrary(t *testing.T) {
	src := `package main

func unused() float {
	return 1
}

func leaf(x float) float {
	return x + 1
}

func mid(x float) float {
	return leaf(x) * 2
}

func Vertex(position vec2) (vec4, vec2, float) {
	return vec4(position, 0, 1), position, 3
}

func Fragment(dstPos vec4, uv vec2, weight float) vec4 {
	return vec4(uv, mid(weight), dstPos.x)
}
`
	p, err := shader.Compile([]byte(src), "Vertex", "Fragment", 0)
	if err != nil {
		t.Fatal(err)
	}
	origFuncs := len(p.Funcs)
	lib, entry, funcs := p.FragmentLibrary()
	if lib == p {
		t.Fatal("FragmentLibrary returned the original program")
	}
	if p.FragmentFunc.Block == nil || p.VertexFunc.Block == nil || len(p.Funcs) != origFuncs {
		t.Error("FragmentLibrary mutated the original program")
	}
	if lib.VertexFunc.Block != nil || lib.FragmentFunc.Block != nil {
		t.Error("library kept entry points")
	}
	if entry == nil {
		t.Fatal("entry is nil")
	}
	// The entry function takes the fragment's position (vec4) followed by the
	// varyings, and returns vec4.
	wantIn := append([]shaderir.Type{{Main: shaderir.Vec4}}, p.Varyings...)
	if !slices.EqualFunc(entry.InParams, wantIn, func(a, b shaderir.Type) bool { return a.Equal(&b) }) {
		t.Errorf("entry InParams = %v, want %v", entry.InParams, wantIn)
	}
	if !entry.Return.Equal(&shaderir.Type{Main: shaderir.Vec4}) {
		t.Errorf("entry Return = %v, want vec4", entry.Return)
	}
	if entry.Block != p.FragmentFunc.Block {
		t.Error("entry Block is not the fragment block")
	}
	// Its index must not collide with any existing function.
	for _, f := range p.Funcs {
		if f.Index == entry.Index {
			t.Errorf("entry Index %d collides with an existing function", entry.Index)
		}
	}
	// Reachable functions are mid and leaf (not unused), with entry last,
	// pointing into lib.Funcs.
	if len(funcs) != 3 {
		t.Fatalf("len(funcs) = %d, want 3 (leaf, mid, entry)", len(funcs))
	}
	if funcs[len(funcs)-1] != entry {
		t.Error("entry is not last in funcs")
	}
	for _, f := range funcs {
		idx := -1
		for i := range lib.Funcs {
			if &lib.Funcs[i] == f {
				idx = i
				break
			}
		}
		if idx < 0 {
			t.Errorf("func %d does not point into lib.Funcs", f.Index)
		}
	}
	// unused (index 0) must not be reachable.
	for _, f := range funcs {
		if f.Index == 0 {
			t.Error("unreachable function 0 was included in funcs")
		}
	}

	// Without a fragment entry point, FragmentLibrary returns p unchanged.
	noFrag := &shaderir.Program{Funcs: p.Funcs}
	gotLib, gotEntry, gotFuncs := noFrag.FragmentLibrary()
	if gotLib != noFrag || gotEntry != nil || gotFuncs != nil {
		t.Errorf("without FragmentFunc: got (%v, %v, %v)", gotLib == noFrag, gotEntry, gotFuncs)
	}
}
