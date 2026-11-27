package parsley

import (
	"fmt"
	"slices"
	"strings"
)

func decodeBitfield(bits []BitSpec, b []byte) (Bitfield, error) {
	decoded, err := readUint(b)
	known := 0
	set := []string{}

	for i := 0; i < len(bits); i++ {
		known |= 1 << int(bits[i].Bit)
		if decoded&(1<<int(bits[i].Bit)) != 0 {
			set = append(set, bits[i].Name)
		}
	}

	bitfield := Bitfield{Raw: decoded, Set: set, Unknown: decoded & ^uint64(known)}
	return bitfield, err
}

func encodeBitfield(bits []BitSpec, flags []string, nbytes int) ([]byte, error) {
	var raw uint64 = 0

	for i := 0; i < len(flags); i++ {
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
	joined := ""
	if len(f.Set) == 0 {
		joined += "NOMINAL"
	}
	joined += strings.Join(f.Set, "|")
	if f.Unknown != 0 {
		joined += fmt.Sprintf("|UNKNOWN(0x%X)", f.Unknown)
	}
	return joined
}
