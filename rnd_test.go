package fixed64

import (
	"math"
	"testing"
)

func TestParseRnd(t *testing.T) {
	for in, want := range map[string][2]Money64{ // truncated, rounded
		"14.58678":  {145867, 145868},
		"14.58674":  {145867, 145867},
		"-14.58675": {-145867, -145868},
		"0.00005":   {0, 1},
		"-0.00005":  {0, -1},
		"-.00005":   {0, -1},
		"0.99995":   {9999, 10000},
		"14.5":      {145000, 145000},
		"":          {0, 0},
	} {
		if got := ParseMoney64(in); got != want[0] {
			t.Errorf("ParseMoney64(%q) = %d, want %d", in, got, want[0])
		}
		if got, err := ParseMoney64WithErrRnd(in); err != nil || got != want[1] || ParseMoney64Rnd(in) != want[1] {
			t.Errorf("ParseMoney64WithErrRnd(%q) = %d, %v; want %d", in, got, err, want[1])
		}
	}
	if got := ParsePercent64Rnd("6.405"); got != 641 {
		t.Errorf("percent: %d", got)
	}
	if got, err := ParseMoney64WithErrRnd("922337203685477.58074"); err != nil || got != math.MaxInt64 {
		t.Errorf("top of the range: %d, %v", got, err)
	}
	for _, in := range []string{"14,50", "1.2.3", "1.12345x", "922337203685477.58075", "-922337203685477.58075"} {
		if got, err := ParseMoney64WithErrRnd(in); err == nil || got != 0 {
			t.Errorf("ParseMoney64WithErrRnd(%q) = %d, want an error", in, got)
		}
	}
}

func TestFromFloat(t *testing.T) {
	for in, want := range map[float64][2]Money64{
		14.58678:    {145867, 145868},
		-14.58678:   {-145867, -145868},
		1.00005:     {10000, 10001},
		1234567.89:  {12345678900, 12345678900},
		1e-7:        {0, 0},
		0.29 * 100:  {290000, 290000}, // a constant: exact
		1e300:       {0, 0},
		math.Inf(1): {0, 0},
	} {
		if cut, rnd := Money64FromFloat(in), Money64FromFloatRnd(in); cut != want[0] || rnd != want[1] {
			t.Errorf("%v: %d and %d, want %v", in, cut, rnd, want)
		}
	}
	if Money64FromFloat(math.NaN()) != 0 || Money64FromFloatRnd(math.NaN()) != 0 {
		t.Error("NaN should give 0")
	}
	price := 0.29
	if cut, rnd := Money64FromFloat(price*100), Money64FromFloatRnd(price*100); cut != 289999 || rnd != 290000 {
		t.Errorf("a computed float: %d and %d", cut, rnd)
	}
	if Percent64FromFloat(6.409) != 640 || Percent64FromFloatRnd(6.409) != 641 {
		t.Error("percent from float")
	}
	if Money64(145867).Float64() != 14.5867 || Percent64(-640).Float64() != -6.4 {
		t.Error("Float64")
	}
}

func TestRndAndTrunc(t *testing.T) {
	for _, c := range []struct {
		in         Money64
		decimals   int
		cut, rnd   Money64
		str, strRd string
	}{
		{145867, 2, 145800, 145900, "14.58", "14.59"},
		{145867, 3, 145860, 145870, "14.586", "14.587"},
		{145867, 0, 140000, 150000, "14", "15"},
		{145867, -1, 140000, 150000, "14", "15"},
		{145867, 4, 145867, 145867, "14.5867", "14.5867"},
		{145867, 6, 145867, 145867, "14.586700", "14.586700"},
		{1250, 2, 1200, 1300, "0.12", "0.13"},
		{-1250, 2, -1200, -1300, "-0.12", "-0.13"},
		{-1249, 2, -1200, -1200, "-0.12", "-0.12"},
		{-1, 2, 0, 0, "0.00", "0.00"},
		{0, 2, 0, 0, "", ""},
		{math.MaxInt64, 2, math.MaxInt64 - 7, math.MaxInt64 - 7, "922337203685477.58", "922337203685477.58"},
	} {
		if cut, rnd := c.in.Trunc(c.decimals), c.in.Rnd(c.decimals); cut != c.cut || rnd != c.rnd {
			t.Errorf("%d to %d: Trunc %d, Rnd %d; want %d, %d", c.in, c.decimals, cut, rnd, c.cut, c.rnd)
		}
		if s, r := c.in.String(c.decimals), c.in.StringRnd(c.decimals); s != c.str || r != c.strRd {
			t.Errorf("%d to %d: String %q, StringRnd %q; want %q, %q", c.in, c.decimals, s, r, c.str, c.strRd)
		}
	}
	p := Percent64(645)
	if p.Rnd(1) != 650 || p.Trunc(1) != 640 || p.StringRnd(1) != "6.5" || p.StringRnd(0) != "6" {
		t.Error("percent")
	}
}

// What follows the last decimal kept is checked too, though it is dropped.
func TestParseRejectsBadDecimals(t *testing.T) {
	for _, in := range []string{"14.1234x", "14.12345,6", "14.1234 ", "14.1234-", ".-5", ".+5", "1.-5"} {
		if m, err := ParseMoney64WithErr(in); err == nil || m != 0 {
			t.Errorf("ParseMoney64WithErr(%q) = %d, want an error", in, m)
		}
		if p, err := ParsePercent64WithErr(in); err == nil || p != 0 {
			t.Errorf("ParsePercent64WithErr(%q) = %d, want an error", in, p)
		}
		if ParseMoney64(in) != 0 || ParseMoney64Rnd(in) != 0 {
			t.Errorf("ParseMoney64(%q) should be 0", in)
		}
	}
	for _, in := range []string{"", "-", ".", "-.", "+1.5", "14.", ".5", "14.123456"} {
		if _, err := ParseMoney64WithErr(in); err != nil {
			t.Errorf("ParseMoney64WithErr(%q): %v", in, err)
		}
	}
}
