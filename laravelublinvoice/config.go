package laravelublinvoice

import (
	"fmt"
	"strings"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// Config holds application-wide defaults for UBL XML generation and untrusted
// XML parsing in Laravel for Go.
type Config struct {
	// CurrencyID is the default ISO 4217 currency code written on monetary amounts
	// (defaults to "EUR").
	CurrencyID string
	// MaxAttachmentBytes bounds files read via Attachment.FilePath during XML
	// generation (defaults to ublinvoice.DefaultMaxAttachmentBytes).
	MaxAttachmentBytes int64
	// AllowFileAttachments controls whether Attachment.FilePath may read local
	// files in Laravel applications. Defaults to false; use Attachment.Base64Content
	// for user-provided files or opt in explicitly.
	AllowFileAttachments bool
	// Limits bounds untrusted UBL XML parsing (defaults to ublinvoice.DefaultLimits()).
	Limits ublinvoice.Limits
}

// DefaultConfig returns safe defaults for Laravel applications: EUR currency,
// DefaultMaxAttachmentBytes, and DefaultLimits().
func DefaultConfig() Config {
	return Config{
		CurrencyID:         "EUR",
		MaxAttachmentBytes: ublinvoice.DefaultMaxAttachmentBytes,
		Limits:             ublinvoice.DefaultLimits(),
	}
}

// Validate checks that configuration values are well-formed.
func (c Config) Validate() error {
	if strings.TrimSpace(c.CurrencyID) == "" {
		return fmt.Errorf("%w: currency ID must not be empty", ublinvoice.ErrValidation)
	}
	if c.MaxAttachmentBytes < 0 {
		return fmt.Errorf("%w: max attachment bytes must not be negative", ublinvoice.ErrValidation)
	}
	if c.Limits.MaxBytes < 0 || c.Limits.MaxDepth < 0 || c.Limits.MaxElements < 0 || c.Limits.MaxAttributes < 0 || c.Limits.MaxTokenBytes < 0 {
		return fmt.Errorf("%w: XML reader limits must not be negative", ublinvoice.ErrValidation)
	}
	return nil
}

func (c Config) normalized() Config {
	d := DefaultConfig()
	if strings.TrimSpace(c.CurrencyID) == "" {
		c.CurrencyID = d.CurrencyID
	}
	if c.MaxAttachmentBytes <= 0 {
		c.MaxAttachmentBytes = d.MaxAttachmentBytes
	}
	if c.Limits.MaxBytes <= 0 {
		c.Limits.MaxBytes = d.Limits.MaxBytes
	}
	if c.Limits.MaxDepth <= 0 {
		c.Limits.MaxDepth = d.Limits.MaxDepth
	}
	if c.Limits.MaxElements <= 0 {
		c.Limits.MaxElements = d.Limits.MaxElements
	}
	if c.Limits.MaxAttributes <= 0 {
		c.Limits.MaxAttributes = d.Limits.MaxAttributes
	}
	if c.Limits.MaxTokenBytes <= 0 {
		c.Limits.MaxTokenBytes = d.Limits.MaxTokenBytes
	}
	return c
}

func (c Config) generatorOptions(overrides []ublinvoice.GeneratorOption) []ublinvoice.GeneratorOption {
	n := c.normalized()
	opts := make([]ublinvoice.GeneratorOption, 0, 3+len(overrides))
	opts = append(opts,
		ublinvoice.WithCurrency(n.CurrencyID),
		ublinvoice.WithMaxAttachmentBytes(n.MaxAttachmentBytes),
		ublinvoice.WithAllowFileAttachments(n.AllowFileAttachments),
	)
	opts = append(opts, overrides...)
	return opts
}

func (c Config) readerOptions(overrides []ublinvoice.ReaderOption) []ublinvoice.ReaderOption {
	n := c.normalized()
	opts := make([]ublinvoice.ReaderOption, 0, 2+len(overrides))
	opts = append(opts,
		ublinvoice.WithLimits(n.Limits),
		ublinvoice.WithReaderCurrency(n.CurrencyID),
	)
	opts = append(opts, overrides...)
	return opts
}
