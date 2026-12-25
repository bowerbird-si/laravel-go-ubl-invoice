package ublinvoice

import (
	"errors"
	"strings"
	"time"
)

// NumberFormatOptions configures FormatNumberWith, matching the parameters of
// NumNum\UBL\NumberFormatter::format in PHP.
type NumberFormatOptions struct {
	// Decimals is the number of digits after the point. Nil or 0 keeps the digits the value has;
	// a negative count rounds to a power of ten.
	Decimals *int
	// DecimalSeparator is written before the fraction digits. Nil is PHP's default, ".". A pointer
	// to an empty string writes no separator, as number_format does in PHP: 1 at two places is "100".
	DecimalSeparator *string
	// ThousandsSeparator is written between groups of three integer digits. Nil is PHP's default,
	// which is none.
	ThousandsSeparator *string
}

// FormatNumber writes the digits the value has, without trailing zeros.
//
// PHP's NumberFormatter::format($number) prints a float and gives the same text wherever the float
// holds the digits as they were written. Where it does not, it prints the digits of its float:
// format(1.5e-5) is 0.0000 there and 0.000015 here.
func FormatNumber(value Decimal) string {
	return FormatNumberWith(value, NumberFormatOptions{})
}

// FormatNumberFixed writes the value with decimals digits after the point. A half rounds away from zero
// exactly: 1.005 at two places is 1.01.
func FormatNumberFixed(value Decimal, decimals int) string {
	d := decimals
	return FormatNumberWith(value, NumberFormatOptions{Decimals: &d})
}

// FormatNumberWith writes a number as PHP's NumberFormatter::format does: with a fixed number of
// digits after the point, or without one the digits the value has; a negative count rounds to a power
// of ten. The separators go around the fraction and between groups of three integer digits; a
// separator that is not given is PHP's default.
func FormatNumberWith(value Decimal, opts NumberFormatOptions) string {
	decSep, thousandsSep := ".", ""
	if opts.DecimalSeparator != nil {
		decSep = *opts.DecimalSeparator
	}
	if opts.ThousandsSeparator != nil {
		thousandsSep = *opts.ThousandsSeparator
	}
	if opts.Decimals == nil || *opts.Decimals == 0 {
		// PHP's `$decimals == null` holds for null and for 0: the digits of the value stay.
		return formatRounded(value, value.Scale(), decSep, thousandsSep)
	}
	if *opts.Decimals < 0 {
		return formatToTens(value, -*opts.Decimals, thousandsSep)
	}
	return formatRounded(value, *opts.Decimals, decSep, thousandsSep)
}

func formatRounded(value Decimal, decimals int, decimalSeparator, thousandsSeparator string) string {
	integer, fraction, negative := roundedDigits(value, decimals)
	out := grouped(integer, negative, thousandsSeparator)
	if decimals > 0 {
		out += decimalSeparator + fraction
	}
	return out
}

// formatToTens rounds to a power of ten: the value has no fraction any more and ends with zeros.
func formatToTens(value Decimal, places int, thousandsSeparator string) string {
	// Zeros in front leave one digit when the value has fewer digits than the power of ten.
	digits := make([]byte, places+1, places+1+len(value.integerDigits()))
	for i := range digits {
		digits[i] = '0'
	}
	digits = append(digits, value.integerDigits()...)
	cut := len(digits) - places
	roundUp := false
	if cut < len(digits) {
		roundUp = digits[cut] >= '5'
	} else if value.fraction != "" {
		roundUp = value.fraction[0] >= '5'
	}
	digits = digits[:cut]
	if roundUp {
		digits = increment(digits)
	}
	for len(digits) > 1 && digits[0] == '0' {
		digits = digits[1:]
	}
	if strings.Trim(string(digits), "0") == "" {
		// A value that rounds to zero is 0, without the zeros of the power of ten.
		digits = digits[:1]
	} else {
		for range places {
			digits = append(digits, '0')
		}
	}
	return grouped(string(digits), value.negative && strings.Trim(string(digits), "0") != "", thousandsSeparator)
}

// roundedDigits gives the digits of the value before and after the point once it is rounded to decimals
// places, half away from zero, and whether the result is negative: a value that rounds to zero is not.
func roundedDigits(value Decimal, decimals int) (string, string, bool) {
	fraction := value.fraction
	kept, roundUp := fraction, false
	if len(fraction) >= decimals {
		kept = fraction[:decimals]
		roundUp = len(fraction) > decimals && fraction[decimals] >= '5'
	}
	// The digits before the point and those that stay after it form one whole number, so that rounding
	// 1.005 up carries into the second decimal place and not into the integer part.
	digits := make([]byte, 0, len(value.integerDigits())+max(decimals, len(kept)))
	digits = append(digits, value.integerDigits()...)
	digits = append(digits, kept...)
	if roundUp {
		digits = increment(digits)
	}
	// A value that has fewer digits after the point than asked for is padded, never rounded up.
	for range max(decimals-len(kept), 0) {
		digits = append(digits, '0')
	}
	nonZero := strings.ContainsFunc(string(digits), func(r rune) bool { return r != '0' })
	return string(digits[:len(digits)-decimals]), string(digits[len(digits)-decimals:]), value.negative && nonZero
}

// increment adds one to the digits of a whole number.
func increment(digits []byte) []byte {
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] == '9' {
			digits[i] = '0'
			continue
		}
		digits[i]++
		return digits
	}
	return append([]byte{'1'}, digits...)
}

