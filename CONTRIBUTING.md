# Contributing to ConfigTally

Thanks for helping make configuration reviews clearer. Check existing issues and discussions before creating new threads.

- Use synthetic JSON snapshots and never attach production settings, tokens, credentials or private names.
- For bugs, include the version, Go/OS version, a minimal input pair, expected result, actual result, and exit status.
- For behavior changes, add a regression test and explain how they affect the deterministic report, allow/ignore rules, and CLI exit codes.
- Run `gofmt -w <changed-go-files>`, `go test ./...`, and `go vet ./...` before opening a pull request.
- Maintain a standard-library-only dependency footprint unless a strong need is discussed first.

Small, focused PRs are welcome. A maintainer may ask for clarification or changes before merging.
