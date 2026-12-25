# Policy files and result formats

ConfigTally accepts a local JSON policy generated or reviewed by the user. It does not retrieve policies from external systems or create policies automatically.

## Version 1

```json
{
  "version": 1,
  "allow": ["/application/workers"],
  "ignore": ["/metadata"]
}
```

- `version`: required numeric value 1.
- `allow`: optional array of RFC 6901 JSON Pointer strings. Changes within a matching subtree remain visible and are counted as allowed.
- `ignore`: optional array of JSON Pointer strings. Matching subtrees are not visited.
- Empty arrays or absent rule arrays are valid. Null, unknown keys, duplicate keys, invalid UTF-8, malformed pointers and wrong field types are errors.
- Maximum policy size: 128 KiB; total rules: 256; aggregate pointer bytes: 64 KiB; per-pointer length: 4,096 bytes.
- File and CLI rules are additive. Ignore always takes precedence over allow, regardless of origin. An empty pointer matches the entire root, so use it only if deliberately intended.

For repeatable local comparisons:

```sh
configtally -policy examples/policy.json -format summary examples/before.json examples/after.json
```

The existing synthetic fixtures yield 1 added, 2 modified, 1 allowed and 2 unallowed changes. The exit status is 1. The metadata change is ignored. A rule file is itself a decision input: review it before relying on the report.

## Format comparison

| Format | Counts | Paths | Values |
| --- | --- | --- | --- |
| text | Yes | Yes, quoted | No |
| json | Yes | Yes, escaped | No |
| summary | Yes | No | No |
| json-summary | Yes | No | No |

All formats preserve evaluation and exit codes. Count-only results disclose how many changes occurred, but do not name the changed keys. They are not equivalent to full audit evidence.

## Upgrade from v0.2

Existing Go API and CLI flags remain compatible. `-format summary` and the JSON/text output structure are unchanged. Very long JSON Pointer strings, excessive aggregate path data, and large rule sets now fail early. If your inputs exceed the documented limits, compare smaller authorized snapshot subsets and ensure all parts are accounted for.

## Release bundle

The Linux and Windows release archives contain the CLI, synthetic examples, README, policy/library documentation and project artwork. The Linux maintainer can recreate them with `bash scripts/build_release.sh` using Go, GNU tar, gzip, Python 3 and sha256sum. The script refuses an existing version directory.
