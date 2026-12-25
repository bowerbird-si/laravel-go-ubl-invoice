// Peppol BIS Billing 3.0 / EN 16931 invoice example with strictly synthetic identifiers.
//
// The same example as the Rust port's examples/peppol_en16931.rs.
package main

import (
	"encoding/base64"
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func main() {
	vat := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}

	supplier := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("0000000000"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		Name:               ublinvoice.Ptr("Acme Example BV"),
		PostalAddress: &ublinvoice.Address{
			StreetName: ublinvoice.Ptr("Example Street 1"),
			CityName:   ublinvoice.Ptr("Exampleville"),
			PostalZone: ublinvoice.Ptr("9999"),
			Country:    &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")},
		},
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000000"),
			TaxScheme: vat,
		},
		LegalEntity: &ublinvoice.LegalEntity{
			RegistrationName: ublinvoice.Ptr("Acme Example BV"),
			CompanyID:        ublinvoice.Ptr("0000000000"),
			CompanyIDAttributes: []ublinvoice.XMLAttr{
				ublinvoice.Attr("schemeID", ublinvoice.EASCodeEnterpriseNumber),
			},
		},
		Contact: &ublinvoice.Contact{
			Name:           ublinvoice.Ptr("Jane Van Placeholder"),
			Telephone:      ublinvoice.Ptr("+32 2 555 01 00"),
			ElectronicMail: ublinvoice.Ptr("billing@supplier.example.test"),
		},
	}}

	customer := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("BE0000000001"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeBelgiumVATNumber),
		Name:               ublinvoice.Ptr("Beta Example NV"),
		PostalAddress: &ublinvoice.Address{
			StreetName: ublinvoice.Ptr("Sample Lane 42"),
			CityName:   ublinvoice.Ptr("Testburg"),
			PostalZone: ublinvoice.Ptr("8888"),
			Country:    &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")},
		},
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000001"),
			TaxScheme: vat,
		},
		LegalEntity: &ublinvoice.LegalEntity{RegistrationName: ublinvoice.Ptr("Beta Example NV")},
	}}

	payment := ublinvoice.NewPaymentMeans()
	payment.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
	payment.PaymentID = ublinvoice.Ptr("+++000/0000/00000+++")
	payment.PayeeFinancialAccount = &ublinvoice.PayeeFinancialAccount{
		ID:   ublinvoice.Ptr("BE00000000000000"),
		Name: ublinvoice.Ptr("Acme Example BV"),
		FinancialInstitutionBranch: &ublinvoice.FinancialInstitutionBranch{
			ID: ublinvoice.Ptr("EXMPXX00"),
		},
	}

	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(21))
	category.TaxScheme = vat

	invoice := ublinvoice.NewInvoice()
	invoice.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	invoice.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	invoice.ID = ublinvoice.Ptr("INV-2026-PEPPOL-01")
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 20)
	invoice.DueDate = ublinvoice.Date(2026, time.February, 19)
	invoice.BuyerReference = ublinvoice.Ptr("BUYER-PO-2026")
	invoice.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{{
		ID: ublinvoice.Ptr("PDF-COPY"),
		Attachment: &ublinvoice.Attachment{
			Base64Content: ublinvoice.Ptr(base64.StdEncoding.EncodeToString([]byte("%PDF-1.4\n%%EOF\n"))),
			FileName:      ublinvoice.Ptr("INV-2026-PEPPOL-01.pdf"),
			MimeType:      ublinvoice.Ptr("application/pdf"),
		},
	}}
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.PaymentMeans = []*ublinvoice.PaymentMeans{payment}
	invoice.PaymentTerms = &ublinvoice.PaymentTerms{Note: ublinvoice.Ptr("Net 30 days")}
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(42)),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(200)),
			TaxAmount:     ublinvoice.Ptr(ublinvoice.DecimalFromInt64(42)),
			TaxCategory:   category,
		}},
	}
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(200)),
		TaxExclusiveAmount:  ublinvoice.Ptr(ublinvoice.DecimalFromInt64(200)),
		TaxInclusiveAmount:  ublinvoice.Ptr(ublinvoice.DecimalFromInt64(242)),
		PayableAmount:       ublinvoice.Ptr(ublinvoice.DecimalFromInt64(242)),
	}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		InvoicedQuantity:    ublinvoice.Ptr(ublinvoice.DecimalFromInt64(2)),
		UnitCode:            ublinvoice.Ptr(ublinvoice.UnitCodeHour),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(200)),
		Item: &ublinvoice.Item{
			Name: ublinvoice.Ptr("Advisory hours"),
			ClassifiedTaxCategory: &ublinvoice.ClassifiedTaxCategory{
				ID:        ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate),
				Percent:   ublinvoice.Ptr(ublinvoice.DecimalFromInt64(21)),
				TaxScheme: vat,
			},
		},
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
	if *parsed.ProfileID != *invoice.ProfileID || *parsed.BuyerReference != "BUYER-PO-2026" {
		panic("the profile and the buyer reference are not read back")
	}
	fmt.Printf("Generated and parsed a Peppol BIS Billing 3.0 invoice (%d bytes).\n", len(xml))
}
