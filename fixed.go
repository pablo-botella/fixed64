package fixed64

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseFixed(s string, scale int) int64 {
	n, _ := parseFixedWithErr(s, scale)
	return n
}

func parseFixedWithErr(s string, scale int) (int64, error) {
	if s == "" {
		return 0, nil
	}
	left := s
	right := ""
	dot := -1
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			if dot >= 0 {
				return 0, fmt.Errorf("invalid decimal: %q", s)
			}
			dot = i
			left = s[:i]
			right = s[i+1:]
		}
	}
	// Checked whole: the part beyond the scale is dropped below, and a sign
	// here would pass for the sign of the number (".-5").
	if strings.Trim(right, "0123456789") != "" {
		return 0, fmt.Errorf("invalid decimal: %q", s)
	}
	for len(right) < scale {
		right += "0"
	}
	right = right[:scale]
	n, err := strconv.ParseInt(left+right, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid decimal: %q", s)
	}
	return n, nil
}

// formatFixed renders v, an integer scaled by 10^scale, with the given
// number of decimals. A negative decimals counts as 0; one above scale is
// padded with zeros.
func formatFixed(v int64, scale int, decimals int) string {
	if decimals < 0 {
		decimals = 0
	}
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	s := strconv.FormatInt(v, 10)
	for len(s) < scale+1 {
		s = "0" + s
	}
	left := s[:len(s)-scale]
	right := s[len(s)-scale:]
	for len(right) < decimals {
		right += "0"
	}
	if decimals < scale {
		right = right[:decimals]
	}
	out := left
	if decimals > 0 {
		out += "." + right
	}
	// A value truncated down to zero must not keep its sign ("-0.00").
	if sign != "" && !hasNonZeroDigit(out) {
		sign = ""
	}
	return sign + out
}

// hasNonZeroDigit reports whether s contains any digit from 1 to 9.
func hasNonZeroDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '1' && s[i] <= '9' {
			return true
		}
	}
	return false
}

// parseFixedRndWithErr is parseFixedWithErr rounding the decimals beyond the
// scale, halves away from zero, instead of dropping them.
func parseFixedRndWithErr(s string, scale int) (int64, error) {
	n, err := parseFixedWithErr(s, scale)
	if err != nil {
		return 0, err
	}
	_, right, _ := strings.Cut(s, ".")
	if len(right) <= scale {
		return n, nil
	}
	if right[scale] < '5' {
		return n, nil
	}
	if s[0] == '-' {
		if n <= -math.MaxInt64 {
			return 0, fmt.Errorf("invalid decimal: %q", s)
		}
		return n - 1, nil
	}
	if n == math.MaxInt64 {
		return 0, fmt.Errorf("invalid decimal: %q", s)
	}
	return n + 1, nil
}

func parseFixedRnd(s string, scale int) int64 {
	n, _ := parseFixedRndWithErr(s, scale)
	return n
}

// floatText writes f with the fewest digits that identify it, never in
// exponential form: 1.005, not 1.00499999999999989...
func floatText(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// cutFixed drops the decimals of v, an integer scaled by 10^scale, beyond the
// given number. v keeps its scale.
func cutFixed(v int64, scale int, decimals int) int64 {
	unit := dropUnit(scale, decimals)
	return v / unit * unit
}

// roundFixed is cutFixed rounding halves away from zero. A value that would
// leave the range of an int64 is cut instead.
func roundFixed(v int64, scale int, decimals int) int64 {
	unit := dropUnit(scale, decimals)
	cut := v / unit * unit
	switch rest := v - cut; {
	case unit == 1:
	case rest >= unit/2 && cut <= math.MaxInt64-unit:
		return cut + unit
	case rest <= -unit/2 && cut >= -math.MaxInt64+unit:
		return cut - unit
	}
	return cut
}

// dropUnit is 10 to the number of decimals to drop; 1 when there are none.
func dropUnit(scale int, decimals int) int64 {
	unit := int64(1)
	for range scale - max(decimals, 0) {
		unit *= 10
	}
	return unit
}
