# Troubleshooting

Find the error you got, what caused it and what to change. A validation error prints as `ublinvoice: validation error: <message>`, or as `ublinvoice: validation error (<field>): <message>` when it names the field; the tables give the message. No error holds the text of a document.

## The generator refuses the document

| Message | Cause | Change |
| --- | --- | --- |
| `Missing invoice id`, `Missing invoice invoiceTypeCode`, `Missing invoice accountingSupplierParty`, `Missing invoice accountingCustomerParty`, `Missing invoice lines`, `Missing invoice LegalMonetaryTotal` | `Validate()` did not get its ID, type code, supplier, customer, lines or monetary total. A credit note and a debit note give the same messages | Set them before you call `Validate()` or the generator |
| `Missing taxcategory id` | A `TaxCategory` or a `ClassifiedTaxCategory` has neither an ID nor a percent | Set `ID` to `ublinvoice.UNCL5305StandardRate`, or `Percent` |
| `Missing taxcategory taxscheme`, `Missing TaxScheme` | The UBL 2.1 schema requires a tax scheme under a tax category and under a party's tax scheme. PHP writes the document without one | Set `TaxScheme` to a `TaxScheme` whose `ID` is `"VAT"` |
| `Missing taxtotal taxamount`, `Missing taxsubtotal taxableAmount`, `Missing taxsubtotal taxamount`, `Missing taxsubtotal taxcategory` | A total or a subtotal is missing an amount or its category | Set every amount, and the category of the subtotal |
| `Invoice has no line; the UBL 2.1 schema requires at least one cac:InvoiceLine`, and the same for `CreditNote` and `DebitNote` | A document without a line. The schema requires at least one in each of the three, and PHP writes it | Add a line to `InvoiceLines`, `CreditNoteLines` or `DebitNoteLines` |
| `Missing InvoiceLine Item` | An invoice line has no item, which the schema requires. A credit note line and a debit note line may be without one | Set `Item` to an `Item` with a `Name` |
| `Missing AddressLine Line` | An address line has no text, also under a delivery location. PHP writes an empty `cac:AddressLine` there | Set `Line`, or leave the address line out |
| `Missing ContractDocumentReference ID` and the same for the order, despatch, receipt, originator and project reference | A reference without its ID | Set the ID, or leave the reference out |
| `Missing AdditionalItemProperty Name` | An additional item property without a name | Set the name |
| `Missing invoicedocumentreference originalinvoiceid`, `Missing billingreference invoicedocumentreference` | A billing reference without the invoice it names | Set `OriginalInvoiceID` |
| `Missing OrderLineReference LineID` | An order line reference without its line ID | Set `LineID` |
| `AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has` | The supplier's account ID is set on the supplier party, where the schema has no place for it. The README example of the PHP package does this | Move it to the customer party, or leave it out |
| `DebitNoteLine has no InvoicePeriod in UBL 2.1; an invoice line and a credit note line have`, and the same for `OrderLineReference` | A debit note line carries an element that the schema gives only to the other two lines | Leave it out, or move the line to an invoice or a credit note |
| `cbc:ID has no attribute listID in UBL 2.1` and the same for another element or attribute | An attribute the schema does not declare on the element. An identifier has the `scheme` attributes, a code the `list` attributes, and `cbc:CompanyLegalForm` has `languageID` and `languageLocaleID` | Use an attribute of the schema, such as `schemeID` or `languageID` |
| `ublinvoice: invalid base64 data: …` | The text of an attachment is not base64. PHP writes it as it is | Put the bytes into `Attachment.Base64Content`, as `base64.StdEncoding.EncodeToString` gives them |
| `cbc:Note contains a character XML 1.0 does not allow (U+000B)` and the same for another element | A value holds a control character that XML 1.0 does not allow | Remove the character before you set the value |
| `cbc:ID has an attribute name that is not an XML name without a prefix`, `cbc:ID has two attributes with the same name` | A bad attribute in an `IDAttributes`, a `PaymentMeansCodeAttributes` or another list of `XMLAttr` | Give each attribute an XML name, once |

## The document differs from what PHP writes

| Symptom | Cause | Change |
| --- | --- | --- |
| The order of the elements differs | The port writes in the order of the UBL 2.1 schemas. PHP writes the document references of an invoice, and parts of a credit note, in another order | Nothing, if the receiver goes by the schema. See [Migrating from PHP](migrating-from-php.md) |
| An amount has other digits | PHP prints the digits of its float; the port prints the exact decimal. `format(1e23, 2)` is `99999999999999991611392.00` in PHP | Give the digits as text: `ublinvoice.ParseDecimal("19.99")` |
| A character above U+007F in an attribute is written as itself, where PHP writes `&#x..;` | Raw UTF-8 and the reference are the same XML. The port writes UTF-8 everywhere | Nothing to change |
| A debit note has no buyer reference, originator reference or project reference | The schema of a DebitNote has no place for them | Nothing to change; PHP writes elements the schema refuses |
| `cbc:DurationMeasure` of a settlement period is another number | The port writes the days between the two dates; PHP the days left after whole months | Nothing to change |
| An empty `cbc:BuyerReference` is missing | An empty buyer reference is left out, as PHP's `!= null` leaves it out | Give it text, or nothing |
| `cbc:DueDate` is missing on a credit note or a debit note | The schemas of the two have no due date | Give the payment date on the `PaymentMeans` |
| The amount of the payment terms has another `currencyID` | The port writes the currency of the call on every amount. PHP writes `EUR` on this one, whatever the currency of the invoice | Nothing to change |
| `cbc:TaxExemptionReason` of a classified tax category is there, or missing | The port writes `cbc:TaxExemptionReasonCode` when a code is set and `cbc:TaxExemptionReason` when a reason is set. PHP writes both only under a code, the reason as an empty element when there is none | Nothing to change |
| The amounts are in another currency than `cbc:DocumentCurrencyCode` | `Config.CurrencyID`, `ublinvoice.WithCurrency` and `Generator.Invoice(invoice, "USD")` set the `currencyID` of the amounts only. `DocumentCurrencyCode` is a field of the document and stays `EUR` unless you set it | Set `DocumentCurrencyCode` too |

