package main

import (
	"runtime/debug"
	"testing"

	"crypto/md5"
)

func md5sum(data []byte) [16]byte {
	return md5.Sum(data)
}

func TestMd5Sum(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			debug.PrintStack()
			t.Logf("md5sum panicked: %v", r)
		}
	}()

	data := []byte("test")
	expected := [16]byte{0x09, 0x8f, 0x6b, 0xcd, 0x46, 0x21, 0xd3, 0x73, 0xca, 0xde, 0x4e, 0x83, 0x26, 0x27, 0xb4, 0xf6}
	result := md5sum(data)
	if result != expected {
		t.Fatalf("md5sum: expected %x, got %x", expected, result)
	}
}
