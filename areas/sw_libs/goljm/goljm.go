//go:build darwin || linux || windows

// Package goljm wraps the LabJack LJM library without cgo.
package goljm

import (
	"errors"
	"fmt"
)

// Load opens the installed LJM shared library.
func Load() error {
	return load(libraryNames...)
}

// load opens the first of names that loads, so a fallback path can follow the usual one.
func load(names ...string) error {
	var errs []error
	for _, name := range names {
		// The handle is never closed: LJM stays loaded for the life of the process.
		if _, err := openLibrary(name); err != nil {
			errs = append(errs, err)
			continue
		}
		return nil
	}
	return fmt.Errorf("goljm: load LJM: %w", errors.Join(errs...))
}
