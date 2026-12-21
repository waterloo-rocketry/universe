//go:build darwin || linux || windows

// Package library finds and opens the installed LJM shared library.
package library

import "errors"

// Open opens the first of names that loads, so a fallback path can follow the usual one.
// The handle is never closed: LJM stays loaded for the life of the process.
func Open(names ...string) (uintptr, error) {
	if len(names) == 0 {
		return 0, errors.New("no library names")
	}
	var errs []error
	for _, name := range names {
		handle, err := open(name)
		if err == nil {
			return handle, nil
		}
		errs = append(errs, err)
	}
	return 0, errors.Join(errs...)
}
