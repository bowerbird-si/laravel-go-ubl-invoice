package ublinvoice_test

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// TestCookbookRecipes compiles and verifies the core recipes documented in docs/cookbook.md.
func TestCookbookRecipes(t *testing.T) {
	t.Run("peppol_bis3_en16931_invoice", func(t *testing.T) {
		vatScheme := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
		countryBE := &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")}
		address := &ublinvoice.Address{
			StreetName: ublinvoice.Ptr("Example Street 1"),
			CityName:   ublinvoice.Ptr("Example City"),
			PostalZone: ublinvoice.Ptr("9000"),
			Country:    countryBE,
		}

		supplier := &ublinvoice.Party{
			Name:               ublinvoice.Ptr("Example Supplier BV"),
			EndpointID:         ublinvoice.Ptr("0000000000"),
			EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
			PostalAddress:      address,
			PartyTaxScheme: &ublinvoice.PartyTaxScheme{
				CompanyID: ublinvoice.Ptr("BE0000000000"),
				TaxScheme: vatScheme,
			},
			LegalEntity: &ublinvoice.LegalEntity{
				RegistrationName:    ublinvoice.Ptr("Example Supplier BV"),
				CompanyID:           ublinvoice.Ptr("0000000000"),
				CompanyIDAttributes: []ublinvoice.XMLAttr{ublinvoice.Attr("schemeID", ublinvoice.ICDCodeEnterpriseNumber)},
			},
		}

		customer := &ublinvoice.Party{
			Name:               ublinvoice.Ptr("Example Customer NV"),
			EndpointID:         ublinvoice.Ptr("0000000100"),
			EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
			PostalAddress:      address,
			PartyTaxScheme: &ublinvoice.PartyTaxScheme{
				CompanyID: ublinvoice.Ptr("BE0000000100"),
				TaxScheme: vatScheme,
			},
			LegalEntity: &ublinvoice.LegalEntity{
				RegistrationName: ublinvoice.Ptr("Example Customer NV"),
			},
		}

		pm := ublinvoice.NewPaymentMeans()
		pm.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
		pm.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
		pm.PaymentID = ublinvoice.Ptr("INV-2026-0042")
		pm.PayeeFinancialAccount = &ublinvoice.PayeeFinancialAccount{
			ID:                         ublinvoice.Ptr("BE00000000000000"),
			FinancialInstitutionBranch: &ublinvoice.FinancialInstitutionBranch{ID: ublinvoice.Ptr("TESTBE00")},
		}

		taxCat := ublinvoice.NewTaxCategory()
		taxCat.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
		taxCat.IDAttributes = []ublinvoice.XMLAttr{}
		taxCat.Percent = ublinvoice.Ptr(21.0)
		taxCat.TaxScheme = vatScheme

		line := ublinvoice.NewInvoiceLine()
		line.ID = ublinvoice.Ptr("1")
		line.InvoicedQuantity = ublinvoice.Ptr(4.0)
		line.UnitCode = ublinvoice.Ptr(ublinvoice.UnitCodeHour)
		line.LineExtensionAmount = ublinvoice.Ptr(400.0)
		line.Item = &ublinvoice.Item{
			Name: ublinvoice.Ptr("Architecture review"),
			ClassifiedTaxCategory: &ublinvoice.ClassifiedTaxCategory{
				ID:        ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate),
				Percent:   ublinvoice.Ptr(21.0),
				TaxScheme: vatScheme,
			},
		}
		line.Price = ublinvoice.NewPrice()
		line.Price.PriceAmount = ublinvoice.Ptr(100.0)

		inv := ublinvoice.NewInvoice()
		inv.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
		inv.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
		inv.ID = ublinvoice.Ptr("INV-2026-0042")
		inv.IssueDate = ublinvoice.Date(2026, time.December, 15)
		inv.DueDate = ublinvoice.Date(2027, time.January, 14)
		inv.BuyerReference = ublinvoice.Ptr("PO-2026-099")
		inv.AccountingSupplierParty = &ublinvoice.AccountingParty{Party: supplier}
		inv.AccountingCustomerParty = &ublinvoice.AccountingParty{Party: customer}
		inv.PaymentMeans = []*ublinvoice.PaymentMeans{pm}
		inv.TaxTotal = &ublinvoice.TaxTotal{
			TaxAmount: ublinvoice.Ptr(84.0),
			TaxSubTotals: []*ublinvoice.TaxSubTotal{
				{TaxableAmount: ublinvoice.Ptr(400.0), TaxAmount: ublinvoice.Ptr(84.0), TaxCategory: taxCat},
			},
		}
		inv.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
		inv.LegalMonetaryTotal.LineExtensionAmount = ublinvoice.Ptr(400.0)
		inv.LegalMonetaryTotal.TaxExclusiveAmount = ublinvoice.Ptr(400.0)
		inv.LegalMonetaryTotal.TaxInclusiveAmount = ublinvoice.Ptr(484.0)
		inv.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(484.0)
		inv.InvoiceLines = []*ublinvoice.InvoiceLine{line}

		// Recipe 3: inline PDF attachment
		pdfBase64 := base64.StdEncoding.EncodeToString([]byte("%PDF-1.4\n%%EOF\n"))
		inv.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{
			{
				ID:                  ublinvoice.Ptr("INV-2026-0042"),
				DocumentDescription: ublinvoice.Ptr("Human-readable invoice PDF"),
				Attachment: &ublinvoice.Attachment{
					Base64Content: ublinvoice.Ptr(pdfBase64),
					FileName:      ublinvoice.Ptr("INV-2026-0042.pdf"),
					MimeType:      ublinvoice.Ptr("application/pdf"),
				},
			},
		}

		xmlStr, err := ublinvoice.GenerateInvoice(inv)
		if err != nil {
			t.Fatalf("GenerateInvoice: %v", err)
		}
		if !strings.Contains(xmlStr, `<cbc:PaymentMeansCode>58</cbc:PaymentMeansCode>`) {
			t.Fatalf("expected attribute-free PaymentMeansCode 58:\n%s", xmlStr)
		}
		if !strings.Contains(xmlStr, `<cbc:ID>S</cbc:ID>`) {
			t.Fatalf("expected attribute-free TaxCategory ID S:\n%s", xmlStr)
		}
		parsed, err := ublinvoice.ParseInvoice([]byte(xmlStr))
		if err != nil {
			t.Fatalf("ParseInvoice: %v", err)
		}
		if *parsed.ID != "INV-2026-0042" || len(parsed.AdditionalDocumentReferences) != 1 {
			t.Fatalf("round-trip mismatch: id=%v refs=%d", parsed.ID, len(parsed.AdditionalDocumentReferences))
		}
	})

	t.Run("credit_note_with_billing_reference", func(t *testing.T) {
		cn := ublinvoice.NewCreditNote()
		cn.ID = ublinvoice.Ptr("CN-2026-0007")
		cn.IssueDate = ublinvoice.Date(2026, time.December, 16)
		cn.BillingReference = &ublinvoice.BillingReference{
			InvoiceDocumentReference: &ublinvoice.InvoiceDocumentReference{
				OriginalInvoiceID: ublinvoice.Ptr("INV-2026-0042"),
				IssueDate:         ublinvoice.Date(2026, time.December, 15),
			},
		}
		cn.AccountingSupplierParty = &ublinvoice.AccountingParty{
			Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
		}
		cn.AccountingCustomerParty = &ublinvoice.AccountingParty{
			Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
		}
		cn.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
		cn.LegalMonetaryTotal.LineExtensionAmount = ublinvoice.Ptr(100.0)
		cn.LegalMonetaryTotal.TaxExclusiveAmount = ublinvoice.Ptr(100.0)
		cn.LegalMonetaryTotal.TaxInclusiveAmount = ublinvoice.Ptr(121.0)
		cn.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(121.0)

		line := ublinvoice.NewCreditNoteLine()
		line.ID = ublinvoice.Ptr("1")
		line.CreditedQuantity = ublinvoice.Ptr(1.0)
		line.LineExtensionAmount = ublinvoice.Ptr(100.0)
		line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Credit adjustment")}
		line.Price = ublinvoice.NewPrice()
		line.Price.PriceAmount = ublinvoice.Ptr(100.0)
		cn.CreditNoteLines = []*ublinvoice.CreditNoteLine{line}

		xmlStr, err := ublinvoice.GenerateCreditNote(cn)
		if err != nil {
			t.Fatalf("GenerateCreditNote: %v", err)
		}
		parsed, err := ublinvoice.ParseCreditNote([]byte(xmlStr))
		if err != nil {
			t.Fatalf("ParseCreditNote: %v", err)
		}
		if parsed.BillingReference == nil || parsed.BillingReference.InvoiceDocumentReference == nil || *parsed.BillingReference.InvoiceDocumentReference.OriginalInvoiceID != "INV-2026-0042" {
			t.Fatalf("unexpected BillingReference: %+v", parsed.BillingReference)
		}
	})
}
