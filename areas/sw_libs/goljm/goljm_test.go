//go:build darwin || linux || windows

package goljm

import "testing"

func TestLoadMissingLibrary(t *testing.T) {
	if err := load("libGoljmDoesNotExist"); err == nil {
		t.Fatal("load of a missing library returned nil error")
	}
}
