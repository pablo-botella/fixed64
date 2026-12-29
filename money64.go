package fixed64

// Money64 stores monetary values as int64 multiplied by 10000.
// Example: $14.00 is stored as 140000.
type Money64 int64

// ParseMoney64 converts a decimal string to Money64 (x10000).
// Invalid input is silently treated as 0. Use ParseMoney64WithErr to detect bad input.
func ParseMoney64(s string) Money64 {
	return Money64(parseFixed(s, 4))
}

// ParseMoney64WithErr converts a decimal string to Money64 (x10000), returning an
// error when the input is not a valid decimal number. The empty string and any input
// without digits ("-", ".", "-.") are valid and return 0.
func ParseMoney64WithErr(s string) (Money64, error) {
	v, err := parseFixedWithErr(s, 4)
	return Money64(v), err
}

// String returns the value as a decimal string with the given number of decimals.
// Fewer than four truncate; more than four pad with zeros.
func (m Money64) String(decimals int) string {
	if m == 0 {
		return ""
	}
	return formatFixed(int64(m), 4, decimals)
}

// Int64 returns the raw int64 value.
func (m Money64) Int64() int64 { return int64(m) }

// Abs returns the absolute value. math.MinInt64 is returned unchanged.
func (m Money64) Abs() Money64 {
	if m < 0 {
		return -m
	}
	return m
}

// IsZero returns true if the value is zero.
func (m Money64) IsZero() bool { return m == 0 }

// Neg returns the negated value. math.MinInt64 is returned unchanged.
func (m Money64) Neg() Money64 { return -m }

// ParseMoney64Rnd is ParseMoney64 rounding the decimals beyond the fourth, halves away
// from zero, instead of truncating them. Invalid input is silently treated as 0.
func ParseMoney64Rnd(s string) Money64 {
	return Money64(parseFixedRnd(s, 4))
}

// ParseMoney64WithErrRnd is ParseMoney64WithErr rounding instead of truncating.
func ParseMoney64WithErrRnd(s string) (Money64, error) {
	v, err := parseFixedRndWithErr(s, 4)
	return Money64(v), err
}

// Money64FromFloat converts a float64, truncating the decimals beyond the fourth.
// The result of a float operation may fall just short of the number expected
// (0.29*100 is 28.999999999999996): use Money64FromFloatRnd for those. NaN,
// infinities and values out of range give 0.
func Money64FromFloat(f float64) Money64 {
	return Money64(parseFixed(floatText(f), 4))
}

// Money64FromFloatRnd is Money64FromFloat rounding, halves away from zero,
// instead of truncating.
func Money64FromFloatRnd(f float64) Money64 {
	return Money64(parseFixedRnd(floatText(f), 4))
}

// Float64 returns the value as a float64: 14.5 for "14.50".
func (m Money64) Float64() float64 { return float64(m) / 10000 }

// StringRnd is String rounding, halves away from zero, instead of truncating.
// Zero is the empty string too.
func (m Money64) StringRnd(decimals int) string {
	if m == 0 {
		return ""
	}
	return formatFixed(int64(m.Rnd(decimals)), 4, decimals)
}

// Trunc returns the value with only the given number of decimals, the rest
// dropped.
func (m Money64) Trunc(decimals int) Money64 { return Money64(cutFixed(int64(m), 4, decimals)) }

// Rnd returns the value rounded to the given number of decimals, halves away
// from zero.
func (m Money64) Rnd(decimals int) Money64 { return Money64(roundFixed(int64(m), 4, decimals)) }
