// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License). The order of the elements and what
// the generator refuses are those of the UBL 2.1 schemas.

package ublinvoice

import (
	"fmt"
	"strconv"
	"time"
)

// DefaultMaxAttachmentBytes is the largest file the generator reads for an attachment by default
// (10 MiB).
const DefaultMaxAttachmentBytes int64 = 10 * 1024 * 1024

// GeneratorOption changes one setting of the generator.
type GeneratorOption func(*generatorConfig)

type generatorConfig struct {
	currencyID           string
	maxAttachmentBytes   int64
	allowFileAttachments bool
}

// WithCurrency sets the currencyID of every amount of the document. It does not set
// cbc:DocumentCurrencyCode, which is a field of the document.
func WithCurrency(currencyID string) GeneratorOption {
	return func(c *generatorConfig) {
		c.currencyID = currencyID
	}
}

// WithMaxAttachmentBytes caps the size of a file read for an attachment. A value of 0 or less keeps
// the default.
func WithMaxAttachmentBytes(maxBytes int64) GeneratorOption {
	return func(c *generatorConfig) {
		if maxBytes > 0 {
			c.maxAttachmentBytes = maxBytes
		}
	}
}

// WithAllowFileAttachments allows or forbids reading a local file for an attachment.
func WithAllowFileAttachments(allow bool) GeneratorOption {
	return func(c *generatorConfig) {
		c.allowFileAttachments = allow
	}
}

// Generator writes UBL 2.1 documents: every element in the order of the UBL 2.1 schemas. It refuses
// what the schemas refuse and PHP writes, with an error that names the element: a required element
// that is missing, an element the schema has no place for, an attribute the schema does not declare,
// and a character XML 1.0 does not allow. It does not check values, such as the number of digits of
// an amount.
type Generator struct {
	cfg generatorConfig
}

// NewGenerator creates a Generator: amounts in EUR, and a local file read for an attachment when it
// is no larger than DefaultMaxAttachmentBytes.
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

// GenerateInvoice writes an Invoice with a new Generator and the options.
func GenerateInvoice(inv *Invoice, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).Invoice(inv)
}

// GenerateCreditNote writes a CreditNote with a new Generator and the options.
func GenerateCreditNote(cn *CreditNote, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).CreditNote(cn)
}

// GenerateDebitNote writes a DebitNote with a new Generator and the options.
func GenerateDebitNote(dn *DebitNote, opts ...GeneratorOption) (string, error) {
	return NewGenerator(opts...).DebitNote(dn)
}

type docKind int

const (
	docInvoice docKind = iota
	docCreditNote
	docDebitNote
)

func (k docKind) tag() string {
	switch k {
	case docInvoice:
		return "Invoice"
	case docCreditNote:
		return "CreditNote"
	default:
		return "DebitNote"
	}
}

func (k docKind) namespace() string {
	switch k {
	case docInvoice:
		return NamespaceInvoice
	case docCreditNote:
		return NamespaceCreditNote
	default:
		return NamespaceDebitNote
	}
}

type lineKind int

const (
	lineInvoice lineKind = iota
	lineCreditNote
	lineDebitNote
)

func (k lineKind) tag() string {
	switch k {
	case lineInvoice:
		return "cac:InvoiceLine"
	case lineCreditNote:
		return "cac:CreditNoteLine"
	default:
		return "cac:DebitNoteLine"
	}
}

func (k lineKind) quantityTag() string {
	switch k {
	case lineInvoice:
		return "cbc:InvoicedQuantity"
	case lineCreditNote:
		return "cbc:CreditedQuantity"
	default:
		return "cbc:DebitedQuantity"
	}
}

