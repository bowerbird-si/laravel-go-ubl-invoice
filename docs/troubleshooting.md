# Troubleshooting

Diagnose common validation, XML generation, parsing, and Laravel upload errors in `laravel-go-ubl-invoice` by error sentinel and symptom.

## `ErrValidation`: missing required field

**Symptom:** `GenerateInvoice`, `GenerateCreditNote`, or `GenerateDebitNote` returns an error matching `errors.Is(err, ublinvoice.ErrValidation)`.

**Cause:** A required UBL field is `nil` (for example `ID`, `IssueDate`, `InvoiceTypeCode`, `AccountingSupplierParty`, `AccountingCustomerParty`, `InvoiceLines`, `LegalMonetaryTotal`, `TaxTotal.TaxAmount`, `TaxCategory` effective ID, `BillingReference.InvoiceDocumentReference`, `OrderLineReference.LineID`, `InvoicePeriod`, `SettlementPeriod`, or `Attachment`).

**Fix:** Construct documents with `NewInvoice()`, `NewCreditNote()`, or `NewDebitNote()` so default header fields are populated, and type-assert `*ublinvoice.ValidationError` to inspect `err.Field` and `err.Message`.

## EN 16931 Schematron complains about `listID` or `schemeID` attributes

**Symptom:** An EN 16931 or Peppol BIS Billing 3.0 validator rejects `<cbc:PaymentMeansCode listID="UN/ECE 4461" ...>` or `<cbc:ID schemeID="UNCL5305" ...>`.

**Cause:** `PaymentMeans.PaymentMeansCodeAttributes` and `TaxCategory.IDAttributes` default to OASIS UBL 2.0/2.1 attributes when left `nil` or initialized by `NewPaymentMeans()` / `NewTaxCategory()`.

**Fix:** Set them to an explicit non-nil empty slice: `pm.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}` and `tc.IDAttributes = []ublinvoice.XMLAttr{}`.

## `ErrUnsafeXML`: XML directive rejected

**Symptom:** `Parse` or `ParseUpload` fails with `ErrUnsafeXML`.

**Cause:** The incoming XML contains a `<!DOCTYPE ...>` or DTD directive.

**Fix:** Reject the untrusted document or have the sender remove DTD declarations. OASIS UBL 2.1 documents do not require a `DOCTYPE`.

## `ErrInputTooLarge` or `ErrTokenTooLarge` on invoices with embedded PDFs

**Symptom:** Valid invoices with large embedded base64 PDFs fail with `ErrInputTooLarge` (default 10 MiB total XML) or `ErrTokenTooLarge` (default 5 MiB per element text).

**Cause:** Base64 encoding expands binary PDFs by about 33%, so a 4 MiB PDF produces a ~5.3 MiB `<cbc:EmbeddedDocumentBinaryObject>` text token.

**Fix:** Raise `Limits.MaxBytes` and `Limits.MaxTokenBytes` explicitly on `NewReader(WithLimits(...))` or `laravelublinvoice.Config.Limits` for routes that intentionally accept large embedded attachments.

## `ErrUnsupportedDocument` when parsing an uploaded file

**Symptom:** `ParseInvoice`, `ParseCreditNote`, `ParseDebitNote`, or `Parse` returns `ErrUnsupportedDocument`.

**Cause:** Either the XML root is a different UBL document type (for example a `CreditNote` passed to `ParseInvoice`), or the root element is missing the OASIS UBL 2 namespace URI (`urn:oasis:names:specification:ubl:schema:xsd:Invoice-2`, `CreditNote-2`, or `DebitNote-2`).

**Fix:** Use `Parse` / `ParseUpload` and switch on `doc.Kind` when accepting mixed invoices, credit notes, and debit notes. Verify the document declares a valid UBL 2 namespace.

## `ErrAttachmentTooLarge` or `ErrAttachmentIO` when using `Attachment.FilePath`

**Symptom:** Generating an invoice with `Attachment.FilePath` returns `ErrAttachmentTooLarge` or `ErrAttachmentIO`.

**Cause:** The target file exceeds `MaxAttachmentBytes` (default 25 MiB), does not exist, is not a regular file, or cannot be opened.

**Fix:** Adjust `WithMaxAttachmentBytes` if larger attachments are expected, verify the file exists and is a regular file, or pass pre-validated bytes via `Attachment.Base64Content` and `Attachment.MimeType`.
