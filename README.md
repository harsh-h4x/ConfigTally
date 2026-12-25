<p align="center"><img src="assets/configtally.svg" alt="ConfigTally — local configuration drift" width="760"></p>

# ConfigTally

[![CI](https://github.com/harsh-h4x/ConfigTally/actions/workflows/ci.yml/badge.svg)](https://github.com/harsh-h4x/ConfigTally/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/harsh-h4x/ConfigTally)](https://github.com/harsh-h4x/ConfigTally/releases)
[![License](https://img.shields.io/github/license/harsh-h4x/ConfigTally)](LICENSE)

[Download releases](https://github.com/harsh-h4x/ConfigTally/releases/latest) · [Go module documentation](https://pkg.go.dev/github.com/harsh-h4x/ConfigTally) · [Discuss](https://github.com/harsh-h4x/ConfigTally/discussions)

**Make configuration changes reviewable before deployment.** ConfigTally is a standalone Go library and CLI for comparing two locally supplied JSON snapshots. It emits deterministic change paths and value types, with explicit allow/ignore rules and CI-friendly exit codes. It does not connect to any service, read environment variables, scan systems, assess targets, or write to your input files.

## Quick start

```sh
go install github.com/harsh-h4x/ConfigTally/cmd/configtally@v0.2.0
configtally -allow /application/workers -ignore /metadata examples/before.json examples/after.json
```

Download the example files from the repository. Example output:

```text
modified "/application/debug" (boolean -> boolean) [unallowed]
modified "/application/workers" (number -> number) [allowed]
added    "/features/1" (missing -> string) [unallowed]
Added: 1  Removed: 0  Modified: 2  Allowed: 1  Unallowed: 2
```

Compare arbitrary JSON snapshots that you are authorized to review. Place flags before filenames. Use `-format json` for downstream CI; this produces changes and counts. No raw values appear in reports. Object keys and paths themselves may be sensitive, so review output before sharing. For CI logs that must not include paths, use the new counts-only format:

```sh
configtally -format summary -allow /application/workers -ignore /metadata examples/before.json examples/after.json
```

Summary mode does not change policy evaluation or exit codes. It prints only the total added, removed, modified, allowed, and unallowed counts.

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | No unexpected changes (allowed changes may be present). |
| 1 | At least one unallowed change. |
| 2 | Invalid arguments, unreadable/non-regular input, invalid or excessive JSON, invalid rule, or report write error. |

### Rules

Repeat `-allow PATH` for expected changes that must remain visible and `-ignore PATH` for irrelevant subtrees. Both use RFC 6901 JSON Pointer, not globs. A parent path matches itself and descendants, never similarly named siblings; ignore takes precedence. Escape slash as `~1` and tilde as `~0`; an empty pointer names the root. A wholly added or removed subtree is one change at the subtree's root, and a narrower allow rule cannot allow that parent change. Arrays compare by index, not by object ID: inserting an element can shift later changes. Object key order is immaterial; numerically equivalent decimal representations compare equal without using floating-point arithmetic.

### Go library

```go
package main

import (
    "fmt"
    "strings"
    "github.com/harsh-h4x/ConfigTally"
)

func main() {
    report, err := configtally.Compare(
        strings.NewReader(`{"workers":4}`),
        strings.NewReader(`{"workers":6}`),
        configtally.Options{Allow: []string{"/workers"}},
    )
    if err != nil { panic(err) }
    fmt.Println(report.Modified, report.Unallowed) // 1 0
    fmt.Println(report.Summary()) // counts only
}
```

Install with `go get github.com/harsh-h4x/ConfigTally@v0.2.0`.
Requires Go 1.22+ and has no external module dependencies.

## Build and verify

```sh
go test ./...
go vet ./...
go build ./cmd/configtally
go run ./cmd/configtally -version
```

The decoder rejects malformed input, duplicate object keys, trailing JSON, invalid UTF-8, inputs over 8 MiB, nesting over 128 levels, over 200,000 value nodes and extremely large exponent magnitudes. The CLI accepts regular local files, not FIFOs, devices or symlinks. It is designed for trusted local filesystem contexts and not as a sandbox against concurrent file replacement. No network access is used during comparison. This is a semantic drift helper, not a schema validator or security scanner. It does not certify that a configuration is safe or valid for any specific application.

## Contributing

Focused fixes, documentation, test coverage, and examples using synthetic configurations are welcome. Never upload real credentials, production configuration values or private paths into issues. Use tiny reproductions, expected/actual output, and OS/Go version. Run tests, vet and formatting before submitting.

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md) for submission and disclosure guidance.

MIT licensed. Version 0.2.0 is an early release; no enterprise certification is claimed.
