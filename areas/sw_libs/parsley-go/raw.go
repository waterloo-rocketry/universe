package parsley

import (
	"encoding/hex"
	"fmt"
)

func ParseRaw(hexStr string, maxBytes int) (Raw, error) {
	if len(hexStr) > maxBytes*2 {
		return []byte{}, fmt.Errorf("length of hex exceeds the max allowed bytes. Max bytes: %d. found: %d", maxBytes, (len(hexStr)+1)/2)
	}

	parsed, err := hex.DecodeString(hexStr)
	return parsed, err
}
