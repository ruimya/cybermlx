.PHONY: build test check integration release clean

VERSION ?= dev

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X github.com/ruimya/cybermlx/internal/version.Version=$(VERSION)" \
		-o bin/cybermlx ./cmd/cybermlx

test:
	go test ./...

check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test -race ./...

integration:
	./scripts/release.sh v0.0.0-dev
	./scripts/verify-release.sh

release:
	./scripts/release.sh v$(VERSION)

clean:
	rm -rf bin dist coverage.out
