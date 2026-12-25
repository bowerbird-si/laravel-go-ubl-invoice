# Reference

The configuration, the limits, the errors and the code lists of `laravel-go-ubl-invoice`.

## Configuration

`laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {...})` sets the configuration before the package registers. A field left at its zero value takes the default.

| Field | Default | Meaning |
| --- | --- | --- |
| `CurrencyID` | `"EUR"` | The `currencyID` of the amounts that `Service.Invoice`, `CreditNote` and `DebitNote` write. It does not set `cbc:DocumentCurrencyCode`, which is the document's own field |
| `MaxAttachmentBytes` | `10485760` (10 MiB) | The largest file read for an attachment |
| `AllowFileAttachments` | `false` | Whether the service may read a local file for an attachment |
| `Limits` | `DefaultLimits()` | What the reader takes of a document: the rows below |

`ublinvoice.DefaultLimits()` has these values, and `ublinvoice.Limits` is the same in the root package:

| Field | Default | Meaning |
| --- | --- | --- |
| `MaxBytes` | `10485760` (10 MiB) | The largest XML input the reader accepts |
| `MaxDepth` | `64` | The deepest nesting of elements |
| `MaxElements` | `100000` | The most elements in one document |
| `MaxAttributes` | `64` | The most attributes on one element, namespace declarations counted |
| `MaxTokenBytes` | `10485760` (10 MiB) | The most text kept while reading: character data, CDATA and attributes, with the name and the value of a namespace declaration |

A `ublinvoice.ReaderOption` changes the limits of one call: `ublinvoice.WithLimits(limits)`, `WithMaxBytes`, `WithMaxDepth`, `WithMaxElements`, `WithMaxAttributes` and `WithMaxTokenBytes` go to `NewReader`, `Parse`, `ParseInvoice`, `ParseCreditNote`, `ParseDebitNote`, and to the methods of the service. In the root package `ublinvoice.NewGenerator()` reads a local file for an attachment, as the PHP package does; the Laravel adapter turns file attachments off.

At most 256 namespace declarations are in scope at one time: `ublinvoice.MaxNamespaceDeclarations`, not a field of `Limits`, because a document has a handful in scope, whatever their number in all, and every lookup of a name walks the declarations that are in scope.

## Errors

The errors of the package are values that `errors.Is` recognizes, also under a `*ublinvoice.ValidationError`.

| Error | When | What the message holds |
| --- | --- | --- |
| `ErrValidation` | A required field is missing in `Validate()`, or the generator finds what the UBL 2.1 schema refuses, an attribute name that is not an XML name without a prefix, two attributes with one name, or a character XML 1.0 does not allow in a value to write | The element: `Missing invoice id`, `Invoice has no line; the UBL 2.1 schema requires at least one cac:InvoiceLine`, `AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has`, `cbc:Note contains a character XML 1.0 does not allow (U+000B)` |
| `ErrInvalidDecimal`, `ErrInvalidNumber` | `ParseDecimal` gets text that is not an xsd:decimal; `DecimalFromFloat` gets `NaN` or an infinity | Nothing of the text |
| `ErrUnsafeXML` | The document has a `<!DOCTYPE>` declaration | Nothing else |
| `ErrInvalidNumber`, `ErrInvalidDate`, `ErrMalformedXML` | An amount or a code in a document is not a decimal number or a whole number, a date or a time is not valid, or a boolean is not `true` or `false` | The element: `cbc:LineExtensionAmount is not a decimal number`, `cbc:InvoiceTypeCode is not a whole number`, `cbc:IssueDate is not a date`, `cbc:CopyIndicator is not true or false` |
| `ErrMalformedXML` | The XML is not well formed | The reason and the byte offset. Never the text of the document |
| `ErrUnsupportedDocument` | The root is not `Invoice`, `CreditNote` or `DebitNote` of UBL, or another kind was asked for | A fixed text, or the two kinds: `expected Invoice, got CreditNote` |
| `ErrUnsupportedXMLDeclaration` | The document declares another XML version than 1.0, or another encoding than UTF-8 | A fixed text |
| `ErrInputTooLarge`, `ErrDepthLimitExceeded`, `ErrElementLimitExceeded`, `ErrAttributeLimitExceeded`, `ErrNamespaceLimitExceeded`, `ErrTokenTooLarge` | A limit is passed | The kind of limit and the limit |
| `ErrFileAttachmentsDisabled` | `Attachment.FilePath` is used while file attachments are off | Nothing else |
| `ErrAttachmentTooLarge` | A file for an attachment is larger than `MaxAttachmentBytes` | The size and the limit |
| `ErrAttachmentIO` | An attachment file cannot be opened or read | The error of the system |
| `ErrInvalidBase64` | Base64 text cannot be decoded | The reason, never the text |

