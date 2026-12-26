// Package environment reads settings from environment variables with the same rules in every
// program. Surrounding spaces are ignored and an empty variable counts as missing.
//
// An invalid variable gives the default and logs one warning per process through [slog.Default],
// with its name and an example but never its text. Configure slog before the first read, so avoid
// reading variables in package-level declarations. The readers don't check ranges: a duration or
// a whole number can be negative.
//
// Callers that want an error instead can use the parsers of package settings.
package environment

import (
	"errors"
	"log/slog"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jacob2161/settings"
)

var (
	errInt   = errors.New("must be a whole number")
	errFloat = errors.New("must be a finite number")
)

// reported holds the names of invalid variables that were already logged.
var reported sync.Map

// Fallbacks are the choices for a switch whose default would be unsafe after a typo.
type Fallbacks struct {
	// Missing applies when the variable is unset or empty.
	Missing bool
	// Invalid applies when the variable is neither on nor off. Choose the side that doesn't
	// delete, share or expose anything.
	Invalid bool
}

// Bool returns an on/off variable, or fallback when it is missing or invalid.
func Bool(name string, fallback bool) bool {
	return readSetting(name, fallback, "true", settings.ParseBool)
}

// SafeBool returns an on/off variable with separate choices for a missing and an invalid one. Use
// it instead of [Bool] when the default deletes, shares or exposes something.
func SafeBool(name string, fallbacks Fallbacks) bool {
	text := strings.TrimSpace(os.Getenv(name))
	if text == "" {
		return fallbacks.Missing
	}
	enabled, err := settings.ParseBool(text)
	if err != nil {
		safeChoice := "off"
		if fallbacks.Invalid {
			safeChoice = "on"
		}
		warnOnce(name, "treating an invalid variable as "+safeChoice, "true", err)
		return fallbacks.Invalid
	}
	return enabled
}

// Duration returns a duration variable such as 72h or 7d, or fallback when it is missing or
// invalid.
func Duration(name string, fallback time.Duration) time.Duration {
	return readSetting(name, fallback, "7d", settings.ParseDuration)
}

// Size returns a variable with a number of bytes such as 512 or 32Gi, or fallback when it is
// missing or invalid.
func Size(name string, fallback int64) int64 {
	return readSetting(name, fallback, "32Gi", settings.ParseSize)
}

// Int returns a decimal whole-number variable, or fallback when it is missing or invalid.
func Int(name string, fallback int) int {
	return readSetting(name, fallback, "100", func(text string) (int, error) {
		number, err := strconv.Atoi(text)
		if err != nil {
			return 0, errInt // The error from strconv repeats the text.
		}
		return number, nil
	})
}

// Float returns a finite number such as 0.5 or 1e3, or fallback when the variable is missing or
// invalid.
func Float(name string, fallback float64) float64 {
	return readSetting(name, fallback, "0.5", func(text string) (float64, error) {
		number, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return 0, errFloat // The error from strconv repeats the text.
		}
		return number, nil
	})
}

// readSetting parses one variable and reports it when parse rejects it. The error from parse must
// not contain the text.
func readSetting[T any](
	name string, fallback T, example string, parse func(text string) (T, error),
) T {
	text := strings.TrimSpace(os.Getenv(name))
	if text == "" {
		return fallback
	}
	setting, err := parse(text)
	if err != nil {
		warnOnce(name, "using the default because a variable is invalid", example, err)
		return fallback
	}
	return setting
}

// warnOnce logs an invalid variable the first time this process reads it.
func warnOnce(name, message, example string, err error) {
	_, repeated := reported.LoadOrStore(name, true)
	if repeated {
		return
	}
	slog.Warn(message, "variable", name, "error", err, "example", example)
}
