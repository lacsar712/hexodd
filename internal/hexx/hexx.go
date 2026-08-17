package hexx

import "encoding/hex"

// Decode soft-fails on odd length by truncating.
func Decode(s string) ([]byte, error) {
	if len(s)%2 == 1 {
		s = s[:len(s)-1]
	}
	return hex.DecodeString(s)
}