No error of the reader holds the text of the document, and a format verb prints `Decimal` for an amount. `ErrAttachmentIO` holds the path that the application gave, not one from a document.

## The schemas

The generator writes the children of every element in the order of the UBL 2.1 schemas (`UBL-Invoice-2.1.xsd`, `UBL-CreditNote-2.1.xsd`, `UBL-DebitNote-2.1.xsd` and `UBL-CommonAggregateComponents-2.1.xsd`). It refuses:

- an invoice, a credit note or a debit note without a line;
- a document reference or an order reference without ID, an address line without its line, a tax scheme missing from a party's tax scheme or from a tax category, an additional item property without a name, and an invoice line without an item;
- an attachment whose text is not base64;
- a supplier account ID on the supplier party, an invoice period or an order line reference on a debit note line, and an attribute the schema does not declare on the element.

`required_children_test.go` goes through the schemas once more: for every element with a required child that the port writes, it checks that the port refuses a document without it or always writes it. `xsd_order_test.go` walks every document the write cases give and checks the order of the elements against the schemas.

The generator checks the elements and their attributes, not the range of a value. An amount of more digits than the schema's type accepts is written, as PHP writes it: `ParseDecimal("15000000000000000000000000.00")` is a valid decimal here and not under the schema.

The namespaces are those of UBL: `ublinvoice.NamespaceInvoice` is `urn:oasis:names:specification:ubl:schema:xsd:Invoice-2` for an invoice, with `NamespaceCBC` and `NamespaceCAC`.

## Code lists

Every code list of `num-num/ubl-invoice` v2.4.1 is a group of constants.

| Constants | Standard | Values |
| --- | --- | --- |
| `InvoiceTypeInvoice`, `InvoiceTypeCreditNote`, ... | UNCL1001 (`380`, `381`, `383`, `384`, `386`, `389`, `261`) | 7 |
| `UNCL5305StandardRate`, `UNCL5305ZeroRatedGoods`, ... | Tax category codes (`S`, `Z`, `E`, `AE`, `K`, `G`, `O`, `L`, `M`, `B`) and the scheme ID | 11 |
| `UNCL4461SEPACreditTransfer`, ... | Payment means codes (`1`..`97`, `ZZZ`) | 82 |
| `UnitCodeUnit`, `UnitCodePiece`, ... | UNECE Recommendation 20 unit codes (`C62`, `H87`, `HUR`, ...) | 16 |
| `EASCodeEnterpriseNumber`, `EASCodeBelgiumVATNumber`, ... | Peppol Electronic Address Scheme codes (`0002`..`9959`) | 89 |
| `ICDCode...` | ISO 6523 ICD scheme codes (`0002`..`0238`) | 233 |
| `VatExemptionEUAE`, ... | CEF VATEX exemption reason codes (`VATEX-EU-*`) | 57 |
| `NamespaceInvoice`, `NamespaceCBC`, ... | The UBL namespaces as URIs | 5 |

`TestConformanceCodeLists` compares each constant with the constant of the PHP package, by name and by value.
