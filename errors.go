package ublinvoice

import (
	"errors"
	"fmt"
)

// Sentinel errors returned by the generator, validator, and XML reader.
var (
	// ErrValidation indicates that a UBL model failed required-field validation
	// before XML serialization, matching PHP InvalidArgumentException checks.
	ErrValidation = errors.New("ublinvoice: validation error")

	// ErrMalformedXML indicates syntactically invalid or unexpected XML input.
	ErrMalformedXML = errors.New("ublinvoice: malformed XML")

	// ErrUnsafeXML indicates XML input that uses disallowed constructs such as
	// DOCTYPE declarations or DTD directives.
	ErrUnsafeXML = errors.New("ublinvoice: unsafe XML construct disallowed")

	// ErrInputTooLarge indicates that the input exceeds the configured MaxBytes limit.
	ErrInputTooLarge = errors.New("ublinvoice: input exceeds maximum byte limit")

	// ErrDepthLimitExceeded indicates that XML element nesting exceeds MaxDepth.
	ErrDepthLimitExceeded = errors.New("ublinvoice: XML nesting depth exceeds limit")

	// ErrElementLimitExceeded indicates that total XML elements exceed MaxElements.
	ErrElementLimitExceeded = errors.New("ublinvoice: XML element count exceeds limit")

	// ErrAttributeLimitExceeded indicates that an XML element has more attributes than MaxAttributes.
	ErrAttributeLimitExceeded = errors.New("ublinvoice: XML attribute count exceeds limit")

	// ErrTokenTooLarge indicates that the text of the document, character data and attribute values
	// together, exceeds MaxTokenBytes.
	ErrTokenTooLarge = errors.New("ublinvoice: XML token exceeds maximum byte limit")

	// ErrUnsupportedDocument indicates that the XML root element is not a UBL
	// Invoice, CreditNote, or DebitNote in a recognized OASIS UBL-2 namespace.
	ErrUnsupportedDocument = errors.New("ublinvoice: unsupported UBL document type")

	// ErrInvalidDate indicates a date or time element that could not be parsed.
	ErrInvalidDate = errors.New("ublinvoice: invalid date or time value")

	// ErrInvalidNumber indicates a non-finite or unparseable numeric value.
	ErrInvalidNumber = errors.New("ublinvoice: invalid numeric value")

	// ErrAttachmentIO indicates an error reading an attachment from disk or
	// detecting its MIME type.
	ErrAttachmentIO = errors.New("ublinvoice: attachment I/O error")

	// ErrFileAttachmentsDisabled indicates that a path was given for an attachment while the generator
	// does not read files: with file attachments disabled, a path is refused before anything on disk
	// is looked at, and the error is the same whether or not the file exists.
	ErrFileAttachmentsDisabled = errors.New("ublinvoice: file path attachments are disabled")

	// ErrAttachmentTooLarge indicates that a file attachment exceeds MaxAttachmentBytes.
	ErrAttachmentTooLarge = errors.New("ublinvoice: attachment exceeds maximum byte limit")

	// ErrNamespaceLimitExceeded indicates more namespace declarations in scope at one time than
	// MaxNamespaceDeclarations.
	ErrNamespaceLimitExceeded = errors.New("ublinvoice: namespace declarations in scope exceed limit")

	// ErrUnsupportedXMLDeclaration indicates a document that declares another XML version than 1.0,
	// or another encoding than UTF-8.
	ErrUnsupportedXMLDeclaration = errors.New("ublinvoice: unsupported XML version or encoding")
)

// ValidationError describes a missing or invalid required field on a UBL model.
// It matches ErrValidation with errors.Is.
type ValidationError struct {
	Field   string
	Message string
}

// Error returns the human-readable validation message.
func (e *ValidationError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("ublinvoice: validation error: %s", e.Message)
	}
	return fmt.Sprintf("ublinvoice: validation error (%s): %s", e.Field, e.Message)
}

// Unwrap returns ErrValidation so callers can match with errors.Is(err, ErrValidation).
func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

func validationErr(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}
