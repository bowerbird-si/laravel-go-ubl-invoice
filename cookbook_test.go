package ublinvoice_test

// The recipes of docs/cookbook.md, compiled and run: the code of a recipe is the code of its
// function here. The same recipes as the Rust port's `tests/cookbook.rs`. Recipe 3, an upload read in
// a Laravel for Go route, is in laravelublinvoice/package_test.go.

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// amount gives an amount from a whole number. With cents it comes from its digits:
// ublinvoice.ParseDecimal("19.99").
func amount(whole int64) *ublinvoice.Decimal {
	return ublinvoice.Ptr(ublinvoice.DecimalFromInt64(whole))
}

// Recipe 1: an invoice with the customization and profile identifiers of Peppol BIS Billing 3.0 and
// a PDF attachment held in memory. It reads the attachment back and gives the XML.
func buildInvoiceWithPDF(pdf []byte) (string, error) {
	vat := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	address := &ublinvoice.Address{
		StreetName: ublinvoice.Ptr("Example Street 1"),
		CityName:   ublinvoice.Ptr("Exampleville"),
		PostalZone: ublinvoice.Ptr("9999"),
		Country:    &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")},
	}
	supplier := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("0000000000"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		Name:               ublinvoice.Ptr("Acme Example BV"),
		PostalAddress:      address,
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000000"),
			TaxScheme: vat,
		},
		LegalEntity: &ublinvoice.LegalEntity{RegistrationName: ublinvoice.Ptr("Acme Example BV")},
	}}
	customer := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("BE0000000001"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeBelgiumVATNumber),
		Name:               ublinvoice.Ptr("Beta Example NV"),
		PostalAddress:      address,
	}}
	payment := ublinvoice.NewPaymentMeans()
	payment.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
	payment.PayeeFinancialAccount = &ublinvoice.PayeeFinancialAccount{
		ID: ublinvoice.Ptr("BE00000000000000"),
		FinancialInstitutionBranch: &ublinvoice.FinancialInstitutionBranch{
			ID: ublinvoice.Ptr("EXMPXX00"),
		},
	}
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = amount(21)
	category.TaxScheme = vat

	invoice := ublinvoice.NewInvoice()
	invoice.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	invoice.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	invoice.ID = ublinvoice.Ptr("INV-2026-1001")
	invoice.IssueDate = ublinvoice.Date(2026, time.February, 1)
	invoice.DueDate = ublinvoice.Date(2026, time.March, 3)
	invoice.BuyerReference = ublinvoice.Ptr("PO-2026-1001")
	invoice.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{{
		ID: ublinvoice.Ptr("INV-2026-1001"),
		Attachment: &ublinvoice.Attachment{
			Base64Content: ublinvoice.Ptr(base64.StdEncoding.EncodeToString(pdf)),
			FileName:      ublinvoice.Ptr("INV-2026-1001.pdf"),
			MimeType:      ublinvoice.Ptr("application/pdf"),
		},
	}}
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.PaymentMeans = []*ublinvoice.PaymentMeans{payment}
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: amount(100),
			TaxAmount:     amount(21),
			TaxCategory:   category,
		}},
	}
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: amount(100),
		TaxExclusiveAmount:  amount(100),
		TaxInclusiveAmount:  amount(121),
		PayableAmount:       amount(121),
	}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		InvoicedQuantity:    amount(1),
		UnitCode:            ublinvoice.Ptr(ublinvoice.UnitCodeUnit),
		LineExtensionAmount: amount(100),
		Item: &ublinvoice.Item{
			Name: ublinvoice.Ptr("Platform subscription"),
			ClassifiedTaxCategory: &ublinvoice.ClassifiedTaxCategory{
				ID:        ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate),
				Percent:   amount(21),
				TaxScheme: vat,
			},
		},
		Price: &ublinvoice.Price{PriceAmount: amount(100)},
	}}

	xml, err := ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		return "", err
	}
	parsed, err := ublinvoice.ParseInvoice([]byte(xml))
	if err != nil {
		return "", err
	}
	decoded, err := parsed.AdditionalDocumentReferences[0].Attachment.DecodedBytes()
	if err != nil {
		return "", err
	}
	if !bytes.Equal(decoded, pdf) {
		return "", fmt.Errorf("the attachment came back as other bytes")
	}
	return xml, nil
}

