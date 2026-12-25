# Security

ConfigTally processes only supplied JSON readers/files. It does not access services or discover configurations itself. Paths and counts may still be sensitive; use `-format summary` or `-format json-summary` for count-only reports. Policies are user-supplied decision inputs, not automatically trusted; review them before relying on a successful comparison.

## Supported versions

The current 0.3.x series is the supported early-release line. This project provides no security certification or guaranteed response SLA.

## Reporting a vulnerability

Please avoid posting vulnerabilities or real configuration data in public issues. Use GitHub's private vulnerability report feature if enabled for this repository; otherwise ask the maintainer for a private disclosure channel without including sensitive details. Include the version, expected/actual behavior, impact, and a minimal reproduction using synthetic data. Do not test without authorization.
