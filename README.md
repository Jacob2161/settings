# settings

[![Go Reference](https://pkg.go.dev/badge/github.com/jacob2161/settings.svg)](https://pkg.go.dev/github.com/jacob2161/settings)
[![CI](https://github.com/jacob2161/settings/actions/workflows/ci.yml/badge.svg)](https://github.com/jacob2161/settings/actions/workflows/ci.yml)

One format for sizes, durations and on/off values in flags, environment variables and configuration
files.

```bash
go get github.com/jacob2161/settings
```

| Function        | Accepts                                                                               | Rejects                         |
| --------------- | ------------------------------------------------------------------------------------- | ------------------------------- |
| `ParseSize`     | `32Gi`, `32G`, `1.5Gi`, `512` (bytes)                                                 | `32GB`, `32gi`, `1e9`, `-1Gi`   |
| `ParseDuration` | `72h`, `7d`, `2w`, `1w2d3h`, `-5m`, `0`                                               | `60`, `1y`, `30 days`           |
| `ParseBool`     | `true`/`false`, `1`/`0`, `yes`/`no`, `on`/`off`, `t`/`f`, `y`/`n`, in any letter case | `flase`, `2`, `enabled`, spaces |

- `Gi` is a power of 1024 and `G` a power of 1000, as in Kubernetes. A fraction of a byte rounds up.
- A day is 24 hours and a week is 7 days. The units of `time.ParseDuration` work too.
- Errors describe the accepted format and never repeat the rejected text, which could be a
  misplaced secret.

The parsers use only the standard library.

## Environment variables

Package `environment` returns the default for a missing or invalid variable:

```go
package main

import (
	"fmt"
	"time"

	"github.com/jacob2161/settings/environment"
)

func main() {
	retention := environment.Duration("ORDERS_RETENTION", 7*24*time.Hour)
	deleteExpired := environment.SafeBool("ORDERS_DELETE_EXPIRED",
		environment.Fallbacks{Missing: true, Invalid: false})
	fmt.Println(retention, deleteExpired)
}
```

- There are readers for `Bool`, `Duration`, `Size`, `Int` and `Float`. They ignore surrounding
  spaces and treat an empty variable as missing.
- An invalid variable logs one warning per process with its name and an example, never its text.
  Warnings go to `slog.Default()`, so configure it before the first read.
- Use `SafeBool` when the default deletes, shares or exposes something, and set `Invalid` to the
  side that doesn't. A typo then can't leave the switch on.
- Check ranges yourself, because a duration or a whole number can be negative.

A bad flag stops the program with an error. A bad variable only warns, so that one typo doesn't
keep a service from starting. Use the parsers directly if you want an error instead.

## Cobra flags

`flags.Apply` changes all on/off and duration flags of a program at once, so flags are still
registered with `BoolVar` and `DurationVar`. Call it right before executing the root command.

```go
flags.SizeVar(root.Flags(), &capacity, "capacity", 32*1024*1024*1024, "how much to store")
flags.Apply(root)
err := root.Execute()
```

Flags with their own `pflag.Value` and Cobra's own `--help` and `--version` normally keep the
format they had. The error for a bad flag quotes its text, because pflag adds it, so keep secrets
out of flags.

Requires Go 1.27. Licensed under the MIT license.
