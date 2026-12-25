package ublinvoice

import (
	"strings"
	"testing"
	"time"
)

// validInvoice is a document the schemas accept, for the tests that need one.
func validInvoice() *Invoice {
	line := NewInvoiceLine()
	line.ID = Ptr("1")
	line.InvoicedQuantity = dec("2")
	line.LineExtensionAmount = dec("100.00")
	line.Item = &Item{Name: Ptr("Advisory hours")}
	line.Price = &Price{PriceAmount: dec("50.00")}
	inv := NewInvoice()
	inv.ID = Ptr("INV-2026-0001")
	inv.IssueDate = Date(2026, time.January, 15)
	inv.AccountingSupplierParty = &AccountingParty{Party: &Party{Name: Ptr("Acme Example BV")}}
	inv.AccountingCustomerParty = &AccountingParty{Party: &Party{Name: Ptr("Beta Example NV")}}
	inv.LegalMonetaryTotal = &LegalMonetaryTotal{PayableAmount: dec("100.00")}
	inv.InvoiceLines = []*InvoiceLine{line}
	return inv
}

// validInvoiceXML is what the generator writes for validInvoice.
func validInvoiceXML() string {
	xml, err := GenerateInvoice(validInvoice())
	if err != nil {
		panic(err)
	}
	return xml
}

const testNamespaces = ` xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"`

// testRoot is an Invoice start tag with the three namespaces.
const testRoot = "<Invoice" + testNamespaces

// invoiceWith gives an invoice with `inner` as the children of its root.
func invoiceWith(inner string) string {
	return testRoot + ">" + inner + "</Invoice>"
}

// invoiceWithLines gives an invoice with `count` lines like LINE.
func invoiceWithLines(count int) string {
	return invoiceWith(strings.Repeat(testLine, count))
}

// testLine is one invoice line: eight elements.
const testLine = `<cac:InvoiceLine><cbc:ID>1</cbc:ID><cbc:InvoicedQuantity unitCode="H87">2</cbc:InvoicedQuantity><cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount><cac:Item><cbc:Name>Advisory hours</cbc:Name></cac:Item><cac:Price><cbc:PriceAmount currencyID="EUR">50.00</cbc:PriceAmount></cac:Price></cac:InvoiceLine>`

// parseInvoice reads the document as an invoice, or fails the test.
func parseInvoice(t *testing.T, xml string) *Invoice {
	t.Helper()
	document, err := NewReader().Parse([]byte(xml))
	if err != nil {
		t.Fatalf("the document is not read: %v", err)
	}
	if document.Kind != DocumentInvoice {
		t.Fatalf("not an invoice: %s", document.Kind)
	}
	return document.Invoice
}

// readError gives the text of the error of a document the reader refuses.
func readError(t *testing.T, xml string) string {
	t.Helper()
	_, err := NewReader().Parse([]byte(xml))
	if err == nil {
		t.Fatalf("the document is read")
	}
	return err.Error()
}

// writeError gives the text of the error of a document the generator refuses.
func writeError(t *testing.T, write func() (string, error)) string {
	t.Helper()
	_, err := write()
	if err == nil {
		t.Fatalf("the document is written")
	}
	return err.Error()
}
