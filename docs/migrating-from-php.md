# Migrating from PHP (`num-num/ubl-invoice`)

Map the classes and methods of `num-num/ubl-invoice` v2.4.1 to `laravel-go-ubl-invoice`, and see every place where the port answers otherwise.

## Side by side

PHP:

```php
$invoice = (new \NumNum\UBL\Invoice())
    ->setId('INV-2026-0001')
    ->setIssueDate(new \DateTime('2026-01-15'))
    ->setAccountingSupplierParty($supplier)
    ->setAccountingCustomerParty($customer)
    ->setLegalMonetaryTotal($totals)
    ->setInvoiceLines([$line]);

$xml = \NumNum\UBL\Generator::invoice($invoice, 'EUR');
$parsed = \NumNum\UBL\Reader::ubl()->parse($xml);
```

Go, the statements of [docs_snippets_test.go](../docs_snippets_test.go), which compiles and runs them:

```go
func roundtrip(supplier, customer *ublinvoice.AccountingParty, totals *ublinvoice.LegalMonetaryTotal, line *ublinvoice.InvoiceLine) (string, error) {
	invoice := ublinvoice.NewInvoice()
	invoice.ID = ublinvoice.Ptr("INV-2026-0001")
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 15)
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.LegalMonetaryTotal = totals
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{line}

	return ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
}

func read(xml []byte) error {
	_, err := ublinvoice.NewReader().Parse(xml)
	return err
}
```

## Mapping

| PHP (`NumNum\UBL\*`) | Go (`ublinvoice.*`) |
| --- | --- |
| `Generator::invoice($inv, 'EUR')` | `ublinvoice.GenerateInvoice(inv, ublinvoice.WithCurrency("EUR"))`, or `Generator.Invoice` |
| `Generator::creditNote($cn, 'EUR')` | `ublinvoice.GenerateCreditNote(cn, ublinvoice.WithCurrency("EUR"))` |
| `Generator::debitNote($dn, 'EUR')` | `ublinvoice.GenerateDebitNote(dn, ublinvoice.WithCurrency("EUR"))` |
| `Reader::ubl()->parse($xml)` | `ublinvoice.NewReader().Parse(xml)`, which gives a `*ublinvoice.Document` |
| `(new Invoice())->setId('...')` | `invoice := ublinvoice.NewInvoice()`, `invoice.ID = ublinvoice.Ptr("...")` |
| `new \DateTime('2026-01-15')` | `ublinvoice.Date(2026, time.January, 15)` |
| `$invoice->getIssueDate()` | `invoice.IssueDate`, a `*time.Time` that is `nil` when the document has none |
| `setTaxAmount(19.99)` | `ublinvoice.ParseDecimal("19.99")`, `ublinvoice.DecimalFromInt64(21)` for an integer, or `ublinvoice.DecimalFromFloat(19.99)` for a float; then `ublinvoice.Ptr(decimal)` |
| `(new TaxCategory())->setId('S', [])` | `category := ublinvoice.NewTaxCategory()`, `category.ID = ublinvoice.Ptr("S")`, `category.IDAttributes = []ublinvoice.XMLAttr{}` |
| `(new PaymentMeans())->setPaymentMeansCode('58', [])` | `payment := ublinvoice.NewPaymentMeans()`, `payment.PaymentMeansCode = ublinvoice.Ptr("58")`, `payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}` |
| `NumberFormatter::format($n, 2)` | `ublinvoice.FormatNumberFixed(decimal, 2)` |
| `NumberFormatter::format($n, 2, '', '')` | `ublinvoice.FormatNumberWith(d, ublinvoice.NumberFormatOptions{Decimals: ublinvoice.Ptr(2), DecimalSeparator: ublinvoice.Ptr(""), ThousandsSeparator: ublinvoice.Ptr("")})`. A separator left `nil` is PHP's default (`.` and none); an empty one is written as none, as in PHP |
| `Generator::$currencyID` | `ublinvoice.WithCurrency`, or `Config.CurrencyID` in the Laravel adapter |
| `EASCode::ÖSTERREICHISCHE_UMSATZSTEUER_IDENTIFIKATIONSNUMMER` | `ublinvoice.EASCodeOesterreichischeUmsatzsteuerIdentifikationsnummer` (the name is ASCII; the value is the same) |

## Differences

The port differs from PHP in the places below. Each one is a `diverged` row in [parity.toml](../parity.toml), and the README lists them under "Differences from PHP".

### Amounts are exact

PHP keeps an amount in a float. The port keeps it in a `Decimal` that holds the digits as you write them (`model.amounts`). The text is the same wherever the float holds the digits as they were written. Where it does not, PHP prints the digits of its float (`NumberFormatter::format`):

