// Package headertest checks Go constants against LJM's C header, for tests.
package headertest

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/waterloo-rocketry/universe/areas/sw_libs/goljm/internal/ljmheader"
)

// Check fails t for each constant in want whose value differs from the one
// LabJackM.h gives its C name. If prefix isn't empty, it also fails for each header
// constant with that prefix that want lacks, so a constant LJM adds isn't missed.
func Check(t testing.TB, prefix string, want map[string]any) {
	t.Helper()
	constants, err := ljmheader.Constants(ljmheader.Header)
	if err != nil {
		t.Fatal(err)
	}
	header := map[string]string{}
	for _, c := range constants {
		header[c.Name] = c.Value
		if _, ok := want[c.Name]; prefix != "" && strings.HasPrefix(c.Name, prefix) && !ok {
			t.Errorf("LabJackM.h has %s = %s, which goljm lacks", c.Name, c.Value)
		}
	}
	for name, goValue := range want {
		value, ok := header[name]
		if !ok {
			t.Errorf("LabJackM.h has no %s", name)
		} else if !SameValue(value, goValue) {
			t.Errorf("%s is %v in goljm, but %s in LabJackM.h", name, goValue, value)
		}
	}
}

// SameValue reports whether goValue equals literal, a number or quoted string from the header.
func SameValue(literal string, goValue any) bool {
	v := reflect.ValueOf(goValue)
	if text, err := strconv.Unquote(literal); err == nil {
		return v.Kind() == reflect.String && v.String() == text
	}
	number, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return false
	}
	switch {
	case v.CanInt():
		return float64(v.Int()) == number
	case v.CanUint():
		return float64(v.Uint()) == number
	case v.CanFloat():
		return v.Float() == number
	}
	return false
}
