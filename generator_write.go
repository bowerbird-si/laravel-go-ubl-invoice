// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License). The order of the elements and what
// the generator refuses are those of the UBL 2.1 schemas.

package ublinvoice

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func writeSimpleIDRef(w *xmlWriter, tag, id string) {
	w.openElement(tag)
	w.textElement("cbc:ID", id)
	w.closeElement(tag)
}

func writeInvoicePeriod(w *xmlWriter, period *InvoicePeriod) error {
	if err := period.Validate(); err != nil {
		return err
	}
	w.openElement("cac:InvoicePeriod")
	if period.StartDate != nil {
		w.textElement("cbc:StartDate", formatYMD(*period.StartDate))
	}
	if period.EndDate != nil {
		w.textElement("cbc:EndDate", formatYMD(*period.EndDate))
	}
	if period.DescriptionCode != nil {
		w.textElement("cbc:DescriptionCode", strconv.Itoa(*period.DescriptionCode))
	}
	w.closeElement("cac:InvoicePeriod")
	return nil
}

// writeOrderReference writes the reference with its ID: checkSchema refused one without it.
func writeOrderReference(w *xmlWriter, order *OrderReference) {
	w.openElement("cac:OrderReference")
	w.optionalTextElement("cbc:ID", order.ID)
	if order.SalesOrderID != nil {
		w.textElement("cbc:SalesOrderID", *order.SalesOrderID)
	}
	if order.IssueDate != nil {
		w.textElement("cbc:IssueDate", formatYMD(*order.IssueDate))
	}
	w.closeElement("cac:OrderReference")
}

func writeBillingReference(w *xmlWriter, br *BillingReference) error {
	if err := br.Validate(); err != nil {
		return err
	}
	w.openElement("cac:BillingReference")
	if reference := br.InvoiceDocumentReference; reference != nil {
		if err := reference.Validate(); err != nil {
			return err
		}
		w.openElement("cac:InvoiceDocumentReference")
		w.optionalTextElement("cbc:ID", reference.OriginalInvoiceID)
		if reference.IssueDate != nil {
			w.textElement("cbc:IssueDate", formatYMD(*reference.IssueDate))
		}
		w.closeElement("cac:InvoiceDocumentReference")
	}
	w.closeElement("cac:BillingReference")
	return nil
}

func writeOrderLineReference(w *xmlWriter, reference *OrderLineReference) error {
	if err := reference.Validate(); err != nil {
		return err
	}
	w.openElement("cac:OrderLineReference")
	w.optionalTextElement("cbc:LineID", reference.LineID)
	w.closeElement("cac:OrderLineReference")
	return nil
}

func (g *Generator) writeAdditionalDocumentReference(w *xmlWriter, reference *AdditionalDocumentReference) error {
	w.openElement("cac:AdditionalDocumentReference")
	w.optionalTextElement("cbc:ID", reference.ID)
	if reference.DocumentTypeCode != nil {
		w.textElement("cbc:DocumentTypeCode", *reference.DocumentTypeCode)
	}
	if reference.DocumentType != nil {
		w.textElement("cbc:DocumentType", *reference.DocumentType)
	}
	if reference.DocumentDescription != nil {
		w.textElement("cbc:DocumentDescription", *reference.DocumentDescription)
	}
	if reference.Attachment != nil {
		if err := g.writeAttachment(w, reference.Attachment); err != nil {
			return err
		}
	}
	w.closeElement("cac:AdditionalDocumentReference")
	return nil
}

// writeAttachment embeds the bytes of a file or the base64 text, and writes the external reference.
// A file is read only when the generator allows it, and never more than maxAttachmentBytes. Nothing
// is fetched from the external reference.
func (g *Generator) writeAttachment(w *xmlWriter, att *Attachment) error {
	// With file attachments disabled, a path is refused before anything on disk is looked at: the
	// error is then the same whether or not the file exists.
	if att.FilePath != nil && *att.FilePath != "" && !g.cfg.allowFileAttachments {
		return ErrFileAttachmentsDisabled
	}
	if err := att.Validate(); err != nil {
		return err
	}
	hasFile := att.FilePath != nil && *att.FilePath != ""
	hasBase64 := !phpEmptyString(att.Base64Content)
	hasExternal := !phpEmptyString(att.ExternalReference)
	if !hasFile && !hasBase64 && !hasExternal {
		w.emptyElement("cac:Attachment")
		return nil
	}
	w.openElement("cac:Attachment")
	if hasFile || hasBase64 {
		var content string
		var fileName, mimeType *string
		if hasFile {
			data, detected, err := g.readAttachmentFile(*att.FilePath)
			if err != nil {
				return err
			}
			content = encodeBase64(data)
			name, mime := filepath.Base(*att.FilePath), detected
			fileName, mimeType = &name, &mime
		} else {
			content, fileName, mimeType = *att.Base64Content, att.FileName, att.MimeType
		}
		// Text that is not base64 is refused where PHP writes it as it is.
		if _, err := decodeBase64(content); err != nil {
			return err
		}
		var attrs []XMLAttr
		if mimeType != nil {
			attrs = append(attrs, XMLAttr{Name: "mimeCode", Value: *mimeType})
		}
		if fileName != nil {
			attrs = append(attrs, XMLAttr{Name: "filename", Value: *fileName})
		}
		w.textElement("cbc:EmbeddedDocumentBinaryObject", content, attrs...)
	}
	if hasExternal {
		w.openElement("cac:ExternalReference")
		w.textElement("cbc:URI", *att.ExternalReference)
		w.closeElement("cac:ExternalReference")
	}
	w.closeElement("cac:Attachment")
	return nil
}

