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

Trim the text, treat an empty variable as missing and name the variable in the warning:

```go
func retention(fallback time.Duration) time.Duration {
	text := strings.TrimSpace(os.Getenv("ORDERS_RETENTION"))
	if text == "" {
		return fallback
	}
	length, err := settings.ParseDuration(text)
	if err != nil {
		slog.Warn("using the default because the variable is invalid",
			"variable", "ORDERS_RETENTION", "error", err)
		return fallback
	}
	return length
}
```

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
