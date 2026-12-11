//go:build darwin || linux || windows

// Package goljm wraps the LabJack LJM library without cgo.
// Doc comments name the LJM function that is wrapped.
//
// LJM loads at run time. A program that never calls LJM runs without LJM installed.
//
// # Errors
//
// LJM error codes are [Error] values. LJM also returns warnings as errors (see [Error.IsWarning]).
// On a warning, a function still returns its data. Check for a warning before you discard the data.
// On other errors, assume that the data is not valid, unless the function says differently.
//
// # Concurrency
//
// LJM is thread-safe. Functions and [Device] methods are safe for concurrent use, with these exceptions:
//
//   - [Device.Close]: no other call can be using the Device.
//   - [CloseAll]: no other call can be using any Device, [Open] and [OpenS] included.
//   - Streams: call [Device.StartStream], [Device.ReadStream], [Device.StopStream] and
//     [Device.StreamBurst] from one goroutine. The stream-out methods are safe to call
//     from another goroutine while ReadStream waits.
//   - [Device.WriteRaw] and [Device.ReadRaw]: no other call can use the Device between
//     a write and the read of its response. That call could receive the response.
//   - Library configs and register constants apply to the whole process. A change
//     from one goroutine affects all Devices.
//   - Interval ids apply to the whole process. Call [CleanInterval] only after all
//     [WaitForNextInterval] calls on that id return.
//
// The generate command reads the copy of LJM's header in internal/ljmheader.
//
//go:generate go run ./internal/generrors errors_generated.go
package goljm

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/library"
)

var (
	loadMutex sync.Mutex
	loaded    atomic.Bool
)

// Load opens the installed LJM library. All functions that need LJM call it, so a call is optional.
// Use it to find a missing or old library early. After a failure, a later call tries again.
func Load() error {
	if loaded.Load() {
		return nil
	}
	loadMutex.Lock()
	defer loadMutex.Unlock()
	if loaded.Load() {
		return nil
	}
	handle, err := library.Open(library.Names...)
	if err != nil {
		return fmt.Errorf("goljm: load LJM: %w", err)
	}
	if err := bindFunctions(handle); err != nil {
		return err
	}
	loaded.Store(true)
	return nil
}

func bindFunctions(handle uintptr) error {
	for _, f := range functions {
		address, err := library.Symbol(handle, f.name)
		if err != nil {
			return fmt.Errorf("goljm: find %s (LJM too old?): %w", f.name, err)
		}
		purego.RegisterFunc(f.pointer, address)
	}
	return nil
}
