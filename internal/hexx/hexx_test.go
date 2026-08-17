package hexx_test

import (
	"testing"
	"example.com/hexodd/internal/hexx"
)

func TestOddError(t *testing.T) {
	_, err := hexx.Decode("abc")
	if err == nil {
		t.Fatal("want error for odd length")
	}
}
