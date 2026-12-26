// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License). The reader takes untrusted XML: it
// reads within limits and refuses what PHP's parser refuses.

package ublinvoice

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits bound what the reader takes of a document. A zero or negative field takes the default.
type Limits struct {
	// MaxBytes is the largest XML input, in bytes. Default: 10 MiB.
	MaxBytes int64
	// MaxDepth is the deepest nesting of elements. Default: 64.
	MaxDepth int
	// MaxElements is the most elements in one document. Default: 100,000.
	MaxElements int
	// MaxAttributes is the most attributes on one element, namespace declarations counted. Default: 64.
	MaxAttributes int
	// MaxTokenBytes is the most text kept while reading: character data and attribute values. Default: 10 MiB.
	MaxTokenBytes int
}

// DefaultLimits are the limits of a new Reader.
func DefaultLimits() Limits {
	return Limits{
		MaxBytes:      10 * 1024 * 1024,
		MaxDepth:      64,
		MaxElements:   100_000,
		MaxAttributes: 64,
		MaxTokenBytes: 10 * 1024 * 1024,
	}
}

func (l Limits) normalized() Limits {
	d := DefaultLimits()
	if l.MaxBytes <= 0 {
		l.MaxBytes = d.MaxBytes
	}
	if l.MaxDepth <= 0 {
		l.MaxDepth = d.MaxDepth
	}
	if l.MaxElements <= 0 {
		l.MaxElements = d.MaxElements
	}
	if l.MaxAttributes <= 0 {
		l.MaxAttributes = d.MaxAttributes
	}
	if l.MaxTokenBytes <= 0 {
		l.MaxTokenBytes = d.MaxTokenBytes
	}
	return l
}

// ReaderOption changes one setting of the reader.
type ReaderOption func(*readerConfig)

type readerConfig struct {
	limits Limits
}

// WithLimits sets every limit; a zero or negative field takes the default.
func WithLimits(limits Limits) ReaderOption {
	return func(c *readerConfig) {
		c.limits = limits
	}
}

// WithMaxBytes sets the largest XML input, in bytes.
func WithMaxBytes(n int64) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxBytes = n
	}
}

// WithMaxDepth sets the deepest nesting of elements.
func WithMaxDepth(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxDepth = n
	}
}

// WithMaxElements sets the most elements in one document.
func WithMaxElements(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxElements = n
	}
}

// WithMaxAttributes sets the most attributes on one element, namespace declarations counted.
func WithMaxAttributes(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxAttributes = n
	}
}

// WithMaxTokenBytes sets the most text kept while reading.
func WithMaxTokenBytes(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxTokenBytes = n
	}
}

// DocumentKind is the kind of document a Document holds.
type DocumentKind int

const (
	// DocumentUnknown is the zero value, for a Document that holds nothing.
	DocumentUnknown DocumentKind = iota
	// DocumentInvoice is an OASIS UBL Invoice.
	DocumentInvoice
	// DocumentCreditNote is an OASIS UBL CreditNote.
	DocumentCreditNote
	// DocumentDebitNote is an OASIS UBL DebitNote.
	DocumentDebitNote
)

// String gives the name of the root element of the kind.
func (k DocumentKind) String() string {
	switch k {
	case DocumentInvoice:
		return "Invoice"
	case DocumentCreditNote:
		return "CreditNote"
	case DocumentDebitNote:
		return "DebitNote"
	default:
		return "Unknown"
	}
}

// Document is what the reader gives: the kind and the document of that kind.
type Document struct {
	Kind       DocumentKind
	Invoice    *Invoice
	CreditNote *CreditNote
	DebitNote  *DebitNote
}

// Reader reads UBL 2.1 documents from untrusted XML. It refuses a DTD, an entity that is not one of
// the five of XML, and a value that is not of its XML Schema type; it reads within its Limits; and no
// error holds the text of the document.
type Reader struct {
	cfg readerConfig
}

// NewReader creates a Reader with the default limits and the options.
func NewReader(opts ...ReaderOption) *Reader {
	cfg := readerConfig{limits: DefaultLimits()}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	cfg.limits = cfg.limits.normalized()
	return &Reader{cfg: cfg}
}

// Limits gives the limits the reader reads with.
func (r *Reader) Limits() Limits {
	if r == nil {
		return DefaultLimits()
	}
	return r.cfg.limits
}

// Parse reads a document with a new Reader and the options.
func Parse(data []byte, opts ...ReaderOption) (*Document, error) {
	return NewReader(opts...).Parse(data)
}

// ParseReader reads a document from a stream with a new Reader and the options.
func ParseReader(src io.Reader, opts ...ReaderOption) (*Document, error) {
	return NewReader(opts...).ParseReader(src)
}

// ParseInvoice reads an invoice with a new Reader and the options.
func ParseInvoice(data []byte, opts ...ReaderOption) (*Invoice, error) {
	return NewReader(opts...).ParseInvoice(data)
}

// ParseCreditNote reads a credit note with a new Reader and the options.
func ParseCreditNote(data []byte, opts ...ReaderOption) (*CreditNote, error) {
	return NewReader(opts...).ParseCreditNote(data)
}

// ParseDebitNote reads a debit note with a new Reader and the options.
func ParseDebitNote(data []byte, opts ...ReaderOption) (*DebitNote, error) {
	return NewReader(opts...).ParseDebitNote(data)
}

// Parse reads an Invoice, a CreditNote or a DebitNote in its UBL namespace.
func (r *Reader) Parse(data []byte) (*Document, error) {
	limits := r.Limits()
	if int64(len(data)) > limits.MaxBytes {
		return nil, fmt.Errorf("%w: %d bytes exceeds %d-byte limit", ErrInputTooLarge, len(data), limits.MaxBytes)
	}
	return parseDocument(data, limits)
}

// ParseReader reads a document from a stream, and stops at MaxBytes.
func (r *Reader) ParseReader(src io.Reader) (*Document, error) {
	if src == nil {
		return nil, fmt.Errorf("%w: reader is nil", ErrMalformedXML)
	}
	limits := r.Limits()
	// One byte over the limit says that the stream is over it, where the limit leaves room for one.
	read := limits.MaxBytes
	if read < math.MaxInt64 {
		read++
	}
	data, err := io.ReadAll(io.LimitReader(src, read))
	if err != nil {
		if errors.Is(err, ErrInputTooLarge) {
			return nil, err
		}
		// The error of the source is kept as it is, for errors.Is: a read that was cancelled is not
		// the document's fault.
		return nil, fmt.Errorf("%w: reading the stream: %w", ErrMalformedXML, err)
	}
	if int64(len(data)) > limits.MaxBytes {
		return nil, fmt.Errorf("%w: stream exceeds %d-byte limit", ErrInputTooLarge, limits.MaxBytes)
	}
	return parseDocument(data, limits)
}

