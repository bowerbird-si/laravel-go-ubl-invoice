package ublinvoice

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// NumberFormatOptions configures FormatNumberWith, matching the parameters of
// NumNum\UBL\NumberFormatter::format in PHP.
type NumberFormatOptions struct {
	// Decimals sets the fixed number of fractional digits. When nil (or zero
	// when MatchPHPZeroDecimals is true), significant fractional digits are preserved.
	Decimals *int
	// DecimalSeparator is inserted before fractional digits. Defaults to ".".
	DecimalSeparator string
	// ThousandsSeparator is inserted between groups of three integer digits. Defaults to "".
	ThousandsSeparator string
}

// FormatNumber formats a float preserving its significant fractional digits
// without trailing zeroes, matching PHP NumberFormatter::format($number).
func FormatNumber(value float64) string {
	return FormatNumberWith(value, NumberFormatOptions{})
}

// FormatNumberFixed formats a float with an exact number of decimal places
// using half-away-from-zero rounding, matching PHP NumberFormatter::format($number, $decimals).
func FormatNumberFixed(value float64, decimals int) string {
	d := decimals
	return FormatNumberWith(value, NumberFormatOptions{Decimals: &d})
}

// FormatNumberWith formats a number according to opts, matching PHP
// NumberFormatter::format($number, $decimals, $decimalSeparator, $thousandsSeparator).
func FormatNumberWith(value float64, opts NumberFormatOptions) string {
	decSep := opts.DecimalSeparator
	if decSep == "" {
		decSep = "."
	}
	thouSep := opts.ThousandsSeparator

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}

	decimals := 0
	if opts.Decimals == nil || *opts.Decimals == 0 {
		// PHP NumberFormatter::format checks `if ($decimals == null)`, which is
		// true for both null and 0, then counts significant decimals from `(string)$number`.
		decimals = countSignificantDecimals(value)
	} else if *opts.Decimals > 0 {
		decimals = *opts.Decimals
	}

	return phpNumberFormat(value, decimals, decSep, thouSep)
}

// countSignificantDecimals replicates PHP's `(string)$number` decimal counting
// in NumberFormatter::format when $decimals is null.
func countSignificantDecimals(value float64) int {
	if value == 0 {
		return 0
	}
	// PHP default precision is 14 significant digits for (string)$float.
	s := strconv.FormatFloat(value, 'g', 14, 64)
	if strings.ContainsAny(s, "eE") {
		// Expand scientific notation for small/large values to match PHP float-to-string
		// before exploding on '.'. PHP uses scientific notation below 1e-4 or >= 1e14.
		parts := strings.SplitN(strings.ToLower(s), "e", 2)
		exp, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0
		}
		if exp < -4 || exp >= 14 {
			// In PHP, `(string)1e-5` is `"1.0E-5"`; exploding on "." yields `"0E-5"` -> length 4.
			// For normal UBL numbers this path is rarely hit, but handle cleanly.
			s = strconv.FormatFloat(value, 'f', -1, 64)
		} else {
			s = strconv.FormatFloat(value, 'f', -1, 64)
		}
	}
	idx := strings.IndexByte(s, '.')
	if idx < 0 {
		return 0
	}
	frac := strings.TrimRight(s[idx+1:], "0")
	return len(frac)
}

// phpNumberFormat formats value with half-away-from-zero rounding like PHP's number_format.
func phpNumberFormat(value float64, decimals int, decSep, thouSep string) string {
	negative := math.Signbit(value)
	absVal := math.Abs(value)

	if decimals < 0 {
		decimals = 0
	}

	// Format with extra precision and perform exact decimal half-away-from-zero rounding
	// to avoid binary floating-point scaling drift (e.g., 1.005 -> 1.01, 2.345 -> 2.35).
	raw := strconv.FormatFloat(absVal, 'f', -1, 64)
	intPart, fracPart, _ := strings.Cut(raw, ".")

	intPart, fracPart = roundDecimalHalfAwayFromZero(intPart, fracPart, decimals)

	// PHP number_format drops the minus sign if the rounded representation is all zeroes.
	if negative && isAllZero(intPart) && isAllZero(fracPart) {
		negative = false
	}

	if thouSep != "" && len(intPart) > 3 {
		intPart = insertThousandsSeparator(intPart, thouSep)
	}

	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}
	b.WriteString(intPart)
	if decimals > 0 {
		b.WriteString(decSep)
		b.WriteString(fracPart)
	}
	return b.String()
}

