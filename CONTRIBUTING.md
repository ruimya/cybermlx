# Contributing

CyberMLX targets a zero-runtime-dependency experience for Apple Silicon users. Production code uses the Go standard library only.

Before opening a pull request:

```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -race ./...
go build -trimpath ./cmd/cybermlx
```

New recipes must pin immutable source and base revisions, record upstream provenance and licenses, define exact tensor counts, and include independently verified per-entry SHA-256 values. Precision variants remain experimental until they pass a full device-level conversion, hash verification, launch, and benchmark.

Do not commit weights, build products, credentials, private configuration, sessions, machine paths, real-incident data, or offensive automation.
