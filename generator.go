// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License).

package ublinvoice

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DefaultMaxAttachmentBytes is the default maximum size (25 MiB) for a file
// read via Attachment.FilePath during XML generation.
const DefaultMaxAttachmentBytes int64 = 25 * 1024 * 1024

// GeneratorOption configures a Generator.
type GeneratorOption func(*generatorConfig)

type generatorConfig struct {
	currencyID           string
	maxAttachmentBytes   int64
	allowFileAttachments bool
}

// WithCurrency overrides the currencyID attribute written on monetary amounts
// (defaults to "EUR"), matching the $currencyId parameter of PHP Generator methods.
func WithCurrency(currencyID string) GeneratorOption {
	return func(c *generatorConfig) {
		c.currencyID = currencyID
	}
}

// WithMaxAttachmentBytes sets the maximum file size in bytes that Attachment.FilePath
// may read when embedding a file into XML. Non-positive values keep DefaultMaxAttachmentBytes.
func WithMaxAttachmentBytes(maxBytes int64) GeneratorOption {
	return func(c *generatorConfig) {
		if maxBytes > 0 {
			c.maxAttachmentBytes = maxBytes
		}
	}
}

// WithAllowFileAttachments controls whether Attachment.FilePath is permitted to
// read files from the local filesystem during XML generation. Defaults to true
// in the core package and false in laravelublinvoice.
func WithAllowFileAttachments(allow bool) GeneratorOption {
	return func(c *generatorConfig) {
		c.allowFileAttachments = allow
	}
}

// Generator serializes UBL 2.1 Invoice, CreditNote, and DebitNote models into XML,
// corresponding to NumNum\UBL\Generator in PHP. Unlike PHP's static Generator::$currencyID,
// Generator is safe for concurrent use across goroutines.
type Generator struct {
	cfg generatorConfig
}

// NewGenerator constructs a Generator with the given options.
func NewGenerator(opts ...GeneratorOption) *Generator {
	cfg := generatorConfig{
		currencyID:           "EUR",
		maxAttachmentBytes:   DefaultMaxAttachmentBytes,
		allowFileAttachments: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &Generator{cfg: cfg}
}

// GenerateInvoice serializes an Invoice into OASIS UBL 2.1 XML using a one-shot Generator,
// matching PHP Generator::invoice($invoice, $currencyId).
func GenerateInvoice(inv *Invoice, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).Invoice(inv)
}

// GenerateCreditNote serializes a CreditNote into OASIS UBL 2.1 XML using a one-shot Generator,
// matching PHP Generator::creditNote($creditNote, $currencyId).
func GenerateCreditNote(cn *CreditNote, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).CreditNote(cn)
}

// GenerateDebitNote serializes a DebitNote into OASIS UBL 2.1 XML using a one-shot Generator,
// matching PHP Generator::debitNote($debitNote, $currencyId).
func GenerateDebitNote(dn *DebitNote, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).DebitNote(dn)
}

// Invoice serializes an Invoice document into OASIS UBL 2.1 XML, matching
// PHP Generator::invoice().
func (g *Generator) Invoice(inv *Invoice) (string, error) {
	if err := inv.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineAdapter, 0, len(inv.InvoiceLines))
	for _, l := range inv.InvoiceLines {
		if l == nil {
			continue
		}
		lines = append(lines, lineAdapter{
			tagName:             "InvoiceLine",
			quantityTagName:     "InvoicedQuantity",
			id:                  l.ID,
			quantity:            l.InvoicedQuantity,
			lineExtensionAmount: l.LineExtensionAmount,
			unitCode:            l.UnitCode,
			unitCodeListID:      l.UnitCodeListID,
			taxTotal:            l.TaxTotal,
			invoicePeriod:       l.InvoicePeriod,
			orderLineReference:  l.OrderLineReference,
			note:                l.Note,
			item:                l.Item,
			price:               l.Price,
			accountingCostCode:  l.AccountingCostCode,
			accountingCost:      l.AccountingCost,
			allowanceCharges:    l.AllowanceCharges,
		})
	}
	return g.writeDocument(docAdapter{
		xmlTagName:                   "Invoice",
		rootNamespace:                NamespaceInvoice,
		ublVersionID:                 inv.UBLVersionID,
		customizationID:              inv.CustomizationID,
		profileID:                    inv.ProfileID,
		id:                           inv.ID,
		copyIndicator:                inv.CopyIndicator,
		issueDate:                    inv.IssueDate,
		issueTime:                    inv.IssueTime,
		dueDate:                      inv.DueDate,
		typeCode:                     inv.InvoiceTypeCode,
		note:                         inv.Note,
		taxPointDate:                 inv.TaxPointDate,
		documentCurrencyCode:         inv.DocumentCurrencyCode,
		accountingCostCode:           inv.AccountingCostCode,
		buyerReference:               inv.BuyerReference,
		invoicePeriod:                inv.InvoicePeriod,
		orderReference:               inv.OrderReference,
		billingReference:             inv.BillingReference,
		contractDocumentReference:    inv.ContractDocumentReference,
		despatchDocumentReference:    inv.DespatchDocumentReference,
		receiptDocumentReference:     inv.ReceiptDocumentReference,
		additionalDocumentReferences: inv.AdditionalDocumentReferences,
		originatorDocumentReference:  inv.OriginatorDocumentReference,
		projectReference:             inv.ProjectReference,
		accountingSupplierParty:      inv.AccountingSupplierParty,
		accountingCustomerParty:      inv.AccountingCustomerParty,
		payeeParty:                   inv.PayeeParty,
		delivery:                     inv.Delivery,
		paymentMeans:                 inv.PaymentMeans,
		paymentTerms:                 inv.PaymentTerms,
		allowanceCharges:             inv.AllowanceCharges,
		taxTotal:                     inv.TaxTotal,
		legalMonetaryTotal:           inv.LegalMonetaryTotal,
		lines:                        lines,
	})
}