// ParseInvoice reads an Invoice; another kind is ErrUnsupportedDocument.
func (r *Reader) ParseInvoice(data []byte) (*Invoice, error) {
	doc, err := r.Parse(data)
	if err != nil {
		return nil, err
	}
	if doc.Kind != DocumentInvoice || doc.Invoice == nil {
		return nil, fmt.Errorf("%w: expected Invoice, got %s", ErrUnsupportedDocument, doc.Kind)
	}
	return doc.Invoice, nil
}

// ParseCreditNote reads a CreditNote; another kind is ErrUnsupportedDocument.
func (r *Reader) ParseCreditNote(data []byte) (*CreditNote, error) {
	doc, err := r.Parse(data)
	if err != nil {
		return nil, err
	}
	if doc.Kind != DocumentCreditNote || doc.CreditNote == nil {
		return nil, fmt.Errorf("%w: expected CreditNote, got %s", ErrUnsupportedDocument, doc.Kind)
	}
	return doc.CreditNote, nil
}

// ParseDebitNote reads a DebitNote; another kind is ErrUnsupportedDocument.
func (r *Reader) ParseDebitNote(data []byte) (*DebitNote, error) {
	doc, err := r.Parse(data)
	if err != nil {
		return nil, err
	}
	if doc.Kind != DocumentDebitNote || doc.DebitNote == nil {
		return nil, fmt.Errorf("%w: expected DebitNote, got %s", ErrUnsupportedDocument, doc.Kind)
	}
	return doc.DebitNote, nil
}

// parseDocument reads the tree within the limits and decodes the root.
func parseDocument(data []byte, limits Limits) (*Document, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, firstInvalidByte(data))
	}
	// encoding/xml reads a reference to a surrogate as U+FFFD instead of refusing it.
	if at, surrogate := surrogateReferenceAt(data); surrogate {
		return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonInvalidReference, at)
	}
	if err := checkXMLDeclaration(data); err != nil {
		return nil, err
	}
	root, err := newTreeReader(data, limits).read()
	if err != nil {
		return nil, err
	}
	switch {
	case root.space == NamespaceInvoice && root.local == "Invoice":
		header, err := decodeHeader(root, "InvoiceTypeCode")
		if err != nil {
			return nil, err
		}
		lines, err := decodeLines(root, "InvoiceLine", "InvoicedQuantity")
		if err != nil {
			return nil, err
		}
		invoices := make([]*InvoiceLine, 0, len(lines))
		for _, line := range lines {
			invoices = append(invoices, line.invoiceLine())
		}
		return &Document{Kind: DocumentInvoice, Invoice: header.invoice(invoices)}, nil
	case root.space == NamespaceCreditNote && root.local == "CreditNote":
		header, err := decodeHeader(root, "CreditNoteTypeCode")
		if err != nil {
			return nil, err
		}
		lines, err := decodeLines(root, "CreditNoteLine", "CreditedQuantity")
		if err != nil {
			return nil, err
		}
		notes := make([]*CreditNoteLine, 0, len(lines))
		for _, line := range lines {
			notes = append(notes, line.creditNoteLine())
		}
		return &Document{Kind: DocumentCreditNote, CreditNote: header.creditNote(notes)}, nil
	case root.space == NamespaceDebitNote && root.local == "DebitNote":
		// The UBL 2.1 schema of a debit note has no type code.
		header, err := decodeHeader(root, "")
		if err != nil {
			return nil, err
		}
		// A debit note has cac:RequestedMonetaryTotal; PHP throws a TypeError there.
		if header.legalMonetaryTotal == nil {
			if total := root.child(NamespaceCAC, "RequestedMonetaryTotal"); total != nil {
				decoded, err := decodeLegalMonetaryTotal(total)
				if err != nil {
					return nil, err
				}
				header.legalMonetaryTotal = decoded
			}
		}
		lines, err := decodeLines(root, "DebitNoteLine", "DebitedQuantity")
		if err != nil {
			return nil, err
		}
		notes := make([]*DebitNoteLine, 0, len(lines))
		for _, line := range lines {
			notes = append(notes, line.debitNoteLine())
		}
		return &Document{Kind: DocumentDebitNote, DebitNote: header.debitNote(notes)}, nil
	default:
		// The element and the namespace of the document are not repeated.
		return nil, fmt.Errorf("%w: unsupported UBL root element: not an Invoice, a CreditNote or a DebitNote in a UBL namespace", ErrUnsupportedDocument)
	}
}

// checkXMLDeclaration reads the XML declaration before encoding/xml does: that refuses another
// version or encoding with an error of its own, and says which of the two the document has.
func checkXMLDeclaration(data []byte) error {
	head := bytes.TrimPrefix(data, utf8BOM)
	if len(head) < 6 || !strings.EqualFold(string(head[:5]), "<?xml") || strings.IndexByte(xmlSpace, head[5]) < 0 {
		return nil
	}
	start := len(data) - len(head)
	end := bytes.Index(head, []byte("?>"))
	if end < 0 {
		// encoding/xml reports where the declaration is not closed.
		return nil
	}
	// The error of a declaration names where the declaration ends, as the Rust port's does.
	return checkDeclaration(string(head[5:end]), start+end+2)
}

// firstInvalidByte gives the offset of the first byte that is not UTF-8.
func firstInvalidByte(data []byte) int {
	for i := 0; i < len(data); {
		_, size := utf8.DecodeRune(data[i:])
		if size == 1 && data[i] >= 0x80 {
			return i
		}
		i += size
	}
	return 0
}

// The typed values. An error names the element and never quotes its text.

func dateField(n *xmlNode, tag string) (*time.Time, error) {
	s := n.childText(NamespaceCBC, tag)
	if s == nil {
		return nil, nil
	}
	t, err := parseUBLDate(*s)
	if err != nil {
		return nil, fmt.Errorf("%w: cbc:%s is not a date", ErrInvalidDate, tag)
	}
	return &t, nil
}

func timeField(n *xmlNode, tag string) (*time.Time, error) {
	s := n.childText(NamespaceCBC, tag)
	if s == nil {
		return nil, nil
	}
	t, err := parseUBLTime(*s)
	if err != nil {
		return nil, fmt.Errorf("%w: cbc:%s is not a time", ErrInvalidDate, tag)
	}
	return &t, nil
}

