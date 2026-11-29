package nsis

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Dir is the cache's NSIS directory for the release; Executable finds
// makensis in it.
func TestDirAndExecutable(t *testing.T) {
	dir := Dir()
	if dir != "" && !strings.HasSuffix(dir, filepath.Join("mygo", "nsis-"+Release.Version)) {
		t.Errorf("Dir() = %q", dir)
	}
	// makensis.exe under Bin, or beside it.
	for _, sub := range []string{filepath.Join("Bin", "makensis.exe"), "makensis.exe"} {
		d := t.TempDir()
		p := filepath.Join(d, sub)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if got := Executable(d); got != p {
			t.Errorf("Executable with %s = %q, want %q", sub, got, p)
		}
	}
	if got := Executable(t.TempDir()); got != "" {
		t.Errorf("Executable of nothing = %q", got)
	}
}