// CreditNote serializes a CreditNote document into OASIS UBL 2.1 XML, matching
// PHP Generator::creditNote().
func (g *Generator) CreditNote(cn *CreditNote) (string, error) {
	if err := cn.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineAdapter, 0, len(cn.CreditNoteLines))
	for _, l := range cn.CreditNoteLines {
		if l == nil {
			continue
		}
		lines = append(lines, lineAdapter{
			tagName:             "CreditNoteLine",
			quantityTagName:     "CreditedQuantity",
			id:                  l.ID,
			quantity:            l.CreditedQuantity,
			lineExtensionAmount: l.LineExtensionAmount,
			unitCode:            l.UnitCode,
			unitCodeListID:      l.UnitCodeListID,
			taxTotal:            l.TaxTotal,
			invoicePeriod:       l.InvoicePeriod,
			orderLineReference:  l.OrderLineReference,
			note:                l.Note,
			item:                l.Item,
			price:               l.Price,
			accountingCostCode:  l.AccountingCostCode,
			accountingCost:      l.AccountingCost,
			allowanceCharges:    l.AllowanceCharges,
		})
	}
	return g.writeDocument(docAdapter{
		xmlTagName:                   "CreditNote",
		rootNamespace:                NamespaceCreditNote,
		ublVersionID:                 cn.UBLVersionID,
		customizationID:              cn.CustomizationID,
		profileID:                    cn.ProfileID,
		id:                           cn.ID,
		copyIndicator:                cn.CopyIndicator,
		issueDate:                    cn.IssueDate,
		issueTime:                    cn.IssueTime,
		dueDate:                      cn.DueDate,
		typeCode:                     cn.CreditNoteTypeCode,
		note:                         cn.Note,
		taxPointDate:                 cn.TaxPointDate,
		documentCurrencyCode:         cn.DocumentCurrencyCode,
		accountingCostCode:           cn.AccountingCostCode,
		buyerReference:               cn.BuyerReference,
		invoicePeriod:                cn.InvoicePeriod,
		orderReference:               cn.OrderReference,
		billingReference:             cn.BillingReference,
		contractDocumentReference:    cn.ContractDocumentReference,
		despatchDocumentReference:    cn.DespatchDocumentReference,
		receiptDocumentReference:     cn.ReceiptDocumentReference,
		additionalDocumentReferences: cn.AdditionalDocumentReferences,
		originatorDocumentReference:  cn.OriginatorDocumentReference,
		projectReference:             cn.ProjectReference,
		accountingSupplierParty:      cn.AccountingSupplierParty,
		accountingCustomerParty:      cn.AccountingCustomerParty,
		payeeParty:                   cn.PayeeParty,
		delivery:                     cn.Delivery,
		paymentMeans:                 cn.PaymentMeans,
		paymentTerms:                 cn.PaymentTerms,
		allowanceCharges:             cn.AllowanceCharges,
		taxTotal:                     cn.TaxTotal,
		legalMonetaryTotal:           cn.LegalMonetaryTotal,
		lines:                        lines,
	})
}

// DebitNote serializes a DebitNote document into OASIS UBL 2.1 XML, matching
// PHP Generator::debitNote().
func (g *Generator) DebitNote(dn *DebitNote) (string, error) {
	if err := dn.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineAdapter, 0, len(dn.DebitNoteLines))
	for _, l := range dn.DebitNoteLines {
		if l == nil {
			continue
		}
		lines = append(lines, lineAdapter{
			tagName:             "DebitNoteLine",
			quantityTagName:     "DebitedQuantity",
			id:                  l.ID,
			quantity:            l.DebitedQuantity,
			lineExtensionAmount: l.LineExtensionAmount,
			unitCode:            l.UnitCode,
			unitCodeListID:      l.UnitCodeListID,
			taxTotal:            l.TaxTotal,
			invoicePeriod:       l.InvoicePeriod,
			orderLineReference:  l.OrderLineReference,
			note:                l.Note,
			item:                l.Item,
			price:               l.Price,
			accountingCostCode:  l.AccountingCostCode,
			accountingCost:      l.AccountingCost,
			allowanceCharges:    l.AllowanceCharges,
		})
	}
	return g.writeDocument(docAdapter{
		xmlTagName:                   "DebitNote",
		rootNamespace:                NamespaceDebitNote,
		ublVersionID:                 dn.UBLVersionID,
		customizationID:              dn.CustomizationID,
		profileID:                    dn.ProfileID,
		id:                           dn.ID,
		copyIndicator:                dn.CopyIndicator,
		issueDate:                    dn.IssueDate,
		issueTime:                    dn.IssueTime,
		dueDate:                      dn.DueDate,
		typeCode:                     dn.DebitNoteTypeCode,
		note:                         dn.Note,
		taxPointDate:                 dn.TaxPointDate,
		documentCurrencyCode:         dn.DocumentCurrencyCode,
		accountingCostCode:           dn.AccountingCostCode,
		buyerReference:               dn.BuyerReference,
		invoicePeriod:                dn.InvoicePeriod,
		orderReference:               dn.OrderReference,
		billingReference:             dn.BillingReference,
		contractDocumentReference:    dn.ContractDocumentReference,
		despatchDocumentReference:    dn.DespatchDocumentReference,
		receiptDocumentReference:     dn.ReceiptDocumentReference,
		additionalDocumentReferences: dn.AdditionalDocumentReferences,
		originatorDocumentReference:  dn.OriginatorDocumentReference,
		projectReference:             dn.ProjectReference,
		accountingSupplierParty:      dn.AccountingSupplierParty,
		accountingCustomerParty:      dn.AccountingCustomerParty,
		payeeParty:                   dn.PayeeParty,
		delivery:                     dn.Delivery,
		paymentMeans:                 dn.PaymentMeans,
		paymentTerms:                 dn.PaymentTerms,
		allowanceCharges:             dn.AllowanceCharges,
		taxTotal:                     dn.TaxTotal,
		legalMonetaryTotal:           dn.LegalMonetaryTotal,
		lines:                        lines,
	})
}

type docAdapter struct {
	xmlTagName                   string
	rootNamespace                string
	ublVersionID                 *string
	customizationID              *string
	profileID                    *string
	id                           *string
	copyIndicator                *bool
	issueDate                    *time.Time
	issueTime                    *time.Time
	dueDate                      *time.Time
	typeCode                     *int
	note                         *string
	taxPointDate                 *time.Time
	documentCurrencyCode         *string
	accountingCostCode           *string
	buyerReference               *string
	invoicePeriod                *InvoicePeriod
	orderReference               *OrderReference
	billingReference             *BillingReference
	contractDocumentReference    *ContractDocumentReference
	despatchDocumentReference    *DespatchDocumentReference
	receiptDocumentReference     *ReceiptDocumentReference
	additionalDocumentReferences []*AdditionalDocumentReference
	originatorDocumentReference  *OriginatorDocumentReference
	projectReference             *ProjectReference
	accountingSupplierParty      *AccountingParty
	accountingCustomerParty      *AccountingParty
	payeeParty                   *PayeeParty
	delivery                     *Delivery
	paymentMeans                 []*PaymentMeans
	paymentTerms                 *PaymentTerms
	allowanceCharges             []*AllowanceCharge
	taxTotal                     *TaxTotal
	legalMonetaryTotal           *LegalMonetaryTotal
	lines                        []lineAdapter
}