// numberField reads cbc:tag as an exact decimal. Text that is not a decimal number is an error where
// PHP's floatval reads the start of it or zero.
func numberField(n *xmlNode, tag string) (*Decimal, error) {
	s := n.childText(NamespaceCBC, tag)
	if s == nil {
		return nil, nil
	}
	v, err := ParseDecimal(*s)
	if err != nil {
		return nil, fmt.Errorf("%w: cbc:%s is not a decimal number", ErrInvalidNumber, tag)
	}
	return &v, nil
}

// integerField reads cbc:tag as a whole number, with XML whitespace around it.
func integerField(n *xmlNode, tag string) (*int, error) {
	s := n.childText(NamespaceCBC, tag)
	if s == nil {
		return nil, nil
	}
	// A type code is a whole number that fits in 32 bits, as the codes of UNCL 1001 do.
	parsed, err := strconv.ParseInt(strings.Trim(*s, " \t\n\r"), 10, 32)
	if err != nil {
		return nil, fmt.Errorf("%w: cbc:%s is not a whole number", ErrMalformedXML, tag)
	}
	v := int(parsed)
	return &v, nil
}

// boolField reads cbc:tag as a boolean of XML Schema: true, false, 1 or 0, with whitespace around
// it. Other text is an error where PHP takes any other non-empty text as true. An empty element reads
// as absent.
func boolField(n *xmlNode, tag string) (*bool, error) {
	s := n.childText(NamespaceCBC, tag)
	if s == nil {
		return nil, nil
	}
	switch strings.Trim(*s, " \t\n\r") {
	case "true", "1":
		v := true
		return &v, nil
	case "false", "0":
		v := false
		return &v, nil
	default:
		return nil, fmt.Errorf("%w: cbc:%s is not true or false", ErrMalformedXML, tag)
	}
}

func attrsOf(n *xmlNode) []XMLAttr {
	if n == nil {
		return nil
	}
	if len(n.attrs) == 0 {
		return []XMLAttr{}
	}
	return append([]XMLAttr(nil), n.attrs...)
}

