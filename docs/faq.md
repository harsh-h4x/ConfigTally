# Frequently asked questions

## What is ConfigTally?

ConfigTally is an offline tool for comparing JSON configuration and reporting drift. It is available as a Go library and a command line tool.

## Does it make network calls?

No. The project is designed for offline use, so it can run in change reviews and CI without sending configuration data to a service.

## What input does it compare?

It compares JSON configuration values and produces deterministic reports. Check the examples folder and docs/LIBRARY.md for sample inputs and library use.

## Can I use it in CI?

Yes. Run it as a check step and fail the job when drift is reported. Keep sample configuration free of secrets, or redact sensitive values before storing reports as build artefacts.

## Why is a difference reported when the files look the same?

Check for type differences such as a number compared with a string, missing keys compared with null values, and array order changes. Re-run with the smallest pair of files that still shows the difference.

## Where can I get help?

Search existing issues first. Include your Go version, the command you ran, small redacted input examples, and the report output.