// Invoice writes the invoice with the currency of the generator. See [Generator].
func (g *Generator) Invoice(inv *Invoice) (string, error) {
	if err := inv.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineData, 0, len(inv.InvoiceLines))
	for _, line := range inv.InvoiceLines {
		if line != nil {
			lines = append(lines, lineData{
				id:                  line.ID,
				quantity:            line.InvoicedQuantity,
				lineExtensionAmount: line.LineExtensionAmount,
				unitCode:            line.UnitCode,
				unitCodeListID:      line.UnitCodeListID,
				taxTotal:            line.TaxTotal,
				invoicePeriod:       line.InvoicePeriod,
				orderLineReference:  line.OrderLineReference,
				note:                line.Note,
				item:                line.Item,
				price:               line.Price,
				accountingCostCode:  line.AccountingCostCode,
				accountingCost:      line.AccountingCost,
				allowanceCharges:    line.AllowanceCharges,
			})
		}
	}
	return g.writeDocument(docInvoice, invoiceHeader(inv), lines, lineInvoice)
}

// CreditNote writes the credit note with the currency of the generator. See [Generator].
func (g *Generator) CreditNote(cn *CreditNote) (string, error) {
	if err := cn.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineData, 0, len(cn.CreditNoteLines))
	for _, line := range cn.CreditNoteLines {
		if line != nil {
			lines = append(lines, lineData{
				id:                  line.ID,
				quantity:            line.CreditedQuantity,
				lineExtensionAmount: line.LineExtensionAmount,
				unitCode:            line.UnitCode,
				unitCodeListID:      line.UnitCodeListID,
				taxTotal:            line.TaxTotal,
				invoicePeriod:       line.InvoicePeriod,
				orderLineReference:  line.OrderLineReference,
				note:                line.Note,
				item:                line.Item,
				price:               line.Price,
				accountingCostCode:  line.AccountingCostCode,
				accountingCost:      line.AccountingCost,
				allowanceCharges:    line.AllowanceCharges,
			})
		}
	}
	return g.writeDocument(docCreditNote, creditNoteHeader(cn), lines, lineCreditNote)
}

// DebitNote writes the debit note with the currency of the generator. See [Generator].
func (g *Generator) DebitNote(dn *DebitNote) (string, error) {
	if err := dn.Validate(); err != nil {
		return "", err
	}
	lines := make([]lineData, 0, len(dn.DebitNoteLines))
	for _, line := range dn.DebitNoteLines {
		if line != nil {
			lines = append(lines, lineData{
				id:                  line.ID,
				quantity:            line.DebitedQuantity,
				lineExtensionAmount: line.LineExtensionAmount,
				unitCode:            line.UnitCode,
				unitCodeListID:      line.UnitCodeListID,
				taxTotal:            line.TaxTotal,
				invoicePeriod:       line.InvoicePeriod,
				orderLineReference:  line.OrderLineReference,
				note:                line.Note,
				item:                line.Item,
				price:               line.Price,
				accountingCostCode:  line.AccountingCostCode,
				accountingCost:      line.AccountingCost,
				allowanceCharges:    line.AllowanceCharges,
			})
		}
	}
	return g.writeDocument(docDebitNote, debitNoteHeader(dn), lines, lineDebitNote)
}

// docHeader holds the header fields the three kinds of document have in common.
type docHeader struct {
	ublVersionID                *string
	customizationID             *string
	profileID                   *string
	id                          *string
	copyIndicator               *bool
	issueDate                   *time.Time
	issueTime                   *time.Time
	dueDate                     *time.Time
	typeCode                    *int
	taxCurrencyCode             *string
	note                        *string
	taxPointDate                *time.Time
	documentCurrencyCode        *string
	accountingCostCode          *string
	buyerReference              *string
	invoicePeriod               *InvoicePeriod
	orderReference              *OrderReference
	billingReference            *BillingReference
	contractDocumentReference   *ContractDocumentReference
	despatchDocumentReference   *DespatchDocumentReference
	receiptDocumentReference    *ReceiptDocumentReference
	originatorDocumentReference *OriginatorDocumentReference
	projectReference            *ProjectReference
	additionalDocumentReference []*AdditionalDocumentReference
	accountingSupplierParty     *AccountingParty
	accountingCustomerParty     *AccountingParty
	payeeParty                  *PayeeParty
	delivery                    *Delivery
	paymentMeans                []*PaymentMeans
	paymentTerms                *PaymentTerms
	allowanceCharges            []*AllowanceCharge
	taxTotal                    *TaxTotal
	legalMonetaryTotal          *LegalMonetaryTotal
}

