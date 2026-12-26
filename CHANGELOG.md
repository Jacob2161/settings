# Changelog

This module follows semantic versioning. Before v1, a minor version may
change the API; each such change says what callers must do.

## v0.2.0 (2026-12-26)

- The new package `environment` reads on/off values, durations, sizes and
  numbers from environment variables. An invalid one logs a single warning
  with its name, never its text, and gives the default. `SafeBool` takes a
  separate choice for a typo.

## v0.1.0 (2026-12-26)

First release.

- `ParseBool`, `ParseSize` and `ParseDuration` read on/off values, numbers
  of bytes and durations with days and weeks.
- `flags.Apply` makes the on/off and duration flags of a Cobra program
  follow those formats, and `flags.SizeVar` registers a size flag.