// readAttachmentFile reads a local file the application named, never one named in a document.
func (g *Generator) readAttachmentFile(path string) ([]byte, string, error) {
	if !g.cfg.allowFileAttachments {
		return nil, "", ErrFileAttachmentsDisabled
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", validationErr("FilePath", "Attachment at filePath does not exist")
		}
		return nil, "", fmt.Errorf("%w: %w", ErrAttachmentIO, err)
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("%w: attachment path is not a regular file", ErrAttachmentIO)
	}
	if info.Size() > g.cfg.maxAttachmentBytes {
		return nil, "", fmt.Errorf("%w: %d bytes exceeds %d-byte limit", ErrAttachmentTooLarge, info.Size(), g.cfg.maxAttachmentBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrAttachmentIO, err)
	}
	defer file.Close()
	// One byte over the limit says that the file grew since it was measured, where the limit leaves
	// room for one: with the largest limit the whole file is read.
	read := g.cfg.maxAttachmentBytes
	if read < math.MaxInt64 {
		read++
	}
	data, err := io.ReadAll(io.LimitReader(file, read))
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrAttachmentIO, err)
	}
	if int64(len(data)) > g.cfg.maxAttachmentBytes {
		return nil, "", fmt.Errorf("%w: exceeds %d-byte limit", ErrAttachmentTooLarge, g.cfg.maxAttachmentBytes)
	}
	return data, detectAttachmentMIME(path, data), nil
}

// detectAttachmentMIME gives the MIME type from the first bytes of the content, and from the
// extension of the file when they say nothing: application/pdf for a PDF, not what libmagic says,
// as PHP asks it. The table is the Rust port's, so that a document does not depend on the mime
// database of the host.
func detectAttachmentMIME(path string, data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return "application/pdf"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "image/gif"
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	}
	if byExtension, ok := mimeByExtension[strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))]; ok {
		return byExtension
	}
	return "application/octet-stream"
}

// mimeByExtension gives the MIME type of a file extension when the content says nothing: the
// table of the Rust port, not the mime database of the host.
var mimeByExtension = map[string]string{
	"pdf":  "application/pdf",
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
	"svg":  "image/svg+xml",
	"xml":  "application/xml",
	"csv":  "text/csv",
	"txt":  "text/plain",
	"json": "application/json",
	"zip":  "application/zip",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"odt":  "application/vnd.oasis.opendocument.text",
	"ods":  "application/vnd.oasis.opendocument.spreadsheet",
}

func writeAccountingParty(w *xmlWriter, tag string, ap *AccountingParty) {
	hasSupplierID := !phpEmptyString(ap.SupplierAssignedAccountID)
	// checkSchema refused the supplier's account ID on the supplier party; the customer party may
	// have it.
	if !hasSupplierID && ap.Party == nil && ap.AccountingContact == nil {
		w.emptyElement(tag)
		return
	}
	w.openElement(tag)
	if hasSupplierID {
		w.textElement("cbc:SupplierAssignedAccountID", *ap.SupplierAssignedAccountID)
	}
	if ap.Party != nil {
		writeParty(w, "cac:Party", ap.Party)
	}
	if ap.AccountingContact != nil {
		writeContact(w, "cac:AccountingContact", ap.AccountingContact)
	}
	w.closeElement(tag)
}

