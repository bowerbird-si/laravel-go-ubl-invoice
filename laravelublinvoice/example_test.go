package laravelublinvoice_test

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
	"github.com/bowerbird-si/laravel-go-ubl-invoice/laravelublinvoice"
)

func ExampleNew() {
	pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.CurrencyID = "EUR"
		cfg.Limits.MaxBytes = 5 * 1024 * 1024
	})
	fmt.Println(pkg != nil)
	// Output: true
}

func ExampleInvoiceResponse() {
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
	inv.InvoiceLines = []*ublinvoice.InvoiceLine{ublinvoice.NewInvoiceLine()}

	res, err := laravelublinvoice.InvoiceResponse("invoice.xml", inv)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Header.Get("Content-Type"))
	// Output: application/xml; charset=utf-8
}
