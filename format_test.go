package ublinvoice

import (
	"testing"
	"time"
)

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		name     string
		number   float64
		decimals *int
		want     string
	}{
		{"zero_nil", 0.0, nil, "0"},
		{"tenth_nil", 0.1, nil, "0.1"},
		{"trailing_zeros_nil", 0.1200500, nil, "0.12005"},
		{"seven_decimals_nil", 1.2345678, nil, "1.2345678"},
		{"six_decimals_nil", 1.236789, nil, "1.236789"},
		{"round_two", 1.236789, Ptr(2), "1.24"},
		{"int_two", 1, Ptr(2), "1.00"},
		{"one_zero_nil", 1.000, nil, "1"},
		{"half_away_from_zero_pos", 1.005, Ptr(2), "1.01"},
		{"half_away_from_zero_neg", -1.005, Ptr(2), "-1.01"},
		{"negative_zero_two", -0.001, Ptr(2), "0.00"},
		{"negative_amount", -12.345, Ptr(2), "-12.35"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			if tc.decimals == nil {
				got = FormatNumber(tc.number)
			} else {
				got = FormatNumberFixed(tc.number, *tc.decimals)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFormatNumberWithSeparators(t *testing.T) {
	got := FormatNumberWith(1234567.89, NumberFormatOptions{
		Decimals:           Ptr(2),
		DecimalSeparator:   ",",
		ThousandsSeparator: ".",
	})
	if got != "1.234.567,89" {
		t.Fatalf("got %q, want %q", got, "1.234.567,89")
	}
}

func TestFormatEndpointSchemeID(t *testing.T) {
	cases := map[string]string{
		"208":  "0208",
		"0208": "0208",
		"9925": "9925",
		"7":    "0007",
		"EM":   "EM",
	}
	for in, want := range cases {
		if got := formatEndpointSchemeID(in); got != want {
			t.Errorf("formatEndpointSchemeID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPHPDateDiffDays(t *testing.T) {
	d1 := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	if got := phpDateDiffDays(d2, d1); got != 14 {
		t.Fatalf("got %d, want 14", got)
	}
	d3 := time.Date(2026, time.February, 5, 0, 0, 0, 0, time.UTC)
	if got := phpDateDiffDays(d3, d1); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
}