type lineAdapter struct {
	tagName             string
	quantityTagName     string
	id                  *string
	quantity            *float64
	lineExtensionAmount *float64
	unitCode            *string
	unitCodeListID      *string
	taxTotal            *TaxTotal
	invoicePeriod       *InvoicePeriod
	orderLineReference  *OrderLineReference
	note                *string
	item                *Item
	price               *Price
	accountingCostCode  *string
	accountingCost      *string
	allowanceCharges    []*AllowanceCharge
}

func (g *Generator) writeDocument(d docAdapter) (string, error) {
	w := newXMLWriter()

	w.startElement(
		d.xmlTagName,
		XMLAttr{Name: "xmlns", Value: d.rootNamespace},
		XMLAttr{Name: "xmlns:cbc", Value: NamespaceCBC},
		XMLAttr{Name: "xmlns:cac", Value: NamespaceCAC},
	)

	w.writeElement("cbc:UBLVersionID", d.ublVersionID)
	w.writeElement("cbc:CustomizationID", d.customizationID)

	if d.profileID != nil {
		w.writeElement("cbc:ProfileID", d.profileID)
	}

	w.writeElement("cbc:ID", d.id)

	if d.copyIndicator != nil {
		if *d.copyIndicator {
			w.writeElementText("cbc:CopyIndicator", "true")
		} else {
			w.writeElementText("cbc:CopyIndicator", "false")
		}
	}

	w.writeElementText("cbc:IssueDate", formatDate(*d.issueDate))

	if d.issueTime != nil {
		w.writeElementText("cbc:IssueTime", formatTime(*d.issueTime))
	}

	if d.dueDate != nil && d.xmlTagName == "Invoice" {
		w.writeElementText("cbc:DueDate", formatDate(*d.dueDate))
	}

	if d.typeCode != nil && d.xmlTagName != "DebitNote" {
		w.writeElementText("cbc:"+d.xmlTagName+"TypeCode", strconv.Itoa(*d.typeCode))
	}

	if d.note != nil {
		w.writeElement("cbc:Note", d.note)
	}

	if d.taxPointDate != nil {
		w.writeElementText("cbc:TaxPointDate", formatDate(*d.taxPointDate))
	}

	w.writeElement("cbc:DocumentCurrencyCode", d.documentCurrencyCode)

	if d.accountingCostCode != nil {
		w.writeElement("cbc:AccountingCostCode", d.accountingCostCode)
	}

	if phpNotNullLoose(d.buyerReference) {
		w.writeElement("cbc:BuyerReference", d.buyerReference)
	}

	if d.invoicePeriod != nil {
		if err := g.writeInvoicePeriod(w, d.invoicePeriod); err != nil {
			return "", err
		}
	}

	if d.orderReference != nil {
		g.writeOrderReference(w, d.orderReference)
	}

	if d.billingReference != nil {
		if err := g.writeBillingReference(w, d.billingReference); err != nil {
			return "", err
		}
	}

	if d.contractDocumentReference != nil {
		g.writeIDRef(w, "cac:ContractDocumentReference", d.contractDocumentReference.ID)
	}

	if d.despatchDocumentReference != nil {
		g.writeIDRef(w, "cac:DespatchDocumentReference", d.despatchDocumentReference.ID)
	}

	if d.receiptDocumentReference != nil {
		g.writeIDRef(w, "cac:ReceiptDocumentReference", d.receiptDocumentReference.ID)
	}

	for _, adr := range d.additionalDocumentReferences {
		if adr == nil {
			continue
		}
		if err := g.writeAdditionalDocumentReference(w, adr); err != nil {
			return "", err
		}
	}

	if d.originatorDocumentReference != nil {
		g.writeIDRef(w, "cac:OriginatorDocumentReference", d.originatorDocumentReference.ID)
	}

	if d.projectReference != nil {
		g.writeIDRef(w, "cac:ProjectReference", d.projectReference.ID)
	}

	g.writeAccountingParty(w, "cac:AccountingSupplierParty", d.accountingSupplierParty)
	g.writeAccountingParty(w, "cac:AccountingCustomerParty", d.accountingCustomerParty)

	if d.payeeParty != nil {
		g.writePayeeParty(w, d.payeeParty)
	}

	if d.delivery != nil {
		g.writeDelivery(w, d.delivery)
	}

	for _, pm := range d.paymentMeans {
		if pm == nil {
			continue
		}
		g.writePaymentMeans(w, pm)
	}

	if d.paymentTerms != nil {
		if err := g.writePaymentTerms(w, d.paymentTerms); err != nil {
			return "", err
		}
	}

	for _, ac := range d.allowanceCharges {
		if ac == nil {
			continue
		}
		if err := g.writeAllowanceCharge(w, ac); err != nil {
			return "", err
		}
	}

	if d.taxTotal != nil {
		if err := g.writeTaxTotal(w, d.taxTotal); err != nil {
			return "", err
		}
	}

	monetaryTag := "cac:LegalMonetaryTotal"
	if d.xmlTagName == "DebitNote" {
		monetaryTag = "cac:RequestedMonetaryTotal"
	}
	if err := g.writeLegalMonetaryTotal(w, monetaryTag, d.legalMonetaryTotal); err != nil {
		return "", err
	}

	for _, line := range d.lines {
		if err := g.writeLine(w, line); err != nil {
			return "", err
		}
	}

	w.endElement()
	return w.String(), nil
}

func (g *Generator) writeIDRef(w *xmlWriter, tag string, id *string) {
	w.startElement(tag)
	if id != nil {
		w.writeElement("cbc:ID", id)
	}
	w.endElement()
}

func (g *Generator) writeAccountingParty(w *xmlWriter, tag string, ap *AccountingParty) {
	w.startElement(tag)
	if !phpEmptyString(ap.SupplierAssignedAccountID) {
		w.writeElement("cbc:SupplierAssignedAccountID", ap.SupplierAssignedAccountID)
	}
	if ap.Party != nil {
		w.startElement("cac:Party")
		g.writePartyBody(w, ap.Party)
		w.endElement()
	}
	if ap.AccountingContact != nil {
		w.startElement("cac:AccountingContact")
		g.writeContactBody(w, ap.AccountingContact)
		w.endElement()
	}
	w.endElement()
}

