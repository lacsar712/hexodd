package hexx

import "encoding/hex"

// Decode requires even-length hex.
func Decode(s string) ([]byte, error) {
	return hex.DecodeString(s)
}