// decodeHeader reads the elements the three kinds of document have in common; typeCodeTag names the
// element with the type code of the kind, which a debit note does not have.
func decodeHeader(root *xmlNode, typeCodeTag string) (docHeader, error) {
	h := docHeader{}
	var err error
	h.ublVersionID = root.childText(NamespaceCBC, "UBLVersionID")
	h.customizationID = root.childText(NamespaceCBC, "CustomizationID")
	h.profileID = root.childText(NamespaceCBC, "ProfileID")
	h.id = root.childText(NamespaceCBC, "ID")
	if h.copyIndicator, err = boolField(root, "CopyIndicator"); err != nil {
		return h, err
	}
	if h.issueDate, err = dateField(root, "IssueDate"); err != nil {
		return h, err
	}
	if h.issueTime, err = timeField(root, "IssueTime"); err != nil {
		return h, err
	}
	if h.dueDate, err = dateField(root, "DueDate"); err != nil {
		return h, err
	}
	if typeCodeTag != "" {
		if h.typeCode, err = integerField(root, typeCodeTag); err != nil {
			return h, err
		}
	}
	h.note = root.childText(NamespaceCBC, "Note")
	if h.taxPointDate, err = dateField(root, "TaxPointDate"); err != nil {
		return h, err
	}
	h.documentCurrencyCode = root.childText(NamespaceCBC, "DocumentCurrencyCode")
	h.taxCurrencyCode = root.childText(NamespaceCBC, "TaxCurrencyCode")
	h.accountingCostCode = root.childText(NamespaceCBC, "AccountingCostCode")
	h.buyerReference = root.childText(NamespaceCBC, "BuyerReference")
	if n := root.child(NamespaceCAC, "InvoicePeriod"); n != nil {
		if h.invoicePeriod, err = decodeInvoicePeriod(n); err != nil {
			return h, err
		}
	}
	if n := root.child(NamespaceCAC, "OrderReference"); n != nil {
		if h.orderReference, err = decodeOrderReference(n); err != nil {
			return h, err
		}
	}
	if n := root.child(NamespaceCAC, "BillingReference"); n != nil {
		if h.billingReference, err = decodeBillingReference(n); err != nil {
			return h, err
		}
	}
	if n := root.child(NamespaceCAC, "ContractDocumentReference"); n != nil {
		h.contractDocumentReference = &ContractDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.child(NamespaceCAC, "DespatchDocumentReference"); n != nil {
		h.despatchDocumentReference = &DespatchDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.child(NamespaceCAC, "ReceiptDocumentReference"); n != nil {
		h.receiptDocumentReference = &ReceiptDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	for _, n := range root.childrenNamed(NamespaceCAC, "AdditionalDocumentReference") {
		h.additionalDocumentReference = append(h.additionalDocumentReference, decodeAdditionalDocumentReference(n))
	}
	if n := root.child(NamespaceCAC, "OriginatorDocumentReference"); n != nil {
		h.originatorDocumentReference = &OriginatorDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.child(NamespaceCAC, "ProjectReference"); n != nil {
		h.projectReference = &ProjectReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.child(NamespaceCAC, "AccountingSupplierParty"); n != nil {
		h.accountingSupplierParty = decodeAccountingParty(n)
	}
	if n := root.child(NamespaceCAC, "AccountingCustomerParty"); n != nil {
		h.accountingCustomerParty = decodeAccountingParty(n)
	}
	if n := root.child(NamespaceCAC, "PayeeParty"); n != nil {
		h.payeeParty = decodePayeeParty(n)
	}
	if n := root.child(NamespaceCAC, "Delivery"); n != nil {
		if h.delivery, err = decodeDelivery(n); err != nil {
			return h, err
		}
	}
	for _, n := range root.childrenNamed(NamespaceCAC, "PaymentMeans") {
		means, err := decodePaymentMeans(n)
		if err != nil {
			return h, err
		}
		h.paymentMeans = append(h.paymentMeans, means)
	}
	if n := root.child(NamespaceCAC, "PaymentTerms"); n != nil {
		if h.paymentTerms, err = decodePaymentTerms(n); err != nil {
			return h, err
		}
	}
	for _, n := range root.childrenNamed(NamespaceCAC, "AllowanceCharge") {
		charge, err := decodeAllowanceCharge(n)
		if err != nil {
			return h, err
		}
		h.allowanceCharges = append(h.allowanceCharges, charge)
	}
	// Of more than one cac:TaxTotal, the first whose amount is in the document currency is the one
	// when the document names its currency, and otherwise the first. PHP keeps the first whatever its
	// currency.
	if total := taxTotalOf(root); total != nil {
		if h.taxTotal, err = decodeTaxTotal(total); err != nil {
			return h, err
		}
	}
	if n := root.child(NamespaceCAC, "LegalMonetaryTotal"); n != nil {
		if h.legalMonetaryTotal, err = decodeLegalMonetaryTotal(n); err != nil {
			return h, err
		}
	}
	return h, nil
}

func taxTotalOf(root *xmlNode) *xmlNode {
	totals := root.childrenNamed(NamespaceCAC, "TaxTotal")
	if currency := root.childText(NamespaceCBC, "DocumentCurrencyCode"); currency != nil {
		for _, total := range totals {
			if amount := total.child(NamespaceCBC, "TaxAmount"); amount != nil {
				if at, ok := amount.attrValue("currencyID"); ok && at == *currency {
					return total
				}
			}
		}
	}
	if len(totals) == 0 {
		return nil
	}
	return totals[0]
}

func decodeLines(root *xmlNode, lineTag, quantityTag string) ([]lineData, error) {
	nodes := root.childrenNamed(NamespaceCAC, lineTag)
	lines := make([]lineData, 0, len(nodes))
	for _, node := range nodes {
		line, err := decodeLine(node, quantityTag)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func decodeLine(n *xmlNode, quantityTag string) (lineData, error) {
	line := lineData{
		id:                 n.childText(NamespaceCBC, "ID"),
		note:               n.childText(NamespaceCBC, "Note"),
		accountingCostCode: n.childText(NamespaceCBC, "AccountingCostCode"),
		accountingCost:     n.childText(NamespaceCBC, "AccountingCost"),
	}
	var err error
	if quantity := n.child(NamespaceCBC, quantityTag); quantity != nil {
		if line.quantity, err = numberField(n, quantityTag); err != nil {
			return line, err
		}
		line.unitCode = quantity.attr("unitCode")
		line.unitCodeListID = quantity.attr("unitCodeListID")
	}
	// The unit of a quantity is an attribute in UBL 2.1; the element is read when it is missing.
	if line.unitCode == nil {
		line.unitCode = n.childText(NamespaceCBC, "UnitCode")
	}
	if line.unitCodeListID == nil {
		line.unitCodeListID = n.childText(NamespaceCBC, "UnitCodeListID")
	}
	if line.lineExtensionAmount, err = numberField(n, "LineExtensionAmount"); err != nil {
		return line, err
	}
	if period := n.child(NamespaceCAC, "InvoicePeriod"); period != nil {
		if line.invoicePeriod, err = decodeInvoicePeriod(period); err != nil {
			return line, err
		}
	}
	if reference := n.child(NamespaceCAC, "OrderLineReference"); reference != nil {
		line.orderLineReference = &OrderLineReference{LineID: reference.childText(NamespaceCBC, "LineID")}
	}
	for _, charge := range n.childrenNamed(NamespaceCAC, "AllowanceCharge") {
		decoded, err := decodeAllowanceCharge(charge)
		if err != nil {
			return line, err
		}
		line.allowanceCharges = append(line.allowanceCharges, decoded)
	}
	if total := n.child(NamespaceCAC, "TaxTotal"); total != nil {
		if line.taxTotal, err = decodeTaxTotal(total); err != nil {
			return line, err
		}
	}
	if item := n.child(NamespaceCAC, "Item"); item != nil {
		if line.item, err = decodeItem(item); err != nil {
			return line, err
		}
	}
	if price := n.child(NamespaceCAC, "Price"); price != nil {
		if line.price, err = decodePrice(price); err != nil {
			return line, err
		}
	}
	return line, nil
}

func (l lineData) invoiceLine() *InvoiceLine {
	return &InvoiceLine{
		ID: l.id, InvoicedQuantity: l.quantity, LineExtensionAmount: l.lineExtensionAmount, UnitCode: l.unitCode,
		UnitCodeListID: l.unitCodeListID, TaxTotal: l.taxTotal, InvoicePeriod: l.invoicePeriod,
		OrderLineReference: l.orderLineReference, Note: l.note, Item: l.item, Price: l.price,
		AccountingCostCode: l.accountingCostCode, AccountingCost: l.accountingCost, AllowanceCharges: l.allowanceCharges,
	}
}

func (l lineData) creditNoteLine() *CreditNoteLine {
	return &CreditNoteLine{
		ID: l.id, CreditedQuantity: l.quantity, LineExtensionAmount: l.lineExtensionAmount, UnitCode: l.unitCode,
		UnitCodeListID: l.unitCodeListID, TaxTotal: l.taxTotal, InvoicePeriod: l.invoicePeriod,
		OrderLineReference: l.orderLineReference, Note: l.note, Item: l.item, Price: l.price,
		AccountingCostCode: l.accountingCostCode, AccountingCost: l.accountingCost, AllowanceCharges: l.allowanceCharges,
	}
}

func (l lineData) debitNoteLine() *DebitNoteLine {
	return &DebitNoteLine{
		ID: l.id, DebitedQuantity: l.quantity, LineExtensionAmount: l.lineExtensionAmount, UnitCode: l.unitCode,
		UnitCodeListID: l.unitCodeListID, TaxTotal: l.taxTotal, InvoicePeriod: l.invoicePeriod,
		OrderLineReference: l.orderLineReference, Note: l.note, Item: l.item, Price: l.price,
		AccountingCostCode: l.accountingCostCode, AccountingCost: l.accountingCost, AllowanceCharges: l.allowanceCharges,
	}
}

func decodeInvoicePeriod(n *xmlNode) (*InvoicePeriod, error) {
	period := &InvoicePeriod{}
	var err error
	if period.StartDate, err = dateField(n, "StartDate"); err != nil {
		return nil, err
	}
	if period.EndDate, err = dateField(n, "EndDate"); err != nil {
		return nil, err
	}
	if period.DescriptionCode, err = integerField(n, "DescriptionCode"); err != nil {
		return nil, err
	}
	return period, nil
}

func decodeOrderReference(n *xmlNode) (*OrderReference, error) {
	order := &OrderReference{
		ID:           n.childText(NamespaceCBC, "ID"),
		SalesOrderID: n.childText(NamespaceCBC, "SalesOrderID"),
	}
	var err error
	if order.IssueDate, err = dateField(n, "IssueDate"); err != nil {
		return nil, err
	}
	return order, nil
}

func decodeBillingReference(n *xmlNode) (*BillingReference, error) {
	br := &BillingReference{}
	reference := n.child(NamespaceCAC, "InvoiceDocumentReference")
	if reference == nil {
		return br, nil
	}
	ref := &InvoiceDocumentReference{OriginalInvoiceID: reference.childText(NamespaceCBC, "ID")}
	var err error
	if ref.IssueDate, err = dateField(reference, "IssueDate"); err != nil {
		return nil, err
	}
	br.InvoiceDocumentReference = ref
	return br, nil
}

func decodeAdditionalDocumentReference(n *xmlNode) *AdditionalDocumentReference {
	reference := &AdditionalDocumentReference{
		ID:                  n.childText(NamespaceCBC, "ID"),
		DocumentType:        n.childText(NamespaceCBC, "DocumentType"),
		DocumentTypeCode:    n.childText(NamespaceCBC, "DocumentTypeCode"),
		DocumentDescription: n.childText(NamespaceCBC, "DocumentDescription"),
	}
	if attachment := n.child(NamespaceCAC, "Attachment"); attachment != nil {
		reference.Attachment = decodeAttachment(attachment)
	}
	return reference
}

// decodeAttachment keeps an embedded attachment as its base64 text until DecodedBytes is called. The
// reader never opens a file for an attachment.
func decodeAttachment(n *xmlNode) *Attachment {
	a := &Attachment{}
	if embedded := n.child(NamespaceCBC, "EmbeddedDocumentBinaryObject"); embedded != nil {
		a.Base64Content = embedded.textOf()
		a.FileName = embedded.attr("filename")
		a.MimeType = embedded.attr("mimeCode")
	}
	if external := n.child(NamespaceCAC, "ExternalReference"); external != nil {
		a.ExternalReference = external.childText(NamespaceCBC, "URI")
	}
	return a
}

// DecodedBytes gives the bytes of an embedded attachment. The base64 text is refused when it is not
// base64; an error names the reason and never the text.
func (a *Attachment) DecodedBytes() ([]byte, error) {
	if a == nil || a.Base64Content == nil {
		return nil, nil
	}
	return decodeBase64(*a.Base64Content)
}

func decodeAccountingParty(n *xmlNode) *AccountingParty {
	ap := &AccountingParty{
		SupplierAssignedAccountID: n.childText(NamespaceCBC, "SupplierAssignedAccountID"),
	}
	if p := n.child(NamespaceCAC, "Party"); p != nil {
		ap.Party = decodeParty(p)
	}
	if c := n.child(NamespaceCAC, "AccountingContact"); c != nil {
		ap.AccountingContact = decodeContact(c)
	}
	return ap
}

func decodeParty(n *xmlNode) *Party {
	p := &Party{}
	if endpoint := n.child(NamespaceCBC, "EndpointID"); endpoint != nil {
		p.EndpointID = endpoint.textOf()
		p.EndpointIDSchemeID = endpoint.attr("schemeID")
	}
	if identification := n.child(NamespaceCAC, "PartyIdentification"); identification != nil {
		if id := identification.child(NamespaceCBC, "ID"); id != nil {
			p.PartyIdentificationID = id.textOf()
			p.PartyIdentificationSchemeID = id.attr("schemeID")
			p.PartyIdentificationSchemeName = id.attr("schemeName")
		}
	}
	if name := n.child(NamespaceCAC, "PartyName"); name != nil {
		p.Name = name.childText(NamespaceCBC, "Name")
	}
	if address := n.child(NamespaceCAC, "PostalAddress"); address != nil {
		p.PostalAddress = decodeAddress(address)
	}
	if location := n.child(NamespaceCAC, "PhysicalLocation"); location != nil {
		if address := location.child(NamespaceCAC, "Address"); address != nil {
			p.PhysicalLocation = decodeAddress(address)
		}
	}
	if scheme := n.child(NamespaceCAC, "PartyTaxScheme"); scheme != nil {
		p.PartyTaxScheme = decodePartyTaxScheme(scheme)
	}
	if entity := n.child(NamespaceCAC, "PartyLegalEntity"); entity != nil {
		p.LegalEntity = decodeLegalEntity(entity)
	}
	if contact := n.child(NamespaceCAC, "Contact"); contact != nil {
		p.Contact = decodeContact(contact)
	}
	return p
}

func decodePayeeParty(n *xmlNode) *PayeeParty {
	p := &PayeeParty{}
	if identification := n.child(NamespaceCAC, "PartyIdentification"); identification != nil {
		if id := identification.child(NamespaceCBC, "ID"); id != nil {
			p.PartyIdentificationID = id.textOf()
			p.PartyIdentificationSchemeID = id.attr("schemeID")
		}
	}
	if name := n.child(NamespaceCAC, "PartyName"); name != nil {
		p.PartyName = name.childText(NamespaceCBC, "Name")
	}
	if entity := n.child(NamespaceCAC, "PartyLegalEntity"); entity != nil {
		if id := entity.child(NamespaceCBC, "CompanyID"); id != nil {
			p.PartyLegalEntityCompanyID = id.textOf()
			p.PartyLegalEntityCompanySchemeID = id.attr("schemeID")
		}
	}
	return p
}

func decodeAddress(n *xmlNode) *Address {
	a := &Address{
		StreetName:           n.childText(NamespaceCBC, "StreetName"),
		AdditionalStreetName: n.childText(NamespaceCBC, "AdditionalStreetName"),
		BuildingNumber:       n.childText(NamespaceCBC, "BuildingNumber"),
		CityName:             n.childText(NamespaceCBC, "CityName"),
		PostalZone:           n.childText(NamespaceCBC, "PostalZone"),
		CountrySubentity:     n.childText(NamespaceCBC, "CountrySubentity"),
	}
	for _, line := range n.childrenNamed(NamespaceCAC, "AddressLine") {
		a.AddressLines = append(a.AddressLines, &AddressLine{Line: line.childText(NamespaceCBC, "Line")})
	}
	if c := n.child(NamespaceCAC, "Country"); c != nil {
		a.Country = decodeCountry(c)
	}
	return a
}

func decodeCountry(n *xmlNode) *Country {
	c := &Country{}
	if id := n.child(NamespaceCBC, "IdentificationCode"); id != nil {
		c.IdentificationCode = id.textOf()
		c.ListID = id.attr("listID")
	}
	return c
}

func decodeContact(n *xmlNode) *Contact {
	return &Contact{
		ID:             n.childText(NamespaceCBC, "ID"),
		Name:           n.childText(NamespaceCBC, "Name"),
		Telephone:      n.childText(NamespaceCBC, "Telephone"),
		Telefax:        n.childText(NamespaceCBC, "Telefax"),
		ElectronicMail: n.childText(NamespaceCBC, "ElectronicMail"),
	}
}

func decodeLegalEntity(n *xmlNode) *LegalEntity {
	le := &LegalEntity{
		RegistrationName: n.childText(NamespaceCBC, "RegistrationName"),
	}
	if id := n.child(NamespaceCBC, "CompanyID"); id != nil {
		le.CompanyID = id.textOf()
		le.CompanyIDAttributes = attrsOf(id)
	}
	if form := n.child(NamespaceCBC, "CompanyLegalForm"); form != nil {
		le.CompanyLegalForm = form.textOf()
		le.CompanyLegalFormAttributes = attrsOf(form)
	}
	return le
}

func decodePartyTaxScheme(n *xmlNode) *PartyTaxScheme {
	pts := &PartyTaxScheme{
		RegistrationName: n.childText(NamespaceCBC, "RegistrationName"),
		CompanyID:        n.childText(NamespaceCBC, "CompanyID"),
	}
	if ts := n.child(NamespaceCAC, "TaxScheme"); ts != nil {
		pts.TaxScheme = decodeTaxScheme(ts)
	}
	return pts
}

func decodeTaxScheme(n *xmlNode) *TaxScheme {
	return &TaxScheme{
		ID:           n.childText(NamespaceCBC, "ID"),
		Name:         n.childText(NamespaceCBC, "Name"),
		TaxTypeCode:  n.childText(NamespaceCBC, "TaxTypeCode"),
		CurrencyCode: n.childText(NamespaceCBC, "CurrencyCode"),
	}
}

func decodeDelivery(n *xmlNode) (*Delivery, error) {
	d := &Delivery{}
	var err error
	if d.ActualDeliveryDate, err = dateField(n, "ActualDeliveryDate"); err != nil {
		return nil, err
	}
	if location := n.child(NamespaceCAC, "DeliveryLocation"); location != nil {
		if address := location.child(NamespaceCAC, "Address"); address != nil {
			d.DeliveryLocation = decodeAddress(address)
		}
	}
	if party := n.child(NamespaceCAC, "DeliveryParty"); party != nil {
		d.DeliveryParty = decodeParty(party)
	}
	return d, nil
}

func decodePaymentMeans(n *xmlNode) (*PaymentMeans, error) {
	pm := &PaymentMeans{
		InstructionID:   n.childText(NamespaceCBC, "InstructionID"),
		InstructionNote: n.childText(NamespaceCBC, "InstructionNote"),
		PaymentID:       n.childText(NamespaceCBC, "PaymentID"),
	}
	if code := n.child(NamespaceCBC, "PaymentMeansCode"); code != nil {
		pm.PaymentMeansCode = code.textOf()
		pm.PaymentMeansCodeAttributes = attrsOf(code)
	}
	var err error
	if pm.PaymentDueDate, err = dateField(n, "PaymentDueDate"); err != nil {
		return nil, err
	}
	if account := n.child(NamespaceCAC, "PayeeFinancialAccount"); account != nil {
		pm.PayeeFinancialAccount = decodePayeeFinancialAccount(account)
	}
	if mandate := n.child(NamespaceCAC, "PaymentMandate"); mandate != nil {
		pm.PaymentMandate = decodePaymentMandate(mandate)
	}
	return pm, nil
}

func decodePayeeFinancialAccount(n *xmlNode) *PayeeFinancialAccount {
	account := &PayeeFinancialAccount{
		ID:   n.childText(NamespaceCBC, "ID"),
		Name: n.childText(NamespaceCBC, "Name"),
	}
	if branch := n.child(NamespaceCAC, "FinancialInstitutionBranch"); branch != nil {
		account.FinancialInstitutionBranch = &FinancialInstitutionBranch{ID: branch.childText(NamespaceCBC, "ID")}
	}
	return account
}

// decodePaymentMandate reads the account of a mandate under the name the schema has for it and under
// the one PHP writes.
func decodePaymentMandate(n *xmlNode) *PaymentMandate {
	mandate := &PaymentMandate{ID: n.childText(NamespaceCBC, "ID")}
	account := n.child(NamespaceCAC, "PayerFinancialAccount")
	if account == nil {
		account = n.child(NamespaceCAC, "PayeeFinancialAccount")
	}
	if account != nil {
		mandate.PayeeFinancialAccount = decodePayeeFinancialAccount(account)
	}
	return mandate
}

func decodePaymentTerms(n *xmlNode) (*PaymentTerms, error) {
	terms := &PaymentTerms{Note: n.childText(NamespaceCBC, "Note")}
	var err error
	if terms.SettlementDiscountPercent, err = numberField(n, "SettlementDiscountPercent"); err != nil {
		return nil, err
	}
	if terms.Amount, err = numberField(n, "Amount"); err != nil {
		return nil, err
	}
	if period := n.child(NamespaceCAC, "SettlementPeriod"); period != nil {
		if terms.SettlementPeriod, err = decodeSettlementPeriod(period); err != nil {
			return nil, err
		}
	}
	return terms, nil
}

func decodeSettlementPeriod(n *xmlNode) (*SettlementPeriod, error) {
	period := &SettlementPeriod{}
	var err error
	if period.StartDate, err = dateField(n, "StartDate"); err != nil {
		return nil, err
	}
	if period.EndDate, err = dateField(n, "EndDate"); err != nil {
		return nil, err
	}
	return period, nil
}

func decodeAllowanceCharge(n *xmlNode) (*AllowanceCharge, error) {
	ac := &AllowanceCharge{
		AllowanceChargeReasonCode: n.childText(NamespaceCBC, "AllowanceChargeReasonCode"),
		AllowanceChargeReason:     n.childText(NamespaceCBC, "AllowanceChargeReason"),
	}
	// cbc:ChargeIndicator is a boolean of XML Schema, and the schema requires the element. PHP reads
	// a charge only from the text `true`, and an allowance when it is missing.
	indicator, err := boolField(n, "ChargeIndicator")
	if err != nil {
		return nil, err
	}
	if indicator == nil {
		return nil, fmt.Errorf("%w: cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires", ErrMalformedXML)
	}
	ac.ChargeIndicator = *indicator
	if ac.MultiplierFactorNumeric, err = numberField(n, "MultiplierFactorNumeric"); err != nil {
		return nil, err
	}
	if ac.BaseAmount, err = numberField(n, "BaseAmount"); err != nil {
		return nil, err
	}
	if ac.Amount, err = numberField(n, "Amount"); err != nil {
		return nil, err
	}
	if category := n.child(NamespaceCAC, "TaxCategory"); category != nil {
		if ac.TaxCategory, err = decodeTaxCategory(category); err != nil {
			return nil, err
		}
	}
	return ac, nil
}

func decodeTaxTotal(n *xmlNode) (*TaxTotal, error) {
	total := &TaxTotal{}
	var err error
	if total.TaxAmount, err = numberField(n, "TaxAmount"); err != nil {
		return nil, err
	}
	for _, subtotal := range n.childrenNamed(NamespaceCAC, "TaxSubtotal") {
		decoded, err := decodeTaxSubTotal(subtotal)
		if err != nil {
			return nil, err
		}
		total.TaxSubTotals = append(total.TaxSubTotals, decoded)
	}
	return total, nil
}

func decodeTaxSubTotal(n *xmlNode) (*TaxSubTotal, error) {
	subtotal := &TaxSubTotal{}
	var err error
	if subtotal.TaxableAmount, err = numberField(n, "TaxableAmount"); err != nil {
		return nil, err
	}
	if subtotal.TaxAmount, err = numberField(n, "TaxAmount"); err != nil {
		return nil, err
	}
	if subtotal.Percent, err = numberField(n, "Percent"); err != nil {
		return nil, err
	}
	if category := n.child(NamespaceCAC, "TaxCategory"); category != nil {
		if subtotal.TaxCategory, err = decodeTaxCategory(category); err != nil {
			return nil, err
		}
	}
	return subtotal, nil
}

func decodeTaxCategory(n *xmlNode) (*TaxCategory, error) {
	category := &TaxCategory{
		Name:                   n.childText(NamespaceCBC, "Name"),
		TaxExemptionReason:     n.childText(NamespaceCBC, "TaxExemptionReason"),
		TaxExemptionReasonCode: n.childText(NamespaceCBC, "TaxExemptionReasonCode"),
	}
	var err error
	if id := n.child(NamespaceCBC, "ID"); id != nil {
		category.ID = id.textOf()
		category.IDAttributes = attrsOf(id)
	}
	if category.Percent, err = numberField(n, "Percent"); err != nil {
		return nil, err
	}
	if scheme := n.child(NamespaceCAC, "TaxScheme"); scheme != nil {
		category.TaxScheme = decodeTaxScheme(scheme)
	}
	return category, nil
}

func decodeClassifiedTaxCategory(n *xmlNode) (*ClassifiedTaxCategory, error) {
	category := &ClassifiedTaxCategory{
		Name:                   n.childText(NamespaceCBC, "Name"),
		TaxExemptionReason:     n.childText(NamespaceCBC, "TaxExemptionReason"),
		TaxExemptionReasonCode: n.childText(NamespaceCBC, "TaxExemptionReasonCode"),
	}
	var err error
	if id := n.child(NamespaceCBC, "ID"); id != nil {
		category.ID = id.textOf()
		category.SchemeID = id.attr("schemeID")
		category.SchemeName = id.attr("schemeName")
	}
	if category.Percent, err = numberField(n, "Percent"); err != nil {
		return nil, err
	}
	if scheme := n.child(NamespaceCAC, "TaxScheme"); scheme != nil {
		category.TaxScheme = decodeTaxScheme(scheme)
	}
	return category, nil
}

func decodeLegalMonetaryTotal(n *xmlNode) (*LegalMonetaryTotal, error) {
	total := &LegalMonetaryTotal{}
	var err error
	fields := []struct {
		tag    string
		target **Decimal
	}{
		{"LineExtensionAmount", &total.LineExtensionAmount},
		{"TaxExclusiveAmount", &total.TaxExclusiveAmount},
		{"TaxInclusiveAmount", &total.TaxInclusiveAmount},
		{"AllowanceTotalAmount", &total.AllowanceTotalAmount},
		{"ChargeTotalAmount", &total.ChargeTotalAmount},
		{"PrepaidAmount", &total.PrepaidAmount},
		{"PayableRoundingAmount", &total.PayableRoundingAmount},
		{"PayableAmount", &total.PayableAmount},
	}
	for _, field := range fields {
		if *field.target, err = numberField(n, field.tag); err != nil {
			return nil, err
		}
	}
	return total, nil
}

func decodeItem(n *xmlNode) (*Item, error) {
	item := &Item{
		Description: n.childText(NamespaceCBC, "Description"),
		Name:        n.childText(NamespaceCBC, "Name"),
	}
	if identification := n.child(NamespaceCAC, "BuyersItemIdentification"); identification != nil {
		item.BuyersItemIdentification = identification.childText(NamespaceCBC, "ID")
	}
	if identification := n.child(NamespaceCAC, "SellersItemIdentification"); identification != nil {
		item.SellersItemIdentification = identification.childText(NamespaceCBC, "ID")
	}
	if identification := n.child(NamespaceCAC, "StandardItemIdentification"); identification != nil {
		if id := identification.child(NamespaceCBC, "ID"); id != nil {
			item.StandardItemIdentification = id.textOf()
			item.StandardItemIdentificationAttributes = attrsOf(id)
		}
	}
	if country := n.child(NamespaceCAC, "OriginCountry"); country != nil {
		item.OriginCountry = decodeCountry(country)
	}
	if classification := n.child(NamespaceCAC, "CommodityClassification"); classification != nil {
		item.CommodityClassification = decodeCommodityClassification(classification)
	}
	var err error
	if category := n.child(NamespaceCAC, "ClassifiedTaxCategory"); category != nil {
		if item.ClassifiedTaxCategory, err = decodeClassifiedTaxCategory(category); err != nil {
			return nil, err
		}
	}
	for _, property := range n.childrenNamed(NamespaceCAC, "AdditionalItemProperty") {
		item.AdditionalItemProperties = append(item.AdditionalItemProperties, &AdditionalItemProperty{
			Name:  property.childText(NamespaceCBC, "Name"),
			Value: property.childText(NamespaceCBC, "Value"),
		})
	}
	return item, nil
}

// decodeCommodityClassification reads cbc:ItemClassificationCode, or the legacy cbc:CommodityCode.
func decodeCommodityClassification(n *xmlNode) *CommodityClassification {
	code := n.child(NamespaceCBC, "ItemClassificationCode")
	if code == nil {
		code = n.child(NamespaceCBC, "CommodityCode")
	}
	if code == nil {
		return &CommodityClassification{}
	}
	return &CommodityClassification{
		ItemClassificationCode:          code.textOf(),
		ItemClassificationListID:        code.attr("listID"),
		ItemClassificationListVersionID: code.attr("listVersionID"),
	}
}

func decodePrice(n *xmlNode) (*Price, error) {
	price := &Price{}
	var err error
	if price.PriceAmount, err = numberField(n, "PriceAmount"); err != nil {
		return nil, err
	}
	if quantity := n.child(NamespaceCBC, "BaseQuantity"); quantity != nil {
		if price.BaseQuantity, err = numberField(n, "BaseQuantity"); err != nil {
			return nil, err
		}
		price.UnitCode = quantity.attr("unitCode")
		price.UnitCodeListID = quantity.attr("unitCodeListID")
	}
	if charge := n.child(NamespaceCAC, "AllowanceCharge"); charge != nil {
		if price.AllowanceCharge, err = decodeAllowanceCharge(charge); err != nil {
			return nil, err
		}
	}
	return price, nil
}

// invoice, creditNote and debitNote give the documents of a decoded header.
func (h docHeader) invoice(lines []*InvoiceLine) *Invoice {
	return &Invoice{
		UBLVersionID:                 h.ublVersionID,
		CustomizationID:              h.customizationID,
		ProfileID:                    h.profileID,
		ID:                           h.id,
		CopyIndicator:                h.copyIndicator,
		IssueDate:                    h.issueDate,
		IssueTime:                    h.issueTime,
		DueDate:                      h.dueDate,
		InvoiceTypeCode:              h.typeCode,
		Note:                         h.note,
		TaxPointDate:                 h.taxPointDate,
		DocumentCurrencyCode:         h.documentCurrencyCode,
		TaxCurrencyCode:              h.taxCurrencyCode,
		AccountingCostCode:           h.accountingCostCode,
		BuyerReference:               h.buyerReference,
		InvoicePeriod:                h.invoicePeriod,
		OrderReference:               h.orderReference,
		BillingReference:             h.billingReference,
		ContractDocumentReference:    h.contractDocumentReference,
		DespatchDocumentReference:    h.despatchDocumentReference,
		ReceiptDocumentReference:     h.receiptDocumentReference,
		AdditionalDocumentReferences: h.additionalDocumentReference,
		OriginatorDocumentReference:  h.originatorDocumentReference,
		ProjectReference:             h.projectReference,
		AccountingSupplierParty:      h.accountingSupplierParty,
		AccountingCustomerParty:      h.accountingCustomerParty,
		PayeeParty:                   h.payeeParty,
		Delivery:                     h.delivery,
		PaymentMeans:                 h.paymentMeans,
		PaymentTerms:                 h.paymentTerms,
		AllowanceCharges:             h.allowanceCharges,
		TaxTotal:                     h.taxTotal,
		LegalMonetaryTotal:           h.legalMonetaryTotal,
		InvoiceLines:                 lines,
	}
}

func (h docHeader) creditNote(lines []*CreditNoteLine) *CreditNote {
	return &CreditNote{
		UBLVersionID:                 h.ublVersionID,
		CustomizationID:              h.customizationID,
		ProfileID:                    h.profileID,
		ID:                           h.id,
		CopyIndicator:                h.copyIndicator,
		IssueDate:                    h.issueDate,
		IssueTime:                    h.issueTime,
		DueDate:                      h.dueDate,
		CreditNoteTypeCode:           h.typeCode,
		Note:                         h.note,
		TaxPointDate:                 h.taxPointDate,
		DocumentCurrencyCode:         h.documentCurrencyCode,
		TaxCurrencyCode:              h.taxCurrencyCode,
		AccountingCostCode:           h.accountingCostCode,
		BuyerReference:               h.buyerReference,
		InvoicePeriod:                h.invoicePeriod,
		OrderReference:               h.orderReference,
		BillingReference:             h.billingReference,
		ContractDocumentReference:    h.contractDocumentReference,
		DespatchDocumentReference:    h.despatchDocumentReference,
		ReceiptDocumentReference:     h.receiptDocumentReference,
		AdditionalDocumentReferences: h.additionalDocumentReference,
		OriginatorDocumentReference:  h.originatorDocumentReference,
		ProjectReference:             h.projectReference,
		AccountingSupplierParty:      h.accountingSupplierParty,
		AccountingCustomerParty:      h.accountingCustomerParty,
		PayeeParty:                   h.payeeParty,
		Delivery:                     h.delivery,
		PaymentMeans:                 h.paymentMeans,
		PaymentTerms:                 h.paymentTerms,
		AllowanceCharges:             h.allowanceCharges,
		TaxTotal:                     h.taxTotal,
		LegalMonetaryTotal:           h.legalMonetaryTotal,
		CreditNoteLines:              lines,
	}
}

func (h docHeader) debitNote(lines []*DebitNoteLine) *DebitNote {
	return &DebitNote{
		UBLVersionID:                 h.ublVersionID,
		CustomizationID:              h.customizationID,
		ProfileID:                    h.profileID,
		ID:                           h.id,
		CopyIndicator:                h.copyIndicator,
		IssueDate:                    h.issueDate,
		IssueTime:                    h.issueTime,
		DueDate:                      h.dueDate,
		DebitNoteTypeCode:            h.typeCode,
		Note:                         h.note,
		TaxPointDate:                 h.taxPointDate,
		DocumentCurrencyCode:         h.documentCurrencyCode,
		TaxCurrencyCode:              h.taxCurrencyCode,
		AccountingCostCode:           h.accountingCostCode,
		BuyerReference:               h.buyerReference,
		InvoicePeriod:                h.invoicePeriod,
		OrderReference:               h.orderReference,
		BillingReference:             h.billingReference,
		ContractDocumentReference:    h.contractDocumentReference,
		DespatchDocumentReference:    h.despatchDocumentReference,
		ReceiptDocumentReference:     h.receiptDocumentReference,
		AdditionalDocumentReferences: h.additionalDocumentReference,
		OriginatorDocumentReference:  h.originatorDocumentReference,
		ProjectReference:             h.projectReference,
		AccountingSupplierParty:      h.accountingSupplierParty,
		AccountingCustomerParty:      h.accountingCustomerParty,
		PayeeParty:                   h.payeeParty,
		Delivery:                     h.delivery,
		PaymentMeans:                 h.paymentMeans,
		PaymentTerms:                 h.paymentTerms,
		AllowanceCharges:             h.allowanceCharges,
		TaxTotal:                     h.taxTotal,
		LegalMonetaryTotal:           h.legalMonetaryTotal,
		DebitNoteLines:               lines,
	}
}