// grouped writes the digits of a whole number with the separator between groups of three.
func grouped(integer string, negative bool, thousandsSeparator string) string {
	var out strings.Builder
	out.Grow(len(integer) + len(integer)/3*len(thousandsSeparator) + 1)
	if negative {
		out.WriteByte('-')
	}
	length := len(integer)
	for index := range length {
		if index > 0 && (length-index)%3 == 0 {
			out.WriteString(thousandsSeparator)
		}
		out.WriteByte(integer[index])
	}
	return out.String()
}

var (
	errInvalidDate = errors.New("invalid date: expected YYYY-MM-DD, optionally with a time or a UTC offset")
	errInvalidTime = errors.New("invalid time: expected HH:MM or HH:MM:SS, optionally with a UTC offset")
)

// parseUBLDate reads YYYY-MM-DD, optionally with a time or a UTC offset, strictly. PHP's parser rolls
// an impossible date over to the next month and takes a date in other spellings.
func parseUBLDate(input string) (time.Time, error) {
	trimmed := strings.Trim(input, " \t\n\r\x0b\x0c")
	b := []byte(trimmed)
	if len(b) < 10 || b[4] != '-' || b[7] != '-' {
		return time.Time{}, errInvalidDate
	}
	year, ok := asciiDigits(b[:4])
	if !ok {
		return time.Time{}, errInvalidDate
	}
	month, ok := asciiDigits(b[5:7])
	if !ok {
		return time.Time{}, errInvalidDate
	}
	day, ok := asciiDigits(b[8:10])
	if !ok {
		return time.Time{}, errInvalidDate
	}
	// What follows the date is nothing, a time, or a UTC offset.
	if rest := trimmed[10:]; rest != "" {
		switch rest[0] {
		case 'T', 't', ' ':
			_, _, _, after, ok := parseClock(rest[1:])
			if !ok || !zoneIsComplete(after) {
				return time.Time{}, errInvalidDate
			}
		default:
			after, ok := parseZone(rest)
			if !ok || after != "" {
				return time.Time{}, errInvalidDate
			}
		}
	}
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || day > daysInMonth(year, time.Month(month)) {
		return time.Time{}, errInvalidDate
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
}

// parseUBLTime reads HH:MM or HH:MM:SS, optionally with a UTC offset, strictly. 24:00:00 and a time
// without leading zeros are refused, where PHP reads them.
func parseUBLTime(input string) (time.Time, error) {
	trimmed := strings.Trim(input, " \t\n\r\x0b\x0c")
	hour, minute, second, after, ok := parseClock(trimmed)
	if !ok || !zoneIsComplete(after) {
		return time.Time{}, errInvalidTime
	}
	return time.Date(1970, time.January, 1, hour, minute, second, 0, time.UTC), nil
}

func asciiDigits(b []byte) (int, bool) {
	value := 0
	if len(b) == 0 {
		return 0, false
	}
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		value = value*10 + int(c-'0')
	}
	return value, true
}

// parseClock reads HH:MM, with optional seconds and fraction of a second, and gives what follows.
func parseClock(input string) (hour, minute, second int, after string, ok bool) {
	b := []byte(input)
	if len(b) < 5 || b[2] != ':' {
		return 0, 0, 0, "", false
	}
	if hour, ok = asciiDigits(b[:2]); !ok || hour > 23 {
		return 0, 0, 0, "", false
	}
	if minute, ok = asciiDigits(b[3:5]); !ok || minute > 59 {
		return 0, 0, 0, "", false
	}
	after = input[5:]
	if strings.HasPrefix(after, ":") {
		seconds := after[1:]
		if len(seconds) < 2 {
			return 0, 0, 0, "", false
		}
		if second, ok = asciiDigits([]byte(seconds[:2])); !ok || second > 59 {
			return 0, 0, 0, "", false
		}
		after = seconds[2:]
		if strings.HasPrefix(after, ".") {
			digits := 0
			for digits+1 < len(after) && after[1+digits] >= '0' && after[1+digits] <= '9' {
				digits++
			}
			if digits == 0 {
				return 0, 0, 0, "", false
			}
			after = after[1+digits:]
		}
	}
	return hour, minute, second, after, true
}

// zoneIsComplete reports whether a zone ends the text.
func zoneIsComplete(after string) bool {
	if after == "" {
		return true
	}
	rest, ok := parseZone(after)
	return ok && rest == ""
}

// parseZone reads Z or a UTC offset, and gives what follows.
func parseZone(input string) (string, bool) {
	b := []byte(input)
	if len(b) == 0 {
		return "", false
	}
	switch b[0] {
	case 'Z', 'z':
		return input[1:], true
	case '+', '-':
		if len(b) < 4 {
			return "", false
		}
		hours, ok := asciiDigits(b[1:3])
		if !ok || hours > 23 {
			return "", false
		}
		// +HHMM, or +HH:MM.
		rest := 5
		if b[3] == ':' {
			rest = 6
		}
		if len(b) < rest {
			return "", false
		}
		var minutes int
		if b[3] == ':' {
			minutes, ok = asciiDigits(b[4:6])
		} else {
			minutes, ok = asciiDigits(b[3:5])
		}
		if !ok || minutes > 59 {
			return "", false
		}
		return input[rest:], true
	}
	return "", false
}

func daysInMonth(year int, month time.Month) int {
	switch month {
	case time.January, time.March, time.May, time.July, time.August, time.October, time.December:
		return 31
	case time.April, time.June, time.September, time.November:
		return 30
	case time.February:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	}
	return 0
}
