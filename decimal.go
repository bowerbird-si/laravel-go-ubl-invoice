// Provenance: the rules are those of num-num/ubl-invoice v2.4.1 (MIT License), read exactly where PHP's
// floats round; the Rust and the Go port share one test table.

package ublinvoice

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// ErrInvalidDecimal is returned by ParseDecimal for text that is not an xsd:decimal.
var ErrInvalidDecimal = errors.New("ublinvoice: invalid decimal value")

// Decimal is an exact decimal number: the digits of an amount, with no binary floating point.
//
// PHP holds every amount as a float and reads it with floatval(). The port keeps the digits, so 0.1 is
// 0.1, a half rounds away from zero exactly, and an amount keeps all the digits it was given. A Decimal
// holds, parses, compares, rounds for output and formats. It does no arithmetic: the caller adds,
// multiplies and divides.
//
// The fields are not exported. Every formatting verb prints "Decimal" and no digit, so an error or a log
// line that holds a Decimal repeats nothing of a document; String gives the digits.
type Decimal struct {
	negative bool
	// The digits before the point without leading zeros, "0" for zero.
	integer string
	// The digits after the point without trailing zeros.
	fraction string
}

// decimalZero is 0, for the generator and the tests of this package.
var decimalZero = Decimal{integer: "0"}

// Zero is the decimal 0.
func Zero() Decimal {
	return Decimal{integer: "0"}
}

// ParseDecimal reads an xsd:decimal: digits with an optional sign and fraction, after XML whitespace is
// trimmed. Other text is ErrInvalidDecimal, and the error names no digit of it.
func ParseDecimal(text string) (Decimal, error) {
	text = strings.Trim(text, " \t\n\r")
	unsigned := text
	negative := false
	if len(unsigned) > 0 && (unsigned[0] == '-' || unsigned[0] == '+') {
		negative = unsigned[0] == '-'
		unsigned = unsigned[1:]
	}
	integer, fraction, _ := strings.Cut(unsigned, ".")
	if (integer == "" && fraction == "") || !digitsOnly(integer) || !digitsOnly(fraction) {
		return Decimal{}, ErrInvalidDecimal
	}
	return decimalFromDigits(negative, integer, fraction), nil
}

func digitsOnly(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func decimalFromDigits(negative bool, integer, fraction string) Decimal {
	integer = strings.TrimLeft(integer, "0")
	fraction = strings.TrimRight(fraction, "0")
	if integer == "" && fraction == "" {
		return decimalZero
	}
	if integer == "" {
		integer = "0"
	}
	return Decimal{negative: negative, integer: integer, fraction: fraction}
}

// DecimalFromInt64 converts a whole number.
func DecimalFromInt64(value int64) Decimal {
	negative := value < 0
	var magnitude uint64
	if negative {
		magnitude = uint64(-(value + 1)) + 1
	} else {
		magnitude = uint64(value)
	}
	return Decimal{negative: negative, integer: strconv.FormatUint(magnitude, 10)}
}

// DecimalFromFloat converts a float that the caller already has: it takes the shortest decimal that reads
// back as the same float. There is no conversion from a float on the way to an amount otherwise.
// NaN and the infinities are ErrInvalidNumber.
func DecimalFromFloat(value float64) (Decimal, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Decimal{}, ErrInvalidNumber
	}
	// The shortest digits that read back as the same float, plain and never with an exponent.
	d, err := ParseDecimal(strconv.FormatFloat(value, 'f', -1, 64))
	if err != nil {
		return Decimal{}, ErrInvalidNumber
	}
	return d, nil
}

// IsZero reports whether the value is 0.
func (d Decimal) IsZero() bool {
	return d.integerDigits() == "0" && d.fraction == ""
}

// IsNegative reports whether the value is below zero.
func (d Decimal) IsNegative() bool {
	return d.negative
}

// Scale is the number of digits after the point.
func (d Decimal) Scale() int {
	return len(d.fraction)
}

// Cmp compares two values: -1 when d is the smaller, 0 when they are equal, 1 when it is the larger.
func (d Decimal) Cmp(other Decimal) int {
	switch {
	case d.negative && !other.negative:
		return -1
	case !d.negative && other.negative:
		return 1
	}
	order := 0
	a, b := d.integerDigits(), other.integerDigits()
	if len(a) != len(b) {
		if len(a) < len(b) {
			order = -1
		} else {
			order = 1
		}
	} else if a != b {
		if a < b {
			order = -1
		} else {
			order = 1
		}
	} else {
		longer := len(d.fraction)
		if len(other.fraction) > longer {
			longer = len(other.fraction)
		}
		for i := range longer {
			a, b := fractionDigit(d.fraction, i), fractionDigit(other.fraction, i)
			if a != b {
				if a < b {
					order = -1
				} else {
					order = 1
				}
				break
			}
		}
	}
	if d.negative {
		order = -order
	}
	return order
}

func fractionDigit(fraction string, index int) byte {
	if index < len(fraction) {
		return fraction[index]
	}
	return '0'
}

// String gives the digits in the form of an xsd:decimal, without a leading plus, leading zeros or
// trailing fraction zeros.
func (d Decimal) String() string {
	if d.fraction == "" {
		if d.negative {
			return "-" + d.integerDigits()
		}
		return d.integerDigits()
	}
	digits := d.integerDigits() + "." + d.fraction
	if d.negative {
		return "-" + digits
	}
	return digits
}

// Format prints "Decimal" for every verb: an error or a log line repeats no digit of a document.
func (d Decimal) Format(f fmt.State, verb rune) {
	_, _ = io.WriteString(f, "Decimal")
}

// integerDigits and fractionDigits give the digits to the formatter.
func (d Decimal) integerDigits() string {
	if d.integer == "" {
		return "0"
	}
	return d.integer
}

func (d Decimal) fractionDigits() string {
	return d.fraction
}
