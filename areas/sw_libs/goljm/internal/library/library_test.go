//go:build darwin || linux || windows

package library_test

import (
	"os"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/library"
)

func TestOpenFailsWithoutALoadableName(t *testing.T) {
	tests := []struct {
		name  string
		names []string
	}{
		{"no names", nil},
		{"one missing", []string{"libGoljmDoesNotExist"}},
		{"all missing", []string{"libGoljmDoesNotExist", "libGoljmAlsoMissing"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := library.Open(test.names...); err == nil {
				t.Error("Open returned nil error")
			}
		})
	}
}

func TestOpenInstalledLibrary(t *testing.T) {
	tests := []struct {
		name  string
		names []string
	}{
		{"usual names", library.Names},
		{"after a missing name", append([]string{"libGoljmDoesNotExist"}, library.Names...)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handle, err := library.Open(test.names...)
			if err != nil {
				if os.Getenv("GOLJM_REQUIRE_LJM") == "1" {
					t.Fatal(err)
				}
				t.Skip("LJM not installed:", err)
			}
			if handle == 0 {
				t.Error("Open returned a zero handle")
			}
		})
	}
}
