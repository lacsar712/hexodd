package hexx_test

import (
	"bytes"
	"testing"

	"example.com/hexodd/internal/hexx"
)

// TestDecodeOddLengthRegress guards against the old behavior of silently
// truncating the trailing nibble of an odd-length hex string.
func TestDecodeOddLengthRegress(t *testing.T) {
	cases := []string{"a", "abc", "abcde", "1"}
	for _, in := range cases {
		in := in
		t.Run(in, func(t *testing.T) {
			got, err := hexx.Decode(in)
			if err == nil {
				t.Fatalf("Decode(%q) = %v, nil; want non-nil error", in, got)
			}
		})
	}
}

// TestDecodeEvenLength ensures valid even-length input still decodes and
// that the fix did not regress the happy path.
func TestDecodeEvenLength(t *testing.T) {
	got, err := hexx.Decode("abcdef")
	if err != nil {
		t.Fatalf("Decode(\"abcdef\") error: %v", err)
	}
	if want := []byte{0xab, 0xcd, 0xef}; !bytes.Equal(got, want) {
		t.Fatalf("Decode(\"abcdef\") = %v; want %v", got, want)
	}

	// Empty string is even-length and must decode to empty bytes, not error.
	if got, err := hexx.Decode(""); err != nil || len(got) != 0 {
		t.Fatalf("Decode(\"\") = %v, %v; want [], nil", got, err)
	}
}

// TestDecodeInvalidHex ensures non-hex characters still surface an error,
// distinct from the odd-length check.
func TestDecodeInvalidHex(t *testing.T) {
	if _, err := hexx.Decode("zz"); err == nil {
		t.Fatal("Decode(\"zz\") = _, nil; want non-nil error for invalid hex")
	}
}

// TestDecodeOddLengthDoesNotPanic confirms a short odd string returns an
// error rather than panicking on the length check.
func TestDecodeOddLengthDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Decode panicked: %v", r)
		}
	}()
	if _, err := hexx.Decode("abc"); err == nil {
		t.Fatal("want error for odd length")
	}
}
