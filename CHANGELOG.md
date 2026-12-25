# Changelog

## 0.3.0

- Add a version-1 local JSON policy format, strict validation and Go reader API.
- Merge policy and command-line rules without changing ignore precedence.
- Add typed path-free Counts, HasUnexpectedChanges and JSON summary output.
- Bound rule count, rule bytes, encoded pointer length, and aggregate path metadata.
- Avoid per-rule suffix allocation during path matching.
- Report version-output writer failures.
- Expand regression tests, add policy fuzzing, coverage and Linux race checks in CI.
- Add synthetic policy, library cookbook, policy format guide and real CLI demo.

## 0.2.0

- Add counts-only summary format and Go Report.Summary.
- Add repository branding, contributor and security guides, issue/PR templates.

## 0.1.0

- Initial local JSON snapshot comparison, Go library and CLI.