func (g *Generator) writePartyBody(w *xmlWriter, p *Party) {
	if p.EndpointID != nil && p.EndpointIDSchemeID != nil {
		w.writeElement("cbc:EndpointID", p.EndpointID, XMLAttr{
			Name:  "schemeID",
			Value: formatEndpointSchemeID(*p.EndpointIDSchemeID),
		})
	}
	if p.PartyIdentificationID != nil {
		var attrs []XMLAttr
		if !phpEmptyString(p.PartyIdentificationSchemeID) {
			attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *p.PartyIdentificationSchemeID})
		}
		if !phpEmptyString(p.PartyIdentificationSchemeName) {
			attrs = append(attrs, XMLAttr{Name: "schemeName", Value: *p.PartyIdentificationSchemeName})
		}
		w.startElement("cac:PartyIdentification")
		w.writeElement("cbc:ID", p.PartyIdentificationID, attrs...)
		w.endElement()
	}
	if p.Name != nil {
		w.startElement("cac:PartyName")
		w.writeElement("cbc:Name", p.Name)
		w.endElement()
	}
	if p.PostalAddress != nil {
		w.startElement("cac:PostalAddress")
		g.writeAddressBody(w, p.PostalAddress)
		w.endElement()
	}
	if p.PhysicalLocation != nil {
		w.startElement("cac:PhysicalLocation")
		w.startElement("cac:Address")
		g.writeAddressBody(w, p.PhysicalLocation)
		w.endElement()
		w.endElement()
	}
	if p.PartyTaxScheme != nil {
		w.startElement("cac:PartyTaxScheme")
		g.writePartyTaxSchemeBody(w, p.PartyTaxScheme)
		w.endElement()
	}
	if p.LegalEntity != nil {
		w.startElement("cac:PartyLegalEntity")
		g.writeLegalEntityBody(w, p.LegalEntity)
		w.endElement()
	}
	if p.Contact != nil {
		w.startElement("cac:Contact")
		g.writeContactBody(w, p.Contact)
		w.endElement()
	}
}

func (g *Generator) writePayeeParty(w *xmlWriter, p *PayeeParty) {
	w.startElement("cac:PayeeParty")
	if p.PartyIdentificationID != nil {
		var attrs []XMLAttr
		if !phpEmptyString(p.PartyIdentificationSchemeID) {
			attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *p.PartyIdentificationSchemeID})
		}
		w.startElement("cac:PartyIdentification")
		w.writeElement("cbc:ID", p.PartyIdentificationID, attrs...)
		w.endElement()
	}
	if p.PartyName != nil {
		w.startElement("cac:PartyName")
		w.writeElement("cbc:Name", p.PartyName)
		w.endElement()
	}
	if p.PartyLegalEntityCompanyID != nil {
		w.startElement("cac:PartyLegalEntity")
		w.writeElement("cbc:CompanyID", p.PartyLegalEntityCompanyID)
		w.endElement()
	}
	w.endElement()
}

func (g *Generator) writeAddressBody(w *xmlWriter, a *Address) {
	if a.StreetName != nil {
		w.writeElement("cbc:StreetName", a.StreetName)
	}
	if a.AdditionalStreetName != nil {
		w.writeElement("cbc:AdditionalStreetName", a.AdditionalStreetName)
	}
	if a.BuildingNumber != nil {
		w.writeElement("cbc:BuildingNumber", a.BuildingNumber)
	}
	if a.CityName != nil {
		w.writeElement("cbc:CityName", a.CityName)
	}
	if a.PostalZone != nil {
		w.writeElement("cbc:PostalZone", a.PostalZone)
	}
	if a.CountrySubentity != nil {
		w.writeElement("cbc:CountrySubentity", a.CountrySubentity)
	}
	for _, al := range a.AddressLines {
		if al == nil {
			continue
		}
		w.startElement("cac:AddressLine")
		if al.Line != nil {
			w.writeElement("cbc:Line", al.Line)
		}
		w.endElement()
	}
	if a.Country != nil {
		w.startElement("cac:Country")
		g.writeCountryBody(w, a.Country)
		w.endElement()
	}
}

func (g *Generator) writeCountryBody(w *xmlWriter, c *Country) {
	var attrs []XMLAttr
	if !phpEmptyString(c.ListID) {
		attrs = append(attrs, XMLAttr{Name: "listID", Value: "ISO3166-1:Alpha2"})
	}
	w.writeElement("cbc:IdentificationCode", c.IdentificationCode, attrs...)
}

func (g *Generator) writeContactBody(w *xmlWriter, c *Contact) {
	if c.ID != nil {
		w.writeElement("cbc:ID", c.ID)
	}
	if c.Name != nil {
		w.writeElement("cbc:Name", c.Name)
	}
	if c.Telephone != nil {
		w.writeElement("cbc:Telephone", c.Telephone)
	}
	if c.Telefax != nil {
		w.writeElement("cbc:Telefax", c.Telefax)
	}
	if c.ElectronicMail != nil {
		w.writeElement("cbc:ElectronicMail", c.ElectronicMail)
	}
}

func (g *Generator) writeLegalEntityBody(w *xmlWriter, le *LegalEntity) {
	if le.RegistrationName != nil {
		w.writeElement("cbc:RegistrationName", le.RegistrationName)
	}
	if le.CompanyID != nil {
		w.writeElement("cbc:CompanyID", le.CompanyID, le.CompanyIDAttributes...)
	}
	if le.CompanyLegalForm != nil {
		w.writeElement("cbc:CompanyLegalForm", le.CompanyLegalForm, le.CompanyLegalFormAttributes...)
	}
}

func (g *Generator) writePartyTaxSchemeBody(w *xmlWriter, pts *PartyTaxScheme) {
	if pts.RegistrationName != nil {
		w.writeElement("cbc:RegistrationName", pts.RegistrationName)
	}
	if pts.CompanyID != nil {
		w.writeElement("cbc:CompanyID", pts.CompanyID)
	}
	if pts.TaxScheme != nil {
		w.startElement("cac:TaxScheme")
		g.writeTaxSchemeBody(w, pts.TaxScheme)
		w.endElement()
	}
}

