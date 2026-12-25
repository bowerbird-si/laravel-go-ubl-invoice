package ublinvoice_test

// Unit and integration edge cases: the same tests as the Rust port's `tests/unit_edges.rs`.

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func one() ublinvoice.Decimal { return ublinvoice.DecimalFromInt64(1) }

// supplierCustomer gives the two accounting parties of the documents here.
func supplierCustomer() (*ublinvoice.AccountingParty, *ublinvoice.AccountingParty) {
	return &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Acme Example BV")}},
		&ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Beta Example NV")}}
}

// unitEdgeInvoice gives a complete invoice with one line.
func unitEdgeInvoice(id string) *ublinvoice.Invoice {
	supplier, customer := supplierCustomer()
	invoice := ublinvoice.NewInvoice()
	invoice.ID = ublinvoice.Ptr(id)
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 15)
	invoice.AccountingSupplierParty, invoice.AccountingCustomerParty = supplier, customer
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{PayableAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100))}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		InvoicedQuantity:    ublinvoice.Ptr(one()),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100)),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Service")},
		Price:               &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100))},
	}}
	return invoice
}

// The currency is an argument of each call: threads that write in different currencies do not
// disturb each other.
func TestGeneratorIsThreadSafeAcrossConcurrentCurrencies(t *testing.T) {
	var group sync.WaitGroup
	for _, currency := range []string{"EUR", "USD", "GBP", "CHF", "SEK", "NOK", "DKK", "PLN"} {
		group.Add(1)
		go func() {
			defer group.Done()
			invoice := unitEdgeInvoice("INV-" + currency)
			for i := 0; i < 25; i++ {
				xml, err := ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency(currency))
				if err != nil || !strings.Contains(xml, `currencyID="`+currency+`"`) {
					t.Errorf("%s: %v", currency, err)
					return
				}
			}
		}()
	}
	group.Wait()
}

// ParseInvoice, ParseCreditNote and ParseDebitNote refuse a document of another kind with an error
// that says which kind it is.
func TestTypedReaderMethodsEnforceDocumentKind(t *testing.T) {
	supplier, customer := supplierCustomer()
	total := &ublinvoice.LegalMonetaryTotal{PayableAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(10))}
	invoiceXML, err := ublinvoice.GenerateInvoice(unitEdgeInvoice("INV-1"), ublinvoice.WithCurrency("EUR"))
	if err != nil {
		t.Fatal(err)
	}
	creditNote := ublinvoice.NewCreditNote()
	creditNote.ID, creditNote.IssueDate = ublinvoice.Ptr("CN-1"), ublinvoice.Date(2026, time.January, 15)
	creditNote.AccountingSupplierParty, creditNote.AccountingCustomerParty = supplier, customer
	creditNote.LegalMonetaryTotal = total
	creditNote.CreditNoteLines = []*ublinvoice.CreditNoteLine{{
		ID:                  ublinvoice.Ptr("1"),
		CreditedQuantity:    ublinvoice.Ptr(one()),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(10)),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Item")},
		Price:               &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(10))},
	}}
	creditXML, err := ublinvoice.GenerateCreditNote(creditNote, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		t.Fatal(err)
	}
	debitNote := ublinvoice.NewDebitNote()
	debitNote.ID, debitNote.IssueDate = ublinvoice.Ptr("DN-1"), ublinvoice.Date(2026, time.January, 15)
	debitNote.AccountingSupplierParty, debitNote.AccountingCustomerParty = supplier, customer
	debitNote.LegalMonetaryTotal = total
	debitNote.DebitNoteLines = []*ublinvoice.DebitNoteLine{{
		ID:                  ublinvoice.Ptr("1"),
		DebitedQuantity:     ublinvoice.Ptr(one()),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(10)),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Item")},
		Price:               &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(10))},
	}}
	debitXML, err := ublinvoice.GenerateDebitNote(debitNote, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		t.Fatal(err)
	}

	reader := ublinvoice.NewReader()
	if invoice, err := reader.ParseInvoice([]byte(invoiceXML)); err != nil || invoice.ID == nil || *invoice.ID != "INV-1" {
		t.Fatalf("the invoice: %v", err)
	}
	if note, err := reader.ParseCreditNote([]byte(creditXML)); err != nil || note.ID == nil || *note.ID != "CN-1" {
		t.Fatalf("the credit note: %v", err)
	}
	if note, err := reader.ParseDebitNote([]byte(debitXML)); err != nil || note.ID == nil || *note.ID != "DN-1" {
		t.Fatalf("the debit note: %v", err)
	}
	for _, c := range []struct {
		read   func([]byte) error
		xml    string
		wanted string
	}{
		{func(xml []byte) error { _, err := reader.ParseInvoice(xml); return err }, creditXML, "expected Invoice, got CreditNote"},
		{func(xml []byte) error { _, err := reader.ParseCreditNote(xml); return err }, debitXML, "expected CreditNote, got DebitNote"},
		{func(xml []byte) error { _, err := reader.ParseDebitNote(xml); return err }, invoiceXML, "expected DebitNote, got Invoice"},
	} {
		err := c.read([]byte(c.xml))
		if !errors.Is(err, ublinvoice.ErrUnsupportedDocument) || !strings.Contains(err.Error(), c.wanted) {
			t.Fatalf("got %v, want %q", err, c.wanted)
		}
	}
}

// A tax category without an ID takes the one PHP infers from its percent: the standard rate above
// zero, zero rated goods otherwise. An ID of `0` counts as none, as PHP's `!empty` reads it.
func TestTaxCategoryDerivesItsIDFromThePercent(t *testing.T) {
	for _, c := range []struct {
		id      string
		percent int64
		want    string
	}{
		{"", 21, "S"}, {"", 0, "Z"}, {"0", 6, "S"}, {"E", 21, "E"},
	} {
		percent := ublinvoice.DecimalFromInt64(c.percent)
		category := &ublinvoice.TaxCategory{Percent: &percent}
		classified := &ublinvoice.ClassifiedTaxCategory{Percent: &percent}
		if c.id != "" {
			category.ID, classified.ID = ublinvoice.Ptr(c.id), ublinvoice.Ptr(c.id)
		}
		if got := category.EffectiveID(); got == nil || *got != c.want {
			t.Errorf("TaxCategory id %q percent %d: got %v, want %q", c.id, c.percent, got, c.want)
		}
		if got := classified.EffectiveID(); got == nil || *got != c.want {
			t.Errorf("ClassifiedTaxCategory id %q percent %d: got %v, want %q", c.id, c.percent, got, c.want)
		}
	}
}
