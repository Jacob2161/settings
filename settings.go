// Package settings reads the text that people write in flags, environment variables and
// configuration files. It gives sizes, durations and on/off values one format in every program.
//
// Errors describe the accepted format and never repeat the rejected text, because a misplaced
// secret could end up in a log. The parsers don't ignore surrounding spaces, but
// package environment does.
package settings

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

var (
	errOnOff         = errors.New("must be true or false")
	errSize          = errors.New("must be a number of bytes or a size such as 32Gi or 32G")
	errSizeLimit     = errors.New("must be at most 9223372036854775807 bytes")
	errDuration      = errors.New("must be a duration such as 90s, 72h, 7d or 1w2d")
	errDurationLimit = errors.New("must be a duration of at most about 106751d")
)

// sizeUnits holds two-letter units first, because Ki and the others also end in a letter.
var sizeUnits = []struct {
	suffix string
	bytes  int64
}{
	{"Ki", 1024},
	{"Mi", 1024 * 1024},
	{"Gi", 1024 * 1024 * 1024},
	{"Ti", 1024 * 1024 * 1024 * 1024},
	{"k", 1000},
	{"M", 1000 * 1000},
	{"G", 1000 * 1000 * 1000},
	{"T", 1000 * 1000 * 1000 * 1000},
}

// durationUnits spells the micro sign both ways, as [time.ParseDuration] does.
var durationUnits = map[string]time.Duration{
	"ns": time.Nanosecond,
	"us": time.Microsecond,
	"µs": time.Microsecond, // U+00B5, the micro sign
	"μs": time.Microsecond, // U+03BC, the Greek letter mu
	"ms": time.Millisecond,
	"s":  time.Second,
	"m":  time.Minute,
	"h":  time.Hour,
	"d":  24 * time.Hour,
	"w":  7 * 24 * time.Hour,
}

// ParseBool reads an on/off value. It accepts true, 1, yes, on, t and y, and false, 0, no, off,
// f and n, in any letter case.
func ParseBool(text string) (bool, error) {
	switch strings.ToLower(text) {
	case "true", "1", "yes", "on", "t", "y":
		return true, nil
	case "false", "0", "no", "off", "f", "n":
		return false, nil
	}
	return false, errOnOff
}

// ParseSize reads a number of bytes. The number can have a fraction and one of the units k, M, G
// and T, which are powers of 1000, or Ki, Mi, Gi and Ti, which are powers of 1024. Letter case
// matters. A fraction of a byte rounds up, and one with more than a million digits is rejected.
// These are Kubernetes quantities without signs, exponents and the units that make no sense for a
// size.
func ParseSize(text string) (int64, error) {
	digits, multiplier := text, int64(1)
	for _, unit := range sizeUnits {
		number, found := strings.CutSuffix(text, unit.suffix)
		if found {
			digits, multiplier = number, unit.bytes
			break
		}
	}
	// Reject the signs, exponents, separators and fractions like 1/2 that big.Rat would accept.
	foreign := strings.ContainsFunc(digits, func(r rune) bool {
		return r != '.' && (r < '0' || r > '9')
	})
	if foreign {
		return 0, errSize
	}
	size, valid := new(big.Rat).SetString(digits)
	if !valid {
		return 0, errSize
	}
	size.Mul(size, new(big.Rat).SetInt64(multiplier))
	bytes, remainder := new(big.Int).QuoRem(size.Num(), size.Denom(), new(big.Int))
	if remainder.Sign() > 0 {
		bytes.Add(bytes, big.NewInt(1))
	}
	if !bytes.IsInt64() {
		return 0, errSizeLimit
	}
	return bytes.Int64(), nil
}

// ParseDuration reads the format of [time.ParseDuration], plus d for 24 hours and w for 7 days, in
// any combination such as 1w2d3h. Months and years are rejected because their length varies.
// Each part is exact to the nanosecond, and a smaller fraction is dropped.
func ParseDuration(text string) (time.Duration, error) {
	unsigned, negative := strings.CutPrefix(text, "-")
	if !negative {
		unsigned = strings.TrimPrefix(text, "+")
	}
	if unsigned == "0" {
		return 0, nil
	}
	if unsigned == "" {
		return 0, errDuration
	}
	// The most negative duration has no positive counterpart, so the limit depends on the sign.
	limit := uint64(math.MaxInt64)
	if negative {
		limit++
	}
	var total uint64
	overflow := false
	for unsigned != "" {
		whole, afterWhole := cutDigits(unsigned)
		fraction, afterFraction := "", afterWhole
		fractionText, pointed := strings.CutPrefix(afterWhole, ".")
		if pointed {
			fraction, afterFraction = cutDigits(fractionText)
		}
		if whole == "" && fraction == "" {
			return 0, errDuration
		}
		end := strings.IndexFunc(afterFraction, func(r rune) bool {
			return r == '.' || (r >= '0' && r <= '9')
		})
		if end < 0 {
			end = len(afterFraction)
		}
		unit, known := durationUnits[afterFraction[:end]]
		if !known {
			return 0, errDuration
		}
		unsigned = afterFraction[end:]
		nanoseconds, fits := scaleDecimal(whole, fraction, uint64(unit))
		if !fits || nanoseconds > limit-total {
			// Keep reading, because text that is also malformed gets the more useful error.
			overflow = true
			continue
		}
		total += nanoseconds
	}
	if overflow {
		return 0, errDurationLimit
	}
	if negative {
		// Negating the unsigned total also covers the most negative duration.
		return time.Duration(-total), nil
	}
	return time.Duration(total), nil
}

// cutDigits splits text after its leading ASCII digits.
func cutDigits(text string) (digits, rest string) {
	end := strings.IndexFunc(text, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		return text, ""
	}
	return text[:end], text[end:]
}

// scaleDecimal multiplies the decimal number whole.fraction by unit and rounds down. It returns
// false when the product doesn't fit.
func scaleDecimal(whole, fraction string, unit uint64) (uint64, bool) {
	var count uint64
	if whole != "" {
		var err error
		count, err = strconv.ParseUint(whole, 10, 64)
		if err != nil {
			return 0, false
		}
	}
	high, product := bits.Mul64(count, unit)
	if high != 0 {
		return 0, false
	}
	// Dividing by ten once per digit, last digit first, loses nothing: each step rounds down, and
	// so does the exact quotient.
	var partial uint64
	for i := len(fraction) - 1; i >= 0; i-- {
		partial = (partial + uint64(fraction[i]-'0')*unit) / 10
	}
	scaled, carry := bits.Add64(product, partial, 0)
	return scaled, carry == 0
}
