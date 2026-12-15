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
