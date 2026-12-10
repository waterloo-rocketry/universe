//go:build darwin || linux || windows

// Package goljm wraps the LabJack LJM library without cgo.
package goljm

import "fmt"

// Load opens the installed LJM shared library.
func Load() error {
	return load(libraryName)
}

func load(name string) error {
	// The handle is never closed: LJM stays loaded for the life of the process.
	if _, err := openLibrary(name); err != nil {
		return fmt.Errorf("goljm: load %s: %w", name, err)
	}
	return nil
}