func writeParty(w *xmlWriter, tag string, p *Party) {
	hasEndpoint := p.EndpointID != nil && p.EndpointIDSchemeID != nil
	hasAny := hasEndpoint || p.PartyIdentificationID != nil || p.Name != nil || p.PostalAddress != nil ||
		p.PhysicalLocation != nil || p.PartyTaxScheme != nil || p.LegalEntity != nil || p.Contact != nil
	if !hasAny {
		w.emptyElement(tag)
		return
	}
	w.openElement(tag)
	if hasEndpoint {
		w.textElement("cbc:EndpointID", *p.EndpointID, XMLAttr{Name: "schemeID", Value: formatEndpointSchemeID(*p.EndpointIDSchemeID)})
	}
	if p.PartyIdentificationID != nil {
		var attrs []XMLAttr
		if !phpEmptyString(p.PartyIdentificationSchemeID) {
			attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *p.PartyIdentificationSchemeID})
		}
		if !phpEmptyString(p.PartyIdentificationSchemeName) {
			attrs = append(attrs, XMLAttr{Name: "schemeName", Value: *p.PartyIdentificationSchemeName})
		}
		w.openElement("cac:PartyIdentification")
		w.textElement("cbc:ID", *p.PartyIdentificationID, attrs...)
		w.closeElement("cac:PartyIdentification")
	}
	if p.Name != nil {
		w.openElement("cac:PartyName")
		w.textElement("cbc:Name", *p.Name)
		w.closeElement("cac:PartyName")
	}
	if p.PostalAddress != nil {
		writeAddress(w, "cac:PostalAddress", p.PostalAddress)
	}
	if p.PhysicalLocation != nil {
		w.openElement("cac:PhysicalLocation")
		writeAddress(w, "cac:Address", p.PhysicalLocation)
		w.closeElement("cac:PhysicalLocation")
	}
	if p.PartyTaxScheme != nil {
		writePartyTaxScheme(w, p.PartyTaxScheme)
	}
	if p.LegalEntity != nil {
		writeLegalEntity(w, p.LegalEntity)
	}
	if p.Contact != nil {
		writeContact(w, "cac:Contact", p.Contact)
	}
	w.closeElement(tag)
}

func writeAddress(w *xmlWriter, tag string, a *Address) {
	hasAny := a.StreetName != nil || a.AdditionalStreetName != nil || a.BuildingNumber != nil ||
		a.CityName != nil || a.PostalZone != nil || a.CountrySubentity != nil ||
		len(a.AddressLines) > 0 || a.Country != nil
	if !hasAny {
		w.emptyElement(tag)
		return
	}
	w.openElement(tag)
	if v := a.StreetName; v != nil {
		w.textElement("cbc:StreetName", *v)
	}
	if v := a.AdditionalStreetName; v != nil {
		w.textElement("cbc:AdditionalStreetName", *v)
	}
	if v := a.BuildingNumber; v != nil {
		w.textElement("cbc:BuildingNumber", *v)
	}
	if v := a.CityName; v != nil {
		w.textElement("cbc:CityName", *v)
	}
	if v := a.PostalZone; v != nil {
		w.textElement("cbc:PostalZone", *v)
	}
	if v := a.CountrySubentity; v != nil {
		w.textElement("cbc:CountrySubentity", *v)
	}
	for _, line := range a.AddressLines {
		if line != nil {
			writeAddressLine(w, line)
		}
	}
	if a.Country != nil {
		writeCountry(w, "cac:Country", a.Country)
	}
	w.closeElement(tag)
}

// writeAddressLine writes the line with its text: checkSchema refused one without it.
func writeAddressLine(w *xmlWriter, line *AddressLine) {
	w.openElement("cac:AddressLine")
	w.optionalTextElement("cbc:Line", line.Line)
	w.closeElement("cac:AddressLine")
}

func writeCountry(w *xmlWriter, tag string, c *Country) {
	w.openElement(tag)
	var attrs []XMLAttr
	// PHP writes the list as a fixed code, whatever the document says.
	if !phpEmptyString(c.ListID) {
		attrs = append(attrs, XMLAttr{Name: "listID", Value: "ISO3166-1:Alpha2"})
	}
	w.optionalTextElement("cbc:IdentificationCode", c.IdentificationCode, attrs...)
	w.closeElement(tag)
}

func writeContact(w *xmlWriter, tag string, c *Contact) {
	if c.ID == nil && c.Name == nil && c.Telephone == nil && c.Telefax == nil && c.ElectronicMail == nil {
		w.emptyElement(tag)
		return
	}
	w.openElement(tag)
	if v := c.ID; v != nil {
		w.textElement("cbc:ID", *v)
	}
	if v := c.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if v := c.Telephone; v != nil {
		w.textElement("cbc:Telephone", *v)
	}
	if v := c.Telefax; v != nil {
		w.textElement("cbc:Telefax", *v)
	}
	if v := c.ElectronicMail; v != nil {
		w.textElement("cbc:ElectronicMail", *v)
	}
	w.closeElement(tag)
}