func (g *Generator) writeTaxSchemeBody(w *xmlWriter, ts *TaxScheme) {
	if ts.ID != nil {
		w.writeElement("cbc:ID", ts.ID)
	}
	if ts.Name != nil {
		w.writeElement("cbc:Name", ts.Name)
	}
	if ts.TaxTypeCode != nil {
		w.writeElement("cbc:TaxTypeCode", ts.TaxTypeCode)
	}
	if ts.CurrencyCode != nil {
		w.writeElement("cbc:CurrencyCode", ts.CurrencyCode)
	}
}

func (g *Generator) writeDelivery(w *xmlWriter, d *Delivery) {
	w.startElement("cac:Delivery")
	if d.ActualDeliveryDate != nil {
		w.writeElementText("cbc:ActualDeliveryDate", formatDate(*d.ActualDeliveryDate))
	}
	if d.DeliveryLocation != nil {
		w.startElement("cac:DeliveryLocation")
		w.startElement("cac:Address")
		g.writeAddressBody(w, d.DeliveryLocation)
		w.endElement()
		w.endElement()
	}
	if d.DeliveryParty != nil {
		w.startElement("cac:DeliveryParty")
		g.writePartyBody(w, d.DeliveryParty)
		w.endElement()
	}
	w.endElement()
}

func (g *Generator) writePaymentMeans(w *xmlWriter, pm *PaymentMeans) {
	w.startElement("cac:PaymentMeans")
	attrs := pm.PaymentMeansCodeAttributes
	if attrs == nil {
		attrs = DefaultPaymentMeansCodeAttributes()
	}
	w.writeElement("cbc:PaymentMeansCode", pm.PaymentMeansCode, attrs...)

	if pm.PaymentDueDate != nil {
		w.writeElementText("cbc:PaymentDueDate", formatDate(*pm.PaymentDueDate))
	}
	if pm.InstructionID != nil {
		w.writeElement("cbc:InstructionID", pm.InstructionID)
	}
	if pm.InstructionNote != nil {
		w.writeElement("cbc:InstructionNote", pm.InstructionNote)
	}
	if pm.PaymentID != nil {
		w.writeElement("cbc:PaymentID", pm.PaymentID)
	}
	if pm.PayeeFinancialAccount != nil {
		g.writePayeeFinancialAccount(w, pm.PayeeFinancialAccount)
	}
	if pm.PaymentMandate != nil {
		g.writePaymentMandate(w, pm.PaymentMandate)
	}
	w.endElement()
}

func (g *Generator) writePayeeFinancialAccount(w *xmlWriter, pfa *PayeeFinancialAccount) {
	w.startElement("cac:PayeeFinancialAccount")
	if pfa.ID != nil {
		w.writeElement("cbc:ID", pfa.ID)
	}
	if pfa.Name != nil {
		w.writeElement("cbc:Name", pfa.Name)
	}
	if pfa.FinancialInstitutionBranch != nil {
		w.startElement("cac:FinancialInstitutionBranch")
		if pfa.FinancialInstitutionBranch.ID != nil {
			w.writeElement("cbc:ID", pfa.FinancialInstitutionBranch.ID)
		}
		w.endElement()
	}
	w.endElement()
}

func (g *Generator) writePaymentMandate(w *xmlWriter, pm *PaymentMandate) {
	w.startElement("cac:PaymentMandate")
	w.writeElement("cbc:ID", pm.ID)
	if pm.PayeeFinancialAccount != nil {
		g.writePayeeFinancialAccount(w, pm.PayeeFinancialAccount)
	}
	w.endElement()
}

