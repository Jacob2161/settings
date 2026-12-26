package environment

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// recordWarnings returns the text logged through the default logger until the test ends.
func recordWarnings(t *testing.T) *bytes.Buffer {
	t.Helper()
	reported.Clear()
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

// TestReaders gives every reader a good, padded, empty, missing and invalid variable.
func TestReaders(t *testing.T) {
	for name, reader := range map[string]struct {
		read     func(name string) any
		text     string
		want     any
		fallback any
		invalid  string
	}{
		"BOOL": {
			func(name string) any { return Bool(name, true) }, "Off", false, true, "flase",
		},
		"SAFE": {
			func(name string) any { return SafeBool(name, Fallbacks{Missing: true, Invalid: true}) },
			"n", false, true, "disabled",
		},
		"DURATION": {
			func(name string) any { return Duration(name, time.Minute) },
			"1w2d", 9 * 24 * time.Hour, time.Minute, "3600",
		},
		"SIZE": {
			func(name string) any { return Size(name, 7) }, "1.5Ki", int64(1536), int64(7), "48GB",
		},
		"INT":   {func(name string) any { return Int(name, 7) }, "-12", -12, 7, "twelve"},
		"FLOAT": {func(name string) any { return Float(name, 7) }, "0.25", 0.25, 7.0, "0,25"},
	} {
		logs := recordWarnings(t)
		variable := "EXAMPLE_" + name
		if setting := reader.read(variable + "_MISSING"); setting != reader.fallback {
			t.Errorf("%s: a missing variable gives %v, want %v", name, setting, reader.fallback)
		}
		for text, want := range map[string]any{
			reader.text:               reader.want,
			"  " + reader.text + "\n": reader.want,
			"":                        reader.fallback,
			"  ":                      reader.fallback,
		} {
			t.Setenv(variable, text)
			if setting := reader.read(variable); setting != want {
				t.Errorf("%s: %q gives %v, want %v", name, text, setting, want)
			}
		}
		if logs.Len() != 0 {
			t.Errorf("%s: valid variables logged %s", name, logs)
		}
		t.Setenv(variable, reader.invalid)
		for range 2 {
			if setting := reader.read(variable); setting != reader.fallback {
				t.Errorf("%s: %q gives %v, want %v", name, reader.invalid, setting, reader.fallback)
			}
		}
		diagnostic := logs.String()
		if strings.Count(diagnostic, "variable="+variable) != 1 || !strings.Contains(diagnostic, "example=") ||
			!strings.Contains(diagnostic, "error=\"must be ") {
			t.Errorf("%s: want one warning that names the variable, got %q", name, diagnostic)
		}
		if strings.Contains(diagnostic, reader.invalid) {
			t.Errorf("%s: the warning repeats the rejected text: %q", name, diagnostic)
		}
	}
}

// TestSafeBool keeps the choice for a typo apart from the choice for a missing variable.
func TestSafeBool(t *testing.T) {
	for name, fallbacks := range map[string]Fallbacks{
		"EXAMPLE_DELETE_ORDERS":  {Missing: true, Invalid: false},
		"EXAMPLE_PRIVATE_ORDERS": {Missing: false, Invalid: true},
	} {
		logs := recordWarnings(t)
		if SafeBool(name, fallbacks) != fallbacks.Missing {
			t.Errorf("%s is not %t when missing", name, fallbacks.Missing)
		}
		t.Setenv(name, "flase")
		if SafeBool(name, fallbacks) != fallbacks.Invalid {
			t.Errorf("%s is not %t after a typo", name, fallbacks.Invalid)
		}
		choice := "as off"
		if fallbacks.Invalid {
			choice = "as on"
		}
		if !strings.Contains(logs.String(), choice) {
			t.Errorf("%s: the warning doesn't say %q: %s", name, choice, logs)
		}
	}
}

// TestFloatLimits rejects numbers that would break later comparisons and arithmetic.
func TestFloatLimits(t *testing.T) {
	for _, text := range []string{"nan", "NaN", "inf", "-Infinity", "1e999"} {
		recordWarnings(t)
		t.Setenv("EXAMPLE_RATIO", text)
		if ratio := Float("EXAMPLE_RATIO", 0.5); ratio != 0.5 {
			t.Errorf("%q gives %v, want 0.5", text, ratio)
		}
	}
}
