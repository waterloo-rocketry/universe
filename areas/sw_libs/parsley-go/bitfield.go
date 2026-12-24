package parsley

import (
	"fmt"
	"slices"
	"strings"
)

func decodeBitfield(bits []BitSpec, b []byte) (*Bitfield, error) {
	if len(bits) == 0 {
		return &Bitfield{Raw: 0, Set: []string{}, Unknown: 0}, nil
	}

	decoded, err := readUint(b)
	known := 0
	set := []string{}

	// early return guard.
	if err != nil || len(bits) > 64 {
		// accidentally use a garbage value is still better than accidentally use a nil and crash
		return &Bitfield{Raw: 0, Set: []string{}, Unknown: 0}, err
	}

	for i := 0; i < len(bits); i++ {
		known |= 1 << int(bits[i].Bit)
		if decoded&(1<<int(bits[i].Bit)) != 0 {
			set = append(set, bits[i].Name)
		}
	}

	bitfield := &Bitfield{Raw: decoded, Set: set, Unknown: decoded & ^uint64(known)}
	return bitfield, err
}

func encodeBitfield(bits []BitSpec, flags []string, nbytes int) ([]byte, error) {
	var raw uint64 = 0
	// early return guard
	if nbytes > 8 || len(bits) > 64 || len(flags) > 64 {
		return []byte{}, fmt.Errorf("invalid input: maximum 8 bytes and 64 flags, got %d bytes, %d flags and %d specs", nbytes, len(flags), len(bits))
	}

	for i := 0; i < len(flags); i++ {
		// a faster way here is to build a dictionary, but given that len(flags) is usually very small, just do dummy loops
		index := slices.IndexFunc(bits, func(b BitSpec) bool {
			return b.Name == flags[i]
		})
		if index == -1 {
			return []byte{}, fmt.Errorf("unknown flag: %s", flags[i])
		}
		raw |= 1 << int(bits[index].Bit)
	}

	bytes := [8]byte{}
	err := putUint(bytes[:nbytes], raw)
	return bytes[:nbytes], err
}

func (f Bitfield) Has(name string) bool {
	return slices.Contains(f.Set, name)
}

// "5V_OVER_CURR|IO_ERROR", "NOMINAL", or "IO_ERROR|UNKNOWN(0x400)"
func (f Bitfield) String() string {
	joined := strings.Join(f.Set, "|")
	if f.Unknown != 0 {
		var seperator string
		if len(joined) == 0 {
			seperator = ""
		} else {
			seperator = "|"
		}
		joined += fmt.Sprintf("%sUNKNOWN(0x%X)", seperator, f.Unknown)
	}
	if len(joined) == 0 {
		joined = "NOMINAL"
	}
	return joined
}
