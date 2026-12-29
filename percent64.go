package fixed64

// Percent64 stores percentage values as int64 multiplied by 100.
// Example: 6.40% is stored as 640.
type Percent64 int64

// ParsePercent64 converts a decimal string to Percent64 (x100).
// Invalid input is silently treated as 0. Use ParsePercent64WithErr to detect bad input.
func ParsePercent64(s string) Percent64 {
	return Percent64(parseFixed(s, 2))
}

// ParsePercent64WithErr converts a decimal string to Percent64 (x100), returning an
// error when the input is not a valid decimal number. The empty string and any input
// without digits ("-", ".", "-.") are valid and return 0.
func ParsePercent64WithErr(s string) (Percent64, error) {
	v, err := parseFixedWithErr(s, 2)
	return Percent64(v), err
}

// String returns the value as a decimal string with the given number of decimals.
// Fewer than two truncate; more than two pad with zeros.
func (p Percent64) String(decimals int) string {
	if p == 0 {
		return ""
	}
	return formatFixed(int64(p), 2, decimals)
}

// Int64 returns the raw int64 value.
func (p Percent64) Int64() int64 { return int64(p) }

// Abs returns the absolute value. math.MinInt64 is returned unchanged.
func (p Percent64) Abs() Percent64 {
	if p < 0 {
		return -p
	}
	return p
}

// IsZero returns true if the value is zero.
func (p Percent64) IsZero() bool { return p == 0 }

// Neg returns the negated value. math.MinInt64 is returned unchanged.
func (p Percent64) Neg() Percent64 { return -p }

// ParsePercent64Rnd is ParsePercent64 rounding the decimals beyond the second, halves away
// from zero, instead of truncating them. Invalid input is silently treated as 0.
func ParsePercent64Rnd(s string) Percent64 {
	return Percent64(parseFixedRnd(s, 2))
}

// ParsePercent64WithErrRnd is ParsePercent64WithErr rounding instead of truncating.
func ParsePercent64WithErrRnd(s string) (Percent64, error) {
	v, err := parseFixedRndWithErr(s, 2)
	return Percent64(v), err
}

// Percent64FromFloat converts a float64, truncating the decimals beyond the second.
// The result of a float operation may fall just short of the number expected
// (0.29*100 is 28.999999999999996): use Percent64FromFloatRnd for those. NaN,
// infinities and values out of range give 0.
func Percent64FromFloat(f float64) Percent64 {
	return Percent64(parseFixed(floatText(f), 2))
}

// Percent64FromFloatRnd is Percent64FromFloat rounding, halves away from zero,
// instead of truncating.
func Percent64FromFloatRnd(f float64) Percent64 {
	return Percent64(parseFixedRnd(floatText(f), 2))
}

// Float64 returns the value as a float64: 14.5 for "14.50".
func (p Percent64) Float64() float64 { return float64(p) / 100 }

// StringRnd is String rounding, halves away from zero, instead of truncating.
// Zero is the empty string too.
func (p Percent64) StringRnd(decimals int) string {
	if p == 0 {
		return ""
	}
	return formatFixed(int64(p.Rnd(decimals)), 2, decimals)
}

// Trunc returns the value with only the given number of decimals, the rest
// dropped.
func (p Percent64) Trunc(decimals int) Percent64 { return Percent64(cutFixed(int64(p), 2, decimals)) }

// Rnd returns the value rounded to the given number of decimals, halves away
// from zero.
func (p Percent64) Rnd(decimals int) Percent64 { return Percent64(roundFixed(int64(p), 2, decimals)) }