func writeLegalEntity(w *xmlWriter, le *LegalEntity) {
	if le.RegistrationName == nil && le.CompanyID == nil && le.CompanyLegalForm == nil {
		w.emptyElement("cac:PartyLegalEntity")
		return
	}
	w.openElement("cac:PartyLegalEntity")
	if v := le.RegistrationName; v != nil {
		w.textElement("cbc:RegistrationName", *v)
	}
	if v := le.CompanyID; v != nil {
		w.textElement("cbc:CompanyID", *v, le.CompanyIDAttributes...)
	}
	if v := le.CompanyLegalForm; v != nil {
		w.textElement("cbc:CompanyLegalForm", *v, le.CompanyLegalFormAttributes...)
	}
	w.closeElement("cac:PartyLegalEntity")
}

func writePartyTaxScheme(w *xmlWriter, pts *PartyTaxScheme) {
	w.openElement("cac:PartyTaxScheme")
	if v := pts.RegistrationName; v != nil {
		w.textElement("cbc:RegistrationName", *v)
	}
	if v := pts.CompanyID; v != nil {
		w.textElement("cbc:CompanyID", *v)
	}
	if pts.TaxScheme != nil {
		writeTaxScheme(w, pts.TaxScheme)
	}
	w.closeElement("cac:PartyTaxScheme")
}

func writeTaxScheme(w *xmlWriter, ts *TaxScheme) {
	if ts.ID == nil && ts.Name == nil && ts.TaxTypeCode == nil && ts.CurrencyCode == nil {
		w.emptyElement("cac:TaxScheme")
		return
	}
	w.openElement("cac:TaxScheme")
	if v := ts.ID; v != nil {
		w.textElement("cbc:ID", *v)
	}
	if v := ts.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if v := ts.TaxTypeCode; v != nil {
		w.textElement("cbc:TaxTypeCode", *v)
	}
	if v := ts.CurrencyCode; v != nil {
		w.textElement("cbc:CurrencyCode", *v)
	}
	w.closeElement("cac:TaxScheme")
}

func writePayeeParty(w *xmlWriter, pp *PayeeParty) {
	if pp.PartyIdentificationID == nil && pp.PartyName == nil && pp.PartyLegalEntityCompanyID == nil {
		w.emptyElement("cac:PayeeParty")
		return
	}
	w.openElement("cac:PayeeParty")
	if pp.PartyIdentificationID != nil {
		var attrs []XMLAttr
		if !phpEmptyString(pp.PartyIdentificationSchemeID) {
			attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *pp.PartyIdentificationSchemeID})
		}
		w.openElement("cac:PartyIdentification")
		w.textElement("cbc:ID", *pp.PartyIdentificationID, attrs...)
		w.closeElement("cac:PartyIdentification")
	}
	if pp.PartyName != nil {
		w.openElement("cac:PartyName")
		w.textElement("cbc:Name", *pp.PartyName)
		w.closeElement("cac:PartyName")
	}
	if pp.PartyLegalEntityCompanyID != nil {
		w.openElement("cac:PartyLegalEntity")
		w.textElement("cbc:CompanyID", *pp.PartyLegalEntityCompanyID)
		w.closeElement("cac:PartyLegalEntity")
	}
	w.closeElement("cac:PayeeParty")
}

func writeDelivery(w *xmlWriter, delivery *Delivery) {
	if delivery.ActualDeliveryDate == nil && delivery.DeliveryLocation == nil && delivery.DeliveryParty == nil {
		w.emptyElement("cac:Delivery")
		return
	}
	w.openElement("cac:Delivery")
	if delivery.ActualDeliveryDate != nil {
		w.textElement("cbc:ActualDeliveryDate", formatYMD(*delivery.ActualDeliveryDate))
	}
	if delivery.DeliveryLocation != nil {
		w.openElement("cac:DeliveryLocation")
		writeAddress(w, "cac:Address", delivery.DeliveryLocation)
		w.closeElement("cac:DeliveryLocation")
	}
	if delivery.DeliveryParty != nil {
		writeParty(w, "cac:DeliveryParty", delivery.DeliveryParty)
	}
	w.closeElement("cac:Delivery")
}

