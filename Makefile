.PHONY: gotip-install test-fips140

gotip-install:
	go install golang.org/dl/gotip@latest
	gotip download

test:
	gotip test -v ./...

test-fips140:
	GODEBUG=fips140=only gotip test -v ./...
