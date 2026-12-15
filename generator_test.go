package ublinvoice

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func buildSyntheticInvoice() *Invoice {
	country := &Country{IdentificationCode: Ptr("BE")}
	address := &Address{
		StreetName:           Ptr("Example Street"),
		AdditionalStreetName: Ptr("Suite 100"),
		BuildingNumber:       Ptr("1"),
		CityName:             Ptr("Example City"),
		PostalZone:           Ptr("9000"),
		CountrySubentity:     Ptr("East"),
		AddressLines: []*AddressLine{
			{Line: Ptr("Floor 2")},
		},
		Country: country,
	}

	taxScheme := &TaxScheme{ID: Ptr("VAT")}

	supplierParty := &Party{
		Name:                          Ptr("Example Supplier BV"),
		EndpointID:                    Ptr("0000000000"),
		EndpointIDSchemeID:            Ptr(EASCodeEnterpriseNumber),
		PartyIdentificationID:         Ptr("BE0000000000"),
		PartyIdentificationSchemeID:   Ptr(ICDCodeEnterpriseNumber),
		PartyIdentificationSchemeName: Ptr("KBO"),
		PostalAddress:                 address,
		PhysicalLocation:              address,
		PartyTaxScheme: &PartyTaxScheme{
			CompanyID: Ptr("BE0000000000"),
			TaxScheme: taxScheme,
		},
		LegalEntity: &LegalEntity{
			RegistrationName:    Ptr("Example Supplier BV"),
			CompanyID:           Ptr("0000000000"),
			CompanyIDAttributes: []XMLAttr{Attr("schemeID", ICDCodeEnterpriseNumber)},
			CompanyLegalForm:    Ptr("BV"),
		},
		Contact: &Contact{
			ID:             Ptr("SUP-1"),
			Name:           Ptr("Jane Van Placeholder"),
			Telephone:      Ptr("+32 2 555 01 00"),
			Telefax:        Ptr("+32 2 555 01 01"),
			ElectronicMail: Ptr("billing@example.com"),
		},
	}

	customerParty := &Party{
		Name:               Ptr("Example Customer NV"),
		EndpointID:         Ptr("0000000100"),
		EndpointIDSchemeID: Ptr(EASCodeEnterpriseNumber),
		PostalAddress:      address,
		PartyTaxScheme: &PartyTaxScheme{
			CompanyID: Ptr("BE0000000100"),
			TaxScheme: taxScheme,
		},
		LegalEntity: &LegalEntity{
			RegistrationName: Ptr("Example Customer NV"),
			CompanyID:        Ptr("0000000100"),
		},
		Contact: &Contact{
			Name:           Ptr("Accounts Payable"),
			ElectronicMail: Ptr("accounts@example.test"),
		},
	}

	line := NewInvoiceLine()
	line.ID = Ptr("1")
	line.Note = Ptr("Consulting hours")
	line.InvoicedQuantity = Ptr(2.5)
	line.LineExtensionAmount = Ptr(250.0)
	line.UnitCode = Ptr(UnitCodeHour)
	line.UnitCodeListID = Ptr("UNECERec20")
	line.AccountingCost = Ptr("CC-42")
	line.AccountingCostCode = Ptr("ACC-42")
	line.InvoicePeriod = &InvoicePeriod{
		StartDate: Date(2026, time.December, 1),
		EndDate:   Date(2026, time.December, 15),
	}
	line.OrderLineReference = &OrderLineReference{LineID: Ptr("PO-LINE-1")}
	line.AllowanceCharges = []*AllowanceCharge{
		{
			ChargeIndicator:           false,
			AllowanceChargeReasonCode: Ptr("95"),
			AllowanceChargeReason:     Ptr("Volume discount"),
			MultiplierFactorNumeric:   Ptr(10.0),
			Amount:                    Ptr(25.0),
			BaseAmount:                Ptr(250.0),
		},
	}
	line.TaxTotal = &TaxTotal{TaxAmount: Ptr(52.5)}
	line.Item = &Item{
		Description:                          Ptr("Engineering advisory"),
		Name:                                 Ptr("Consulting"),
		BuyersItemIdentification:             Ptr("BUY-1"),
		SellersItemIdentification:            Ptr("SELL-1"),
		StandardItemIdentification:           Ptr("0000000000001"),
		StandardItemIdentificationAttributes: []XMLAttr{Attr("schemeID", ICDCodeGTINGlobalTradeItemNumber)},
		OriginCountry:                        &Country{IdentificationCode: Ptr("BE")},
		CommodityClassification: &CommodityClassification{
			ItemClassificationCode:          Ptr("81111500"),
			ItemClassificationListID:        Ptr("UNSPSC"),
			ItemClassificationListVersionID: Ptr("19.0501"),
		},
		ClassifiedTaxCategory: &ClassifiedTaxCategory{
			ID:        Ptr(UNCL5305StandardRate),
			Percent:   Ptr(21.0),
			TaxScheme: taxScheme,
		},
		AdditionalItemProperties: []*AdditionalItemProperty{
			{Name: Ptr("Region"), Value: Ptr("EU")},
		},
	}
	line.Price = NewPrice()
	line.Price.PriceAmount = Ptr(100.0)
	line.Price.BaseQuantity = Ptr(1.0)
	line.Price.UnitCode = Ptr(UnitCodeHour)
	line.Price.UnitCodeListID = Ptr("UNECERec20")

	taxCat := NewTaxCategory()
	taxCat.ID = Ptr(UNCL5305StandardRate)
	taxCat.IDAttributes = []XMLAttr{}
	taxCat.Name = Ptr("VAT 21%")
	taxCat.Percent = Ptr(21.0)
	taxCat.TaxScheme = taxScheme

	pm := NewPaymentMeans()
	pm.PaymentMeansCode = Ptr(UNCL4461SEPACreditTransfer)
	pm.PaymentMeansCodeAttributes = []XMLAttr{}
	pm.PaymentDueDate = Date(2027, time.January, 14)
	pm.InstructionID = Ptr("INST-1")
	pm.InstructionNote = Ptr("Pay within 30 days")
	pm.PaymentID = Ptr("+++000/0000/00000+++")
	pm.PayeeFinancialAccount = &PayeeFinancialAccount{
		ID:                         Ptr("BE00000000000000"),
		Name:                       Ptr("Example Supplier BV"),
		FinancialInstitutionBranch: &FinancialInstitutionBranch{ID: Ptr("TESTBE00")},
	}
	pm.PaymentMandate = &PaymentMandate{
		ID: Ptr("MANDATE-001"),
		PayeeFinancialAccount: &PayeeFinancialAccount{
			ID: Ptr("NL00TEST0000000000"),
		},
	}

	inv := NewInvoice()
	inv.CustomizationID = Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	inv.ProfileID = Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	inv.ID = Ptr("INV-2026-0001")
	inv.CopyIndicator = Ptr(false)
	inv.IssueDate = Date(2026, time.December, 15)
	inv.IssueTime = TimeOfDay(10, 30, 0)
	inv.DueDate = Date(2027, time.January, 14)
	inv.Note = Ptr("Thank you for your business")
	inv.TaxPointDate = Date(2026, time.December, 15)
	inv.AccountingCostCode = Ptr("COST-1")
	inv.BuyerReference = Ptr("BUYER-REF-01")
	inv.InvoicePeriod = &InvoicePeriod{
		StartDate:       Date(2026, time.December, 1),
		EndDate:         Date(2026, time.December, 15),
		DescriptionCode: Ptr(3),
	}
	inv.OrderReference = &OrderReference{
		ID:           Ptr("PO-2026-001"),
		SalesOrderID: Ptr("SO-2026-001"),
		IssueDate:    Date(2026, time.November, 30),
	}
	inv.BillingReference = &BillingReference{
		InvoiceDocumentReference: &InvoiceDocumentReference{
			OriginalInvoiceID: Ptr("INV-2026-0000"),
			IssueDate:         Date(2026, time.November, 15),
		},
	}
	inv.ContractDocumentReference = &ContractDocumentReference{ID: Ptr("CTR-2026-1")}
	inv.DespatchDocumentReference = &DespatchDocumentReference{ID: Ptr("DSP-2026-1")}
	inv.ReceiptDocumentReference = &ReceiptDocumentReference{ID: Ptr("RCP-2026-1")}
	inv.OriginatorDocumentReference = &OriginatorDocumentReference{ID: Ptr("ORG-2026-1")}
	inv.ProjectReference = &ProjectReference{ID: Ptr("PRJ-2026-1")}
	inv.AdditionalDocumentReferences = []*AdditionalDocumentReference{
		{
			ID:                  Ptr("ATT-1"),
			DocumentTypeCode:    Ptr("130"),
			DocumentType:        Ptr("CommercialInvoice"),
			DocumentDescription: Ptr("Supporting summary"),
			Attachment: &Attachment{
				Base64Content:     Ptr("JVBERi0xLjQK"),
				FileName:          Ptr("summary.pdf"),
				MimeType:          Ptr("application/pdf"),
				ExternalReference: Ptr("https://example.test/invoices/summary.pdf"),
			},
		},
	}
	inv.AccountingSupplierParty = &AccountingParty{
		SupplierAssignedAccountID: Ptr("SUP-ACC-1"),
		Party:                     supplierParty,
	}
	inv.AccountingCustomerParty = &AccountingParty{
		SupplierAssignedAccountID: Ptr("CUST-ACC-1"),
		Party:                     customerParty,
		AccountingContact: &Contact{
			Name:           Ptr("Accounting Desk"),
			ElectronicMail: Ptr("accounting@example.test"),
		},
	}
	inv.PayeeParty = &PayeeParty{
		PartyIdentificationID:       Ptr("PAYEE-001"),
		PartyIdentificationSchemeID: Ptr(ICDCodeEnterpriseNumber),
		PartyName:                   Ptr("Example Payee BV"),
		PartyLegalEntityCompanyID:   Ptr("0000000200"),
	}
	inv.Delivery = &Delivery{
		ActualDeliveryDate: Date(2026, time.December, 14),
		DeliveryLocation:   &Address{Country: country},
		DeliveryParty:      &Party{Name: Ptr("Example Warehouse")},
	}
	inv.PaymentMeans = []*PaymentMeans{pm}
	inv.PaymentTerms = &PaymentTerms{
		Note:                      Ptr("30 days net"),
		SettlementDiscountPercent: Ptr(2.0),
		Amount:                    Ptr(5.0),
		SettlementPeriod: &SettlementPeriod{
			StartDate: Date(2026, time.December, 15),
			EndDate:   Date(2026, time.December, 25),
		},
	}
	inv.AllowanceCharges = []*AllowanceCharge{
		{
			ChargeIndicator:       true,
			AllowanceChargeReason: Ptr("Handling fee"),
			Amount:                Ptr(10.0),
			TaxCategory:           taxCat,
		},
	}
	inv.TaxTotal = &TaxTotal{
		TaxAmount: Ptr(54.6),
		TaxSubTotals: []*TaxSubTotal{
			{
				TaxableAmount: Ptr(260.0),
				TaxAmount:     Ptr(54.6),
				TaxCategory:   taxCat,
			},
		},
	}
	lmt := NewLegalMonetaryTotal()
	lmt.LineExtensionAmount = Ptr(250.0)
	lmt.TaxExclusiveAmount = Ptr(260.0)
	lmt.TaxInclusiveAmount = Ptr(314.6)
	lmt.AllowanceTotalAmount = Ptr(0.0)
	lmt.ChargeTotalAmount = Ptr(10.0)
	lmt.PrepaidAmount = Ptr(0.0)
	lmt.PayableRoundingAmount = Ptr(0.0)
	lmt.PayableAmount = Ptr(314.6)
	inv.LegalMonetaryTotal = lmt
	inv.InvoiceLines = []*InvoiceLine{line}
	return inv
}