func writePaymentMeans(w *xmlWriter, pm *PaymentMeans) {
	w.openElement("cac:PaymentMeans")
	attrs := pm.PaymentMeansCodeAttributes
	if attrs == nil {
		attrs = DefaultPaymentMeansCodeAttributes()
	}
	w.optionalTextElement("cbc:PaymentMeansCode", pm.PaymentMeansCode, attrs...)
	if pm.PaymentDueDate != nil {
		w.textElement("cbc:PaymentDueDate", formatYMD(*pm.PaymentDueDate))
	}
	if v := pm.InstructionID; v != nil {
		w.textElement("cbc:InstructionID", *v)
	}
	if v := pm.InstructionNote; v != nil {
		w.textElement("cbc:InstructionNote", *v)
	}
	if v := pm.PaymentID; v != nil {
		w.textElement("cbc:PaymentID", *v)
	}
	if pm.PayeeFinancialAccount != nil {
		writeFinancialAccount(w, "cac:PayeeFinancialAccount", pm.PayeeFinancialAccount)
	}
	if pm.PaymentMandate != nil {
		writePaymentMandate(w, pm.PaymentMandate)
	}
	w.closeElement("cac:PaymentMeans")
}

func writeFinancialAccount(w *xmlWriter, tag string, account *PayeeFinancialAccount) {
	if account.ID == nil && account.Name == nil && account.FinancialInstitutionBranch == nil {
		w.emptyElement(tag)
		return
	}
	w.openElement(tag)
	if v := account.ID; v != nil {
		w.textElement("cbc:ID", *v)
	}
	if v := account.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if branch := account.FinancialInstitutionBranch; branch != nil {
		if branch.ID == nil {
			w.emptyElement("cac:FinancialInstitutionBranch")
		} else {
			w.openElement("cac:FinancialInstitutionBranch")
			w.textElement("cbc:ID", *branch.ID)
			w.closeElement("cac:FinancialInstitutionBranch")
		}
	}
	w.closeElement(tag)
}

// writePaymentMandate writes the account of a mandate as cac:PayerFinancialAccount, the element the
// schema has there. PHP writes the payee's account element.
func writePaymentMandate(w *xmlWriter, mandate *PaymentMandate) {
	w.openElement("cac:PaymentMandate")
	w.optionalTextElement("cbc:ID", mandate.ID)
	if mandate.PayeeFinancialAccount != nil {
		writeFinancialAccount(w, "cac:PayerFinancialAccount", mandate.PayeeFinancialAccount)
	}
	w.closeElement("cac:PaymentMandate")
}

func writePaymentTerms(w *xmlWriter, pt *PaymentTerms, currencyID string) {
	if pt.Note == nil && pt.SettlementDiscountPercent == nil && pt.Amount == nil && pt.SettlementPeriod == nil {
		w.emptyElement("cac:PaymentTerms")
		return
	}
	w.openElement("cac:PaymentTerms")
	if v := pt.Note; v != nil {
		w.textElement("cbc:Note", *v)
	}
	if v := pt.SettlementDiscountPercent; v != nil {
		w.textElement("cbc:SettlementDiscountPercent", v.String())
	}
	if v := pt.Amount; v != nil {
		// The currency of the document. PHP writes EUR whatever currency it was given.
		w.textElement("cbc:Amount", FormatNumberFixed(*v, 2), XMLAttr{Name: "currencyID", Value: currencyID})
	}
	if pt.SettlementPeriod != nil {
		writeSettlementPeriod(w, pt.SettlementPeriod)
	}
	w.closeElement("cac:PaymentTerms")
}

// writeSettlementPeriod writes the days between the start date and the end date. PHP writes the days
// left after whole months: 5 for the 36 days from 2026-01-10 to 2026-02-15.
func writeSettlementPeriod(w *xmlWriter, sp *SettlementPeriod) {
	if err := sp.Validate(); err != nil {
		w.fail(err)
		return
	}
	w.openElement("cac:SettlementPeriod")
	if sp.StartDate != nil {
		w.textElement("cbc:StartDate", formatYMD(*sp.StartDate))
	}
	if sp.EndDate != nil {
		w.textElement("cbc:EndDate", formatYMD(*sp.EndDate))
	}
	if sp.StartDate != nil && sp.EndDate != nil {
		w.textElement("cbc:DurationMeasure", strconv.Itoa(daysBetween(*sp.StartDate, *sp.EndDate)), XMLAttr{Name: "unitCode", Value: "DAY"})
	}
	w.closeElement("cac:SettlementPeriod")
}

func writeAllowanceCharges(w *xmlWriter, charges []*AllowanceCharge, currencyID string) error {
	for _, charge := range charges {
		if charge == nil {
			continue
		}
		if err := writeAllowanceCharge(w, charge, currencyID); err != nil {
			return err
		}
	}
	return nil
}

