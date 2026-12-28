# Getting started

Install the module, generate a UBL 2.1 invoice, read it back, and register the package in Laravel for Go.

## Prerequisites

- Go 1.27 or newer.
- Laravel for Go v0.7.0 when you use the `laravelublinvoice` package. The root package needs no framework.

## Installation

```sh
go get github.com/bowerbird-si/laravel-go-ubl-invoice
```

Import `github.com/bowerbird-si/laravel-go-ubl-invoice` in any program. For Laravel for Go, import `github.com/bowerbird-si/laravel-go-ubl-invoice/laravelublinvoice` as well.

## Generate and read an invoice

This is [example_test.go](../example_test.go). It builds an invoice with a VAT total, writes it as XML and reads it back:

```go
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
```

It prints `INV-2026-0001 121`: an amount is read back in the form of an xsd:decimal, without trailing zeros.

## Amounts

An amount is a `Decimal` that keeps the digits you give it. There is no float on the way, so `1.005` at two places is `1.01`:

```go
fromText, err := ublinvoice.ParseDecimal("19.99")
if err != nil {
	return err
}
fromWholeNumber := ublinvoice.DecimalFromInt64(21)
// For a float you already have. NaN and the infinities are an error.
fromFloat, err := ublinvoice.DecimalFromFloat(19.99)
```

`Decimal` has no arithmetic. Add, multiply and divide the amounts yourself, as decimals, before you set them. A format verb (`fmt.Println`) prints `Decimal` for an amount, so that a log line repeats no digit of a document; `String()` gives the digits.

## The currency

The option `ublinvoice.WithCurrency` of `GenerateInvoice`, `GenerateCreditNote` and `GenerateDebitNote` is the `currencyID` of every amount of the document. It does not set `cbc:DocumentCurrencyCode`: that is the document's own field, `EUR` until you set it. An invoice in USD needs both:

```go
// Writes an invoice in USD. Its amounts and its document currency say so.
func invoiceInUSD(invoice *ublinvoice.Invoice) (string, error) {
	invoice.DocumentCurrencyCode = ublinvoice.Ptr("USD")
	return ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("USD"))
}
```

In the Laravel adapter, `Config.CurrencyID` is that option for the service.

## Register in Laravel for Go

`laravelublinvoice.New` gives the package to list in `laravel.Options.Packages`. Its configuration holds the currency, the attachment rules and the reader limits. In a route, `laravelublinvoice.From(r)` gives the service, and `InvoiceResponse` writes the document as a download:

```go
pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
	cfg.CurrencyID = "EUR"
	cfg.Limits.MaxDepth = 32
	cfg.AllowFileAttachments = false
})
```

In a route of your application, where `invoice` is the document to send:

```go
service := laravelublinvoice.From(r)
response, err := service.InvoiceResponse("invoice.xml", invoice)
if err != nil {
	return web.Fail(err)
}
return response
```

[Reference](reference.md) lists the fields of `Config` and the errors.

## What the port checks, and what it does not

The generator writes each element in the order of the UBL 2.1 schemas. It refuses a required element that is missing, an element the schema has no place for and an attribute the schema does not declare, with an error that names the element. It does not check values, such as the number of digits of an amount, and it does not check the rules of EN 16931 or of Peppol. Validate a document with a validator for those rules before you send it.

## Next

- Set the identifiers of Peppol BIS Billing 3.0 and EN 16931 in [Peppol and EN 16931](peppol-and-en16931.md).
- Copy a recipe from the [Cookbook](cookbook.md).
- See what the reader refuses in [Security](security.md).