func invoiceHeader(inv *Invoice) docHeader {
	return docHeader{
		ublVersionID:                inv.UBLVersionID,
		customizationID:             inv.CustomizationID,
		profileID:                   inv.ProfileID,
		id:                          inv.ID,
		copyIndicator:               inv.CopyIndicator,
		issueDate:                   inv.IssueDate,
		issueTime:                   inv.IssueTime,
		dueDate:                     inv.DueDate,
		typeCode:                    inv.InvoiceTypeCode,
		note:                        inv.Note,
		taxPointDate:                inv.TaxPointDate,
		documentCurrencyCode:        inv.DocumentCurrencyCode,
		accountingCostCode:          inv.AccountingCostCode,
		buyerReference:              inv.BuyerReference,
		invoicePeriod:               inv.InvoicePeriod,
		orderReference:              inv.OrderReference,
		billingReference:            inv.BillingReference,
		contractDocumentReference:   inv.ContractDocumentReference,
		despatchDocumentReference:   inv.DespatchDocumentReference,
		receiptDocumentReference:    inv.ReceiptDocumentReference,
		originatorDocumentReference: inv.OriginatorDocumentReference,
		projectReference:            inv.ProjectReference,
		additionalDocumentReference: inv.AdditionalDocumentReferences,
		accountingSupplierParty:     inv.AccountingSupplierParty,
		accountingCustomerParty:     inv.AccountingCustomerParty,
		payeeParty:                  inv.PayeeParty,
		delivery:                    inv.Delivery,
		paymentMeans:                inv.PaymentMeans,
		paymentTerms:                inv.PaymentTerms,
		allowanceCharges:            inv.AllowanceCharges,
		taxTotal:                    inv.TaxTotal,
		legalMonetaryTotal:          inv.LegalMonetaryTotal,
	}
}

func creditNoteHeader(cn *CreditNote) docHeader {
	return docHeader{
		ublVersionID:                cn.UBLVersionID,
		customizationID:             cn.CustomizationID,
		profileID:                   cn.ProfileID,
		id:                          cn.ID,
		copyIndicator:               cn.CopyIndicator,
		issueDate:                   cn.IssueDate,
		issueTime:                   cn.IssueTime,
		dueDate:                     cn.DueDate,
		typeCode:                    cn.CreditNoteTypeCode,
		note:                        cn.Note,
		taxPointDate:                cn.TaxPointDate,
		documentCurrencyCode:        cn.DocumentCurrencyCode,
		accountingCostCode:          cn.AccountingCostCode,
		buyerReference:              cn.BuyerReference,
		invoicePeriod:               cn.InvoicePeriod,
		orderReference:              cn.OrderReference,
		billingReference:            cn.BillingReference,
		contractDocumentReference:   cn.ContractDocumentReference,
		despatchDocumentReference:   cn.DespatchDocumentReference,
		receiptDocumentReference:    cn.ReceiptDocumentReference,
		originatorDocumentReference: cn.OriginatorDocumentReference,
		projectReference:            cn.ProjectReference,
		additionalDocumentReference: cn.AdditionalDocumentReferences,
		accountingSupplierParty:     cn.AccountingSupplierParty,
		accountingCustomerParty:     cn.AccountingCustomerParty,
		payeeParty:                  cn.PayeeParty,
		delivery:                    cn.Delivery,
		paymentMeans:                cn.PaymentMeans,
		paymentTerms:                cn.PaymentTerms,
		allowanceCharges:            cn.AllowanceCharges,
		taxTotal:                    cn.TaxTotal,
		legalMonetaryTotal:          cn.LegalMonetaryTotal,
	}
}