func writeAllowanceCharge(w *xmlWriter, ac *AllowanceCharge, currencyID string) error {
	w.openElement("cac:AllowanceCharge")
	w.textElement("cbc:ChargeIndicator", phpBool(ac.ChargeIndicator))
	if v := ac.AllowanceChargeReasonCode; v != nil {
		w.textElement("cbc:AllowanceChargeReasonCode", *v)
	}
	if v := ac.AllowanceChargeReason; v != nil {
		w.textElement("cbc:AllowanceChargeReason", *v)
	}
	if v := ac.MultiplierFactorNumeric; v != nil {
		w.textElement("cbc:MultiplierFactorNumeric", FormatNumber(*v))
	}
	w.textElement("cbc:Amount", FormatNumberFixed(amountOrZero(ac.Amount), 2), XMLAttr{Name: "currencyID", Value: currencyID})
	if v := ac.BaseAmount; v != nil {
		w.textElement("cbc:BaseAmount", FormatNumberFixed(*v, 2), XMLAttr{Name: "currencyID", Value: currencyID})
	}
	if ac.TaxCategory != nil {
		if err := writeTaxCategory(w, ac.TaxCategory); err != nil {
			return err
		}
	}
	w.closeElement("cac:AllowanceCharge")
	return nil
}

func writeTaxCategory(w *xmlWriter, tc *TaxCategory) error {
	if err := tc.Validate(); err != nil {
		return err
	}
	w.openElement("cac:TaxCategory")
	attrs := tc.IDAttributes
	if attrs == nil {
		attrs = DefaultTaxCategoryIDAttributes()
	}
	w.optionalTextElement("cbc:ID", tc.EffectiveID(), attrs...)
	if v := tc.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if v := tc.Percent; v != nil {
		w.textElement("cbc:Percent", FormatNumberFixed(*v, 2))
	}
	if v := tc.TaxExemptionReasonCode; v != nil {
		w.textElement("cbc:TaxExemptionReasonCode", *v)
	}
	if v := tc.TaxExemptionReason; v != nil {
		w.textElement("cbc:TaxExemptionReason", *v)
	}
	if tc.TaxScheme != nil {
		writeTaxScheme(w, tc.TaxScheme)
	} else {
		w.emptyElement("cac:TaxScheme")
	}
	w.closeElement("cac:TaxCategory")
	return nil
}

// writeClassifiedTaxCategory writes the exemption reason code and the exemption reason each when it
// is set. PHP writes both only under a code, and the reason as an empty element when there is none.
func writeClassifiedTaxCategory(w *xmlWriter, tc *ClassifiedTaxCategory) error {
	if err := tc.Validate(); err != nil {
		return err
	}
	w.openElement("cac:ClassifiedTaxCategory")
	var attrs []XMLAttr
	if v := tc.SchemeID; v != nil {
		attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *v})
	}
	if v := tc.SchemeName; v != nil {
		attrs = append(attrs, XMLAttr{Name: "schemeName", Value: *v})
	}
	w.optionalTextElement("cbc:ID", tc.EffectiveID(), attrs...)
	if v := tc.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if v := tc.Percent; v != nil {
		w.textElement("cbc:Percent", FormatNumberFixed(*v, 2))
	}
	if v := tc.TaxExemptionReasonCode; v != nil {
		w.textElement("cbc:TaxExemptionReasonCode", *v)
	}
	if v := tc.TaxExemptionReason; v != nil {
		w.textElement("cbc:TaxExemptionReason", *v)
	}
	if tc.TaxScheme != nil {
		writeTaxScheme(w, tc.TaxScheme)
	} else {
		w.emptyElement("cac:TaxScheme")
	}
	w.closeElement("cac:ClassifiedTaxCategory")
	return nil
}

func writeTaxTotal(w *xmlWriter, tt *TaxTotal, currencyID string) error {
	if err := tt.Validate(); err != nil {
		return err
	}
	w.openElement("cac:TaxTotal")
	w.textElement("cbc:TaxAmount", FormatNumberFixed(amountOrZero(tt.TaxAmount), 2), XMLAttr{Name: "currencyID", Value: currencyID})
	for _, subtotal := range tt.TaxSubTotals {
		if subtotal == nil {
			continue
		}
		if err := writeTaxSubTotal(w, subtotal, currencyID); err != nil {
			return err
		}
	}
	w.closeElement("cac:TaxTotal")
	return nil
}

func writeTaxSubTotal(w *xmlWriter, st *TaxSubTotal, currencyID string) error {
	if err := st.Validate(); err != nil {
		return err
	}
	currency := XMLAttr{Name: "currencyID", Value: currencyID}
	w.openElement("cac:TaxSubtotal")
	w.textElement("cbc:TaxableAmount", FormatNumberFixed(amountOrZero(st.TaxableAmount), 2), currency)
	w.textElement("cbc:TaxAmount", FormatNumberFixed(amountOrZero(st.TaxAmount), 2), currency)
	// PHP passes the float itself to the XML there, which prints up to 14 significant digits.
	if v := st.Percent; v != nil {
		w.textElement("cbc:Percent", v.String())
	}
	if st.TaxCategory != nil {
		if err := writeTaxCategory(w, st.TaxCategory); err != nil {
			return err
		}
	}
	w.closeElement("cac:TaxSubtotal")
	return nil
}

