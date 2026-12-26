# Changelog

This module follows semantic versioning. Before v1, a minor version may
change the API; each such change says what callers must do.

## v0.1.0 (2026-12-26)

First release.

- `ParseBool`, `ParseSize` and `ParseDuration` read on/off values, numbers
  of bytes and durations with days and weeks.
- `flags.Apply` makes the on/off and duration flag of a Cobra program
  follow those formats, and `flags.SizeVar` registers a size flag.
