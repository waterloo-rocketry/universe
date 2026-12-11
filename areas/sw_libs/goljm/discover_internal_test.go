//go:build darwin || linux || windows

package goljm

import (
	"os"
	"testing"
)

// This test replaces LJM_CleanInfo with a fake, to see which handle readInfo frees.
// It is an internal test because that call is a package variable.
func TestReadInfoCleansTheHandleWithoutAnInfoPointer(t *testing.T) {
	if err := Load(); err != nil {
		if os.Getenv("GOLJM_REQUIRE_LJM") == "1" {
			t.Fatal(err)
		}
		t.Skip("LJM not installed:", err)
	}
	saved := ljmCleanInfo
	t.Cleanup(func() { ljmCleanInfo = saved })
	var cleaned int32
	ljmCleanInfo = func(infoHandle int32) int32 {
		cleaned = infoHandle
		return 0
	}

	// LJM gave out a handle for the report but left the pointer to it nil.
	report, err := readInfo(func(infoHandle *int32, _ **byte) int32 {
		*infoHandle = 7
		return 0
	})

	if report != "" || err != nil {
		t.Errorf("readInfo = %q, %v; want %q, nil", report, err, "")
	}
	if cleaned != 7 {
		t.Errorf("CleanInfo got handle %d, want 7: the handle owns the report, so LJM keeps it", cleaned)
	}
}
