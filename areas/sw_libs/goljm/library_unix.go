//go:build darwin || linux

package goljm

import (
	"runtime"

	"github.com/ebitengine/purego"
)

var libraryName = map[string]string{
	"darwin": "libLabJackM.dylib",
	"linux":  "libLabJackM.so",
}[runtime.GOOS]

func openLibrary(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}