func TestGenerateAndRoundTripInvoice(t *testing.T) {
	inv := buildSyntheticInvoice()
	xmlStr, err := GenerateInvoice(inv)
	if err != nil {
		t.Fatalf("GenerateInvoice failed: %v", err)
	}

	if !strings.HasPrefix(xmlStr, "<?xml version=\"1.0\"?>\n<Invoice xmlns=\"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2\"") {
		t.Fatalf("unexpected XML header:\n%s", xmlStr[:min(len(xmlStr), 200)])
	}
	if !strings.Contains(xmlStr, `<cbc:DurationMeasure unitCode="DAY">10</cbc:DurationMeasure>`) {
		t.Fatalf("expected SettlementPeriod DurationMeasure=10 in XML:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, `<cbc:EndpointID schemeID="0208">0000000000</cbc:EndpointID>`) {
		t.Fatalf("expected zero-padded EndpointID schemeID in XML")
	}

	parsed, err := ParseInvoice([]byte(xmlStr))
	if err != nil {
		t.Fatalf("ParseInvoice failed: %v", err)
	}
	if parsed.ID == nil || *parsed.ID != "INV-2026-0001" {
		t.Fatalf("parsed ID = %v, want INV-2026-0001", parsed.ID)
	}
	if parsed.DueDate == nil || formatDate(*parsed.DueDate) != "2027-01-14" {
		t.Fatalf("parsed DueDate = %v, want 2027-01-14", parsed.DueDate)
	}
	if parsed.ProjectReference == nil || parsed.ProjectReference.ID == nil || *parsed.ProjectReference.ID != "PRJ-2026-1" {
		t.Fatalf("parsed ProjectReference mismatch: %+v", parsed.ProjectReference)
	}
	if parsed.PayeeParty == nil || parsed.PayeeParty.PartyName == nil || *parsed.PayeeParty.PartyName != "Example Payee BV" {
		t.Fatalf("parsed PayeeParty mismatch: %+v", parsed.PayeeParty)
	}
	if len(parsed.InvoiceLines) != 1 || parsed.InvoiceLines[0].InvoicedQuantity == nil || *parsed.InvoiceLines[0].InvoicedQuantity != 2.5 {
		t.Fatalf("parsed InvoiceLines mismatch: %+v", parsed.InvoiceLines)
	}
	if parsed.InvoiceLines[0].UnitCode == nil || *parsed.InvoiceLines[0].UnitCode != UnitCodeHour {
		t.Fatalf("parsed line UnitCode = %v, want %s", parsed.InvoiceLines[0].UnitCode, UnitCodeHour)
	}
}

func TestGenerateAndRoundTripCreditNote(t *testing.T) {
	cn := NewCreditNote()
	cn.ID = Ptr("CN-2026-0001")
	cn.IssueDate = Date(2026, time.December, 15)
	cn.DueDate = Date(2027, time.January, 14) // Omitted in CreditNote XML like PHP
	cn.CreditNoteTypeCode = Ptr(InvoiceTypeSelfBillingCreditNote)
	cn.AccountingSupplierParty = &AccountingParty{Party: &Party{Name: Ptr("Example Supplier BV")}}
	cn.AccountingCustomerParty = &AccountingParty{Party: &Party{Name: Ptr("Example Customer NV")}}
	cn.LegalMonetaryTotal = NewLegalMonetaryTotal()
	cn.LegalMonetaryTotal.PayableAmount = Ptr(100.0)
	line := NewCreditNoteLine()
	line.ID = Ptr("1")
	line.CreditedQuantity = Ptr(2.0)
	line.LineExtensionAmount = Ptr(100.0)
	cn.CreditNoteLines = []*CreditNoteLine{line}

	xmlStr, err := GenerateCreditNote(cn, WithCurrency("USD"))
	if err != nil {
		t.Fatalf("GenerateCreditNote failed: %v", err)
	}
	if !strings.Contains(xmlStr, `<cbc:CreditNoteTypeCode>261</cbc:CreditNoteTypeCode>`) {
		t.Fatalf("expected CreditNoteTypeCode=261:\n%s", xmlStr)
	}
	if strings.Contains(xmlStr, `<cbc:DueDate>`) {
		t.Fatalf("CreditNote must not serialize DueDate:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, `<cbc:CreditedQuantity unitCode="C62">2</cbc:CreditedQuantity>`) {
		t.Fatalf("expected CreditedQuantity:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, `currencyID="USD"`) {
		t.Fatalf("expected USD currencyID:\n%s", xmlStr)
	}

	parsed, err := ParseCreditNote([]byte(xmlStr))
	if err != nil {
		t.Fatalf("ParseCreditNote failed: %v", err)
	}
	if parsed.CreditNoteTypeCode == nil || *parsed.CreditNoteTypeCode != InvoiceTypeSelfBillingCreditNote {
		t.Fatalf("parsed CreditNoteTypeCode = %v, want 261", parsed.CreditNoteTypeCode)
	}
	if len(parsed.CreditNoteLines) != 1 || parsed.CreditNoteLines[0].CreditedQuantity == nil || *parsed.CreditNoteLines[0].CreditedQuantity != 2.0 {
		t.Fatalf("parsed CreditNoteLines mismatch: %+v", parsed.CreditNoteLines)
	}
}

func TestGenerateAndRoundTripDebitNote(t *testing.T) {
	dn := NewDebitNote()
	dn.ID = Ptr("DN-2026-0001")
	dn.IssueDate = Date(2026, time.December, 15)
	dn.AccountingSupplierParty = &AccountingParty{Party: &Party{Name: Ptr("Example Supplier BV")}}
	dn.AccountingCustomerParty = &AccountingParty{Party: &Party{Name: Ptr("Example Customer NV")}}
	dn.LegalMonetaryTotal = NewLegalMonetaryTotal()
	dn.LegalMonetaryTotal.PayableAmount = Ptr(50.0)
	line := NewDebitNoteLine()
	line.ID = Ptr("1")
	line.DebitedQuantity = Ptr(1.0)
	line.LineExtensionAmount = Ptr(50.0)
	dn.DebitNoteLines = []*DebitNoteLine{line}

	xmlStr, err := GenerateDebitNote(dn)
	if err != nil {
		t.Fatalf("GenerateDebitNote failed: %v", err)
	}
	if strings.Contains(xmlStr, "TypeCode>") {
		t.Fatalf("DebitNote must not emit TypeCode:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, "<cac:RequestedMonetaryTotal>") {
		t.Fatalf("DebitNote must emit RequestedMonetaryTotal:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, `<cbc:DebitedQuantity unitCode="C62">1</cbc:DebitedQuantity>`) {
		t.Fatalf("expected DebitedQuantity:\n%s", xmlStr)
	}

	parsed, err := ParseDebitNote([]byte(xmlStr))
	if err != nil {
		t.Fatalf("ParseDebitNote failed: %v", err)
	}
	if parsed.LegalMonetaryTotal == nil || parsed.LegalMonetaryTotal.PayableAmount == nil || *parsed.LegalMonetaryTotal.PayableAmount != 50.0 {
		t.Fatalf("parsed RequestedMonetaryTotal mismatch: %+v", parsed.LegalMonetaryTotal)
	}
	if len(parsed.DebitNoteLines) != 1 || parsed.DebitNoteLines[0].DebitedQuantity == nil || *parsed.DebitNoteLines[0].DebitedQuantity != 1.0 {
		t.Fatalf("parsed DebitNoteLines mismatch: %+v", parsed.DebitNoteLines)
	}
}

func TestAttachmentFilePathAndLimit(t *testing.T) {
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "sample.pdf")
	pdfBytes := []byte("%PDF-1.4\n%synthetic test pdf\n%%EOF\n")
	if err := os.WriteFile(pdfPath, pdfBytes, 0o600); err != nil {
		t.Fatalf("write temp pdf: %v", err)
	}

	inv := NewInvoice()
	inv.ID = Ptr("INV-ATT-1")
	inv.IssueDate = Date(2026, time.December, 15)
	inv.AccountingSupplierParty = &AccountingParty{Party: &Party{Name: Ptr("Example Supplier BV")}}
	inv.AccountingCustomerParty = &AccountingParty{Party: &Party{Name: Ptr("Example Customer NV")}}
	inv.LegalMonetaryTotal = NewLegalMonetaryTotal()
	inv.InvoiceLines = []*InvoiceLine{NewInvoiceLine()}
	inv.AdditionalDocumentReferences = []*AdditionalDocumentReference{
		{
			ID:         Ptr("DOC-1"),
			Attachment: &Attachment{FilePath: Ptr(pdfPath)},
		},
	}

	xmlStr, err := GenerateInvoice(inv)
	if err != nil {
		t.Fatalf("GenerateInvoice with FilePath failed: %v", err)
	}
	if !strings.Contains(xmlStr, `mimeCode="application/pdf" filename="sample.pdf"`) {
		t.Fatalf("expected pdf mimeCode and filename in XML:\n%s", xmlStr)
	}

	// Enforce MaxAttachmentBytes limit.
	_, err = GenerateInvoice(inv, WithMaxAttachmentBytes(8))
	if !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("expected ErrAttachmentTooLarge, got %v", err)
	}

	// Enforce WithAllowFileAttachments(false).
	_, err = GenerateInvoice(inv, WithAllowFileAttachments(false))
	if !errors.Is(err, ErrAttachmentIO) {
		t.Fatalf("expected ErrAttachmentIO when file attachments disabled, got %v", err)
	}
}

func TestGeneratorConcurrentCurrencies(t *testing.T) {
	currencies := []string{"EUR", "USD", "GBP", "CHF"}
	errCh := make(chan error, len(currencies)*4)
	for _, cur := range currencies {
		for i := 0; i < 4; i++ {
			cur := cur
			go func() {
				inv := buildSyntheticInvoice()
				inv.DocumentCurrencyCode = Ptr(cur)
				out, err := GenerateInvoice(inv, WithCurrency(cur))
				if err != nil {
					errCh <- err
					return
				}
				if !strings.Contains(out, `currencyID="`+cur+`"`) {
					errCh <- errors.New("missing expected currencyID " + cur)
					return
				}
				errCh <- nil
			}()
		}
	}
	for i := 0; i < len(currencies)*4; i++ {
		if err := <-errCh; err != nil {
			t.Fatalf("concurrent generate failed: %v", err)
		}
	}
}

func TestValidationErrors(t *testing.T) {
	inv := NewInvoice()
	if _, err := GenerateInvoice(inv); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for missing ID, got %v", err)
	}

	att := &Attachment{}
	if err := att.Validate(); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for empty Attachment, got %v", err)
	}
	att2 := &Attachment{Base64Content: Ptr("AAAA")}
	if err := att2.Validate(); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for Base64Content without MimeType, got %v", err)
	}
	sp := &SettlementPeriod{}
	if err := sp.Validate(); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for empty SettlementPeriod, got %v", err)
	}
	ip := &InvoicePeriod{}
	if err := ip.Validate(); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for empty InvoicePeriod, got %v", err)
	}
	tc := NewTaxCategory()
	if err := tc.Validate(); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for empty TaxCategory, got %v", err)
	}
}