| Call | PHP | The port |
| --- | --- | --- |
| `format(1.005, 2)` | `1.01` | `1.01` |
| `format(1e23, 2)` | `99999999999999991611392.00` | `100000000000000000000000.00` |
| `format(0.1, 17)` | `0.10000000000000001` | `0.10000000000000000` |
| `format(1.5e-5, null)` | `0.0000` | `0.000015` |
| `format(0.30000000000000004, null)` | `0.3` | `0.30000000000000004` |

To move an amount, give its digits as text: `ublinvoice.ParseDecimal("19.99")`. A float that you already have goes through `ublinvoice.DecimalFromFloat`, and `NaN` and the infinities are an error where PHP writes `NAN` and `INF`.

### Documents follow the UBL 2.1 schemas

- **Order (`generator.element_order`):** the port writes the children of each element in the order of the UBL 2.1 schemas. PHP writes the document references of an invoice in another order (despatch after contract), on a credit note the type code and the notes before the tax point date, and on a credit note line and a debit note line the tax total after the allowances and charges. A tool that compares documents element by element sees the difference; a validator does not.
- **Required children (`generator.schema_requirements`):** the port refuses, with an error that names the element, what the schema requires and PHP leaves out or writes empty: an invoice, a credit note or a debit note without a line, a document reference or an order reference without ID, an address line without its line, a tax scheme missing from a party's tax scheme or from a tax category, an additional item property without a name, an invoice line without an item, an attachment whose text is not base64, and a supplier account ID on the supplier party (the customer party has it). Set the missing element. `required_children_test.go` lists every element with a required child.
- **Attributes (`generator.attribute_names`):** an attribute the schema does not declare on the element is refused, such as `listID` on an identifier or `lang` on `cbc:CompanyLegalForm`, which has `languageID`. The error names the element and the attribute.
- **Debit notes (`generator.debit_note`):** a DebitNote has no buyer reference, originator document reference or project reference in the schema: the port leaves them out where PHP writes them. A DebitNoteLine has no invoice period and no order line reference: a line with either is refused.
- **Payment mandate (`payment_mandate.account`):** the port writes the account of a mandate as `cac:PayerFinancialAccount`, where PHP writes the payee's account element. The reader takes both.
- **Settlement period (`settlement_period.serialize`):** `cbc:DurationMeasure` is the number of days between the start date and the end date. PHP writes the days left after whole months: 5 for the 36 days from 2026-01-10 to 2026-02-15.
- **Characters above U+007F in an attribute (`generator.xml_escaping`):** the port writes them in UTF-8, where PHP writes a reference (`&#xE9;`). The two are the same XML.

### Other differences in writing

- **The currency of the payment terms (`payment_terms.amount_currency`):** `cbc:Amount` of the payment terms carries the currency of the call, as every other amount does. PHP writes `EUR` there, also on an invoice in another currency.
- **The exemption reason of a classified tax category (`classified_tax_category.exemption_reason`):** `cbc:TaxExemptionReasonCode` is written when a code is set and `cbc:TaxExemptionReason` when a reason is set. PHP writes both only under a code, and the reason as an empty element when there is none.
- **`cbc:TaxCurrencyCode`:** `TaxCurrencyCode` is set on the document and read from it, as in PHP, and the generator does not write the element, as the generator of `num-num/ubl-invoice` 2.4.1 does not.

### The currency argument

`ublinvoice.WithCurrency`, the second argument of `Generator.Invoice`, `CreditNote` and `DebitNote`, and `Config.CurrencyID` in the Laravel adapter, take the place of PHP's `Generator::$currencyID`: they are the `currencyID` of every amount. They do not set `cbc:DocumentCurrencyCode`, which is the document's own field, `EUR` until `DocumentCurrencyCode` sets it. An invoice in USD needs both, as in PHP.

The example of the PHP package's README (`profile.en16931_peppol_bis3`) puts the supplier's account ID on the supplier party and gives the legal form's language the attribute `lang`. The port refuses it as it is. Move the ID to the customer party, or drop it, and write `languageID`.

### Reading

