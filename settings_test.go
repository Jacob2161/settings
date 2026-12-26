package settings

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"
	"time"
)

// TestParseBool covers every spelling in several letter cases.
func TestParseBool(t *testing.T) {
	for _, test := range []struct {
		enabled bool
		texts   string
	}{
		{true, "true True TRUE tRuE 1 yes YES on On t T y Y"},
		{false, "false False FALSE 0 no NO off Off f F n N"},
	} {
		for text := range strings.FieldsSeq(test.texts) {
			enabled, err := ParseBool(text)
			if err != nil || enabled != test.enabled {
				t.Errorf("ParseBool(%q) = %t, %v, want %t", text, enabled, err, test.enabled)
			}
		}
	}
	for _, text := range []string{"", " ", " true", "true ", "flase", "2", "enabled", "01", "-1", "ye"} {
		enabled, err := ParseBool(text)
		if err == nil || enabled {
			t.Errorf("ParseBool(%q) = %t, %v, want false and an error", text, enabled, err)
		}
	}
}

// TestParseSize checks exact byte counts, rounding and the largest size.
func TestParseSize(t *testing.T) {
	for text, want := range map[string]int64{
		"0":                     0,
		"0Gi":                   0,
		"512":                   512,
		"007":                   7,
		"1k":                    1000,
		"1Ki":                   1024,
		"1M":                    1_000_000,
		"1Mi":                   1_048_576,
		"32G":                   32_000_000_000,
		"32Gi":                  34_359_738_368,
		"1T":                    1_000_000_000_000,
		"1Ti":                   1_099_511_627_776,
		"1.5Gi":                 1_610_612_736,
		".5Ki":                  512,
		"2.k":                   2000,
		"0.1":                   1,
		"0.3Ki":                 308,
		"1.0000000000001G":      1_000_000_001,
		"9223372036854775807":   math.MaxInt64,
		"8388607.99999999999Ti": 9223372036854775798,
		"8388607Ti":             8388607 * 1024 * 1024 * 1024 * 1024,
	} {
		size, err := ParseSize(text)
		if err != nil || size != want {
			t.Errorf("ParseSize(%q) = %d, %v, want %d", text, size, err, want)
		}
	}
	for _, text := range []string{
		"", " ", ".", "Gi", ".Gi", "32GB", "32GiB", "32gi", "32g", "32K", "32ki", "32B", "1e9",
		"1E9", "1E", "1P", "1Pi", "1m", "-1Gi", "+1Gi", "-0", "1/2", "1_000", "1,000", "0x10",
		"1.2.3", "32 Gi", " 32Gi", "32Gi ", "off", "٣", "9223372036854775808",
		"9223372036854775806.5G", "8388608Ti", "99999999999999999999999Ti",
	} {
		size, err := ParseSize(text)
		if err == nil || size != 0 {
			t.Errorf("ParseSize(%q) = %d, %v, want 0 and an error", text, size, err)
		}
	}
}

// TestParseDuration checks days, weeks, exact fractions and both ends of the range.
func TestParseDuration(t *testing.T) {
	const day = 24 * time.Hour
	for text, want := range map[string]time.Duration{
		"0":                      0,
		"-0":                     0,
		"0s":                     0,
		"90s":                    90 * time.Second,
		"72h":                    72 * time.Hour,
		"7d":                     7 * day,
		"2w":                     14 * day,
		"1w2d3h":                 9*day + 3*time.Hour,
		"3h1w":                   7*day + 3*time.Hour,
		"365d":                   365 * day,
		"1.5d":                   36 * time.Hour,
		".5w":                    84 * time.Hour,
		"1.s":                    time.Second,
		"1h30m":                  90 * time.Minute,
		"250ms":                  250 * time.Millisecond,
		"5us":                    5 * time.Microsecond,
		"5µs":                    5 * time.Microsecond,
		"5μs":                    5 * time.Microsecond,
		"-5m":                    -5 * time.Minute,
		"+5m":                    5 * time.Minute,
		"-1d12h":                 -36 * time.Hour,
		"0.1d":                   2*time.Hour + 24*time.Minute,
		"0.000000000000001d":     0,
		"0.3333333333333333w":    201599999999999,
		"9223372036854775807ns":  math.MaxInt64,
		"-9223372036854775808ns": math.MinInt64,
		"106751d":                106751 * day,
	} {
		length, err := ParseDuration(text)
		if err != nil || length != want {
			t.Errorf("ParseDuration(%q) = %d, %v, want %d", text, length, err, want)
		}
	}
	for _, text := range []string{
		"", " ", "-", "+", "--5m", "60", "1y", "1mo", "30 days", "30days", "7D", "2W", "1h 30m",
		" 7d", "7d ", "d", ".", ".d", "1.2.3h", "1h60", "1e3s", "1,5h", "never", "٣d",
		"9223372036854775808ns", "-9223372036854775809ns", "106752d", "99999999999999999999w",
		"106751d24h", "9223372036854775808ns9223372036854775808ns1s", "15251w", "99999w1y",
	} {
		length, err := ParseDuration(text)
		if err == nil || length != 0 {
			t.Errorf("ParseDuration(%q) = %d, %v, want 0 and an error", text, length, err)
		}
	}
}

