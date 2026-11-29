//go:build !windows

package update

import "testing"

// Off Windows there is no uninstall entry to refresh.
func TestRefreshUninstallEntry(t *testing.T) {
	if err := RefreshUninstallEntry(t.TempDir(), "com.example.app", "1.0"); err != nil {
		t.Fatalf("RefreshUninstallEntry = %v", err)
	}
}