func debitNoteHeader(dn *DebitNote) docHeader {
	return docHeader{
		ublVersionID:                dn.UBLVersionID,
		customizationID:             dn.CustomizationID,
		profileID:                   dn.ProfileID,
		id:                          dn.ID,
		copyIndicator:               dn.CopyIndicator,
		issueDate:                   dn.IssueDate,
		issueTime:                   dn.IssueTime,
		dueDate:                     dn.DueDate,
		typeCode:                    dn.DebitNoteTypeCode,
		note:                        dn.Note,
		taxPointDate:                dn.TaxPointDate,
		documentCurrencyCode:        dn.DocumentCurrencyCode,
		accountingCostCode:          dn.AccountingCostCode,
		buyerReference:              dn.BuyerReference,
		invoicePeriod:               dn.InvoicePeriod,
		orderReference:              dn.OrderReference,
		billingReference:            dn.BillingReference,
		contractDocumentReference:   dn.ContractDocumentReference,
		despatchDocumentReference:   dn.DespatchDocumentReference,
		receiptDocumentReference:    dn.ReceiptDocumentReference,
		originatorDocumentReference: dn.OriginatorDocumentReference,
		projectReference:            dn.ProjectReference,
		additionalDocumentReference: dn.AdditionalDocumentReferences,
		accountingSupplierParty:     dn.AccountingSupplierParty,
		accountingCustomerParty:     dn.AccountingCustomerParty,
		payeeParty:                  dn.PayeeParty,
		delivery:                    dn.Delivery,
		paymentMeans:                dn.PaymentMeans,
		paymentTerms:                dn.PaymentTerms,
		allowanceCharges:            dn.AllowanceCharges,
		taxTotal:                    dn.TaxTotal,
		legalMonetaryTotal:          dn.LegalMonetaryTotal,
	}
}