func roundDecimalHalfAwayFromZero(intPart, fracPart string, decimals int) (string, string) {
	if len(fracPart) <= decimals {
		if decimals == 0 {
			return intPart, ""
		}
		return intPart, fracPart + strings.Repeat("0", decimals-len(fracPart))
	}

	// Digit right after the rounding position determines whether we round up (>= '5').
	roundUp := fracPart[decimals] >= '5'
	keptFrac := []byte(fracPart[:decimals])
	keptInt := []byte(intPart)

	if !roundUp {
		return string(keptInt), string(keptFrac)
	}

	carry := true
	for i := len(keptFrac) - 1; i >= 0 && carry; i-- {
		if keptFrac[i] == '9' {
			keptFrac[i] = '0'
		} else {
			keptFrac[i]++
			carry = false
		}
	}
	for i := len(keptInt) - 1; i >= 0 && carry; i-- {
		if keptInt[i] == '9' {
			keptInt[i] = '0'
		} else {
			keptInt[i]++
			carry = false
		}
	}
	if carry {
		keptInt = append([]byte{'1'}, keptInt...)
	}
	return string(keptInt), string(keptFrac)
}

func isAllZero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

func insertThousandsSeparator(intPart, sep string) string {
	n := len(intPart)
	first := n % 3
	if first == 0 {
		first = 3
	}
	var b strings.Builder
	b.WriteString(intPart[:first])
	for i := first; i < n; i += 3 {
		b.WriteString(sep)
		b.WriteString(intPart[i : i+3])
	}
	return b.String()
}

// formatPHPRawFloat formats a float64 similarly to PHP's `(string)$float` conversion
// (used by TaxSubTotal::Percent and PaymentTerms::SettlementDiscountPercent where
// PHP passes the float directly to Sabre\Xml without NumberFormatter::format).
func formatPHPRawFloat(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 14, 64)
}

// formatEndpointSchemeID reproduces PHP Party::xmlSerialize's numeric zero-padding:
// `is_numeric($s) ? sprintf('%04d', +$s) : $s`.
func formatEndpointSchemeID(schemeID string) string {
	trimmed := strings.TrimSpace(schemeID)
	if trimmed == "" {
		return schemeID
	}
	// PHP is_numeric accepts optional leading +/-, digits, optional decimal/exponent.
	if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return fmt.Sprintf("%04d", n)
	}
	if f, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return fmt.Sprintf("%04d", int64(f))
	}
	return schemeID
}

// formatDate formats t as YYYY-MM-DD (PHP's DateTime::format("Y-m-d")).
func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// formatTime formats t as HH:MM:SS (PHP's DateTime::format("H:i:s")).
func formatTime(t time.Time) string {
	return t.Format("15:04:05")
}

// phpDateDiffDays computes the day component (`%d`) of PHP's `$endDate->diff($startDate)`
// for two dates. Note that PHP's `%d` is the calendar days remainder after whole
// years and months (0..30), matching SettlementPeriod::xmlSerialize.
func phpDateDiffDays(a, b time.Time) int {
	// Normalize order so start <= end, matching DateTime::diff which always returns
	// non-negative components with an invert flag.
	start, end := a, b
	if start.After(end) {
		start, end = end, start
	}

	y1, m1, d1 := start.Date()
	y2, m2, d2 := end.Date()
	h1, min1, s1 := start.Clock()
	h2, min2, s2 := end.Clock()

	days := d2 - d1
	// If the time-of-day on end is earlier than start, borrow 1 day.
	if h2 < h1 || (h2 == h1 && (min2 < min1 || (min2 == min1 && s2 < s1))) {
		days--
	}

	if days < 0 {
		// Borrow days from the month preceding end (matching PHP timelib_diff).
		prevMonthEnd := time.Date(y2, m2, 0, 0, 0, 0, 0, time.UTC)
		days += prevMonthEnd.Day()
		// Keep y1, m1 referenced only for clarity if needed.
		_ = y1
		_ = m1
	}

	return days
}

// parseUBLDate parses an ISO-8601 / UBL date string (such as "2026-12-15",
// "2026-12-15Z", "2026-12-15+01:00", or full RFC 3339 timestamp).
func parseUBLDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: empty date", ErrInvalidDate)
	}
	layouts := []string{
		"2006-01-02",
		"2006-01-02Z07:00",
		"2006-01-02-07:00",
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: %q", ErrInvalidDate, s)
}

// parseUBLTime parses a UBL time string (such as "14:30:00", "14:30:00Z",
// "14:30:00+01:00", or "14:30:00.123456Z").
func parseUBLTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: empty time", ErrInvalidDate)
	}
	layouts := []string{
		"15:04:05",
		"15:04:05Z07:00",
		"15:04:05.999999999",
		"15:04:05.999999999Z07:00",
		"15:04",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: %q", ErrInvalidDate, s)
}
