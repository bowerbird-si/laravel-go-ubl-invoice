# laravel-go-ubl-invoice

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-ubl-invoice/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-ubl-invoice/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-ubl-invoice/blob/main/docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2060%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`num-num/ubl-invoice`](https://github.com/num-num/ubl-invoice): build and read OASIS UBL 2.1, EN 16931, and Peppol BIS Billing 3.0 invoices, credit notes, and debit notes. Community package, not affiliated with Laravel.

The root `ublinvoice` package depends only on the Go standard library, produces deterministic XML matching PHP's `num-num/ubl-invoice` v2.4.1, and parses untrusted XML with bounded byte size, nesting depth, element count, attribute count, and token size. The `laravelublinvoice` subpackage integrates with Laravel for Go for configuration, upload parsing, and XML download responses.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-ubl-invoice
```

```go
package ublinvoice_test

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	inv := ublinvoice.NewInvoice()
	inv.ID = ublinvoice.Ptr("INV-2026-0001")
	inv.IssueDate = ublinvoice.Date(2026, time.December, 15)
	inv.AccountingSupplierParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
	}
	inv.AccountingCustomerParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
	}
	inv.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	inv.LegalMonetaryTotal.LineExtensionAmount = ublinvoice.Ptr(100.0)
	inv.LegalMonetaryTotal.TaxExclusiveAmount = ublinvoice.Ptr(100.0)
	inv.LegalMonetaryTotal.TaxInclusiveAmount = ublinvoice.Ptr(121.0)
	inv.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(121.0)

	line := ublinvoice.NewInvoiceLine()
	line.ID = ublinvoice.Ptr("1")
	line.InvoicedQuantity = ublinvoice.Ptr(1.0)
	line.LineExtensionAmount = ublinvoice.Ptr(100.0)
	line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Consulting")}
	line.Price = ublinvoice.NewPrice()
	line.Price.PriceAmount = ublinvoice.Ptr(100.0)
	inv.InvoiceLines = []*ublinvoice.InvoiceLine{line}

	xmlOutput, err := ublinvoice.GenerateInvoice(inv)
	if err != nil {
		panic(err)
	}

	parsed, err := ublinvoice.ParseInvoice([]byte(xmlOutput))
	if err != nil {
		panic(err)
	}
	fmt.Println(*parsed.ID, *parsed.LegalMonetaryTotal.PayableAmount)
	// Output: INV-2026-0001 121
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [num-num/ubl-invoice](https://github.com/num-num/ubl-invoice) 2.4.1 (commit `30fc1d9a1a8b`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 42 | 37 | 5 | 0 | 60 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-ubl-invoice/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Concurrency-safe `Generator` and `Reader`:** Currency and parsing bounds are per-instance options rather than global static properties.
- **Bounded untrusted XML reader:** `Reader` enforces `MaxBytes` (10 MiB), `MaxDepth` (64), `MaxElements` (100,000), `MaxAttributes` (64), and `MaxTokenBytes` (5 MiB), rejects DTD / `DOCTYPE` directives with `ErrUnsafeXML`, and decodes directly into typed structs rather than exposing Doctrine `ArrayCollection` `ReaderHelper` helpers.
- **DebitNote and round-trip reader fields:** `Reader` parses `cac:RequestedMonetaryTotal` (falling back to `cac:LegalMonetaryTotal`) on `DebitNote`, accepts documents without `cac:TaxTotal`, leaves `IssueTime` as `nil` when absent, parses `cbc:CopyIndicator` strictly as boolean, reads quantity `unitCode`/`unitCodeListID` attributes, reads `cbc:PayableRoundingAmount`, and decodes `cac:DeliveryLocation/cac:Address`, `cac:DeliveryParty`, `cac:AccountingContact`, `cac:ProjectReference`, `Contact.ID`, `AdditionalItemProperty`, and `Country.ListID`.
- **Bounded file attachments:** `Attachment.FilePath` requires a regular file without NUL bytes, detects MIME types via file extensions and magic bytes, enforces `MaxAttachmentBytes` (25 MiB default), and can be disabled with `WithAllowFileAttachments(false)` (disabled by default in the Laravel adapter).

## Installation and configuration

Install the module with `go get github.com/bowerbird-si/laravel-go-ubl-invoice`. Import `github.com/bowerbird-si/laravel-go-ubl-invoice` for the stdlib-only core or `github.com/bowerbird-si/laravel-go-ubl-invoice/laravelublinvoice` to register `laravelublinvoice.New(...)` in a Laravel for Go application. See the [guide](docs/index.md) for full configuration and cookbook recipes.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-ubl-invoice` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
31 tests · 60 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-ubl-invoice`](https://github.com/bowerbird-si/laravel-rust-ubl-invoice): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [num-num/ubl-invoice](https://github.com/num-num/ubl-invoice). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
