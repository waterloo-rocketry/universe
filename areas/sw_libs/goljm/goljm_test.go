//go:build darwin || linux || windows

package goljm_test

import (
	"os"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm"
)

func TestLoadTwice(t *testing.T) {
	requireLJM(t) // the first Load
	if err := goljm.Load(); err != nil {
		t.Errorf("second Load: %v", err)
	}
}

// requireLJM skips the test when LJM isn't installed. Set GOLJM_REQUIRE_LJM=1 to fail instead.
func requireLJM(t *testing.T) {
	t.Helper()
	if err := goljm.Load(); err != nil {
		if os.Getenv("GOLJM_REQUIRE_LJM") == "1" {
			t.Fatal(err)
		}
		t.Skip("LJM not installed:", err)
	}
}