func (g *Generator) writePaymentTerms(w *xmlWriter, pt *PaymentTerms) error {
	w.startElement("cac:PaymentTerms")
	if pt.Note != nil {
		w.writeElement("cbc:Note", pt.Note)
	}
	if pt.SettlementDiscountPercent != nil {
		if err := checkFinite("SettlementDiscountPercent", *pt.SettlementDiscountPercent); err != nil {
			return err
		}
		w.writeElementText("cbc:SettlementDiscountPercent", formatPHPRawFloat(*pt.SettlementDiscountPercent))
	}
	if pt.Amount != nil {
		if err := checkFinite("PaymentTerms.Amount", *pt.Amount); err != nil {
			return err
		}
		// PHP PaymentTerms::xmlSerialize hardcodes currencyID='EUR'.
		w.writeElementText("cbc:Amount", FormatNumberFixed(*pt.Amount, 2), XMLAttr{Name: "currencyID", Value: "EUR"})
	}
	if pt.SettlementPeriod != nil {
		if err := g.writeSettlementPeriod(w, pt.SettlementPeriod); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeSettlementPeriod(w *xmlWriter, sp *SettlementPeriod) error {
	if err := sp.Validate(); err != nil {
		return err
	}
	w.startElement("cac:SettlementPeriod")
	if sp.StartDate != nil {
		w.writeElementText("cbc:StartDate", formatDate(*sp.StartDate))
	}
	if sp.EndDate != nil {
		w.writeElementText("cbc:EndDate", formatDate(*sp.EndDate))
	}
	if sp.StartDate != nil && sp.EndDate != nil {
		days := phpDateDiffDays(*sp.EndDate, *sp.StartDate)
		w.writeElementText("cbc:DurationMeasure", strconv.Itoa(days), XMLAttr{Name: "unitCode", Value: "DAY"})
	}
	w.endElement()
	return nil
}

func (g *Generator) writeAllowanceCharge(w *xmlWriter, ac *AllowanceCharge) error {
	w.startElement("cac:AllowanceCharge")
	if ac.ChargeIndicator {
		w.writeElementText("cbc:ChargeIndicator", "true")
	} else {
		w.writeElementText("cbc:ChargeIndicator", "false")
	}
	if ac.AllowanceChargeReasonCode != nil {
		w.writeElement("cbc:AllowanceChargeReasonCode", ac.AllowanceChargeReasonCode)
	}
	if ac.AllowanceChargeReason != nil {
		w.writeElement("cbc:AllowanceChargeReason", ac.AllowanceChargeReason)
	}
	if ac.MultiplierFactorNumeric != nil {
		if err := checkFinite("MultiplierFactorNumeric", *ac.MultiplierFactorNumeric); err != nil {
			return err
		}
		w.writeElementText("cbc:MultiplierFactorNumeric", FormatNumber(*ac.MultiplierFactorNumeric))
	}

	amount := 0.0
	if ac.Amount != nil {
		if err := checkFinite("AllowanceCharge.Amount", *ac.Amount); err != nil {
			return err
		}
		amount = *ac.Amount
	}
	w.writeElementText("cbc:Amount", FormatNumberFixed(amount, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})

	if ac.BaseAmount != nil {
		if err := checkFinite("AllowanceCharge.BaseAmount", *ac.BaseAmount); err != nil {
			return err
		}
		w.writeElementText("cbc:BaseAmount", FormatNumberFixed(*ac.BaseAmount, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})
	}
	if ac.TaxCategory != nil {
		if err := g.writeTaxCategory(w, ac.TaxCategory); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeTaxTotal(w *xmlWriter, tt *TaxTotal) error {
	if err := tt.Validate(); err != nil {
		return err
	}
	w.startElement("cac:TaxTotal")
	w.writeElementText("cbc:TaxAmount", FormatNumberFixed(*tt.TaxAmount, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})
	for _, st := range tt.TaxSubTotals {
		if st == nil {
			continue
		}
		if err := g.writeTaxSubTotal(w, st); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeTaxSubTotal(w *xmlWriter, st *TaxSubTotal) error {
	if err := st.Validate(); err != nil {
		return err
	}
	w.startElement("cac:TaxSubtotal")
	w.writeElementText("cbc:TaxableAmount", FormatNumberFixed(*st.TaxableAmount, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})
	w.writeElementText("cbc:TaxAmount", FormatNumberFixed(*st.TaxAmount, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})
	if st.Percent != nil {
		if err := checkFinite("TaxSubTotal.Percent", *st.Percent); err != nil {
			return err
		}
		w.writeElementText("cbc:Percent", formatPHPRawFloat(*st.Percent))
	}
	if err := g.writeTaxCategory(w, st.TaxCategory); err != nil {
		return err
	}
	w.endElement()
	return nil
}

func (g *Generator) writeTaxCategory(w *xmlWriter, tc *TaxCategory) error {
	if err := tc.Validate(); err != nil {
		return err
	}
	w.startElement("cac:TaxCategory")
	attrs := tc.IDAttributes
	if attrs == nil {
		attrs = DefaultTaxCategoryIDAttributes()
	}
	w.writeElement("cbc:ID", tc.EffectiveID(), attrs...)
	if tc.Name != nil {
		w.writeElement("cbc:Name", tc.Name)
	}
	if tc.Percent != nil {
		if err := checkFinite("TaxCategory.Percent", *tc.Percent); err != nil {
			return err
		}
		w.writeElementText("cbc:Percent", FormatNumberFixed(*tc.Percent, 2))
	}
	if tc.TaxExemptionReasonCode != nil {
		w.writeElement("cbc:TaxExemptionReasonCode", tc.TaxExemptionReasonCode)
	}
	if tc.TaxExemptionReason != nil {
		w.writeElement("cbc:TaxExemptionReason", tc.TaxExemptionReason)
	}
	w.startElement("cac:TaxScheme")
	if tc.TaxScheme != nil {
		g.writeTaxSchemeBody(w, tc.TaxScheme)
	}
	w.endElement()
	w.endElement()
	return nil
}

func (g *Generator) writeClassifiedTaxCategory(w *xmlWriter, ctc *ClassifiedTaxCategory) error {
	if err := ctc.Validate(); err != nil {
		return err
	}
	w.startElement("cac:ClassifiedTaxCategory")
	var attrs []XMLAttr
	if ctc.SchemeID != nil {
		attrs = append(attrs, XMLAttr{Name: "schemeID", Value: *ctc.SchemeID})
	}
	if ctc.SchemeName != nil {
		attrs = append(attrs, XMLAttr{Name: "schemeName", Value: *ctc.SchemeName})
	}
	w.writeElement("cbc:ID", ctc.EffectiveID(), attrs...)
	if ctc.Name != nil {
		w.writeElement("cbc:Name", ctc.Name)
	}
	if ctc.Percent != nil {
		if err := checkFinite("ClassifiedTaxCategory.Percent", *ctc.Percent); err != nil {
			return err
		}
		w.writeElementText("cbc:Percent", FormatNumberFixed(*ctc.Percent, 2))
	}
	if ctc.TaxExemptionReasonCode != nil {
		w.writeElement("cbc:TaxExemptionReasonCode", ctc.TaxExemptionReasonCode)
		w.writeElement("cbc:TaxExemptionReason", ctc.TaxExemptionReason)
	}
	w.startElement("cac:TaxScheme")
	if ctc.TaxScheme != nil {
		g.writeTaxSchemeBody(w, ctc.TaxScheme)
	}
	w.endElement()
	w.endElement()
	return nil
}

func (g *Generator) writeLegalMonetaryTotal(w *xmlWriter, tag string, lmt *LegalMonetaryTotal) error {
	w.startElement(tag)
	currAttr := XMLAttr{Name: "currencyID", Value: g.cfg.currencyID}

	lineExt := 0.0
	if lmt.LineExtensionAmount != nil {
		if err := checkFinite("LineExtensionAmount", *lmt.LineExtensionAmount); err != nil {
			return err
		}
		lineExt = *lmt.LineExtensionAmount
	}
	w.writeElementText("cbc:LineExtensionAmount", FormatNumberFixed(lineExt, 2), currAttr)

	taxExcl := 0.0
	if lmt.TaxExclusiveAmount != nil {
		if err := checkFinite("TaxExclusiveAmount", *lmt.TaxExclusiveAmount); err != nil {
			return err
		}
		taxExcl = *lmt.TaxExclusiveAmount
	}
	w.writeElementText("cbc:TaxExclusiveAmount", FormatNumberFixed(taxExcl, 2), currAttr)

	taxIncl := 0.0
	if lmt.TaxInclusiveAmount != nil {
		if err := checkFinite("TaxInclusiveAmount", *lmt.TaxInclusiveAmount); err != nil {
			return err
		}
		taxIncl = *lmt.TaxInclusiveAmount
	}
	w.writeElementText("cbc:TaxInclusiveAmount", FormatNumberFixed(taxIncl, 2), currAttr)

	if lmt.AllowanceTotalAmount != nil {
		if err := checkFinite("AllowanceTotalAmount", *lmt.AllowanceTotalAmount); err != nil {
			return err
		}
		w.writeElementText("cbc:AllowanceTotalAmount", FormatNumberFixed(*lmt.AllowanceTotalAmount, 2), currAttr)
	}
	if lmt.ChargeTotalAmount != nil {
		if err := checkFinite("ChargeTotalAmount", *lmt.ChargeTotalAmount); err != nil {
			return err
		}
		w.writeElementText("cbc:ChargeTotalAmount", FormatNumberFixed(*lmt.ChargeTotalAmount, 2), currAttr)
	}
	if lmt.PrepaidAmount != nil {
		if err := checkFinite("PrepaidAmount", *lmt.PrepaidAmount); err != nil {
			return err
		}
		w.writeElementText("cbc:PrepaidAmount", FormatNumberFixed(*lmt.PrepaidAmount, 2), currAttr)
	}
	if lmt.PayableRoundingAmount != nil {
		if err := checkFinite("PayableRoundingAmount", *lmt.PayableRoundingAmount); err != nil {
			return err
		}
		w.writeElementText("cbc:PayableRoundingAmount", FormatNumberFixed(*lmt.PayableRoundingAmount, 2), currAttr)
	}

	payable := 0.0
	if lmt.PayableAmount != nil {
		if err := checkFinite("PayableAmount", *lmt.PayableAmount); err != nil {
			return err
		}
		payable = *lmt.PayableAmount
	}
	w.writeElementText("cbc:PayableAmount", FormatNumberFixed(payable, 2), currAttr)

	w.endElement()
	return nil
}

func (g *Generator) writeLine(w *xmlWriter, l lineAdapter) error {
	w.startElement("cac:" + l.tagName)
	w.writeElement("cbc:ID", l.id)

	if !phpEmptyString(l.note) {
		w.writeElement("cbc:Note", l.note)
	}

	unitCode := UnitCodeUnit
	if l.unitCode != nil {
		unitCode = *l.unitCode
	}
	qtyAttrs := []XMLAttr{{Name: "unitCode", Value: unitCode}}
	if !phpEmptyString(l.unitCodeListID) {
		qtyAttrs = append(qtyAttrs, XMLAttr{Name: "unitCodeListID", Value: *l.unitCodeListID})
	}
	qty := 0.0
	if l.quantity != nil {
		if err := checkFinite(l.quantityTagName, *l.quantity); err != nil {
			return err
		}
		qty = *l.quantity
	}
	w.writeElementText("cbc:"+l.quantityTagName, FormatNumber(qty), qtyAttrs...)

	lineExt := 0.0
	if l.lineExtensionAmount != nil {
		if err := checkFinite("LineExtensionAmount", *l.lineExtensionAmount); err != nil {
			return err
		}
		lineExt = *l.lineExtensionAmount
	}
	w.writeElementText("cbc:LineExtensionAmount", FormatNumberFixed(lineExt, 2), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})

	if l.accountingCostCode != nil {
		w.writeElement("cbc:AccountingCostCode", l.accountingCostCode)
	}
	if l.accountingCost != nil {
		w.writeElement("cbc:AccountingCost", l.accountingCost)
	}
	if l.invoicePeriod != nil {
		if err := g.writeInvoicePeriod(w, l.invoicePeriod); err != nil {
			return err
		}
	}
	if l.orderLineReference != nil {
		if err := l.orderLineReference.Validate(); err != nil {
			return err
		}
		w.startElement("cac:OrderLineReference")
		w.writeElement("cbc:LineID", l.orderLineReference.LineID)
		w.endElement()
	}
	for _, ac := range l.allowanceCharges {
		if ac == nil {
			continue
		}
		if err := g.writeAllowanceCharge(w, ac); err != nil {
			return err
		}
	}
	if l.taxTotal != nil {
		if err := g.writeTaxTotal(w, l.taxTotal); err != nil {
			return err
		}
	}
	if l.item != nil {
		if err := g.writeItem(w, l.item); err != nil {
			return err
		}
	}
	if l.price != nil {
		if err := g.writePrice(w, l.price); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeItem(w *xmlWriter, item *Item) error {
	w.startElement("cac:Item")
	if !phpEmptyString(item.Description) {
		w.writeElement("cbc:Description", item.Description)
	}
	w.writeElement("cbc:Name", item.Name)

	if !phpEmptyString(item.BuyersItemIdentification) {
		w.startElement("cac:BuyersItemIdentification")
		w.writeElement("cbc:ID", item.BuyersItemIdentification)
		w.endElement()
	}
	if !phpEmptyString(item.SellersItemIdentification) {
		w.startElement("cac:SellersItemIdentification")
		w.writeElement("cbc:ID", item.SellersItemIdentification)
		w.endElement()
	}
	if !phpEmptyString(item.StandardItemIdentification) {
		w.startElement("cac:StandardItemIdentification")
		w.writeElement("cbc:ID", item.StandardItemIdentification, item.StandardItemIdentificationAttributes...)
		w.endElement()
	}
	if item.OriginCountry != nil {
		w.startElement("cac:OriginCountry")
		g.writeCountryBody(w, item.OriginCountry)
		w.endElement()
	}
	if item.CommodityClassification != nil {
		g.writeCommodityClassification(w, item.CommodityClassification)
	}
	if item.ClassifiedTaxCategory != nil {
		if err := g.writeClassifiedTaxCategory(w, item.ClassifiedTaxCategory); err != nil {
			return err
		}
	}
	for _, prop := range item.AdditionalItemProperties {
		if prop == nil {
			continue
		}
		w.startElement("cac:AdditionalItemProperty")
		if prop.Name != nil {
			w.writeElement("cbc:Name", prop.Name)
		}
		if prop.Value != nil {
			w.writeElement("cbc:Value", prop.Value)
		}
		w.endElement()
	}
	w.endElement()
	return nil
}

func (g *Generator) writeCommodityClassification(w *xmlWriter, cc *CommodityClassification) {
	w.startElement("cac:CommodityClassification")
	listID := ""
	if cc.ItemClassificationListID != nil {
		listID = *cc.ItemClassificationListID
	}
	attrs := []XMLAttr{{Name: "listID", Value: listID}}
	if !phpEmptyString(cc.ItemClassificationListVersionID) {
		attrs = append(attrs, XMLAttr{Name: "listVersionID", Value: *cc.ItemClassificationListVersionID})
	}
	code := ""
	if cc.ItemClassificationCode != nil {
		code = *cc.ItemClassificationCode
	}
	w.writeElementText("cbc:ItemClassificationCode", code, attrs...)
	w.endElement()
}

func (g *Generator) writePrice(w *xmlWriter, p *Price) error {
	w.startElement("cac:Price")
	priceAmount := 0.0
	if p.PriceAmount != nil {
		if err := checkFinite("PriceAmount", *p.PriceAmount); err != nil {
			return err
		}
		priceAmount = *p.PriceAmount
	}
	w.writeElementText("cbc:PriceAmount", FormatNumber(priceAmount), XMLAttr{Name: "currencyID", Value: g.cfg.currencyID})

	if p.BaseQuantity != nil {
		if err := checkFinite("BaseQuantity", *p.BaseQuantity); err != nil {
			return err
		}
		unitCode := UnitCodeUnit
		if p.UnitCode != nil {
			unitCode = *p.UnitCode
		}
		attrs := []XMLAttr{{Name: "unitCode", Value: unitCode}}
		if !phpEmptyString(p.UnitCodeListID) {
			attrs = append(attrs, XMLAttr{Name: "unitCodeListID", Value: *p.UnitCodeListID})
		}
		w.writeElementText("cbc:BaseQuantity", FormatNumber(*p.BaseQuantity), attrs...)
	}
	if p.AllowanceCharge != nil {
		if err := g.writeAllowanceCharge(w, p.AllowanceCharge); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeInvoicePeriod(w *xmlWriter, ip *InvoicePeriod) error {
	if err := ip.Validate(); err != nil {
		return err
	}
	w.startElement("cac:InvoicePeriod")
	if ip.StartDate != nil {
		w.writeElementText("cbc:StartDate", formatDate(*ip.StartDate))
	}
	if ip.EndDate != nil {
		w.writeElementText("cbc:EndDate", formatDate(*ip.EndDate))
	}
	if ip.DescriptionCode != nil {
		w.writeElementText("cbc:DescriptionCode", strconv.Itoa(*ip.DescriptionCode))
	}
	w.endElement()
	return nil
}

func (g *Generator) writeOrderReference(w *xmlWriter, or *OrderReference) {
	w.startElement("cac:OrderReference")
	if or.ID != nil {
		w.writeElement("cbc:ID", or.ID)
	}
	if or.SalesOrderID != nil {
		w.writeElement("cbc:SalesOrderID", or.SalesOrderID)
	}
	if or.IssueDate != nil {
		w.writeElementText("cbc:IssueDate", formatDate(*or.IssueDate))
	}
	w.endElement()
}

func (g *Generator) writeBillingReference(w *xmlWriter, br *BillingReference) error {
	if err := br.Validate(); err != nil {
		return err
	}
	if err := br.InvoiceDocumentReference.Validate(); err != nil {
		return err
	}
	w.startElement("cac:BillingReference")
	w.startElement("cac:InvoiceDocumentReference")
	w.writeElement("cbc:ID", br.InvoiceDocumentReference.OriginalInvoiceID)
	if br.InvoiceDocumentReference.IssueDate != nil {
		w.writeElementText("cbc:IssueDate", formatDate(*br.InvoiceDocumentReference.IssueDate))
	}
	w.endElement()
	w.endElement()
	return nil
}

func (g *Generator) writeAdditionalDocumentReference(w *xmlWriter, adr *AdditionalDocumentReference) error {
	w.startElement("cac:AdditionalDocumentReference")
	w.writeElement("cbc:ID", adr.ID)
	if adr.DocumentTypeCode != nil {
		w.writeElement("cbc:DocumentTypeCode", adr.DocumentTypeCode)
	}
	if adr.DocumentType != nil {
		w.writeElement("cbc:DocumentType", adr.DocumentType)
	}
	if adr.DocumentDescription != nil {
		w.writeElement("cbc:DocumentDescription", adr.DocumentDescription)
	}
	if adr.Attachment != nil {
		if err := g.writeAttachment(w, adr.Attachment); err != nil {
			return err
		}
	}
	w.endElement()
	return nil
}

func (g *Generator) writeAttachment(w *xmlWriter, a *Attachment) error {
	if err := a.Validate(); err != nil {
		return err
	}
	w.startElement("cac:Attachment")
	if !phpEmptyString(a.FilePath) || !phpEmptyString(a.Base64Content) {
		var fileContents, fileName, mimeType string
		if !phpEmptyString(a.FilePath) {
			data, detectedMime, err := g.readAttachmentFile(*a.FilePath)
			if err != nil {
				return err
			}
			fileContents = base64.StdEncoding.EncodeToString(data)
			fileName = filepath.Base(*a.FilePath)
			mimeType = detectedMime
		} else {
			fileContents = *a.Base64Content
			if a.FileName != nil {
				fileName = *a.FileName
			}
			if a.MimeType != nil {
				mimeType = *a.MimeType
			}
		}
		w.writeElementText(
			"cbc:EmbeddedDocumentBinaryObject",
			fileContents,
			XMLAttr{Name: "mimeCode", Value: mimeType},
			XMLAttr{Name: "filename", Value: fileName},
		)
	}
	if !phpEmptyString(a.ExternalReference) {
		w.startElement("cac:ExternalReference")
		w.writeElement("cbc:URI", a.ExternalReference)
		w.endElement()
	}
	w.endElement()
	return nil
}

func (g *Generator) readAttachmentFile(path string) ([]byte, string, error) {
	if !g.cfg.allowFileAttachments {
		return nil, "", fmt.Errorf("%w: file path attachments are disabled", ErrAttachmentIO)
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", validationErr("FilePath", "Attachment at filePath does not exist")
		}
		return nil, "", fmt.Errorf("%w: %v", ErrAttachmentIO, err)
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("%w: attachment path is not a regular file", ErrAttachmentIO)
	}
	if info.Size() > g.cfg.maxAttachmentBytes {
		return nil, "", fmt.Errorf("%w: %d bytes exceeds %d-byte limit", ErrAttachmentTooLarge, info.Size(), g.cfg.maxAttachmentBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrAttachmentIO, err)
	}
	defer f.Close()

	limited := io.LimitReader(f, g.cfg.maxAttachmentBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrAttachmentIO, err)
	}
	if int64(len(data)) > g.cfg.maxAttachmentBytes {
		return nil, "", fmt.Errorf("%w: exceeds %d-byte limit", ErrAttachmentTooLarge, g.cfg.maxAttachmentBytes)
	}
	return data, detectAttachmentMIME(path, data), nil
}

func detectAttachmentMIME(path string, data []byte) string {
	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	detected := http.DetectContentType(data[:sniffLen])
	if semi := strings.IndexByte(detected, ';'); semi >= 0 {
		detected = strings.TrimSpace(detected[:semi])
	}
	if detected != "" && detected != "application/octet-stream" {
		return detected
	}
	if ext := filepath.Ext(path); ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			if semi := strings.IndexByte(byExt, ';'); semi >= 0 {
				byExt = strings.TrimSpace(byExt[:semi])
			}
			return byExt
		}
	}
	return "application/octet-stream"
}
