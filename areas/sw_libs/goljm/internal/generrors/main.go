// Command generrors writes errors_generated.go from the LabJackM.h in internal/ljmheader.
//
// Usage: go run ./internal/generrors OUTPUT
package main

import (
	"log"
	"os"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/errorgen"
	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/ljmheader"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: generrors OUTPUT")
	}
	constants, err := ljmheader.Constants(ljmheader.Header)
	if err != nil {
		log.Fatal(err)
	}
	source, err := errorgen.Generate(constants, ljmheader.Version)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[1], source, 0o644); err != nil {
		log.Fatal(err)
	}
}
