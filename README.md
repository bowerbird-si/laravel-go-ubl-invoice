# laravel-go-ubl-invoice

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-ubl-invoice/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-ubl-invoice/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-ubl-invoice) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-ubl-invoice/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20183%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`num-num/ubl-invoice`](https://github.com/num-num/ubl-invoice) v2.4.1: build and read OASIS UBL 2.1 invoices, credit notes and debit notes, in any Go program and in Laravel for Go. EN 16931 and Peppol BIS Billing 3.0 are rule sets on that XML.

The root package `ublinvoice` uses only the standard library. It writes every element in the order of the UBL 2.1 schemas. It refuses a required element that is missing, an element the schema has no place for and an attribute the schema does not declare, or leaves the element out. It does not check values, such as the number of digits of an amount, nor the rules of EN 16931 or of Peppol: run a validator for those before you send a document. The `laravelublinvoice` package adds configuration, upload parsing and XML responses for Laravel for Go.

<!-- kit:counts -->
96 tests · 183 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-ubl-invoice
```

Build a UBL 2.1 invoice, write it as XML, and read it back (compiled and run in CI from [example_test.go](example_test.go)):

```go
package ublinvoice_test

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func Example() {
	address := &ublinvoice.Address{
		StreetName: ublinvoice.Ptr("Example Street 1"),
		CityName:   ublinvoice.Ptr("Exampleville"),
		PostalZone: ublinvoice.Ptr("9999"),
		Country:    &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")},
	}
	supplier := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		Name:          ublinvoice.Ptr("Acme Example BV"),
		PostalAddress: address,
	}}
	customer := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		Name:          ublinvoice.Ptr("Beta Example NV"),
		PostalAddress: address,
	}}

	taxScheme := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr("S")
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(21))
	category.TaxScheme = taxScheme
	taxTotal := &ublinvoice.TaxTotal{
		TaxAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(21)),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100)),
			TaxAmount:     ublinvoice.Ptr(ublinvoice.DecimalFromInt64(21)),
			TaxCategory:   category,
		}},
	}

	invoice := ublinvoice.NewInvoice()
	invoice.ID = ublinvoice.Ptr("INV-2026-0001")
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 15)
	invoice.DueDate = ublinvoice.Date(2026, time.February, 14)
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.TaxTotal = taxTotal
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100)),
		TaxExclusiveAmount:  ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100)),
		TaxInclusiveAmount:  ublinvoice.Ptr(ublinvoice.DecimalFromInt64(121)),
		PayableAmount:       ublinvoice.Ptr(ublinvoice.DecimalFromInt64(121)),
	}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		InvoicedQuantity:    ublinvoice.Ptr(ublinvoice.DecimalFromInt64(1)),
		UnitCode:            ublinvoice.Ptr(ublinvoice.UnitCodeUnit),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100)),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Monthly advisory")},
		// An amount comes from its digits: a whole number, or text such as "19.99".
		Price: &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100))},
	}}

	xml, err := ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		panic(err)
	}
	parsed, err := ublinvoice.ParseInvoice([]byte(xml))
	if err != nil {
		panic(err)
	}
	// A format verb prints "Decimal" for an amount, so that a log line repeats no digit; String gives the digits.
	fmt.Println(*parsed.ID, parsed.LegalMonetaryTotal.PayableAmount.String())
	// Output: INV-2026-0001 121
}
```

Every amount is a `Decimal` that holds its digits as you give it: `ublinvoice.DecimalFromInt64(21)` for a whole number, `ublinvoice.ParseDecimal("100.00")` for text, and `ublinvoice.DecimalFromFloat(19.99)` for a float you already have. There is no float on the way, so `1.005` at two places is `1.01`. `Decimal` has no arithmetic: add, multiply and divide yourself.

## PHP parity

<!-- kit:parity -->
Follows [num-num/ubl-invoice](https://github.com/num-num/ubl-invoice) 2.4.1 (commit `30fc1d9a1a8b`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 54 | 33 | 21 | 0 | 183 | 2026-12-25 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-ubl-invoice/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

PHP is the reference, and the tests compare the port with it case by case. The fixtures are PHP's answers, generated in the pinned PHP image by the Rust port of the same package. The port differs where PHP's own output breaks the UBL 2.1 schemas, where a float loses digits, or where reading must be safe on an untrusted document:

- **The order of the elements (`generator.element_order`):** the port writes the children of every element in the order of the UBL 2.1 schemas. PHP writes the document references of an invoice in another order (despatch after contract), on a credit note the type code and the notes before the tax point date, and on a credit note line and a debit note line the tax total after the allowances and charges.
- **What the schema requires (`generator.schema_requirements`):** the port refuses an invoice, a credit note or a debit note without a line, a document reference or an order reference without ID, an address line without its line, a tax scheme missing from a party's tax scheme or from a tax category, an additional item property without a name, an invoice line without an item, an attachment whose text is not base64, and a supplier account ID on the supplier party (the customer party has it). PHP writes these documents. The error names the element that is missing.
- **The currency of the payment terms (`payment_terms.amount_currency`):** `cbc:Amount` of the payment terms carries the currency of the call, as every other amount does. PHP writes `EUR` there, also on an invoice in another currency.
- **The exemption reason of a classified tax category (`classified_tax_category.exemption_reason`):** `cbc:TaxExemptionReasonCode` is written when a code is set and `cbc:TaxExemptionReason` when a reason is set. PHP writes both only under a code, and the reason as an empty element when there is none.
- **Attributes (`generator.attribute_names`):** an attribute the schema does not declare on the element is refused, such as `listID` on an identifier or `lang` on `cbc:CompanyLegalForm` (it has `languageID`). PHP writes it.
- **Debit notes (`generator.debit_note`):** a DebitNote has no buyer reference, originator document reference or project reference in the schema, and a DebitNoteLine no invoice period and no order line reference. The port leaves the first three out and refuses a line with the last two; PHP writes all of them.
- **The account of a payment mandate (`payment_mandate.account`):** the port writes `cac:PayerFinancialAccount`, the element of the schema. PHP writes the payee's account there, where the schema has no place for it. The reader takes both.
- **The Peppol and EN 16931 example of the PHP package (`profile.en16931_peppol_bis3`):** it has the supplier's account ID on the supplier party and `lang` on the legal form, so the port refuses it as it is. Without the first and with the second as `languageID`, the port writes the same fields.
- **The days of a settlement period (`settlement_period.serialize`):** `cbc:DurationMeasure` holds the days between the start date and the end date. PHP writes the days left after whole months: 5 for the 36 days from 2026-01-10 to 2026-02-15.
- **Amounts (`model.amounts`, `number_formatter.format`):** PHP keeps an amount as a float and prints the digits of that float. The port keeps it as an exact decimal and gives the same text wherever the float holds the digits as they were written. It differs where the float does not: `FormatNumberFixed(d, 2)` of `1e23` gives `100000000000000000000000.00` here, where PHP's `format(1e23, 2)` gives `99999999999999991611392.00`, and `0.000015` here where PHP's `format(1.5e-5, null)` gives `0.0000`.
- **Values that are not of their type (`reader.typed_values`):** a date, a time, a number or a boolean whose text is not of its XML Schema type is an error that names the element. PHP rolls `2026-02-30` over to March, reads `381abc` as 381 and `1,5` as 1, and takes any text but `0` as true. `cbc:ChargeIndicator` is a boolean here: `1` and ` true ` are a charge, where PHP reads an allowance from any text but `true`; `yes` is an error, and so is an allowance or charge without the indicator.
- **A repeated element (`reader.repeated_element`):** where the schema has an element once and a document has it more than once, the reader keeps the first, as PHP does, with one exception. A document in a tax currency has two `cac:TaxTotal`, and nothing in UBL says whether the one in the tax currency comes first: `TaxTotal` is the first whose amount is in the document currency, and otherwise the first. PHP keeps the first whatever its currency. PHP also throws a `TypeError` for two `cac:OrderReference` and keeps the last of two `cac:TaxCategory` in a tax subtotal.
- **No issue date (`reader.issue_date`):** a document without an issue date, or with an empty one, has `IssueDate` nil. PHP returns the current date and time.
- **Debit notes (`reader.parse_debit_note`):** the port reads `cac:RequestedMonetaryTotal` and an optional `cac:TaxTotal`. PHP throws a `TypeError` for a document without `cac:TaxTotal`.
- **Fields PHP drops (`reader.roundtrip_field_fixes`):** the port reads the delivery location and party, the accounting contact, the contact ID, the project reference, the additional item properties, the list of a country, `cbc:PayableRoundingAmount` and the unit of a quantity where PHP leaves them out or reads them in the wrong place, and it keeps a reason code of `1.5` as text where PHP cuts it to 1.
- **The reader's limits (`reader.limits_and_dtd`):** the reader enforces `Limits` (input bytes, nesting depth, elements, attributes per element with their namespace declarations, text bytes with the name and the value of a namespace declaration counted) and at most 256 namespace declarations in scope at one time, and rejects a `<!DOCTYPE>` declaration, an unknown entity, an XML declaration that is not first or not XML 1.0 in UTF-8, and content outside the root element. A parse error names the reason and the byte offset, or for a value that is not of its type the element, and never the text of the document.
- **What XML the reader takes (`reader.well_formedness`):** the reader refuses what PHP's parser refuses: a prefix declared to no namespace (`xmlns:p=""`), a namespace name that is not a URI (one with a space in it, for example), an instruction whose target is `xml` in another case (`<?xmL …?>`), the prefix `xmlns` in a name, a declaration that binds a reserved prefix, two attributes with one name in one namespace, no whitespace between attributes, a `<` in an attribute value, a reference after the root element, two hyphens in a comment, a character XML 1.0 does not allow, and an XML declaration of another shape than that of XML 1.0. A namespace name written with a character reference is the name it writes. The reader reads what PHP's parser refuses: `xml:space` with another value than `default` or `preserve`, a processing instruction whose target begins with `xml` in another way than `xml-stylesheet` and `xml-model`, and a namespace name with `[` or `]` in it or of another shape that is not a URI, as `:::`. PHP's parser reads a declaration without whitespace between its parts (`encoding="utf-8"standalone="yes"`), which the reader refuses, as XML 1.0 does.
- **Names (`reader.well_formedness`):** `encoding/xml`, the parser under the reader, has the name tables of the Fourth Edition of XML 1.0. A name that starts with U+0387, with a character of the planes 1 to 14 (an emoji) or with U+F900 is refused here, where PHP's parser reads it: it follows the Fifth Edition, as the Rust port does.
- **No `ReaderHelper` (`reader.helper`):** there is no collection to traverse. The reader gives typed structs. The lists are slices from 0, so `InvoiceLines[0]` is the first line. In PHP a list keeps the position of each element among the children of its parent as its key, so `getInvoiceLines()[0]` is `null` unless the first line is the first child of the document.
- **Attachments (`attachment.file_path`):** bytes in memory go into `Attachment.Base64Content`, encoded as base64. The generator reads a local file only while file attachments are allowed (`ublinvoice.WithAllowFileAttachments`, on in the root package as in PHP) and never one larger than `WithMaxAttachmentBytes` (10 MiB). In the Laravel adapter they are off until `Config.AllowFileAttachments` is set. The MIME type of a file comes from its first bytes and its extension, not from `libmagic`.
- **The currency (`generator.currency_state`):** PHP keeps the currency in a public static. The port takes it as an option of each call (`ublinvoice.WithCurrency`) or holds it on `laravelublinvoice.Config.CurrencyID`.

A character above U+007F in an attribute value is written as the character; PHP writes `&#xE9;` for `é`. Both are the same attribute value.