func TestRecipe1InvoiceWithPDF(t *testing.T) {
	pdf := []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")
	xml, err := buildInvoiceWithPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{
		"<cbc:CustomizationID>urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0</cbc:CustomizationID>",
		`<cbc:EndpointID schemeID="0208">0000000000</cbc:EndpointID>`,
		`<cbc:EndpointID schemeID="9925">BE0000000001</cbc:EndpointID>`,
		`<cbc:PaymentMeansCode>58</cbc:PaymentMeansCode>`,
		`mimeCode="application/pdf"`,
		// The empty IDAttributes leave the schemeID and schemeName attributes off.
		"<cbc:ID>S</cbc:ID>",
	} {
		if !bytes.Contains([]byte(xml), []byte(wanted)) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
}

// Recipe 2: a credit note of type 381 that names the invoice it credits, through BillingReference and
// InvoiceDocumentReference. It reads the reference back and gives the XML. Without the ID of the
// credited invoice, the generator refuses the document: the schema requires it.
func buildCreditNote(creditNoteID, originalInvoiceID string) (string, error) {
	vat := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = amount(21)
	category.TaxScheme = vat

	reference := &ublinvoice.InvoiceDocumentReference{IssueDate: ublinvoice.Date(2026, time.February, 1)}
	if originalInvoiceID != "" {
		reference.OriginalInvoiceID = ublinvoice.Ptr(originalInvoiceID)
	}
	creditNote := ublinvoice.NewCreditNote()
	creditNote.ID = ublinvoice.Ptr(creditNoteID)
	creditNote.IssueDate = ublinvoice.Date(2026, time.February, 10)
	creditNote.CreditNoteTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeCreditNote)
	creditNote.BillingReference = &ublinvoice.BillingReference{InvoiceDocumentReference: reference}
	creditNote.AccountingSupplierParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Acme Example BV")}}
	creditNote.AccountingCustomerParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Beta Example NV")}}
	creditNote.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: amount(100),
			TaxAmount:     amount(21),
			TaxCategory:   category,
		}},
	}
	creditNote.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: amount(100),
		TaxExclusiveAmount:  amount(100),
		TaxInclusiveAmount:  amount(121),
		PayableAmount:       amount(121),
	}
	creditNote.CreditNoteLines = []*ublinvoice.CreditNoteLine{{
		ID:                  ublinvoice.Ptr("1"),
		CreditedQuantity:    amount(1),
		LineExtensionAmount: amount(100),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Credited subscription")},
		Price:               &ublinvoice.Price{PriceAmount: amount(100)},
	}}

	xml, err := ublinvoice.GenerateCreditNote(creditNote, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		return "", err
	}
	parsed, err := ublinvoice.ParseCreditNote([]byte(xml))
	if err != nil {
		return "", err
	}
	read := parsed.BillingReference.InvoiceDocumentReference
	if read == nil || read.OriginalInvoiceID == nil || *read.OriginalInvoiceID != originalInvoiceID {
		return "", fmt.Errorf("the credited invoice is not read back")
	}
	return xml, nil
}

func TestRecipe2CreditNoteForAnEarlierInvoice(t *testing.T) {
	xml, err := buildCreditNote("CN-2026-1002", "INV-2026-1001")
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"<cbc:CreditNoteTypeCode>381</cbc:CreditNoteTypeCode>", "<cbc:ID>INV-2026-1001</cbc:ID>"} {
		if !bytes.Contains([]byte(xml), []byte(wanted)) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	// Without the ID of the credited invoice the generator refuses the document: the schema requires it.
	_, err = buildCreditNote("CN-2026-1002", "")
	if err == nil || !strings.Contains(err.Error(), "Missing invoicedocumentreference originalinvoiceid") {
		t.Fatalf("a reference without the ID of the invoice: got %v", err)
	}
}

// Recipe 4: a parse error as a short answer for a user or a log. No error holds the text of the
// document: a malformed one names the reason and the byte offset, a value of the wrong type names the
// element.
func classifyParseError(xml []byte) string {
	_, err := ublinvoice.Parse(xml)
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ublinvoice.ErrUnsafeXML):
		return "rejected: DTD/XXE disallowed"
	case errors.Is(err, ublinvoice.ErrInputTooLarge):
		return "rejected: payload too large"
	case errors.Is(err, ublinvoice.ErrDepthLimitExceeded),
		errors.Is(err, ublinvoice.ErrElementLimitExceeded),
		errors.Is(err, ublinvoice.ErrAttributeLimitExceeded),
		errors.Is(err, ublinvoice.ErrNamespaceLimitExceeded),
		errors.Is(err, ublinvoice.ErrTokenTooLarge):
		return "rejected: XML structure limit exceeded"
	case errors.Is(err, ublinvoice.ErrUnsupportedDocument):
		return "rejected: unsupported root element"
	case errors.Is(err, ublinvoice.ErrMalformedXML),
		errors.Is(err, ublinvoice.ErrInvalidDate),
		errors.Is(err, ublinvoice.ErrInvalidNumber):
		return "rejected: malformed XML or a value of the wrong type"
	default:
		return "rejected: other UBL error"
	}
}

func TestRecipe4ClassifyParseErrors(t *testing.T) {
	invoiceXML, err := ublinvoice.GenerateInvoice(unitEdgeInvoice("INV-1"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ xml, wanted string }{
		{invoiceXML, "ok"},
		{"<?xml version=\"1.0\"?><!DOCTYPE Invoice [<!ENTITY a \"b\">]><Invoice xmlns=\"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2\"/>", "rejected: DTD/XXE disallowed"},
		{strings.Replace(invoiceXML, "<cbc:IssueDate>2026-01-15</cbc:IssueDate>", "<cbc:IssueDate>2026-02-30</cbc:IssueDate>", 1), "rejected: malformed XML or a value of the wrong type"},
		{strings.Replace(invoiceXML, "</Invoice>", "</Invoice>&#32;", 1), "rejected: malformed XML or a value of the wrong type"},
		{"<UnknownRoot/>", "rejected: unsupported root element"},
		{invoiceXML[:len(invoiceXML)/2], "rejected: malformed XML or a value of the wrong type"},
		{invoiceWith(strings.Repeat("<a>", 70) + strings.Repeat("</a>", 70)), "rejected: XML structure limit exceeded"},
	} {
		if got := classifyParseError([]byte(c.xml)); got != c.wanted {
			t.Errorf("%.60s: got %q, want %q", c.xml, got, c.wanted)
		}
	}
}