## The reader refuses the document

| Message | Cause | Change |
| --- | --- | --- |
| `ublinvoice: unsafe XML construct disallowed: XML DOCTYPE and DTD declarations are disallowed (byte N)` | The document has a `<!DOCTYPE …>` declaration | Refuse the payload. A UBL document needs no DTD |
| `ublinvoice: unsupported XML version or encoding: only XML 1.0 in UTF-8 is read (byte N)` | The declaration says another version, or another encoding than UTF-8 | Convert the document to UTF-8 first |
| `ublinvoice: input exceeds maximum byte limit: …`, `ublinvoice: XML nesting depth exceeds limit: depth exceeds 64 (byte N)`, `… XML element count exceeds limit: more than 100000 elements (byte N)`, `… XML attribute count exceeds limit: more than 64 attributes on one element (byte N)`, `… XML token exceeds maximum byte limit: more than … bytes of text` | The document is deeper, larger or longer than `Limits` allows | Raise that one limit in the configuration or with a `ReaderOption`, if the document is expected |
| `ublinvoice: invalid date or time value: cbc:IssueDate is not a date`, `… is not a time`, `ublinvoice: invalid numeric value: cbc:LineExtensionAmount is not a decimal number`, `ublinvoice: malformed XML: cbc:CopyIndicator is not true or false`, `… cbc:InvoiceTypeCode is not a whole number` | A typed element holds text that is not of its type: `2026-02-30`, `2026-2-3`, `1,5`, `381abc`, `yes`. PHP reads most of these | Fix the document; the error names the element |
| `ublinvoice: malformed XML: the document uses a namespace prefix that is not declared (byte N)` | A prefix without a declaration | Fix the document |
| `ublinvoice: unsupported UBL document type: unsupported UBL root element: not an Invoice, a CreditNote or a DebitNote in a UBL namespace` | The root is another element, or in another namespace | Send the document to a reader for its kind |
| `ublinvoice: malformed XML: cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires` | An allowance or charge without its indicator. PHP reads an allowance | Fix the document |
| `ublinvoice: unsupported UBL document type: expected Invoice, got CreditNote` | `ParseInvoice` got another kind | Call `Parse` and look at `Document.Kind` |
| `ublinvoice: namespace declarations in scope exceed limit: more than 256 namespace declarations in scope (byte N)` | More than 256 `xmlns` declarations in scope at one time, on the open elements together. On one element they count as attributes, so more than 64 there is the attribute limit | A document needs a handful in scope. Refuse the payload |
| `ublinvoice: malformed XML: the document holds a reference to an entity that is not defined (byte N)`, `… the document holds a character reference that is not valid (byte N)` | The document uses `&name;` for a name XML does not define, or a character reference of another form, such as `&#+65;` | Fix the document; the offset is where the reference ends |
| `ublinvoice: malformed XML: the document declares a namespace prefix with an empty namespace name, which XML forbids (byte N)`, `… the document declares a namespace name that is not a URI (byte N)`, `… a processing instruction has the reserved target xml, in another case (byte N)`, `… the document uses the namespace prefix xmlns, which is reserved (byte N)`, `… the document declares a namespace prefix or name that is reserved (byte N)`, `… the document has two attributes with one name in one namespace, which XML forbids (byte N)`, `… malformed attribute: no whitespace before an attribute (byte N)`, `… an attribute value with a < in it (byte N)`, `… malformed XML declaration (byte N)`, `… the document has a name that is not an XML name (byte N)`, `… the document has content outside the root element (byte N)`, `… the document holds a character that XML 1.0 does not allow (byte N)` | The XML is not well-formed, or breaks a rule of XML that PHP's parser also refuses | Fix the document; the offset is where the reader stopped |

A document without `cbc:TaxTotal` is read here; PHP throws a `TypeError` for it. A document without an issue date has `IssueDate == nil`; PHP returns the current date and time.

Where the schema has an element once and a document has it more than once, the reader keeps the first, as PHP does, except for `cac:TaxTotal`. A document in a tax currency has two, and nothing in UBL says which comes first: `TaxTotal` is the first whose amount is in the document currency, and otherwise the first. PHP throws a `TypeError` for two `cac:OrderReference` and keeps the last of two `cac:TaxCategory` in a tax subtotal; the port keeps the first. A `Note`, a `PaymentTerms`, a `PartyTaxScheme`, a `Delivery` and the other repeated elements that the model has once are the first of the document.

## Attachments

| Message | Cause | Change |
| --- | --- | --- |
| `ublinvoice: file path attachments are disabled` | `Attachment.FilePath` is set while file attachments are off (`WithAllowFileAttachments(false)`, or `Config.AllowFileAttachments` left false in the Laravel adapter) | Put the bytes into `Attachment.Base64Content`, or set `Config.AllowFileAttachments` for paths you control |
| `ublinvoice: validation error (FilePath): Attachment at filePath does not exist` | The generator calls `Attachment.Validate()`, which finds no file at the path of the attachment | Check the path, or put the bytes into `Base64Content` |
| `ublinvoice: attachment exceeds maximum byte limit: …` | The file is larger than `MaxAttachmentBytes` | Raise `MaxAttachmentBytes`, or embed a smaller file |
| `ublinvoice: attachment I/O error: …` | The file passed `Validate()` but could not be opened or read after that | Check that the application may read the file |
