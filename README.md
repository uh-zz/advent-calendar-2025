# advent-calendar-2025

This repository contains verification code for `FIPS 140-3 mode` introduced in Go 1.24.

# Install

To use features supported in Go 1.26, install `gotip`. (Go 1.26 has not been released in 2025/12.)

```
make gotip-install
go install golang.org/dl/gotip@latest
gotip download
Updating the go development tree...
From https://go.googlesource.com/go
 * branch            master     -> FETCH_HEAD
HEAD is now at 0d0d5c9 test/codegen: test negation with add/sub on riscv64
Building Go cmd/dist using /usr/local/go. (go1.25.0 darwin/arm64)
Building Go toolchain1 using /usr/local/go.
Building Go bootstrap cmd/go (go_bootstrap) using Go toolchain1.
Building Go toolchain2 using go_bootstrap and Go toolchain1.
Building Go toolchain3 using go_bootstrap and Go toolchain2.
Building packages and commands for darwin/arm64.
---
Installed Go for darwin/arm64 in /path/to/sdk/gotip
Installed commands in /path/to/sdk/gotip/bin
Success. You may now run 'gotip'!
```

# Getting Started

## non FIPS 140-3 mode

```
make test
gotip test -v ./...
=== RUN   TestDisabled
    fips140_go1.26_test.go:24: before enforcement disabled: expected: false, got: true
--- FAIL: TestDisabled (0.00s)
=== RUN   TestMd5Sum
--- PASS: TestMd5Sum (0.00s)
FAIL
FAIL    github.com/uh-zz/advent-calendar-2025   0.245s
FAIL
make: *** [test] Error 1
```

## FIPS 140-3 mode

```
make test-fips140
GODEBUG=fips140=only gotip test -v ./...
=== RUN   TestDisabled
--- PASS: TestDisabled (0.00s)
=== RUN   TestMd5Sum
goroutine 36 [running]:
runtime/debug.Stack()
        /path/to/sdk/gotip/src/runtime/debug/stack.go:26 +0x64
runtime/debug.PrintStack()
        /path/to/sdk/gotip/src/runtime/debug/stack.go:18 +0x1c
github.com/uh-zz/advent-calendar-2025.TestMd5Sum.func1()
        /path/to/go/src/github.com/uh-zz/advent-calendar-2025/fips140_test.go:17 +0x34
panic({0x100a0db20?, 0x100a41990?})
        /path/to/sdk/gotip/src/runtime/panic.go:860 +0x12c
crypto/md5.(*digest).checkSum(0x745d7e506e58)
        /path/to/sdk/gotip/src/crypto/md5/md5.go:177 +0xf8
crypto/md5.Sum({0x745d7e506f1c?, 0x100843800?, 0x32?})
        /path/to/sdk/gotip/src/crypto/md5/md5.go:209 +0x88
github.com/uh-zz/advent-calendar-2025.md5sum(...)
        /path/to/go/src/github.com/uh-zz/advent-calendar-2025/fips140_test.go:11
github.com/uh-zz/advent-calendar-2025.TestMd5Sum(0x745d7e572488)
        /path/to/go/src/github.com/uh-zz/advent-calendar-2025/fips140_test.go:24 +0x60
testing.tRunner(0x745d7e572488, 0x100a40388)
        /path/to/sdk/gotip/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 1
        /path/to/sdk/gotip/src/testing/testing.go:2101 +0x3c0
    fips140_test.go:18: md5sum panicked: crypto/md5: use of MD5 is not allowed in FIPS 140-only mode
--- PASS: TestMd5Sum (0.00s)
PASS
ok      github.com/uh-zz/advent-calendar-2025   0.406s
```