// lineData holds the fields the three kinds of line have in common.
type lineData struct {
	id                  *string
	quantity            *Decimal
	lineExtensionAmount *Decimal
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

func (g *Generator) writeDocument(kind docKind, doc docHeader, lines []lineData, linesKind lineKind) (string, error) {
	if err := checkSchema(&doc, lines, kind); err != nil {
		return "", err
	}
	currencyID := g.cfg.currencyID
	w := newXMLWriter()
	rootTag := kind.tag()
	w.openRoot(rootTag, kind.namespace())
	w.optionalTextElement("cbc:UBLVersionID", doc.ublVersionID)
	w.optionalTextElement("cbc:CustomizationID", doc.customizationID)
	if doc.profileID != nil {
		w.textElement("cbc:ProfileID", *doc.profileID)
	}
	w.optionalTextElement("cbc:ID", doc.id)
	if doc.copyIndicator != nil {
		w.textElement("cbc:CopyIndicator", phpBool(*doc.copyIndicator))
	}
	if doc.issueDate != nil {
		w.textElement("cbc:IssueDate", formatYMD(*doc.issueDate))
	}
	if doc.issueTime != nil {
		w.textElement("cbc:IssueTime", formatHMS(*doc.issueTime))
	}
	// A credit note and a debit note have no due date in the schema.
	if kind == docInvoice && doc.dueDate != nil {
		w.textElement("cbc:DueDate", formatYMD(*doc.dueDate))
	}
	// From here on each kind follows its own sequence in the UBL 2.1 schema. A credit note has its
	// tax point date before its notes, an invoice after them, and a debit note after them. A debit
	// note has no type code in the schema: its DebitNoteTypeCode is checked and left out, as PHP
	// leaves it out.
	if kind == docCreditNote && doc.taxPointDate != nil {
		w.textElement("cbc:TaxPointDate", formatYMD(*doc.taxPointDate))
	}
	if kind != docDebitNote && doc.typeCode != nil {
		tag := "cbc:InvoiceTypeCode"
		if kind == docCreditNote {
			tag = "cbc:CreditNoteTypeCode"
		}
		w.textElement(tag, strconv.Itoa(*doc.typeCode))
	}
	if doc.note != nil {
		w.textElement("cbc:Note", *doc.note)
	}
	if kind != docCreditNote && doc.taxPointDate != nil {
		w.textElement("cbc:TaxPointDate", formatYMD(*doc.taxPointDate))
	}
	w.optionalTextElement("cbc:DocumentCurrencyCode", doc.documentCurrencyCode)
	if doc.accountingCostCode != nil {
		w.textElement("cbc:AccountingCostCode", *doc.accountingCostCode)
	}
	// A debit note has no buyer reference in the schema. An empty one is left out, as PHP's `!= null`
	// leaves an empty string out: "0" is written.
	if kind != docDebitNote && doc.buyerReference != nil && *doc.buyerReference != "" {
		w.textElement("cbc:BuyerReference", *doc.buyerReference)
	}
	if doc.invoicePeriod != nil {
		if err := writeInvoicePeriod(w, doc.invoicePeriod); err != nil {
			return "", err
		}
	}
	if doc.orderReference != nil {
		writeOrderReference(w, doc.orderReference)
	}
	if doc.billingReference != nil {
		if err := writeBillingReference(w, doc.billingReference); err != nil {
			return "", err
		}
	}
	// The document references, each kind of document in the order of its schema.
	if ref := doc.despatchDocumentReference; ref != nil && ref.ID != nil {
		writeSimpleIDRef(w, "cac:DespatchDocumentReference", *ref.ID)
	}
	if ref := doc.receiptDocumentReference; ref != nil && ref.ID != nil {
		writeSimpleIDRef(w, "cac:ReceiptDocumentReference", *ref.ID)
	}
	if kind == docInvoice {
		if ref := doc.originatorDocumentReference; ref != nil && ref.ID != nil {
			writeSimpleIDRef(w, "cac:OriginatorDocumentReference", *ref.ID)
		}
	}
	if ref := doc.contractDocumentReference; ref != nil && ref.ID != nil {
		writeSimpleIDRef(w, "cac:ContractDocumentReference", *ref.ID)
	}
	for _, reference := range doc.additionalDocumentReference {
		if reference == nil {
			continue
		}
		if err := g.writeAdditionalDocumentReference(w, reference); err != nil {
			return "", err
		}
	}
	if kind == docCreditNote {
		if ref := doc.originatorDocumentReference; ref != nil && ref.ID != nil {
			writeSimpleIDRef(w, "cac:OriginatorDocumentReference", *ref.ID)
		}
	}
	// A debit note has no originator document reference and no project reference in the schema.
	if kind == docInvoice {
		if ref := doc.projectReference; ref != nil && ref.ID != nil {
			writeSimpleIDRef(w, "cac:ProjectReference", *ref.ID)
		}
	}
	if doc.accountingSupplierParty != nil {
		writeAccountingParty(w, "cac:AccountingSupplierParty", doc.accountingSupplierParty)
	}
	if doc.accountingCustomerParty != nil {
		writeAccountingParty(w, "cac:AccountingCustomerParty", doc.accountingCustomerParty)
	}
	if doc.payeeParty != nil {
		writePayeeParty(w, doc.payeeParty)
	}
	// On a debit note the allowances and charges come before the delivery and the payment means.
	if kind == docDebitNote {
		if err := writeAllowanceCharges(w, doc.allowanceCharges, currencyID); err != nil {
			return "", err
		}
	}
	if doc.delivery != nil {
		writeDelivery(w, doc.delivery)
	}
	for _, means := range doc.paymentMeans {
		if means != nil {
			writePaymentMeans(w, means)
		}
	}
	if doc.paymentTerms != nil {
		writePaymentTerms(w, doc.paymentTerms, currencyID)
	}
	if kind != docDebitNote {
		if err := writeAllowanceCharges(w, doc.allowanceCharges, currencyID); err != nil {
			return "", err
		}
	}
	if doc.taxTotal != nil {
		if err := writeTaxTotal(w, doc.taxTotal, currencyID); err != nil {
			return "", err
		}
	}
	if doc.legalMonetaryTotal != nil {
		tag := "cac:LegalMonetaryTotal"
		if kind == docDebitNote {
			tag = "cac:RequestedMonetaryTotal"
		}
		writeLegalMonetaryTotal(w, tag, doc.legalMonetaryTotal, currencyID)
	}
	for i := range lines {
		if err := writeLine(w, &lines[i], linesKind, currencyID); err != nil {
			return "", err
		}
	}
	w.closeElement(rootTag)
	return w.finish()
}

// checkSchema refuses what the UBL 2.1 schemas refuse and PHP writes: a document without a line, a
// reference without its ID, a tax scheme the schema requires, and an element a debit note or its line
// has no place for. The error names the element.
func checkSchema(doc *docHeader, lines []lineData, kind docKind) error {
	if len(lines) == 0 {
		return validationErr("", fmt.Sprintf(
			"%s has no line; the UBL 2.1 schema requires at least one cac:%sLine", kind.tag(), kind.tag()))
	}
	if doc.accountingSupplierParty != nil && !phpEmptyString(doc.accountingSupplierParty.SupplierAssignedAccountID) {
		return validationErr("", "AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has")
	}
	if err := doc.checkReferences(); err != nil {
		return err
	}
	var parties []*Party
	for _, accounting := range []*AccountingParty{doc.accountingSupplierParty, doc.accountingCustomerParty} {
		if accounting != nil && accounting.Party != nil {
			parties = append(parties, accounting.Party)
		}
	}
	if doc.delivery != nil && doc.delivery.DeliveryParty != nil {
		parties = append(parties, doc.delivery.DeliveryParty)
	}
	for _, party := range parties {
		if party.PartyTaxScheme != nil {
			if err := party.PartyTaxScheme.Validate(); err != nil {
				return err
			}
		}
	}
	var addresses []*Address
	for _, party := range parties {
		addresses = append(addresses, party.PostalAddress, party.PhysicalLocation)
	}
	if doc.delivery != nil {
		addresses = append(addresses, doc.delivery.DeliveryLocation)
	}
	for _, address := range addresses {
		if address == nil {
			continue
		}
		for _, line := range address.AddressLines {
			if line == nil {
				continue
			}
			if err := line.Validate(); err != nil {
				return err
			}
		}
	}
	for i := range lines {
		line := &lines[i]
		if kind == docInvoice && line.item == nil {
			return validationErr("", "Missing InvoiceLine Item")
		}
		if kind == docDebitNote {
			if line.invoicePeriod != nil {
				return validationErr("", "DebitNoteLine has no InvoicePeriod in UBL 2.1; an invoice line and a credit note line have")
			}
			if line.orderLineReference != nil {
				return validationErr("", "DebitNoteLine has no OrderLineReference in UBL 2.1; an invoice line and a credit note line have")
			}
		}
		if line.item != nil {
			for _, property := range line.item.AdditionalItemProperties {
				if property == nil {
					continue
				}
				if err := property.Validate(); err != nil {
					return err
				}
			}
			if line.item.ClassifiedTaxCategory != nil {
				if err := line.item.ClassifiedTaxCategory.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkReferences refuses a document reference without its ID.
func (h *docHeader) checkReferences() error {
	if r := h.orderReference; r != nil && r.ID == nil {
		return validationErr("", "Missing OrderReference ID")
	}
	if r := h.contractDocumentReference; r != nil && r.ID == nil {
		return validationErr("", "Missing ContractDocumentReference ID")
	}
	if r := h.despatchDocumentReference; r != nil && r.ID == nil {
		return validationErr("", "Missing DespatchDocumentReference ID")
	}
	if r := h.receiptDocumentReference; r != nil && r.ID == nil {
		return validationErr("", "Missing ReceiptDocumentReference ID")
	}
	if r := h.originatorDocumentReference; r != nil && r.ID == nil {
		return validationErr("", "Missing OriginatorDocumentReference ID")
	}
	if r := h.projectReference; r != nil && r.ID == nil {
		return validationErr("", "Missing ProjectReference ID")
	}
	return nil
}

func phpBool(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func formatYMD(t time.Time) string {
	return t.Format("2006-01-02")
}

func formatHMS(t time.Time) string {
	return t.Format("15:04:05")
}

// daysBetween gives the days from `from` to `to` in the calendar, whatever their order: 36 from
// 2026-01-10 to 2026-02-15.
func daysBetween(from, to time.Time) int {
	a := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	days := int(b.Sub(a) / (24 * time.Hour))
	if days < 0 {
		return -days
	}
	return days
}

// amountOrZero gives the amount, or 0 when it is not set.
func amountOrZero(amount *Decimal) Decimal {
	if amount == nil {
		return decimalZero
	}
	return *amount
}
