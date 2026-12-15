# Reading UBL documents

Parse OASIS UBL 2.1 invoices, credit notes, and debit notes from byte slices or `io.Reader` streams with explicit size, depth, element, attribute, and token limits.

## Quick parsing helpers

Use `Parse` or `ParseReader` when the incoming XML could be an invoice, credit note, or debit note:

```go
doc, err := ublinvoice.Parse(xmlBytes)
if err != nil {
	return err
}

switch doc.Kind {
case ublinvoice.DocumentInvoice:
	// use doc.Invoice
case ublinvoice.DocumentCreditNote:
	// use doc.CreditNote
case ublinvoice.DocumentDebitNote:
	// use doc.DebitNote
}
```

When you expect one specific root type, call `ParseInvoice`, `ParseCreditNote`, or `ParseDebitNote`. They return `ErrUnsupportedDocument` if the root element or namespace does not match.

## Reusable readers and limits

Construct a reusable `*Reader` with `NewReader(opts...)`. A `Reader` holds no mutable parse state and is safe for concurrent use across goroutines:

```go
reader := ublinvoice.NewReader(
	ublinvoice.WithMaxBytes(4 * 1024 * 1024),
	ublinvoice.WithMaxDepth(32),
	ublinvoice.WithMaxElements(25_000),
	ublinvoice.WithMaxAttributes(32),
	ublinvoice.WithMaxTokenBytes(2 * 1024 * 1024),
)

doc, err := reader.ParseReader(body)
```

`DefaultLimits()` sets conservative bounds:

| Field | Default | Error sentinel when exceeded |
| --- | --- | --- |
| `MaxBytes` | 10 MiB (`10 << 20`) | `ErrInputTooLarge` |
| `MaxDepth` | `64` | `ErrDepthLimitExceeded` |
| `MaxElements` | `100_000` | `ErrElementLimitExceeded` |
| `MaxAttributes` | `64` | `ErrAttributeLimitExceeded` |
| `MaxTokenBytes` | 5 MiB (`5 << 20`) | `ErrTokenTooLarge` |

## XML namespace handling

The reader resolves elements by OASIS UBL 2 namespace URI (`NamespaceInvoice`, `NamespaceCreditNote`, `NamespaceDebitNote`, `NamespaceCBC`, `NamespaceCAC`) rather than hardcoding prefixes. Documents using default namespaces, `cbc:`/`cac:`, or custom prefixes parse identically.

## Matching parse errors

All failure modes wrap exported sentinel errors so callers can branch with `errors.Is`:

- `ErrUnsafeXML`: XML contains a DTD or `<!DOCTYPE ...>` directive.
- `ErrMalformedXML`: syntactically invalid XML, empty input, or unclosed elements.
- `ErrUnsupportedDocument`: root element is not a recognized UBL 2 Invoice, CreditNote, or DebitNote (or wrong type for `ParseInvoice`/`ParseCreditNote`/`ParseDebitNote`).
- `ErrInputTooLarge`, `ErrDepthLimitExceeded`, `ErrElementLimitExceeded`, `ErrAttributeLimitExceeded`, `ErrTokenTooLarge`: resource limit exceeded.
- `ErrInvalidDate`: a date or time field could not be parsed.
- `ErrInvalidNumber`: a numeric element is not a valid finite number.
