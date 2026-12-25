// Minimal quick start: build a UBL 2.1 invoice, generate XML, and parse it back.
//
// The first example of docs/home.toml, and the same example as the Rust port's examples/quickstart.rs.
package main

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func main() {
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

	price, err := ublinvoice.ParseDecimal("100.00")
	if err != nil {
		panic(err)
	}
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
		Price: &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(price)},
	}}

	xml, err := ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		panic(err)
	}
	parsed, err := ublinvoice.ParseInvoice([]byte(xml))
	if err != nil {
		panic(err)
	}

	if *parsed.ID != "INV-2026-0001" {
		panic("the ID is not read back")
	}
	payable, err := ublinvoice.ParseDecimal("121")
	if err != nil {
		panic(err)
	}
	if parsed.LegalMonetaryTotal.PayableAmount.Cmp(payable) != 0 {
		panic("the payable amount is not read back")
	}
	fmt.Println(xml)
}
