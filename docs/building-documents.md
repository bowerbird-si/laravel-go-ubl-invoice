# Building UBL documents

Construct OASIS UBL 2.1 `Invoice`, `CreditNote`, and `DebitNote` structs with deterministic XML output, Peppol BIS Billing 3.0 fields, code lists, and attachments.

## Constructors and defaults

Use the constructor helpers so fields start with the same defaults as PHP `num-num/ubl-invoice`:

| Constructor | Defaults set |
| --- | --- |
| `NewInvoice()` | `UBLVersionID: "2.1"`, `CustomizationID: "1.0"`, `InvoiceTypeCode: 380`, `DocumentCurrencyCode: "EUR"` |
| `NewCreditNote()` | `UBLVersionID: "2.1"`, `CustomizationID: "1.0"`, `CreditNoteTypeCode: 381`, `DocumentCurrencyCode: "EUR"` |
| `NewDebitNote()` | `UBLVersionID: "2.1"`, `CustomizationID: "1.0"`, `DebitNoteTypeCode: 383`, `DocumentCurrencyCode: "EUR"` |
| `NewInvoiceLine()` / `NewCreditNoteLine()` / `NewDebitNoteLine()` | `UnitCode: UnitCodeUnit` (`"C62"`) |
| `NewPrice()` | `UnitCode: UnitCodeUnit` (`"C62"`) |
| `NewPaymentMeans()` | `PaymentMeansCode: "1"`, `PaymentMeansCodeAttributes: DefaultPaymentMeansCodeAttributes()` |
| `NewTaxCategory()` | `IDAttributes: DefaultTaxCategoryIDAttributes()` |
| `NewLegalMonetaryTotal()` | `LineExtensionAmount`, `TaxExclusiveAmount`, `TaxInclusiveAmount`, `PayableAmount` set to `0` |

Use `Ptr(v)`, `Date(year, month, day)`, and `TimeOfDay(hour, min, sec)` to populate pointer fields concisely.

## Document types

`Generator` is safe for concurrent use across goroutines. Create one with `NewGenerator(opts...)` or use the one-shot helpers `GenerateInvoice`, `GenerateCreditNote`, and `GenerateDebitNote`:

- **Invoices** emit `<Invoice>`, `<cbc:DueDate>` (when set), `<cbc:InvoiceTypeCode>`, `<cac:LegalMonetaryTotal>`, and `<cac:InvoiceLine>` with `<cbc:InvoicedQuantity>`.
- **Credit notes** emit `<CreditNote>`, omit `<cbc:DueDate>`, emit `<cbc:CreditNoteTypeCode>` (for example `InvoiceTypeCreditNote` `381` or `InvoiceTypeSelfBillingCreditNote` `261`), `<cac:LegalMonetaryTotal>`, and `<cac:CreditNoteLine>` with `<cbc:CreditedQuantity>`.
- **Debit notes** emit `<DebitNote>`, omit `<cbc:DueDate>` and `*TypeCode`, emit `<cac:RequestedMonetaryTotal>`, and emit `<cac:DebitNoteLine>` with `<cbc:DebitedQuantity>`.

Override the monetary `currencyID` attribute per generator with `WithCurrency("USD")`.

## Peppol BIS Billing 3.0 and EN 16931 attributes

Some UBL elements carry default XML attributes from OASIS UBL 2.0/2.1 (`PaymentMeans.PaymentMeansCodeAttributes` and `TaxCategory.IDAttributes`). For EN 16931 / Peppol BIS Billing 3.0 profiles where those legacy `listID`/`schemeID` attributes must be omitted, assign an empty non-nil slice:

```go
pm := ublinvoice.NewPaymentMeans()
pm.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
pm.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}

tc := ublinvoice.NewTaxCategory()
tc.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
tc.IDAttributes = []ublinvoice.XMLAttr{}
```

Leaving an attribute slice `nil` keeps the default UBL attributes; passing an empty slice `[]XMLAttr{}` emits no attributes on that element.

## Endpoint IDs and code lists

When `Party.EndpointID` and `Party.EndpointIDSchemeID` are both set, numeric scheme IDs are zero-padded to four digits (for example `"208"` becomes `schemeID="0208"`). The package exports all upstream code lists as typed constants:

- `InvoiceType*` (UNCL 1001 invoice and credit note type codes)
- `UnitCode*` (UN/ECE Recommendation 20 unit codes)
- `UNCL5305*` (duty, tax, or fee category codes)
- `UNCL4461*` (payment means codes)
- `EASCode*` (Peppol Electronic Address Scheme codes)
- `ICDCode*` (ISO 6523 International Code Designator codes)
- `VatExemption*` (CEF VATEX exemption reason codes)

## Tax category inference

If `TaxCategory.ID` or `ClassifiedTaxCategory.ID` is unset or empty, `EffectiveID()` infers `UNCL5305StandardRate` (`"S"`) when `Percent > 0` and `UNCL5305ZeroRatedGoods` (`"Z"`) when `Percent <= 0`. If both `ID` and `Percent` are unset, `Validate()` returns an error matching `ErrValidation`.

## Number formatting

Monetary amounts format to two decimal places using half-away-from-zero rounding (`FormatNumberFixed(v, 2)`), while quantities and unit prices preserve significant fractional digits without trailing zeroes (`FormatNumber(v)`). Use `FormatNumberWith` for custom decimal or thousands separators. Non-finite values (`NaN`, `±Inf`) return `ErrInvalidNumber`.

## Attachments

`AdditionalDocumentReference.Attachment` supports three modes:

1. **Inline base64:** set `Base64Content`, `MimeType` (required), and optional `FileName`.
2. **External URI:** set `ExternalReference` to emit `<cac:ExternalReference><cbc:URI>…</cbc:URI></cac:ExternalReference>`.
3. **File path:** set `FilePath` to read a regular file from disk, detect its MIME type, base64-encode its contents, and use `filepath.Base(path)` as `filename`. File reads are bounded by `WithMaxAttachmentBytes` (default 25 MiB). See [Security](security.md#attachment-file-paths) before using `FilePath`.

## Validation failures

`Generator` validates models before writing XML and returns a `*ValidationError` matching `errors.Is(err, ublinvoice.ErrValidation)` when required fields are missing (for example `Invoice.ID`, `IssueDate`, `AccountingSupplierParty`, `AccountingCustomerParty`, `InvoiceLines`, `LegalMonetaryTotal`, `TaxTotal.TaxAmount`, `TaxSubTotal` fields, `BillingReference.InvoiceDocumentReference`, `OrderLineReference.LineID`, `InvoicePeriod`, `SettlementPeriod`, or `Attachment`).
