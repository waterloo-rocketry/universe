//go:build darwin || linux

package goljm

import (
	"runtime"

	"github.com/ebitengine/purego"
)

// macOS dyld doesn't search /usr/local/lib for bare names, so list the installer's absolute path first.
var libraryNames = map[string][]string{
	"darwin": {"/usr/local/lib/libLabJackM.dylib", "libLabJackM.dylib"},
	"linux":  {"libLabJackM.so", "/usr/local/lib/libLabJackM.so"},
}[runtime.GOOS]

func openLibrary(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}
