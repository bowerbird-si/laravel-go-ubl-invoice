package ublinvoice

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		name     string
		number   string
		decimals *int
		want     string
	}{
		{"zero_without_scale", "0", nil, "0"},
		{"tenth_without_scale", "0.1", nil, "0.1"},
		{"trailing_zeros_without_scale", "0.1200500", nil, "0.12005"},
		{"one_at_two", "1", Ptr(2), "1.00"},
		{"digits_stay", "1.000", nil, "1"},
		{"half_away_from_zero", "1.005", Ptr(2), "1.01"},
		{"half_away_from_zero_negative", "-1.005", Ptr(2), "-1.01"},
		{"a_carry_stays_in_the_fraction", "1.015", Ptr(2), "1.02"},
		{"an_eighth_rounds_up", "0.125", Ptr(2), "0.13"},
		{"negative_zero_loses_its_sign", "-0.001", Ptr(2), "0.00"},
		{"negative_amount", "-12.345", Ptr(2), "-12.35"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			if tc.decimals == nil {
				got = FormatNumber(*dec(tc.number))
			} else {
				got = FormatNumberFixed(*dec(tc.number), *tc.decimals)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// Where PHP's float holds the digits as they were written, the text is the same. These four are the
// cases of the fixtures where it does not, and PHP prints the digits of its float.
func TestFormatNumberWherePHPsFloatDiffers(t *testing.T) {
	// The sums are made at run time: a constant expression of Go is exact.
	a, b := 0.1, 0.2
	for _, tc := range []struct {
		value    float64
		decimals *int
		php      string
		port     string
	}{
		{1e23, Ptr(2), "99999999999999991611392.00", "100000000000000000000000.00"},
		{0.1, Ptr(17), "0.10000000000000001", "0.10000000000000000"},
		{1.5e-5, nil, "0.0000", "0.000015"},
		{a + b, nil, "0.3", "0.30000000000000004"},
	} {
		value, err := DecimalFromFloat(tc.value)
		if err != nil {
			t.Fatalf("%v: %v", tc.value, err)
		}
		got := FormatNumberWith(value, NumberFormatOptions{Decimals: tc.decimals})
		if got != tc.port {
			t.Errorf("%v: got %q, want %q", tc.value, got, tc.port)
		}
	}
}

func TestFormatNumberRoundsToAPowerOfTen(t *testing.T) {
	for _, tc := range []struct {
		number   string
		decimals int
		want     string
	}{
		{"1234", -2, "1200"},
		{"1234", -3, "1000"},
		{"-1234", -2, "-1200"},
		{"12", -1, "10"},
		{"5", -1, "10"},
		{"4", -1, "0"},
		{"-4", -1, "0"},
		{"15", -1, "20"},
		{"1500", -3, "2000"},
		{"999", -1, "1000"},
		{"1234.5678", -2, "1200"},
	} {
		if got := FormatNumberFixed(*dec(tc.number), tc.decimals); got != tc.want {
			t.Errorf("%s at %d: got %q, want %q", tc.number, tc.decimals, got, tc.want)
		}
	}
}

func TestFormatNumberWithSeparators(t *testing.T) {
	// A separator given as an empty string is written as none, as number_format does in PHP. PHP's
	// answers for the eight cases are from the generated set of the differential (PHP 8.5, in the
	// pinned image).
	for _, tc := range []struct {
		number         string
		decimals       *int
		decimal, group *string
		want           string
	}{
		{"1234567.89", Ptr(2), Ptr(","), Ptr("."), "1.234.567,89"},
		{"1234567.891", Ptr(2), nil, nil, "1234567.89"},
		{"1234567.891", Ptr(2), nil, Ptr(""), "1234567.89"},
		{"1", Ptr(2), Ptr(""), Ptr(""), "100"},
		{"1234.5", Ptr(2), Ptr(""), Ptr(""), "123450"},
		{"1234567.891", Ptr(2), Ptr(""), Ptr(""), "123456789"},
		{"-1234.5678", Ptr(2), Ptr(""), Ptr(""), "-123457"},
		{"0.5", Ptr(2), Ptr(""), Ptr(""), "050"},
		{"1000", Ptr(2), Ptr(""), Ptr(""), "100000"},
		{"1000000.005", Ptr(2), Ptr(""), Ptr(""), "100000001"},
		{"0.123456789", Ptr(2), Ptr(""), Ptr(""), "012"},
	} {
		got := FormatNumberWith(*dec(tc.number), NumberFormatOptions{
			Decimals: tc.decimals, DecimalSeparator: tc.decimal, ThousandsSeparator: tc.group,
		})
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.number, got, tc.want)
		}
	}
}

func TestFormatEndpointSchemeID(t *testing.T) {
	cases := map[string]string{
		"208":                 "0208",
		"0208":                "0208",
		"9925":                "9925",
		"7":                   "0007",
		"1.5":                 "0001",
		"1e3":                 "1000",
		".5":                  "0000",
		"-5":                  "-005",
		"9223372036854775807": "9223372036854775807",
		"9223372036854775808": "9223372036854775808",
		"1e400":               "1e400",
		"EM":                  "EM",
		"":                    "",
		" 208 ":               "0208",
	}
	for in, want := range cases {
		if got := formatEndpointSchemeID(in); got != want {
			t.Errorf("formatEndpointSchemeID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDaysBetween(t *testing.T) {
	start, end := Date(2026, time.January, 10), Date(2026, time.February, 15)
	if got := daysBetween(*start, *end); got != 36 {
		t.Fatalf("got %d, want 36", got)
	}
	if got := daysBetween(*end, *start); got != 36 {
		t.Fatalf("the other way round: got %d, want 36", got)
	}
	// The days of the calendar, with the leap year rule: 2000 is a leap year and 1900 is not.
	for _, c := range []struct {
		from yearMonthDay
		to   yearMonthDay
		want int
	}{
		{yearMonthDay{2026, 1, 25}, yearMonthDay{2026, 2, 5}, 11},
		{yearMonthDay{2026, 2, 28}, yearMonthDay{2026, 7, 1}, 123},
		{yearMonthDay{2000, 1, 1}, yearMonthDay{2001, 1, 1}, 366},
		{yearMonthDay{1900, 1, 1}, yearMonthDay{1901, 1, 1}, 365},
		{yearMonthDay{1969, 12, 31}, yearMonthDay{1970, 1, 1}, 1},
	} {
		if got := daysBetween(*Date(c.from.year, time.Month(c.from.month), c.from.day), *Date(c.to.year, time.Month(c.to.month), c.to.day)); got != c.want {
			t.Errorf("%v to %v: got %d, want %d", c.from, c.to, got, c.want)
		}
	}
}

// yearMonthDay is a date of a case, as the digits are written.
type yearMonthDay struct{ year, month, day int }

func TestParseDecimal(t *testing.T) {
	for text, want := range map[string]string{
		"1.005":        "1.005",
		"+1.5":         "1.5",
		".5":           "0.5",
		"-.5":          "-0.5",
		"1.":           "1",
		"-0.000":       "0",
		" 1.5\n":       "1.5",
		"\t100.00\r\n": "100",
		"123456789012345678901234567890.123456789": "123456789012345678901234567890.123456789",
		"007":  "7",
		"0.10": "0.1",
	} {
		d, err := ParseDecimal(text)
		if err != nil || d.String() != want {
			t.Errorf("ParseDecimal(%q) = %v, %v; want %q", text, d.String(), err, want)
		}
	}
	for _, text := range []string{"", ".", "+", "-", "1e5", "NaN", "inf", "abc", "1,5", "1.2.3", "0x10", "１２", "0x1p4", "--1", "1-", "-+1", "\u00a01", "1\u00a0"} {
		if _, err := ParseDecimal(text); !errors.Is(err, ErrInvalidDecimal) {
			t.Errorf("ParseDecimal(%q): error %v, want ErrInvalidDecimal", text, err)
		}
	}
}

func TestDecimalFromFloat(t *testing.T) {
	a, b := 0.1, 0.2
	for value, want := range map[float64]string{19.99: "19.99", 1e23: "100000000000000000000000", 1.5e-5: "0.000015", a + b: "0.30000000000000004"} {
		d, err := DecimalFromFloat(value)
		if err != nil || d.String() != want {
			t.Errorf("DecimalFromFloat(%v) = %v, %v; want %q", value, d.String(), err, want)
		}
	}
	for value, want := range map[int64]string{-9223372036854775808: "-9223372036854775808", 0: "0", 9223372036854775807: "9223372036854775807"} {
		if got := DecimalFromInt64(value).String(); got != want {
			t.Errorf("DecimalFromInt64(%d) = %q, want %q", value, got, want)
		}
	}
	for _, value := range []float64{math.NaN()} {
		if _, err := DecimalFromFloat(value); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("%v: %v, want ErrInvalidNumber", value, err)
		}
	}
	for _, value := range []float64{math.Inf(1), math.Inf(-1)} {
		if _, err := DecimalFromFloat(value); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("%v: %v, want ErrInvalidNumber", value, err)
		}
	}
}

func TestDecimalCompare(t *testing.T) {
	ordered := []string{"-2", "-1.005", "-1", "-0.5", "0", "0.5", "1", "1.0000001", "10", "1000000000000000000000000"}
	for _, equal := range [][2]string{{"0", "0.00"}, {"1", "1.00"}, {"-1.5", "-1.500"}, {"007", "7"}} {
		if dec(equal[0]).Cmp(*dec(equal[1])) != 0 {
			t.Errorf("%s and %s are not equal", equal[0], equal[1])
		}
	}
	for i, smaller := range ordered {
		for j, larger := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := dec(smaller).Cmp(*dec(larger)); got != want {
				t.Errorf("%s Cmp %s = %d, want %d", smaller, larger, got, want)
			}
		}
	}
	// A Decimal holds its digits in canonical form: "1.50" is 1.5.
	if (*dec("1.25")).Scale() != 2 || (*dec("1.50")).Scale() != 1 || (*dec("1")).Scale() != 0 || (*dec("0.5")).IsNegative() || !(*dec("-0.5")).IsNegative() {
		t.Errorf("scale and sign")
	}
}

// The zero value of Decimal is 0.
func TestDecimalZeroValue(t *testing.T) {
	var d Decimal
	if !d.IsZero() || d.String() != "0" || d.Cmp(Zero()) != 0 || Zero().String() != "0" {
		t.Errorf("the zero value is not 0: %q", d.String())
	}
}

// Every formatting verb prints "Decimal" and no digit, so a log line repeats nothing of a document.
func TestDecimalFormatPrintsNoDigit(t *testing.T) {
	shown := fmt.Sprintf("%v %s %d %q %+v %x %v", *dec("19.99"), *dec("19.99"), *dec("19.99"), *dec("19.99"), *dec("19.99"), *dec("19.99"), struct{ Amount Decimal }{*dec("19.99")})
	if strings.Contains(shown, "19") || strings.Contains(shown, "99") {
		t.Fatalf("a verb printed digits: %q", shown)
	}
	if !strings.Contains(shown, "Decimal") {
		t.Fatalf("no verb named the type: %q", shown)
	}
	if errorText := fmt.Sprintf("%v", errorWithDecimal{dec("19.99")}); strings.Contains(errorText, "19.99") {
		t.Fatalf("an error printed the digits: %q", errorText)
	}
}

type errorWithDecimal struct{ amount *Decimal }

func (e errorWithDecimal) Error() string { return fmt.Sprintf("amount %v refused", *e.amount) }

func TestParseUBLDateAndTime(t *testing.T) {
	for text, want := range map[string]string{
		"2026-01-15": "2026-01-15", " 2026-01-15\n": "2026-01-15", "2026-01-15T10:30:00": "2026-01-15",
		"2026-01-15T10:30:00Z": "2026-01-15", "2026-01-15+01:00": "2026-01-15", "2026-01-15Z": "2026-01-15",
		"2026-01-15 10:30": "2026-01-15", "2024-02-29": "2024-02-29", "2026-01-15-05:00": "2026-01-15", "2026-01-15+0100": "2026-01-15",
	} {
		got, err := parseUBLDate(text)
		if err != nil || got.Format("2006-01-02") != want {
			t.Errorf("parseUBLDate(%q) = %v, %v; want %q", text, got.Format("2006-01-02"), err, want)
		}
	}
	for _, text := range []string{"", "2026-02-30", "2026-2-3", "20260115", "15-01-2026", "now", "2026-13-01", "2026-01-00", "2026-01-15T", "2026-01-15T25:00", "2026-01-15T10:30:00+01", "2026-01-15X", "0000-01-01", "2026-01-15 10:30 +01:00", "2026-01-15+1", "2026-01-15+24:00", "2026-01-15+01:60", "2026-01-15+01:0", "2026-01-15T7:05"} {
		if _, err := parseUBLDate(text); !errors.Is(err, errInvalidDate) {
			t.Errorf("parseUBLDate(%q): error %v, want errInvalidDate", text, err)
		}
	}
	for text, want := range map[string]string{"10:30:00": "10:30:00", "10:30": "10:30:00", "07:05:03": "07:05:03", "10:30:00.123Z": "10:30:00", " 10:30:00 ": "10:30:00", "10:30:00+02:00": "10:30:00", "10:30:00-0230": "10:30:00"} {
		got, err := parseUBLTime(text)
		if err != nil || got.Format("15:04:05") != want {
			t.Errorf("parseUBLTime(%q) = %v, %v; want %q", text, got.Format("15:04:05"), err, want)
		}
	}
	for _, text := range []string{"", "24:00:00", "7:5:3", "25:00:00", "10:60:00", "10:30:60", "1030", "10:30:00.", "10:30:00+0", "soon", "7:05:03", "10:30:00+02:0"} {
		if _, err := parseUBLTime(text); !errors.Is(err, errInvalidTime) {
			t.Errorf("parseUBLTime(%q): error %v, want errInvalidTime", text, err)
		}
	}
}
