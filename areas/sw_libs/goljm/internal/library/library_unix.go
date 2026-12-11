//go:build darwin || linux

package library

import (
	"runtime"

	"github.com/ebitengine/purego"
)

// Names lists where the LJM installer puts the library, in the order to try.
// macOS dyld doesn't search /usr/local/lib for bare names, so the installer's absolute path comes first.
var Names = map[string][]string{
	"darwin": {"/usr/local/lib/libLabJackM.dylib", "libLabJackM.dylib"},
	"linux":  {"libLabJackM.so", "/usr/local/lib/libLabJackM.so"},
}[runtime.GOOS]

func open(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

// Symbol returns the address of the function name in an opened library.
func Symbol(library uintptr, name string) (uintptr, error) {
	return purego.Dlsym(library, name)
}
