# ConfigTally: captured synthetic workflow

Compare synthetic JSON snapshots. One expected change; two remaining unallowed. Count-only JSON is available for CI.

![ConfigTally actual captured command output and exit statuses, rendered for readability](../assets/synthetic-workflow.png)

![Silent ConfigTally replay showing real command invocation and captured output](../assets/synthetic-workflow.gif)

[Read the exact captured transcript](synthetic-workflow.txt). The image and GIF are terminal-style renders of actual command output; the GIF is a paced silent replay, not a native GUI or realtime screen recording.

## Reproduce

Linux x86_64. Source commit: `06dac1fee26558f5becff9e9a18b579a3a495d4c`. Go 1.27.5; built from the source commit above with `go build -trimpath`.

Build with `go build -trimpath ./cmd/configtally`. The recording used a dedicated scratch directory with the binary at `../bin/configtally`. Adapt the executable path to your own installation. Run these commands from the project root:

```sh
../bin/configtally -version
../bin/configtally -policy examples/policy.json examples/before.json examples/after.json
../bin/configtally -policy examples/policy.json -format json-summary examples/before.json examples/after.json
```

The captured commands ran with the bundled synthetic examples and returned exit codes 0, 1, 1. Binary SHA-256: `437f806af70f6dbf96ebe984d4ab557d562de11a46469f92b0f8e1f4138ffd76`.

## Interpretation and limits

Exit code 1 is intentional: unexpected changes remain. Reports use paths/types; count-only mode omits paths, not the result of policy evaluation. No service was queried.

These examples are a local smoke run, not production validation or coverage guarantees.