func writeLegalMonetaryTotal(w *xmlWriter, tag string, total *LegalMonetaryTotal, currencyID string) {
	currency := XMLAttr{Name: "currencyID", Value: currencyID}
	w.openElement(tag)
	w.textElement("cbc:LineExtensionAmount", FormatNumberFixed(amountOrZero(total.LineExtensionAmount), 2), currency)
	w.textElement("cbc:TaxExclusiveAmount", FormatNumberFixed(amountOrZero(total.TaxExclusiveAmount), 2), currency)
	w.textElement("cbc:TaxInclusiveAmount", FormatNumberFixed(amountOrZero(total.TaxInclusiveAmount), 2), currency)
	if v := total.AllowanceTotalAmount; v != nil {
		w.textElement("cbc:AllowanceTotalAmount", FormatNumberFixed(*v, 2), currency)
	}
	if v := total.ChargeTotalAmount; v != nil {
		w.textElement("cbc:ChargeTotalAmount", FormatNumberFixed(*v, 2), currency)
	}
	if v := total.PrepaidAmount; v != nil {
		w.textElement("cbc:PrepaidAmount", FormatNumberFixed(*v, 2), currency)
	}
	if v := total.PayableRoundingAmount; v != nil {
		w.textElement("cbc:PayableRoundingAmount", FormatNumberFixed(*v, 2), currency)
	}
	w.textElement("cbc:PayableAmount", FormatNumberFixed(amountOrZero(total.PayableAmount), 2), currency)
	w.closeElement(tag)
}

// writeLine writes a line of the kind: on an invoice line the allowances and charges come before the
// tax total, on a credit note line and a debit note line after it.
func writeLine(w *xmlWriter, line *lineData, kind lineKind, currencyID string) error {
	tag := kind.tag()
	w.openElement(tag)
	w.optionalTextElement("cbc:ID", line.id)
	if line.note != nil && !phpEmptyString(line.note) {
		w.textElement("cbc:Note", *line.note)
	}
	var quantityAttrs []XMLAttr
	if line.unitCode != nil {
		quantityAttrs = append(quantityAttrs, XMLAttr{Name: "unitCode", Value: *line.unitCode})
	}
	if line.unitCodeListID != nil && !phpEmptyString(line.unitCodeListID) {
		quantityAttrs = append(quantityAttrs, XMLAttr{Name: "unitCodeListID", Value: *line.unitCodeListID})
	}
	w.textElement(kind.quantityTag(), FormatNumber(amountOrZero(line.quantity)), quantityAttrs...)
	w.textElement("cbc:LineExtensionAmount", FormatNumberFixed(amountOrZero(line.lineExtensionAmount), 2), XMLAttr{Name: "currencyID", Value: currencyID})
	if v := line.accountingCostCode; v != nil {
		w.textElement("cbc:AccountingCostCode", *v)
	}
	if v := line.accountingCost; v != nil {
		w.textElement("cbc:AccountingCost", *v)
	}
	if line.invoicePeriod != nil {
		if err := writeInvoicePeriod(w, line.invoicePeriod); err != nil {
			return err
		}
	}
	if line.orderLineReference != nil {
		if err := writeOrderLineReference(w, line.orderLineReference); err != nil {
			return err
		}
	}
	taxTotal := func() error {
		if line.taxTotal != nil {
			return writeTaxTotal(w, line.taxTotal, currencyID)
		}
		return nil
	}
	if kind == lineInvoice {
		if err := writeAllowanceCharges(w, line.allowanceCharges, currencyID); err != nil {
			return err
		}
		if err := taxTotal(); err != nil {
			return err
		}
	} else {
		if err := taxTotal(); err != nil {
			return err
		}
		if err := writeAllowanceCharges(w, line.allowanceCharges, currencyID); err != nil {
			return err
		}
	}
	if line.item != nil {
		if err := writeItem(w, line.item); err != nil {
			return err
		}
	}
	if line.price != nil {
		if err := writePrice(w, line.price, currencyID); err != nil {
			return err
		}
	}
	w.closeElement(tag)
	return nil
}

