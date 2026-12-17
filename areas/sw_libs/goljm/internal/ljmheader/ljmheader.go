// Package ljmheader holds a copy of LJM's C header, LabJackM.h, and reads its constants.
// The error code generator and goljm's tests use it, so goljm's values match the header.
package ljmheader

import (
	"bytes"
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
)

// Version is the LJM release that LabJackM.h comes from.
// Its LJM_VERSION is this version written as major.minor×100+revision, such as 1.2304.
const Version = "1.23.4"

// Header is the contents of LabJackM.h.
//
//go:embed LabJackM.h
var Header []byte

// Constant is a name the header gives a value, such as LJM_dtT7 = 7.
type Constant struct {
	Name string
	// Value is the literal as the header writes it: a number such as -9999,
	// or a quoted string such as "-2".
	Value string
}

var (
	comment    = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)
	assignment = regexp.MustCompile(`\b(LJME?_\w+)\s*=\s*([^;,}\n]*)`)
	literal    = regexp.MustCompile(`^(-?[0-9]+(\.[0-9]+)?|"[^"]*")$`)
	define     = regexp.MustCompile(`(?m)^#define LJM_VERSION ([0-9.]+)\r?$`)
)

// Constants returns the header's LJM_ and LJME_ constants in the order it declares them.
// An alias for an earlier constant gets that constant's value. It fails on any other
// value that isn't a plain number or string, or on a name declared twice,
// so a header change it can't read doesn't silently drop a constant.
func Constants(header []byte) ([]Constant, error) {
	code := comment.ReplaceAll(header, nil)
	var constants []Constant
	values := map[string]string{}
	for _, match := range assignment.FindAllSubmatch(code, -1) {
		name, value := string(match[1]), string(bytes.TrimSpace(match[2]))
		if aliased, ok := values[value]; ok { // such as LJM_ctANY_TCP = LJM_ctANY
			value = aliased
		}
		if !literal.MatchString(value) {
			return nil, fmt.Errorf("ljmheader: %s = %q is not a number, string or earlier constant", name, value)
		}
		if _, ok := values[name]; ok {
			return nil, fmt.Errorf("ljmheader: %s is declared twice", name)
		}
		values[name] = value
		constants = append(constants, Constant{name, value})
	}
	return constants, nil
}

// HeaderVersion returns the header's LJM_VERSION in Version's form, such as "1.23.4".
func HeaderVersion(header []byte) (string, error) {
	match := define.FindSubmatch(header)
	if match == nil {
		return "", fmt.Errorf("ljmheader: no #define LJM_VERSION")
	}
	number, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil {
		return "", fmt.Errorf("ljmheader: LJM_VERSION: %w", err)
	}
	hundredths := int(number*10000 + 0.5) // 1.2304 → 12304
	return fmt.Sprintf("%d.%d.%d", hundredths/10000, hundredths/100%100, hundredths%100), nil
}
