package main

import (
	"testing"

	"crypto/des"
	"crypto/fips140"
)

func expectAllowed(t *testing.T, why string, expected bool) {
	t.Helper()
	result := isAllowed()
	if result != expected {
		t.Fatalf("%v: expected: %v, got: %v", why, expected, result)
	}
}

func isAllowed() bool {
	_, err := des.NewCipher(make([]byte, 8))
	return err == nil
}

func TestDisabled(t *testing.T) {
	expectAllowed(t, "before enforcement disabled", false)
	fips140.WithoutEnforcement(func() {
		expectAllowed(t, "inside WithoutEnforcement", true)
	})
	// make sure that bypass doesn't live on after returning
	expectAllowed(t, "after WithoutEnforcement", false)
}
