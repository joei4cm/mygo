package update

import "testing"

// Delta finds the delta of the version asked, or none.
func TestManifestDelta(t *testing.T) {
	m := &Manifest{Deltas: []Delta{{From: "1.0", URL: "a"}, {From: "1.1", URL: "b"}}}
	if d := m.Delta("1.1"); d == nil || d.URL != "b" {
		t.Fatalf("Delta(1.1) = %v", d)
	}
	if d := m.Delta("1.2"); d != nil {
		t.Fatalf("Delta(1.2) = %v, want nil", d)
	}
	if d := (&Manifest{}).Delta("1.0"); d != nil {
		t.Fatalf("Delta of none = %v", d)
	}
}

// ManifestName is the file name of a target's manifest.
func TestManifestName(t *testing.T) {
	if got := ManifestName("darwin-arm64"); got != "update-darwin-arm64.json" {
		t.Fatalf("ManifestName = %q", got)
	}
}
