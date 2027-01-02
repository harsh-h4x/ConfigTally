<p align="center"><img src="assets/configtally.svg" alt="ConfigTally — local configuration drift" width="760"></p>

# ConfigTally

[![CI](https://github.com/harsh-h4x/ConfigTally/actions/workflows/ci.yml/badge.svg)](https://github.com/harsh-h4x/ConfigTally/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/harsh-h4x/ConfigTally)](https://github.com/harsh-h4x/ConfigTally/releases)
[![License](https://img.shields.io/github/license/harsh-h4x/ConfigTally)](LICENSE)

[Download releases](https://github.com/harsh-h4x/ConfigTally/releases/latest) · [Go module documentation](https://pkg.go.dev/github.com/harsh-h4x/ConfigTally) · [Discuss](https://github.com/harsh-h4x/ConfigTally/discussions)

A Go library and command-line tool for comparing two supplied JSON configuration snapshots. Reports change paths and value types with allow/ignore rules and CI exit codes. Runs locally without contacting services, scanning systems, reading environment variables or modifying inputs.

## Quick start

```sh
go install github.com/harsh-h4x/ConfigTally/cmd/configtally@v0.3.0
configtally -allow /application/workers -ignore /metadata examples/before.json examples/after.json
```

Download the example files from the repository. Example output:

```text
modified "/application/debug" (boolean -> boolean) [unallowed]
modified "/application/workers" (number -> number) [allowed]
added    "/features/1" (missing -> string) [unallowed]
Added: 1  Removed: 0  Modified: 2  Allowed: 1  Unallowed: 2
```

Compare arbitrary JSON snapshots that you are authorized to review. Place flags before filenames. Use `-format json` for downstream CI; this produces changes and counts. No raw values appear in reports. Object keys and paths themselves may be sensitive, so review output before sharing. For CI logs that must not include paths, use the counts-only format:

```sh
configtally -format summary -allow /application/workers -ignore /metadata examples/before.json examples/after.json
```

Summary mode does not change policy evaluation or exit codes. It prints only the total added, removed, modified, allowed, and unallowed counts. Use `-format json-summary` for the same path-free totals as a JSON object suitable for CI report collection.

## Captured synthetic workflow

![ConfigTally captured command output rendered as a silent terminal replay](assets/synthetic-workflow.gif)

[Static screenshot, exact commands, captured transcript and limitations](docs/synthetic-workflow.md). The animation replays captured CLI output from a local Linux x86_64 run using bundled fictional inputs; it is not a native GUI recording.

## Versioned policy files

Reuse a local JSON rule file across runs, without typing each rule again. The sample [policy](examples/policy.json) contains expected worker changes and ignores only synthetic metadata.

```sh
configtally -policy examples/policy.json -format json-summary examples/before.json examples/after.json
```

![Actual terminal-output demo with synthetic fixtures](assets/demo.gif)

The demo shows a real CLI execution; exit 1 intentionally indicates remaining unexpected changes. Policy files require numeric version 1, reject unknown and duplicate fields, and accept only arrays of JSON Pointer strings for `allow` and `ignore`. Optional CLI allow/ignore flags are combined with file rules. Review policies independently because ignored subtrees are omitted. [Full policy and migration guide](docs/POLICY.md).

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | No unexpected changes (allowed changes may be present). |
| 1 | At least one unallowed change. |
| 2 | Invalid arguments, unreadable/non-regular input, invalid or excessive JSON, invalid rule, invalid policy, or report write error. |

### Use ConfigTally as a CI gate

In a build that already produces two authorized JSON configuration snapshots,
install the pinned release and run the gate before deploying. Keep the policy
in source control and review changes to its allow and ignore rules independently
of the candidate configuration.

```sh
go install github.com/harsh-h4x/ConfigTally/cmd/configtally@v0.3.0 || exit $?

# Run with a shell that supports POSIX exit status handling.
# Capture the exit status even when the CI shell uses set -e.
: > drift-summary.json || exit 2
status=0
configtally -policy examples/policy.json -format json-summary \
  examples/before.json examples/after.json > drift-summary.json || status=$?

case "$status" in
  0) echo "Configuration drift check passed" ;;
  1) echo "Unexpected changes: review the candidate" >&2; exit 1 ;;
  2) echo "Comparison failed: check inputs or policy" >&2; exit 2 ;;
  *) echo "Command did not complete normally (exit $status)" >&2; exit "$status" ;;
esac
```

Ensure the Go binary directory (usually `$(go env GOPATH)/bin` unless
`GOBIN` is configured) is on the CI runner's PATH. Replace the example
paths with your own generated snapshot paths. The bundled example intentionally
fails the gate with exit 1: one addition, two modifications, one allowed change,
and two unexpected changes. A comparison error must never be interpreted as
a passing check. Only upload the summary artifact after a completed comparison
(exit 0 or 1); retain raw snapshots and detailed path reports in restricted
storage. This gate checks configuration drift, not whether a deployment is secure.

### Rules

Repeat `-allow PATH` for expected changes that must remain visible and `-ignore PATH` for irrelevant subtrees. Both use RFC 6901 JSON Pointer, not globs. A parent path matches itself and descendants, never similarly named siblings; ignore takes precedence. Escape slash as `~1` and tilde as `~0`; an empty pointer names the root. A wholly added or removed subtree is one change at the subtree's root, and a narrower allow rule cannot allow that parent change. Arrays compare by index, not by object ID: inserting an element can shift later changes. Object key order is immaterial; numerically equivalent decimal representations compare equal without using floating-point arithmetic.


## Safe CI usage

For CI logs that must not include configuration paths or values, use `-format summary`. It prints counts only. The default `text` format and the `json` format still include paths, so review those outputs before sharing them.

A copyable workflow step using the synthetic fixtures in this repository:

```yaml
- name: Check configuration drift
  run: |
    go install github.com/harsh-h4x/ConfigTally/cmd/configtally@v0.3.0
    configtally -format summary -allow /application/workers -ignore /metadata examples/before.json examples/after.json
```

Count-only output for those fixtures:

```text
Added: 1  Removed: 0  Modified: 2  Allowed: 1  Unallowed: 2
```

Exit codes:

- `0`: every reported change is allowed or ignored.
- `1`: at least one change is unallowed, so the CI step fails.
- `2`: an input or usage error, such as a missing file or invalid JSON.

To allow an expected change, add an `-allow` rule for its JSON Pointer path, for example `-allow /application/workers`. A parent path matches itself and its descendants, so prefer the narrowest path that covers the expected change. Use `-ignore` only for a subtree that is irrelevant to the review, such as `/metadata`.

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
    fmt.Println(report.Counts().Unallowed, report.HasUnexpectedChanges()) // 0 false
}
```

Install with `go get github.com/harsh-h4x/ConfigTally@v0.3.0`.
Requires Go 1.22+ and has no external module dependencies.

For `ReadPolicy`, `MergeOptions`, and the typed counts API, see the [library cookbook](docs/LIBRARY.md).

## Build and verify

```sh
go test ./...
go vet ./...
go build ./cmd/configtally
go run ./cmd/configtally -version
```

The decoder rejects malformed input, duplicate object keys, trailing JSON, invalid UTF-8, inputs over 8 MiB, nesting over 128 levels, over 200,000 value nodes, extremely large exponent magnitudes, JSON Pointer paths over 4,096 bytes and aggregate path metadata over 16 MiB per snapshot. Rules are capped at 256 total and 64 KiB of pointer bytes; policy documents are capped at 128 KiB. The CLI accepts regular local files, not FIFOs, devices or symlinks. It is designed for trusted local filesystem contexts and not as a sandbox against concurrent file replacement. No network access is used during comparison. This is a semantic drift helper, not a schema validator or security scanner. It does not certify that a configuration is safe or valid for any specific application.

## Contributing

Focused fixes, documentation, test coverage, and examples using synthetic configurations are welcome. Never upload real credentials, production configuration values or private paths into issues. Use tiny reproductions, expected/actual output, and OS/Go version. Run tests, vet and formatting before submitting.

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md) for submission and disclosure guidance.

MIT licensed. Version 0.3.0 is an early release; no enterprise certification is claimed.
