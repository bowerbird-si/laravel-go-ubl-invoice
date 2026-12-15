# Getting started

Install `laravel-go-ubl-invoice`, build your first OASIS UBL 2.1 invoice in plain Go, and register the optional Laravel for Go adapter.

## Prerequisites

- Go 1.27 or newer
- For framework integration: `go.laravel.com` v0.3.0 (the core package needs no framework)

## Installation

Add the module to your Go project:

```shellscript
go get github.com/bowerbird-si/laravel-go-ubl-invoice
```

## Build and parse your first invoice

Start with `NewInvoice()` to populate UBL 2.1 defaults (`UBLVersionID` `"2.1"`, `CustomizationID` `"1.0"`, `InvoiceTypeCode` `380`, `DocumentCurrencyCode` `"EUR"`), then serialize with `GenerateInvoice` and parse back with `ParseInvoice`:

```go
package main

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func main() {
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
}
```

This matches the compiled example in [`example_test.go`](../example_test.go).

## Register with Laravel for Go

Import `laravelublinvoice` and pass `laravelublinvoice.New(...)` to `laravel.Options.Packages`:

```go
pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
	cfg.CurrencyID = "EUR"
	cfg.Limits.MaxBytes = 5 * 1024 * 1024
})
```

Inside route handlers, call `laravelublinvoice.From(r)` to generate XML download responses (`InvoiceResponse`, `CreditNoteResponse`, `DebitNoteResponse`) or parse uploaded UBL files (`ParseUpload`, `ParseInvoiceUpload`).

## Next

- [Building UBL documents](building-documents.md) covers Peppol BIS Billing 3.0 profiles, credit notes, debit notes, tax categories, code lists, and attachments.
- [Reading UBL documents](reading-documents.md) covers streaming XML parsing, bounds, and error sentinels.
- [Cookbook](cookbook.md) shows complete recipes you can adapt to your application.
