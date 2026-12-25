// Provenance: RFC 4648 base64 for UBL embedded attachments.

package ublinvoice

import (
	"encoding/base64"
	"errors"
	"fmt"
)

// ErrInvalidBase64 is wrapped by the error for attachment text that is not base64.
var ErrInvalidBase64 = errors.New("ublinvoice: invalid base64 data")

type invalidBase64Error struct {
	reason string
}

func (e *invalidBase64Error) Error() string {
	return fmt.Sprintf("ublinvoice: invalid base64 data: %s", e.reason)
}

func (e *invalidBase64Error) Unwrap() error {
	return ErrInvalidBase64
}

// encodeBase64 gives the base64 text of the bytes, as RFC 4648 with padding.
func encodeBase64(input []byte) string {
	return base64.StdEncoding.EncodeToString(input)
}

// decodeBase64 reads base64 text with padding, as RFC 4648: spaces, tabs, line feeds and carriage
// returns are skipped. Other text is ErrInvalidBase64. An error names the reason, never the text.
func decodeBase64(input string) ([]byte, error) {
	var out []byte
	var quad [4]byte
	count := 0
	seenPadding := false
	invalid := func(reason string) error { return &invalidBase64Error{reason: reason} }
	for i := 0; i < len(input); i++ {
		b := input[i]
		if b == ' ' || b == '\n' || b == '\r' || b == '\t' {
			continue
		}
		if seenPadding {
			return nil, invalid("unexpected characters after base64 padding")
		}
		quad[count] = b
		count++
		if count == 4 {
			bytes, err := decodeQuad(quad)
			if err != nil {
				return nil, err
			}
			out = append(out, bytes...)
			if quad[2] == '=' || quad[3] == '=' {
				seenPadding = true
			}
			count = 0
		}
	}
	if count != 0 {
		return nil, invalid("base64 input length must be a multiple of 4")
	}
	return out, nil
}

// decodeQuad reads four characters; the output is shorter when they end with padding.
func decodeQuad(quad [4]byte) ([]byte, error) {
	invalid := func(reason string) error { return &invalidBase64Error{reason: reason} }
	a, err := decodeChar(quad[0])
	if err != nil {
		return nil, err
	}
	b, err := decodeChar(quad[1])
	if err != nil {
		return nil, err
	}
	switch {
	case quad[2] == '=' && quad[3] == '=':
		return []byte{a<<2 | b>>4}, nil
	case quad[3] == '=':
		c, err := decodeChar(quad[2])
		if err != nil {
			return nil, err
		}
		return []byte{a<<2 | b>>4, b<<4 | c>>2}, nil
	case quad[2] == '=':
		return nil, invalid("invalid base64 padding placement")
	default:
		c, err := decodeChar(quad[2])
		if err != nil {
			return nil, err
		}
		d, err := decodeChar(quad[3])
		if err != nil {
			return nil, err
		}
		return []byte{a<<2 | b>>4, b<<4 | c>>2, c<<6 | d}, nil
	}
}

func decodeChar(b byte) (byte, error) {
	switch {
	case b >= 'A' && b <= 'Z':
		return b - 'A', nil
	case b >= 'a' && b <= 'z':
		return b - 'a' + 26, nil
	case b >= '0' && b <= '9':
		return b - '0' + 52, nil
	case b == '+':
		return 62, nil
	case b == '/':
		return 63, nil
	default:
		return 0, &invalidBase64Error{reason: fmt.Sprintf("invalid base64 byte 0x%02x", b)}
	}
}
