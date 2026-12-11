//go:build darwin || linux || windows

// Package goljm wraps the LabJack LJM library without cgo.
package goljm

import (
	"fmt"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/library"
)

// Load opens the installed LJM library. It returns an error if LJM is not installed.
func Load() error {
	if _, err := library.Open(library.Names...); err != nil {
		return fmt.Errorf("goljm: load LJM: %w", err)
	}
	return nil
}