The currency option of a generator call is the `currencyID` of the amounts. It does not set `cbc:DocumentCurrencyCode`, which is the document's own field: set both for an invoice in another currency.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-ubl-invoice
```

Import `github.com/bowerbird-si/laravel-go-ubl-invoice` for the root package, which needs only the standard library. In a Laravel for Go application, register `laravelublinvoice.New(...)` from `github.com/bowerbird-si/laravel-go-ubl-invoice/laravelublinvoice`: it binds a `*laravelublinvoice.Service` with the currency, the attachment rules and the reader limits of `laravelublinvoice.Config`. See [Reference](docs/reference.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-ubl-invoice` | `go.laravel.com` v0.5.0 | v0.5.0 | v0.5.0 | 1.27 |
<!-- /kit:compatibility -->

## Related packages

<!-- kit:related -->
## Related packages

- [`laravel-rust-ubl-invoice`](https://github.com/bowerbird-si/laravel-rust-ubl-invoice): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Contributions of every size are welcome, including AI-assisted ones. Please say what you checked in your pull request, run `scripts/kit ci` before opening it, and see [CONTRIBUTING.md](CONTRIBUTING.md). Open an issue first if you are unsure about a design change.

## Credits

Based on [`num-num/ubl-invoice`](https://github.com/num-num/ubl-invoice) v2.4.1 (MIT). Third-party notices are kept in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