- **Typed values (`reader.typed_values`):** a date, a time, a number or a boolean whose text is not of its XML Schema type is an error that names the element. PHP rolls `2026-02-30` over to March, reads `2026-2-3`, `7:5:3` and `24:00:00`, reads `381abc` as 381, `100abc.50` as 100, `1e3` as 1000 and `1,5` as 1, and takes any text but `0` as `true`. `cbc:ChargeIndicator` is a boolean here: `1` and ` true ` are a charge, where PHP reads an allowance from any text but `true`; `yes` is an error, and so is an allowance or charge without the indicator, which the schema requires. A document that PHP reads may be refused here: fix the document.
- **A repeated element (`reader.repeated_element`):** where the schema has an element once and a document has it more than once, the reader keeps the first: the note, the payment terms, the order reference, the delivery, the supplier, the customer and the payee, and in a line, an item and a party for every element the port reads once. A slice (the lines, the allowances and charges, the payment means, the tax subtotals) keeps every element. The exception is `cac:TaxTotal`: a document in a tax currency has two, and nothing in UBL says whether the one in the tax currency comes first, so `TaxTotal` is the first whose amount is in the document currency, and otherwise the first. PHP keeps the first whatever its currency; it also throws a `TypeError` for two `cac:OrderReference` and keeps the last of two `cac:TaxCategory` in a tax subtotal.
- **No issue date (`reader.issue_date`):** a document without `cbc:IssueDate`, or with an empty one, has `IssueDate == nil`. `getIssueDate()` in PHP returns the current date and time.
- **Debit notes (`reader.parse_debit_note`):** the port reads `cac:RequestedMonetaryTotal` and an optional `cac:TaxTotal`. PHP throws a `TypeError` for a document without `cac:TaxTotal`.
- **Fields PHP drops (`reader.roundtrip_field_fixes`):** the port reads the delivery location and party, the accounting contact, the contact ID, the project reference, the additional item properties, the list of a country and `cbc:PayableRoundingAmount` where PHP leaves them out, reads the unit of a quantity from its attributes, and keeps a reason code of `1.5` as text where PHP cuts it to 1. Code that relies on a field being `nil` sees a value.
- **Limits and declarations (`reader.limits_and_dtd`):** `Reader` enforces `Limits` and refuses a `<!DOCTYPE>` declaration, an unknown entity, an XML declaration that is not first or not XML 1.0 in UTF-8, and content outside the root element. Namespace declarations count as attributes of their element and, by their name and value, towards the text limit, and at most 256 are in scope at one time. A parse error names the reason and the byte offset, or for a value that is not of its type the element, and never the text of the document, so a log line is safe to keep.
- **What XML the reader takes (`reader.well_formedness`):** the reader refuses what PHP's parser, libxml, refuses: `xmlns:p=""` ("Empty XML namespace is not allowed"), a namespace name that is not a URI, as one with a space in it, `<?xmL version="1.0"?>`, an element with the prefix `xmlns` (`<xmlns:a/>`), a declaration that binds `xmlns`, that binds `xml` to another namespace or another prefix to the namespace of `xml`, two attributes with one name in one namespace, a `<` in an attribute value, two attributes without whitespace between them, a reference after the root element, two hyphens in a comment, a character XML 1.0 does not allow in a comment, in an instruction or in the declaration, and a declaration of another shape than that of XML 1.0. A namespace name written with a character reference, as `xmlns:cac="…Components&#45;2"`, is the name it writes, as libxml reads it, so the lines are where the document says they are. The port reads what libxml refuses: `xml:space` with another value than `default` or `preserve`, a processing instruction whose target begins with `xml` in another way than `xml-stylesheet` and `xml-model` (`<?xmlversion?>`), and a namespace name with `[` or `]` in it or of another shape that is not a URI (`:::`). The port refuses a declaration without whitespace between its parts (`encoding="utf-8"standalone="yes"`), which libxml reads: XML 1.0 requires the whitespace. One difference is Go's own: the parser under the port, `encoding/xml`, has the name tables of the Fourth Edition of XML 1.0, where libxml follows the Fifth. A name that starts with U+0387, with an emoji or another character of the planes 1 to 14, or with U+F900 is refused here and read by PHP. A UBL document has no such name.
- **No `ReaderHelper` (`reader.helper`):** there is no collection to traverse. `Parse` gives typed structs. The slices start at 0, so `InvoiceLines[0]` is the first line. In PHP a list keeps the position of each element among the children of its parent as its key, so `getInvoiceLines()[0]` is `null` unless the first line is the first child of the document.

### Attachments and the currency

- **Attachments (`attachment.file_path`):** `Attachment.Base64Content` keeps bytes in memory as base64, as `base64.StdEncoding.EncodeToString` gives them, and `DecodedBytes()` gives them back. The generator reads a local file only while file attachments are allowed (`ublinvoice.WithAllowFileAttachments(true)`, on in the root package as in PHP and off by default in the Laravel adapter), never one larger than `MaxAttachmentBytes`. MIME types come from magic bytes and the file extension, not from `libmagic`.
- **The currency (`generator.currency_state`):** PHP keeps the currency in a public static. The port takes it per call with `ublinvoice.WithCurrency`, or from `Config.CurrencyID` in the Laravel adapter.