func writeItem(w *xmlWriter, item *Item) error {
	w.openElement("cac:Item")
	if v := item.Description; v != nil && !phpEmptyString(v) {
		w.textElement("cbc:Description", *v)
	}
	w.optionalTextElement("cbc:Name", item.Name)
	if v := item.BuyersItemIdentification; v != nil && !phpEmptyString(v) {
		w.openElement("cac:BuyersItemIdentification")
		w.textElement("cbc:ID", *v)
		w.closeElement("cac:BuyersItemIdentification")
	}
	if v := item.SellersItemIdentification; v != nil && !phpEmptyString(v) {
		w.openElement("cac:SellersItemIdentification")
		w.textElement("cbc:ID", *v)
		w.closeElement("cac:SellersItemIdentification")
	}
	if v := item.StandardItemIdentification; v != nil && !phpEmptyString(v) {
		w.openElement("cac:StandardItemIdentification")
		w.textElement("cbc:ID", *v, item.StandardItemIdentificationAttributes...)
		w.closeElement("cac:StandardItemIdentification")
	}
	if item.OriginCountry != nil {
		writeCountry(w, "cac:OriginCountry", item.OriginCountry)
	}
	if item.CommodityClassification != nil {
		writeCommodityClassification(w, item.CommodityClassification)
	}
	if item.ClassifiedTaxCategory != nil {
		if err := writeClassifiedTaxCategory(w, item.ClassifiedTaxCategory); err != nil {
			return err
		}
	}
	for _, property := range item.AdditionalItemProperties {
		if property != nil {
			writeAdditionalItemProperty(w, property)
		}
	}
	w.closeElement("cac:Item")
	return nil
}

func writeCommodityClassification(w *xmlWriter, cc *CommodityClassification) {
	w.openElement("cac:CommodityClassification")
	listID := ""
	if cc.ItemClassificationListID != nil {
		listID = *cc.ItemClassificationListID
	}
	attrs := []XMLAttr{{Name: "listID", Value: listID}}
	if v := cc.ItemClassificationListVersionID; v != nil && !phpEmptyString(v) {
		attrs = append(attrs, XMLAttr{Name: "listVersionID", Value: *v})
	}
	code := ""
	if cc.ItemClassificationCode != nil {
		code = *cc.ItemClassificationCode
	}
	w.textElement("cbc:ItemClassificationCode", code, attrs...)
	w.closeElement("cac:CommodityClassification")
}

func writeAdditionalItemProperty(w *xmlWriter, property *AdditionalItemProperty) {
	if property.Name == nil && property.Value == nil {
		w.emptyElement("cac:AdditionalItemProperty")
		return
	}
	w.openElement("cac:AdditionalItemProperty")
	if v := property.Name; v != nil {
		w.textElement("cbc:Name", *v)
	}
	if v := property.Value; v != nil {
		w.textElement("cbc:Value", *v)
	}
	w.closeElement("cac:AdditionalItemProperty")
}

func writePrice(w *xmlWriter, price *Price, currencyID string) error {
	w.openElement("cac:Price")
	w.textElement("cbc:PriceAmount", FormatNumber(amountOrZero(price.PriceAmount)), XMLAttr{Name: "currencyID", Value: currencyID})
	if price.BaseQuantity != nil {
		var attrs []XMLAttr
		if price.UnitCode != nil {
			attrs = append(attrs, XMLAttr{Name: "unitCode", Value: *price.UnitCode})
		}
		if v := price.UnitCodeListID; v != nil && !phpEmptyString(v) {
			attrs = append(attrs, XMLAttr{Name: "unitCodeListID", Value: *v})
		}
		w.textElement("cbc:BaseQuantity", FormatNumber(*price.BaseQuantity), attrs...)
	}
	if price.AllowanceCharge != nil {
		if err := writeAllowanceCharge(w, price.AllowanceCharge, currencyID); err != nil {
			return err
		}
	}
	w.closeElement("cac:Price")
	return nil
}

// phpNumeric is the text PHP's is_numeric takes: a number, with a fraction and an exponent.
var phpNumeric = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// formatEndpointSchemeID does what the PHP package does with the scheme of an endpoint ID: a number
// is written with at least four digits.
func formatEndpointSchemeID(schemeID string) string {
	trimmed := strings.Trim(schemeID, " \t\n\r\x0b\x0c")
	if trimmed == "" || !phpNumeric.MatchString(trimmed) {
		return schemeID
	}
	if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return fmt.Sprintf("%04d", n)
	}
	number, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsInf(number, 0) || math.IsNaN(number) {
		return schemeID
	}
	truncated := math.Trunc(number)
	const int64Limit = 9223372036854775808.0
	if truncated >= -int64Limit && truncated < int64Limit {
		return fmt.Sprintf("%04d", int64(truncated))
	}
	return schemeID
}

// phpEmptyString is PHP's empty() on a string: one that is not set, empty, or "0".
func phpEmptyString(s *string) bool {
	return s == nil || *s == "" || *s == "0"
}
