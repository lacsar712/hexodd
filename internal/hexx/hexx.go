package hexx

import "encoding/hex"

// Decode returns an error for odd-length hex strings instead of
// silently truncating the last nibble.
func Decode(s string) ([]byte, error) {
	if len(s)%2 == 1 {
		return nil, hex.ErrLength
	}
	return hex.DecodeString(s)
}
