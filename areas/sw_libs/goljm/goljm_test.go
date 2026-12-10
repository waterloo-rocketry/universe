//go:build darwin || linux || windows

package goljm

import (
	"os"
	"testing"
)

func TestLoadMissingLibrary(t *testing.T) {
	if err := load("libGoljmDoesNotExist", "libGoljmAlsoMissing"); err == nil {
		t.Fatal("load of missing libraries returned nil error")
	}
}

func TestLoadInstalledLibrary(t *testing.T) {
	requireLJM(t)
}

// requireLJM skips the test when LJM isn't installed. Set GOLJM_REQUIRE_LJM=1 to fail instead.
func requireLJM(t *testing.T) {
	t.Helper()
	if err := Load(); err != nil {
		if os.Getenv("GOLJM_REQUIRE_LJM") == "1" {
			t.Fatal(err)
		}
		t.Skip("LJM not installed:", err)
	}
}