// TestErrorsOmitText checks that no parser repeats text it rejected, at any length or cause.
func TestErrorsOmitText(t *testing.T) {
	for _, text := range []string{"hunter2-Zx9", "31337Zx9Ti", "31337313373133731337Ti", "31337313373133731337w"} {
		_, boolErr := ParseBool(text)
		_, sizeErr := ParseSize(text)
		_, durationErr := ParseDuration(text)
		for _, err := range []error{boolErr, sizeErr, durationErr} {
			if err != nil && (strings.Contains(err.Error(), "31337") || strings.Contains(err.Error(), "Zx9")) {
				t.Errorf("the error for %q repeats it: %v", text, err)
			}
		}
	}
}

// FuzzParseBool checks that accepted text ignores letter case and that both spellings exclude
// each other.
func FuzzParseBool(f *testing.F) {
	for _, text := range []string{"true", "OFF", "1", "n", "maybe", ""} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		enabled, err := ParseBool(text)
		if err != nil {
			if enabled {
				t.Fatalf("ParseBool(%q) is on with an error", text)
			}
			return
		}
		upper, err := ParseBool(strings.ToUpper(text))
		if err != nil || upper != enabled {
			t.Fatalf("ParseBool(%q) = %t, but its upper case is %t, %v", text, enabled, upper, err)
		}
	})
}

// FuzzParseSize compares accepted sizes with exact decimal arithmetic.
func FuzzParseSize(f *testing.F) {
	for _, text := range []string{"32Gi", "1.5k", "0", ".5", "9223372036854775807", "1e9", "-1"} {
		f.Add(text)
	}
	units := map[string]int64{
		"": 1, "k": 1e3, "M": 1e6, "G": 1e9, "T": 1e12, "Ki": 1 << 10, "Mi": 1 << 20, "Gi": 1 << 30, "Ti": 1 << 40,
	}
	f.Fuzz(func(t *testing.T, text string) {
		size, err := ParseSize(text)
		if err != nil {
			return
		}
		number := strings.TrimRight(text, "kKMGTi")
		exact, valid := new(big.Rat).SetString(number)
		unit, known := units[text[len(number):]]
		if !valid || !known || size < 0 {
			t.Fatalf("ParseSize(%q) = %d for malformed text", text, size)
		}
		exact.Mul(exact, new(big.Rat).SetInt64(unit))
		excess := new(big.Rat).Sub(new(big.Rat).SetInt64(size), exact)
		if excess.Sign() < 0 || excess.Cmp(big.NewRat(1, 1)) >= 0 {
			t.Fatalf("ParseSize(%q) = %d, want %s rounded up", text, size, exact.FloatString(3))
		}
	})
}

// FuzzParseDuration compares ParseDuration with the standard library, which rounds fractions through
// floating point and doesn't notice every overflow. TestParseDuration covers the limits.
func FuzzParseDuration(f *testing.F) {
	for _, text := range []string{"1h30m", "1.5h", "7d", "-2w", "0", "1w2d3h4m5.678s", "9223372036854775807ns", "60"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		length, err := ParseDuration(text)
		if errors.Is(err, errDurationLimit) {
			return
		}
		fractions := time.Duration(strings.Count(text, "."))
		want, standardErr := time.ParseDuration(text)
		if standardErr != nil {
			nearLimit := fractions > 0 && (length > math.MaxInt64-fractions || length < math.MinInt64+fractions)
			if err == nil && !nearLimit && !strings.ContainsAny(text, "dw") {
				t.Fatalf("ParseDuration(%q) = %v, but time.ParseDuration rejects it", text, length)
			}
			return
		}
		// Rounding differs by at most a nanosecond for each part with a fraction.
		difference := length - want
		if err != nil || difference < -fractions || difference > fractions {
			t.Fatalf("ParseDuration(%q) = %d, %v, want about %d", text, length, err, want)
		}
	})
}
