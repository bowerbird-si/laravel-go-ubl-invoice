// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License).

package ublinvoice

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Limits bounds resource consumption when parsing untrusted UBL XML.
// Zero fields fall back to DefaultLimits().
type Limits struct {
	// MaxBytes is the maximum XML input size in bytes. Default: 10 MiB.
	MaxBytes int64
	// MaxDepth is the maximum XML element nesting depth. Default: 64.
	MaxDepth int
	// MaxElements is the maximum total XML elements parsed in one document. Default: 100,000.
	MaxElements int
	// MaxAttributes is the maximum XML attributes allowed on any single element. Default: 64.
	MaxAttributes int
	// MaxTokenBytes is the maximum byte length of a single text, attribute value,
	// comment, or processing instruction token. Default: 5 MiB.
	MaxTokenBytes int
}

// DefaultLimits returns conservative resource bounds for untrusted UBL XML input.
func DefaultLimits() Limits {
	return Limits{
		MaxBytes:      10 * 1024 * 1024,
		MaxDepth:      64,
		MaxElements:   100_000,
		MaxAttributes: 64,
		MaxTokenBytes: 5 * 1024 * 1024,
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

// ReaderOption configures a Reader.
type ReaderOption func(*readerConfig)

type readerConfig struct {
	limits     Limits
	currencyID string
}

// WithLimits sets all XML parsing bounds at once. Zero fields keep defaults.
func WithLimits(limits Limits) ReaderOption {
	return func(c *readerConfig) {
		c.limits = limits
	}
}

// WithMaxBytes sets the maximum XML input size in bytes.
func WithMaxBytes(n int64) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxBytes = n
	}
}

// WithMaxDepth sets the maximum XML element nesting depth.
func WithMaxDepth(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxDepth = n
	}
}

// WithMaxElements sets the maximum total XML elements allowed per document.
func WithMaxElements(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxElements = n
	}
}

// WithMaxAttributes sets the maximum attributes allowed on any single XML element.
func WithMaxAttributes(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxAttributes = n
	}
}

// WithMaxTokenBytes sets the maximum byte length of a single XML text or attribute token.
func WithMaxTokenBytes(n int) ReaderOption {
	return func(c *readerConfig) {
		c.limits.MaxTokenBytes = n
	}
}

// WithReaderCurrency sets the reader's default currency context, matching the
// $currencyId argument of PHP Reader::ubl($currencyId).
func WithReaderCurrency(currencyID string) ReaderOption {
	return func(c *readerConfig) {
		c.currencyID = currencyID
	}
}

// DocumentKind identifies which OASIS UBL 2 document root was parsed.
type DocumentKind int

const (
	// DocumentUnknown indicates an uninitialized or unrecognized document kind.
	DocumentUnknown DocumentKind = iota
	// DocumentInvoice indicates an OASIS UBL Invoice document.
	DocumentInvoice
	// DocumentCreditNote indicates an OASIS UBL CreditNote document.
	DocumentCreditNote
	// DocumentDebitNote indicates an OASIS UBL DebitNote document.
	DocumentDebitNote
)

// String returns the UBL element name for k.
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

// Document holds the parsed result of Reader.Parse or Reader.ParseReader.
// Exactly one of Invoice, CreditNote, or DebitNote is non-nil matching Kind.
type Document struct {
	Kind       DocumentKind
	Invoice    *Invoice
	CreditNote *CreditNote
	DebitNote  *DebitNote
}

// Reader parses OASIS UBL 2.1 Invoice, CreditNote, and DebitNote XML with
// bounded resource usage, corresponding to NumNum\UBL\Reader in PHP.
// Reader is safe for concurrent use across goroutines.
type Reader struct {
	cfg readerConfig
}

// NewReader constructs a Reader with DefaultLimits() and the given options.
func NewReader(opts ...ReaderOption) *Reader {
	cfg := readerConfig{
		limits:     DefaultLimits(),
		currencyID: "EUR",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	cfg.limits = cfg.limits.normalized()
	return &Reader{cfg: cfg}
}

// Limits returns the effective resource bounds enforced by the Reader.
func (r *Reader) Limits() Limits {
	if r == nil {
		return DefaultLimits()
	}
	return r.cfg.limits
}

// Parse parses a UBL XML byte slice into a Document using a one-shot Reader.
func Parse(data []byte, opts ...ReaderOption) (*Document, error) {
	return NewReader(opts...).Parse(data)
}

// ParseReader parses a UBL XML stream into a Document using a one-shot Reader.
func ParseReader(r io.Reader, opts ...ReaderOption) (*Document, error) {
	return NewReader(opts...).ParseReader(r)
}

// ParseInvoice parses a UBL XML byte slice and requires an Invoice root element.
func ParseInvoice(data []byte, opts ...ReaderOption) (*Invoice, error) {
	return NewReader(opts...).ParseInvoice(data)
}

// ParseCreditNote parses a UBL XML byte slice and requires a CreditNote root element.
func ParseCreditNote(data []byte, opts ...ReaderOption) (*CreditNote, error) {
	return NewReader(opts...).ParseCreditNote(data)
}

// ParseDebitNote parses a UBL XML byte slice and requires a DebitNote root element.
func ParseDebitNote(data []byte, opts ...ReaderOption) (*DebitNote, error) {
	return NewReader(opts...).ParseDebitNote(data)
}

// Parse parses a UBL XML byte slice into a Document.
func (r *Reader) Parse(data []byte) (*Document, error) {
	limits := r.Limits()
	if int64(len(data)) > limits.MaxBytes {
		return nil, fmt.Errorf("%w: %d bytes exceeds %d-byte limit", ErrInputTooLarge, len(data), limits.MaxBytes)
	}
	return r.parseBounded(bytes.NewReader(data), limits)
}

// ParseReader parses a UBL XML stream into a Document while enforcing MaxBytes
// without reading unbounded input into memory.
func (r *Reader) ParseReader(src io.Reader) (*Document, error) {
	if src == nil {
		return nil, fmt.Errorf("%w: reader is nil", ErrMalformedXML)
	}
	limits := r.Limits()
	cr := &countingReader{r: src, limit: limits.MaxBytes}
	return r.parseBounded(cr, limits)
}

// ParseInvoice parses data and requires an Invoice document.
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

// ParseCreditNote parses data and requires a CreditNote document.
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

// ParseDebitNote parses data and requires a DebitNote document.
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

type countingReader struct {
	r        io.Reader
	read     int64
	limit    int64
	exceeded bool
}

func (c *countingReader) Read(p []byte) (int, error) {
	if c.exceeded {
		return 0, ErrInputTooLarge
	}
	remaining := c.limit - c.read
	if remaining < 0 {
		c.exceeded = true
		return 0, ErrInputTooLarge
	}
	if int64(len(p)) > remaining+1 {
		p = p[:remaining+1]
	}
	n, err := c.r.Read(p)
	c.read += int64(n)
	if c.read > c.limit {
		c.exceeded = true
		return 0, fmt.Errorf("%w: stream exceeds %d-byte limit", ErrInputTooLarge, c.limit)
	}
	return n, err
}

// xmlNode is an internal bounded DOM tree built strictly by streaming xml.Decoder
// tokens with depth, element, attribute, directive, and token-size enforcement.
type xmlNode struct {
	space    string
	local    string
	attrs    []XMLAttr
	children []*xmlNode
	text     strings.Builder
}

func (n *xmlNode) firstChild(space, local string) *xmlNode {
	for _, c := range n.children {
		if c.space == space && c.local == local {
			return c
		}
	}
	return nil
}

func (n *xmlNode) allChildren(space, local string) []*xmlNode {
	var out []*xmlNode
	for _, c := range n.children {
		if c.space == space && c.local == local {
			out = append(out, c)
		}
	}
	return out
}

func (n *xmlNode) childText(space, local string) *string {
	c := n.firstChild(space, local)
	if c == nil {
		return nil
	}
	s := c.text.String()
	return &s
}

func (n *xmlNode) attr(name string) *string {
	for _, a := range n.attrs {
		if a.Name == name {
			v := a.Value
			return &v
		}
	}
	return nil
}

func (r *Reader) parseBounded(src io.Reader, limits Limits) (*Document, error) {
	dec := xml.NewDecoder(src)
	dec.Strict = true
	// Empty Entity map ensures only the 5 standard XML predefined entities
	// (&lt;, &gt;, &amp;, &apos;, &quot;) and numeric character references are expanded.
	dec.Entity = map[string]string{}

	var stack []*xmlNode
	var root *xmlNode
	elements := 0

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			if errors.Is(err, ErrInputTooLarge) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %v", ErrMalformedXML, err)
		}

		switch t := tok.(type) {
		case xml.Directive:
			// Reject DOCTYPE, ENTITY, ATTLIST, ELEMENT, NOTATION directives to
			// prevent DTD/XXE/entity expansion attacks.
			return nil, fmt.Errorf("%w: XML directive <!%s...> is not permitted", ErrUnsafeXML, firstWord(string(t)))

		case xml.ProcInst:
			if len(t.Target)+len(t.Inst) > limits.MaxTokenBytes {
				return nil, fmt.Errorf("%w: processing instruction exceeds %d bytes", ErrTokenTooLarge, limits.MaxTokenBytes)
			}

		case xml.Comment:
			if len(t) > limits.MaxTokenBytes {
				return nil, fmt.Errorf("%w: comment exceeds %d bytes", ErrTokenTooLarge, limits.MaxTokenBytes)
			}

		case xml.StartElement:
			elements++
			if elements > limits.MaxElements {
				return nil, fmt.Errorf("%w: more than %d elements", ErrElementLimitExceeded, limits.MaxElements)
			}
			if len(stack)+1 > limits.MaxDepth {
				return nil, fmt.Errorf("%w: depth exceeds %d", ErrDepthLimitExceeded, limits.MaxDepth)
			}
			if len(t.Attr) > limits.MaxAttributes {
				return nil, fmt.Errorf("%w: element %s has %d attributes (limit %d)", ErrAttributeLimitExceeded, t.Name.Local, len(t.Attr), limits.MaxAttributes)
			}

			if len(t.Name.Local) > limits.MaxTokenBytes {
				return nil, fmt.Errorf("%w: element name exceeds %d bytes", ErrTokenTooLarge, limits.MaxTokenBytes)
			}
			var attrs []XMLAttr
			for _, a := range t.Attr {
				// Skip xmlns namespace declarations from model attribute slices.
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					continue
				}
				if len(a.Name.Local)+len(a.Value) > limits.MaxTokenBytes {
					return nil, fmt.Errorf("%w: attribute %s exceeds %d bytes", ErrTokenTooLarge, a.Name.Local, limits.MaxTokenBytes)
				}
				attrs = append(attrs, XMLAttr{Name: a.Name.Local, Value: a.Value})
			}

			node := &xmlNode{
				space: t.Name.Space,
				local: t.Name.Local,
				attrs: attrs,
			}

			if len(stack) == 0 {
				if root != nil {
					return nil, fmt.Errorf("%w: multiple root elements", ErrMalformedXML)
				}
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)

		case xml.CharData:
			if len(stack) == 0 {
				if len(bytes.TrimSpace(t)) > 0 {
					return nil, fmt.Errorf("%w: unexpected character data outside root element", ErrMalformedXML)
				}
				continue
			}
			top := stack[len(stack)-1]
			if top.text.Len()+len(t) > limits.MaxTokenBytes {
				return nil, fmt.Errorf("%w: text content of %s exceeds %d bytes", ErrTokenTooLarge, top.local, limits.MaxTokenBytes)
			}
			top.text.Write(t)

		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("%w: unexpected closing tag </%s>", ErrMalformedXML, t.Name.Local)
			}
			stack = stack[:len(stack)-1]
		}
	}

	if root == nil {
		return nil, fmt.Errorf("%w: empty XML document", ErrMalformedXML)
	}
	if len(stack) != 0 {
		return nil, fmt.Errorf("%w: unclosed XML element", ErrMalformedXML)
	}

	switch {
	case root.space == NamespaceInvoice && root.local == "Invoice":
		inv, err := decodeInvoiceNode(root)
		if err != nil {
			return nil, err
		}
		return &Document{Kind: DocumentInvoice, Invoice: inv}, nil

	case root.space == NamespaceCreditNote && root.local == "CreditNote":
		cn, err := decodeCreditNoteNode(root)
		if err != nil {
			return nil, err
		}
		return &Document{Kind: DocumentCreditNote, CreditNote: cn}, nil

	case root.space == NamespaceDebitNote && root.local == "DebitNote":
		dn, err := decodeDebitNoteNode(root)
		if err != nil {
			return nil, err
		}
		return &Document{Kind: DocumentDebitNote, DebitNote: dn}, nil

	default:
		return nil, fmt.Errorf("%w: {%s}%s", ErrUnsupportedDocument, root.space, root.local)
	}
}

func firstWord(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, " \t\r\n["); i > 0 {
		return s[:i]
	}
	if len(s) > 16 {
		return s[:16]
	}
	return s
}

func decodeCommonHeader(root *xmlNode) (*Invoice, error) {
	inv := &Invoice{
		UBLVersionID:         root.childText(NamespaceCBC, "UBLVersionID"),
		CustomizationID:      root.childText(NamespaceCBC, "CustomizationID"),
		ProfileID:            root.childText(NamespaceCBC, "ProfileID"),
		ID:                   root.childText(NamespaceCBC, "ID"),
		DocumentCurrencyCode: root.childText(NamespaceCBC, "DocumentCurrencyCode"),
		TaxCurrencyCode:      root.childText(NamespaceCBC, "TaxCurrencyCode"),
		Note:                 root.childText(NamespaceCBC, "Note"),
		BuyerReference:       root.childText(NamespaceCBC, "BuyerReference"),
		AccountingCostCode:   root.childText(NamespaceCBC, "AccountingCostCode"),
	}

	if ci := root.childText(NamespaceCBC, "CopyIndicator"); ci != nil {
		v := strings.EqualFold(strings.TrimSpace(*ci), "true") || strings.TrimSpace(*ci) == "1"
		inv.CopyIndicator = &v
	}

	if s := root.childText(NamespaceCBC, "IssueDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("IssueDate: %w", err)
		}
		inv.IssueDate = &t
	}
	if s := root.childText(NamespaceCBC, "IssueTime"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLTime(*s)
		if err != nil {
			return nil, fmt.Errorf("IssueTime: %w", err)
		}
		inv.IssueTime = &t
	}
	if s := root.childText(NamespaceCBC, "DueDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("DueDate: %w", err)
		}
		inv.DueDate = &t
	}
	if s := root.childText(NamespaceCBC, "TaxPointDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxPointDate: %w", err)
		}
		inv.TaxPointDate = &t
	}

	if s := root.childText(NamespaceCBC, "InvoiceTypeCode"); s != nil {
		n, err := parseIntString(*s)
		if err != nil {
			return nil, fmt.Errorf("InvoiceTypeCode: %w", err)
		}
		inv.InvoiceTypeCode = &n
	}

	if n := root.firstChild(NamespaceCAC, "InvoicePeriod"); n != nil {
		ip, err := decodeInvoicePeriod(n)
		if err != nil {
			return nil, err
		}
		inv.InvoicePeriod = ip
	}
	if n := root.firstChild(NamespaceCAC, "OrderReference"); n != nil {
		or, err := decodeOrderReference(n)
		if err != nil {
			return nil, err
		}
		inv.OrderReference = or
	}
	if n := root.firstChild(NamespaceCAC, "BillingReference"); n != nil {
		br, err := decodeBillingReference(n)
		if err != nil {
			return nil, err
		}
		inv.BillingReference = br
	}
	if n := root.firstChild(NamespaceCAC, "ContractDocumentReference"); n != nil {
		inv.ContractDocumentReference = &ContractDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.firstChild(NamespaceCAC, "DespatchDocumentReference"); n != nil {
		inv.DespatchDocumentReference = &DespatchDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.firstChild(NamespaceCAC, "ReceiptDocumentReference"); n != nil {
		inv.ReceiptDocumentReference = &ReceiptDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	for _, n := range root.allChildren(NamespaceCAC, "AdditionalDocumentReference") {
		inv.AdditionalDocumentReferences = append(inv.AdditionalDocumentReferences, decodeAdditionalDocumentReference(n))
	}
	if n := root.firstChild(NamespaceCAC, "OriginatorDocumentReference"); n != nil {
		inv.OriginatorDocumentReference = &OriginatorDocumentReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.firstChild(NamespaceCAC, "ProjectReference"); n != nil {
		inv.ProjectReference = &ProjectReference{ID: n.childText(NamespaceCBC, "ID")}
	}
	if n := root.firstChild(NamespaceCAC, "AccountingSupplierParty"); n != nil {
		inv.AccountingSupplierParty = decodeAccountingParty(n)
	}
	if n := root.firstChild(NamespaceCAC, "AccountingCustomerParty"); n != nil {
		inv.AccountingCustomerParty = decodeAccountingParty(n)
	}
	if n := root.firstChild(NamespaceCAC, "PayeeParty"); n != nil {
		inv.PayeeParty = decodePayeeParty(n)
	}
	if n := root.firstChild(NamespaceCAC, "Delivery"); n != nil {
		del, err := decodeDelivery(n)
		if err != nil {
			return nil, err
		}
		inv.Delivery = del
	}
	for _, n := range root.allChildren(NamespaceCAC, "PaymentMeans") {
		pm, err := decodePaymentMeans(n)
		if err != nil {
			return nil, err
		}
		inv.PaymentMeans = append(inv.PaymentMeans, pm)
	}
	if n := root.firstChild(NamespaceCAC, "PaymentTerms"); n != nil {
		pt, err := decodePaymentTerms(n)
		if err != nil {
			return nil, err
		}
		inv.PaymentTerms = pt
	}
	for _, n := range root.allChildren(NamespaceCAC, "AllowanceCharge") {
		ac, err := decodeAllowanceCharge(n)
		if err != nil {
			return nil, err
		}
		inv.AllowanceCharges = append(inv.AllowanceCharges, ac)
	}
	if n := root.firstChild(NamespaceCAC, "TaxTotal"); n != nil {
		tt, err := decodeTaxTotal(n)
		if err != nil {
			return nil, err
		}
		inv.TaxTotal = tt
	}
	if n := root.firstChild(NamespaceCAC, "LegalMonetaryTotal"); n != nil {
		lmt, err := decodeLegalMonetaryTotal(n)
		if err != nil {
			return nil, err
		}
		inv.LegalMonetaryTotal = lmt
	} else if n := root.firstChild(NamespaceCAC, "RequestedMonetaryTotal"); n != nil {
		lmt, err := decodeLegalMonetaryTotal(n)
		if err != nil {
			return nil, err
		}
		inv.LegalMonetaryTotal = lmt
	}

	return inv, nil
}

func decodeInvoiceNode(root *xmlNode) (*Invoice, error) {
	inv, err := decodeCommonHeader(root)
	if err != nil {
		return nil, err
	}
	for _, ln := range root.allChildren(NamespaceCAC, "InvoiceLine") {
		line, err := decodeInvoiceLine(ln)
		if err != nil {
			return nil, err
		}
		inv.InvoiceLines = append(inv.InvoiceLines, line)
	}
	return inv, nil
}

func decodeCreditNoteNode(root *xmlNode) (*CreditNote, error) {
	base, err := decodeCommonHeader(root)
	if err != nil {
		return nil, err
	}
	typeCode := base.InvoiceTypeCode
	if s := root.childText(NamespaceCBC, "CreditNoteTypeCode"); s != nil {
		n, err := parseIntString(*s)
		if err != nil {
			return nil, fmt.Errorf("CreditNoteTypeCode: %w", err)
		}
		typeCode = &n
	}
	var lines []*CreditNoteLine
	for _, ln := range root.allChildren(NamespaceCAC, "CreditNoteLine") {
		l, err := decodeCreditNoteLine(ln)
		if err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	return &CreditNote{
		UBLVersionID:                   base.UBLVersionID,
		CustomizationID:                base.CustomizationID,
		ProfileID:                      base.ProfileID,
		ID:                             base.ID,
		CopyIndicator:                  base.CopyIndicator,
		IssueDate:                      base.IssueDate,
		IssueTime:                      base.IssueTime,
		DueDate:                        base.DueDate,
		CreditNoteTypeCode:             typeCode,
		Note:                           base.Note,
		TaxPointDate:                   base.TaxPointDate,
		DocumentCurrencyCode:           base.DocumentCurrencyCode,
		TaxCurrencyCode:                base.TaxCurrencyCode,
		AccountingCostCode:             base.AccountingCostCode,
		BuyerReference:                 base.BuyerReference,
		InvoicePeriod:                  base.InvoicePeriod,
		OrderReference:                 base.OrderReference,
		BillingReference:               base.BillingReference,
		ContractDocumentReference:      base.ContractDocumentReference,
		DespatchDocumentReference:      base.DespatchDocumentReference,
		ReceiptDocumentReference:       base.ReceiptDocumentReference,
		AdditionalDocumentReferences:   base.AdditionalDocumentReferences,
		OriginatorDocumentReference:    base.OriginatorDocumentReference,
		ProjectReference:               base.ProjectReference,
		AccountingSupplierParty:        base.AccountingSupplierParty,
		AccountingCustomerParty:        base.AccountingCustomerParty,
		AccountingCustomerPartyContact: base.AccountingCustomerPartyContact,
		PayeeParty:                     base.PayeeParty,
		Delivery:                       base.Delivery,
		PaymentMeans:                   base.PaymentMeans,
		PaymentTerms:                   base.PaymentTerms,
		AllowanceCharges:               base.AllowanceCharges,
		TaxTotal:                       base.TaxTotal,
		LegalMonetaryTotal:             base.LegalMonetaryTotal,
		CreditNoteLines:                lines,
	}, nil
}

func decodeDebitNoteNode(root *xmlNode) (*DebitNote, error) {
	base, err := decodeCommonHeader(root)
	if err != nil {
		return nil, err
	}
	var lines []*DebitNoteLine
	for _, ln := range root.allChildren(NamespaceCAC, "DebitNoteLine") {
		l, err := decodeDebitNoteLine(ln)
		if err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	return &DebitNote{
		UBLVersionID:                   base.UBLVersionID,
		CustomizationID:                base.CustomizationID,
		ProfileID:                      base.ProfileID,
		ID:                             base.ID,
		CopyIndicator:                  base.CopyIndicator,
		IssueDate:                      base.IssueDate,
		IssueTime:                      base.IssueTime,
		DueDate:                        base.DueDate,
		DebitNoteTypeCode:              base.InvoiceTypeCode,
		Note:                           base.Note,
		TaxPointDate:                   base.TaxPointDate,
		DocumentCurrencyCode:           base.DocumentCurrencyCode,
		TaxCurrencyCode:                base.TaxCurrencyCode,
		AccountingCostCode:             base.AccountingCostCode,
		BuyerReference:                 base.BuyerReference,
		InvoicePeriod:                  base.InvoicePeriod,
		OrderReference:                 base.OrderReference,
		BillingReference:               base.BillingReference,
		ContractDocumentReference:      base.ContractDocumentReference,
		DespatchDocumentReference:      base.DespatchDocumentReference,
		ReceiptDocumentReference:       base.ReceiptDocumentReference,
		AdditionalDocumentReferences:   base.AdditionalDocumentReferences,
		OriginatorDocumentReference:    base.OriginatorDocumentReference,
		ProjectReference:               base.ProjectReference,
		AccountingSupplierParty:        base.AccountingSupplierParty,
		AccountingCustomerParty:        base.AccountingCustomerParty,
		AccountingCustomerPartyContact: base.AccountingCustomerPartyContact,
		PayeeParty:                     base.PayeeParty,
		Delivery:                       base.Delivery,
		PaymentMeans:                   base.PaymentMeans,
		PaymentTerms:                   base.PaymentTerms,
		AllowanceCharges:               base.AllowanceCharges,
		TaxTotal:                       base.TaxTotal,
		LegalMonetaryTotal:             base.LegalMonetaryTotal,
		DebitNoteLines:                 lines,
	}, nil
}

func decodeAccountingParty(n *xmlNode) *AccountingParty {
	ap := &AccountingParty{
		SupplierAssignedAccountID: n.childText(NamespaceCBC, "SupplierAssignedAccountID"),
	}
	if p := n.firstChild(NamespaceCAC, "Party"); p != nil {
		ap.Party = decodeParty(p)
	}
	if c := n.firstChild(NamespaceCAC, "AccountingContact"); c != nil {
		ap.AccountingContact = decodeContact(c)
	}
	return ap
}

func decodeParty(n *xmlNode) *Party {
	p := &Party{}
	if ep := n.firstChild(NamespaceCBC, "EndpointID"); ep != nil {
		v := ep.text.String()
		p.EndpointID = &v
		p.EndpointIDSchemeID = ep.attr("schemeID")
	}
	if pi := n.firstChild(NamespaceCAC, "PartyIdentification"); pi != nil {
		if idNode := pi.firstChild(NamespaceCBC, "ID"); idNode != nil {
			v := idNode.text.String()
			p.PartyIdentificationID = &v
			p.PartyIdentificationSchemeID = idNode.attr("schemeID")
			p.PartyIdentificationSchemeName = idNode.attr("schemeName")
		}
	}
	if pn := n.firstChild(NamespaceCAC, "PartyName"); pn != nil {
		p.Name = pn.childText(NamespaceCBC, "Name")
	}
	if pa := n.firstChild(NamespaceCAC, "PostalAddress"); pa != nil {
		p.PostalAddress = decodeAddress(pa)
	}
	if pl := n.firstChild(NamespaceCAC, "PhysicalLocation"); pl != nil {
		if addr := pl.firstChild(NamespaceCAC, "Address"); addr != nil {
			p.PhysicalLocation = decodeAddress(addr)
		}
	}
	if pts := n.firstChild(NamespaceCAC, "PartyTaxScheme"); pts != nil {
		p.PartyTaxScheme = decodePartyTaxScheme(pts)
	}
	if le := n.firstChild(NamespaceCAC, "PartyLegalEntity"); le != nil {
		p.LegalEntity = decodeLegalEntity(le)
	}
	if c := n.firstChild(NamespaceCAC, "Contact"); c != nil {
		p.Contact = decodeContact(c)
	}
	return p
}

func decodePayeeParty(n *xmlNode) *PayeeParty {
	p := &PayeeParty{}
	if pi := n.firstChild(NamespaceCAC, "PartyIdentification"); pi != nil {
		if idNode := pi.firstChild(NamespaceCBC, "ID"); idNode != nil {
			v := idNode.text.String()
			p.PartyIdentificationID = &v
			p.PartyIdentificationSchemeID = idNode.attr("schemeID")
		}
	}
	if pn := n.firstChild(NamespaceCAC, "PartyName"); pn != nil {
		p.PartyName = pn.childText(NamespaceCBC, "Name")
	}
	if le := n.firstChild(NamespaceCAC, "PartyLegalEntity"); le != nil {
		if cid := le.firstChild(NamespaceCBC, "CompanyID"); cid != nil {
			v := cid.text.String()
			p.PartyLegalEntityCompanyID = &v
			p.PartyLegalEntityCompanySchemeID = cid.attr("schemeID")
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
	for _, al := range n.allChildren(NamespaceCAC, "AddressLine") {
		a.AddressLines = append(a.AddressLines, &AddressLine{Line: al.childText(NamespaceCBC, "Line")})
	}
	if c := n.firstChild(NamespaceCAC, "Country"); c != nil {
		a.Country = decodeCountry(c)
	}
	return a
}

func decodeCountry(n *xmlNode) *Country {
	c := &Country{}
	if id := n.firstChild(NamespaceCBC, "IdentificationCode"); id != nil {
		v := id.text.String()
		c.IdentificationCode = &v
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
	if cid := n.firstChild(NamespaceCBC, "CompanyID"); cid != nil {
		v := cid.text.String()
		le.CompanyID = &v
		if len(cid.attrs) > 0 {
			le.CompanyIDAttributes = append([]XMLAttr(nil), cid.attrs...)
		}
	}
	if clf := n.firstChild(NamespaceCBC, "CompanyLegalForm"); clf != nil {
		v := clf.text.String()
		le.CompanyLegalForm = &v
		if len(clf.attrs) > 0 {
			le.CompanyLegalFormAttributes = append([]XMLAttr(nil), clf.attrs...)
		}
	}
	return le
}

func decodePartyTaxScheme(n *xmlNode) *PartyTaxScheme {
	pts := &PartyTaxScheme{
		RegistrationName: n.childText(NamespaceCBC, "RegistrationName"),
		CompanyID:        n.childText(NamespaceCBC, "CompanyID"),
	}
	if ts := n.firstChild(NamespaceCAC, "TaxScheme"); ts != nil {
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
	if s := n.childText(NamespaceCBC, "ActualDeliveryDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("ActualDeliveryDate: %w", err)
		}
		d.ActualDeliveryDate = &t
	}
	if dl := n.firstChild(NamespaceCAC, "DeliveryLocation"); dl != nil {
		if addr := dl.firstChild(NamespaceCAC, "Address"); addr != nil {
			d.DeliveryLocation = decodeAddress(addr)
		}
	}
	if dp := n.firstChild(NamespaceCAC, "DeliveryParty"); dp != nil {
		d.DeliveryParty = decodeParty(dp)
	}
	return d, nil
}

func decodePaymentMeans(n *xmlNode) (*PaymentMeans, error) {
	pm := &PaymentMeans{
		InstructionID:   n.childText(NamespaceCBC, "InstructionID"),
		InstructionNote: n.childText(NamespaceCBC, "InstructionNote"),
		PaymentID:       n.childText(NamespaceCBC, "PaymentID"),
	}
	if code := n.firstChild(NamespaceCBC, "PaymentMeansCode"); code != nil {
		v := code.text.String()
		pm.PaymentMeansCode = &v
		if len(code.attrs) > 0 {
			pm.PaymentMeansCodeAttributes = append([]XMLAttr(nil), code.attrs...)
		} else {
			pm.PaymentMeansCodeAttributes = []XMLAttr{}
		}
	}
	if s := n.childText(NamespaceCBC, "PaymentDueDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("PaymentDueDate: %w", err)
		}
		pm.PaymentDueDate = &t
	}
	if pfa := n.firstChild(NamespaceCAC, "PayeeFinancialAccount"); pfa != nil {
		pm.PayeeFinancialAccount = decodePayeeFinancialAccount(pfa)
	}
	if mand := n.firstChild(NamespaceCAC, "PaymentMandate"); mand != nil {
		pm.PaymentMandate = decodePaymentMandate(mand)
	}
	return pm, nil
}

func decodePayeeFinancialAccount(n *xmlNode) *PayeeFinancialAccount {
	pfa := &PayeeFinancialAccount{
		ID:   n.childText(NamespaceCBC, "ID"),
		Name: n.childText(NamespaceCBC, "Name"),
	}
	if fib := n.firstChild(NamespaceCAC, "FinancialInstitutionBranch"); fib != nil {
		pfa.FinancialInstitutionBranch = &FinancialInstitutionBranch{
			ID: fib.childText(NamespaceCBC, "ID"),
		}
	}
	return pfa
}

func decodePaymentMandate(n *xmlNode) *PaymentMandate {
	pm := &PaymentMandate{
		ID: n.childText(NamespaceCBC, "ID"),
	}
	if pfa := n.firstChild(NamespaceCAC, "PayeeFinancialAccount"); pfa != nil {
		pm.PayeeFinancialAccount = decodePayeeFinancialAccount(pfa)
	}
	return pm
}

func decodePaymentTerms(n *xmlNode) (*PaymentTerms, error) {
	pt := &PaymentTerms{
		Note: n.childText(NamespaceCBC, "Note"),
	}
	if s := n.childText(NamespaceCBC, "SettlementDiscountPercent"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("SettlementDiscountPercent: %w", err)
		}
		pt.SettlementDiscountPercent = &v
	}
	if s := n.childText(NamespaceCBC, "Amount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("PaymentTerms.Amount: %w", err)
		}
		pt.Amount = &v
	}
	if sp := n.firstChild(NamespaceCAC, "SettlementPeriod"); sp != nil {
		decoded, err := decodeSettlementPeriod(sp)
		if err != nil {
			return nil, err
		}
		pt.SettlementPeriod = decoded
	}
	return pt, nil
}

func decodeSettlementPeriod(n *xmlNode) (*SettlementPeriod, error) {
	sp := &SettlementPeriod{}
	if s := n.childText(NamespaceCBC, "StartDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("SettlementPeriod.StartDate: %w", err)
		}
		sp.StartDate = &t
	}
	if s := n.childText(NamespaceCBC, "EndDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("SettlementPeriod.EndDate: %w", err)
		}
		sp.EndDate = &t
	}
	return sp, nil
}

func decodeAllowanceCharge(n *xmlNode) (*AllowanceCharge, error) {
	ac := &AllowanceCharge{
		AllowanceChargeReasonCode: n.childText(NamespaceCBC, "AllowanceChargeReasonCode"),
		AllowanceChargeReason:     n.childText(NamespaceCBC, "AllowanceChargeReason"),
	}
	if ci := n.childText(NamespaceCBC, "ChargeIndicator"); ci != nil {
		ac.ChargeIndicator = strings.TrimSpace(*ci) == "true"
	}
	if s := n.childText(NamespaceCBC, "MultiplierFactorNumeric"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("MultiplierFactorNumeric: %w", err)
		}
		ac.MultiplierFactorNumeric = &v
	}
	if s := n.childText(NamespaceCBC, "BaseAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("BaseAmount: %w", err)
		}
		ac.BaseAmount = &v
	}
	if s := n.childText(NamespaceCBC, "Amount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("AllowanceCharge.Amount: %w", err)
		}
		ac.Amount = &v
	}
	if tc := n.firstChild(NamespaceCAC, "TaxCategory"); tc != nil {
		decoded, err := decodeTaxCategory(tc)
		if err != nil {
			return nil, err
		}
		ac.TaxCategory = decoded
	}
	return ac, nil
}

func decodeTaxTotal(n *xmlNode) (*TaxTotal, error) {
	tt := &TaxTotal{}
	if s := n.childText(NamespaceCBC, "TaxAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxAmount: %w", err)
		}
		tt.TaxAmount = &v
	}
	for _, st := range n.allChildren(NamespaceCAC, "TaxSubtotal") {
		decoded, err := decodeTaxSubTotal(st)
		if err != nil {
			return nil, err
		}
		tt.TaxSubTotals = append(tt.TaxSubTotals, decoded)
	}
	return tt, nil
}

func decodeTaxSubTotal(n *xmlNode) (*TaxSubTotal, error) {
	st := &TaxSubTotal{}
	if s := n.childText(NamespaceCBC, "TaxableAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxableAmount: %w", err)
		}
		st.TaxableAmount = &v
	}
	if s := n.childText(NamespaceCBC, "TaxAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxSubTotal.TaxAmount: %w", err)
		}
		st.TaxAmount = &v
	}
	if s := n.childText(NamespaceCBC, "Percent"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxSubTotal.Percent: %w", err)
		}
		st.Percent = &v
	}
	if tc := n.firstChild(NamespaceCAC, "TaxCategory"); tc != nil {
		decoded, err := decodeTaxCategory(tc)
		if err != nil {
			return nil, err
		}
		st.TaxCategory = decoded
	}
	return st, nil
}

func decodeTaxCategory(n *xmlNode) (*TaxCategory, error) {
	tc := &TaxCategory{
		Name:                   n.childText(NamespaceCBC, "Name"),
		TaxExemptionReason:     n.childText(NamespaceCBC, "TaxExemptionReason"),
		TaxExemptionReasonCode: n.childText(NamespaceCBC, "TaxExemptionReasonCode"),
	}
	if id := n.firstChild(NamespaceCBC, "ID"); id != nil {
		v := id.text.String()
		tc.ID = &v
		if len(id.attrs) > 0 {
			tc.IDAttributes = append([]XMLAttr(nil), id.attrs...)
		} else {
			tc.IDAttributes = []XMLAttr{}
		}
	}
	if s := n.childText(NamespaceCBC, "Percent"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("TaxCategory.Percent: %w", err)
		}
		tc.Percent = &v
	}
	if ts := n.firstChild(NamespaceCAC, "TaxScheme"); ts != nil {
		tc.TaxScheme = decodeTaxScheme(ts)
	}
	return tc, nil
}

func decodeClassifiedTaxCategory(n *xmlNode) (*ClassifiedTaxCategory, error) {
	ctc := &ClassifiedTaxCategory{
		Name:                   n.childText(NamespaceCBC, "Name"),
		TaxExemptionReason:     n.childText(NamespaceCBC, "TaxExemptionReason"),
		TaxExemptionReasonCode: n.childText(NamespaceCBC, "TaxExemptionReasonCode"),
	}
	if id := n.firstChild(NamespaceCBC, "ID"); id != nil {
		v := id.text.String()
		ctc.ID = &v
		ctc.SchemeID = id.attr("schemeID")
		ctc.SchemeName = id.attr("schemeName")
	}
	if s := n.childText(NamespaceCBC, "Percent"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("ClassifiedTaxCategory.Percent: %w", err)
		}
		ctc.Percent = &v
	}
	if ts := n.firstChild(NamespaceCAC, "TaxScheme"); ts != nil {
		ctc.TaxScheme = decodeTaxScheme(ts)
	}
	return ctc, nil
}

func decodeLegalMonetaryTotal(n *xmlNode) (*LegalMonetaryTotal, error) {
	lmt := &LegalMonetaryTotal{}
	pairs := []struct {
		tag string
		dst **float64
	}{
		{"LineExtensionAmount", &lmt.LineExtensionAmount},
		{"TaxExclusiveAmount", &lmt.TaxExclusiveAmount},
		{"TaxInclusiveAmount", &lmt.TaxInclusiveAmount},
		{"AllowanceTotalAmount", &lmt.AllowanceTotalAmount},
		{"ChargeTotalAmount", &lmt.ChargeTotalAmount},
		{"PrepaidAmount", &lmt.PrepaidAmount},
		{"PayableRoundingAmount", &lmt.PayableRoundingAmount},
		{"PayableAmount", &lmt.PayableAmount},
	}
	for _, p := range pairs {
		if s := n.childText(NamespaceCBC, p.tag); s != nil {
			v, err := parseFloatString(*s)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p.tag, err)
			}
			*p.dst = &v
		}
	}
	return lmt, nil
}

func decodeLineCommon(n *xmlNode, qtyTag string) (lineAdapter, error) {
	l := lineAdapter{
		id:                 n.childText(NamespaceCBC, "ID"),
		note:               n.childText(NamespaceCBC, "Note"),
		accountingCostCode: n.childText(NamespaceCBC, "AccountingCostCode"),
		accountingCost:     n.childText(NamespaceCBC, "AccountingCost"),
	}
	if qn := n.firstChild(NamespaceCBC, qtyTag); qn != nil {
		v, err := parseFloatString(qn.text.String())
		if err != nil {
			return l, fmt.Errorf("%s: %w", qtyTag, err)
		}
		l.quantity = &v
		l.unitCode = qn.attr("unitCode")
		l.unitCodeListID = qn.attr("unitCodeListID")
	}
	if l.unitCode == nil {
		l.unitCode = n.childText(NamespaceCBC, "UnitCode")
	}
	if l.unitCodeListID == nil {
		l.unitCodeListID = n.childText(NamespaceCBC, "UnitCodeListID")
	}
	if s := n.childText(NamespaceCBC, "LineExtensionAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return l, fmt.Errorf("LineExtensionAmount: %w", err)
		}
		l.lineExtensionAmount = &v
	}
	if ip := n.firstChild(NamespaceCAC, "InvoicePeriod"); ip != nil {
		decoded, err := decodeInvoicePeriod(ip)
		if err != nil {
			return l, err
		}
		l.invoicePeriod = decoded
	}
	if olr := n.firstChild(NamespaceCAC, "OrderLineReference"); olr != nil {
		l.orderLineReference = &OrderLineReference{LineID: olr.childText(NamespaceCBC, "LineID")}
	}
	for _, ac := range n.allChildren(NamespaceCAC, "AllowanceCharge") {
		decoded, err := decodeAllowanceCharge(ac)
		if err != nil {
			return l, err
		}
		l.allowanceCharges = append(l.allowanceCharges, decoded)
	}
	if tt := n.firstChild(NamespaceCAC, "TaxTotal"); tt != nil {
		decoded, err := decodeTaxTotal(tt)
		if err != nil {
			return l, err
		}
		l.taxTotal = decoded
	}
	if item := n.firstChild(NamespaceCAC, "Item"); item != nil {
		decoded, err := decodeItem(item)
		if err != nil {
			return l, err
		}
		l.item = decoded
	}
	if price := n.firstChild(NamespaceCAC, "Price"); price != nil {
		decoded, err := decodePrice(price)
		if err != nil {
			return l, err
		}
		l.price = decoded
	}
	return l, nil
}

func decodeInvoiceLine(n *xmlNode) (*InvoiceLine, error) {
	l, err := decodeLineCommon(n, "InvoicedQuantity")
	if err != nil {
		return nil, err
	}
	return &InvoiceLine{
		ID:                  l.id,
		InvoicedQuantity:    l.quantity,
		LineExtensionAmount: l.lineExtensionAmount,
		UnitCode:            l.unitCode,
		UnitCodeListID:      l.unitCodeListID,
		TaxTotal:            l.taxTotal,
		InvoicePeriod:       l.invoicePeriod,
		OrderLineReference:  l.orderLineReference,
		Note:                l.note,
		Item:                l.item,
		Price:               l.price,
		AccountingCostCode:  l.accountingCostCode,
		AccountingCost:      l.accountingCost,
		AllowanceCharges:    l.allowanceCharges,
	}, nil
}

func decodeCreditNoteLine(n *xmlNode) (*CreditNoteLine, error) {
	l, err := decodeLineCommon(n, "CreditedQuantity")
	if err != nil {
		return nil, err
	}
	return &CreditNoteLine{
		ID:                  l.id,
		CreditedQuantity:    l.quantity,
		LineExtensionAmount: l.lineExtensionAmount,
		UnitCode:            l.unitCode,
		UnitCodeListID:      l.unitCodeListID,
		TaxTotal:            l.taxTotal,
		InvoicePeriod:       l.invoicePeriod,
		OrderLineReference:  l.orderLineReference,
		Note:                l.note,
		Item:                l.item,
		Price:               l.price,
		AccountingCostCode:  l.accountingCostCode,
		AccountingCost:      l.accountingCost,
		AllowanceCharges:    l.allowanceCharges,
	}, nil
}

func decodeDebitNoteLine(n *xmlNode) (*DebitNoteLine, error) {
	l, err := decodeLineCommon(n, "DebitedQuantity")
	if err != nil {
		return nil, err
	}
	return &DebitNoteLine{
		ID:                  l.id,
		DebitedQuantity:     l.quantity,
		LineExtensionAmount: l.lineExtensionAmount,
		UnitCode:            l.unitCode,
		UnitCodeListID:      l.unitCodeListID,
		TaxTotal:            l.taxTotal,
		InvoicePeriod:       l.invoicePeriod,
		OrderLineReference:  l.orderLineReference,
		Note:                l.note,
		Item:                l.item,
		Price:               l.price,
		AccountingCostCode:  l.accountingCostCode,
		AccountingCost:      l.accountingCost,
		AllowanceCharges:    l.allowanceCharges,
	}, nil
}

func decodeItem(n *xmlNode) (*Item, error) {
	item := &Item{
		Description: n.childText(NamespaceCBC, "Description"),
		Name:        n.childText(NamespaceCBC, "Name"),
	}
	if b := n.firstChild(NamespaceCAC, "BuyersItemIdentification"); b != nil {
		item.BuyersItemIdentification = b.childText(NamespaceCBC, "ID")
	}
	if s := n.firstChild(NamespaceCAC, "SellersItemIdentification"); s != nil {
		item.SellersItemIdentification = s.childText(NamespaceCBC, "ID")
	}
	if std := n.firstChild(NamespaceCAC, "StandardItemIdentification"); std != nil {
		if id := std.firstChild(NamespaceCBC, "ID"); id != nil {
			v := id.text.String()
			item.StandardItemIdentification = &v
			if len(id.attrs) > 0 {
				item.StandardItemIdentificationAttributes = append([]XMLAttr(nil), id.attrs...)
			}
		}
	}
	if oc := n.firstChild(NamespaceCAC, "OriginCountry"); oc != nil {
		item.OriginCountry = decodeCountry(oc)
	}
	if cc := n.firstChild(NamespaceCAC, "CommodityClassification"); cc != nil {
		item.CommodityClassification = decodeCommodityClassification(cc)
	}
	if ctc := n.firstChild(NamespaceCAC, "ClassifiedTaxCategory"); ctc != nil {
		decoded, err := decodeClassifiedTaxCategory(ctc)
		if err != nil {
			return nil, err
		}
		item.ClassifiedTaxCategory = decoded
	}
	for _, prop := range n.allChildren(NamespaceCAC, "AdditionalItemProperty") {
		item.AdditionalItemProperties = append(item.AdditionalItemProperties, &AdditionalItemProperty{
			Name:  prop.childText(NamespaceCBC, "Name"),
			Value: prop.childText(NamespaceCBC, "Value"),
		})
	}
	return item, nil
}

func decodeCommodityClassification(n *xmlNode) *CommodityClassification {
	codeNode := n.firstChild(NamespaceCBC, "ItemClassificationCode")
	if codeNode == nil {
		codeNode = n.firstChild(NamespaceCBC, "CommodityCode")
	}
	if codeNode == nil {
		return &CommodityClassification{}
	}
	v := codeNode.text.String()
	return &CommodityClassification{
		ItemClassificationCode:          &v,
		ItemClassificationListID:        codeNode.attr("listID"),
		ItemClassificationListVersionID: codeNode.attr("listVersionID"),
	}
}

func decodePrice(n *xmlNode) (*Price, error) {
	p := &Price{}
	if s := n.childText(NamespaceCBC, "PriceAmount"); s != nil {
		v, err := parseFloatString(*s)
		if err != nil {
			return nil, fmt.Errorf("PriceAmount: %w", err)
		}
		p.PriceAmount = &v
	}
	if bq := n.firstChild(NamespaceCBC, "BaseQuantity"); bq != nil {
		v, err := parseFloatString(bq.text.String())
		if err != nil {
			return nil, fmt.Errorf("BaseQuantity: %w", err)
		}
		p.BaseQuantity = &v
		p.UnitCode = bq.attr("unitCode")
		p.UnitCodeListID = bq.attr("unitCodeListID")
	}
	if ac := n.firstChild(NamespaceCAC, "AllowanceCharge"); ac != nil {
		decoded, err := decodeAllowanceCharge(ac)
		if err != nil {
			return nil, err
		}
		p.AllowanceCharge = decoded
	}
	return p, nil
}

func decodeInvoicePeriod(n *xmlNode) (*InvoicePeriod, error) {
	ip := &InvoicePeriod{}
	if s := n.childText(NamespaceCBC, "StartDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("InvoicePeriod.StartDate: %w", err)
		}
		ip.StartDate = &t
	}
	if s := n.childText(NamespaceCBC, "EndDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("InvoicePeriod.EndDate: %w", err)
		}
		ip.EndDate = &t
	}
	if s := n.childText(NamespaceCBC, "DescriptionCode"); s != nil {
		v, err := parseIntString(*s)
		if err != nil {
			return nil, fmt.Errorf("InvoicePeriod.DescriptionCode: %w", err)
		}
		ip.DescriptionCode = &v
	}
	return ip, nil
}

func decodeOrderReference(n *xmlNode) (*OrderReference, error) {
	or := &OrderReference{
		ID:           n.childText(NamespaceCBC, "ID"),
		SalesOrderID: n.childText(NamespaceCBC, "SalesOrderID"),
	}
	if s := n.childText(NamespaceCBC, "IssueDate"); s != nil && strings.TrimSpace(*s) != "" {
		t, err := parseUBLDate(*s)
		if err != nil {
			return nil, fmt.Errorf("OrderReference.IssueDate: %w", err)
		}
		or.IssueDate = &t
	}
	return or, nil
}

func decodeBillingReference(n *xmlNode) (*BillingReference, error) {
	br := &BillingReference{}
	if idr := n.firstChild(NamespaceCAC, "InvoiceDocumentReference"); idr != nil {
		ref := &InvoiceDocumentReference{
			OriginalInvoiceID: idr.childText(NamespaceCBC, "ID"),
		}
		if s := idr.childText(NamespaceCBC, "IssueDate"); s != nil && strings.TrimSpace(*s) != "" {
			t, err := parseUBLDate(*s)
			if err != nil {
				return nil, fmt.Errorf("InvoiceDocumentReference.IssueDate: %w", err)
			}
			ref.IssueDate = &t
		}
		br.InvoiceDocumentReference = ref
	}
	return br, nil
}

func decodeAdditionalDocumentReference(n *xmlNode) *AdditionalDocumentReference {
	adr := &AdditionalDocumentReference{
		ID:                  n.childText(NamespaceCBC, "ID"),
		DocumentType:        n.childText(NamespaceCBC, "DocumentType"),
		DocumentTypeCode:    n.childText(NamespaceCBC, "DocumentTypeCode"),
		DocumentDescription: n.childText(NamespaceCBC, "DocumentDescription"),
	}
	if att := n.firstChild(NamespaceCAC, "Attachment"); att != nil {
		adr.Attachment = decodeAttachment(att)
	}
	return adr
}

func decodeAttachment(n *xmlNode) *Attachment {
	a := &Attachment{}
	if emb := n.firstChild(NamespaceCBC, "EmbeddedDocumentBinaryObject"); emb != nil {
		v := emb.text.String()
		a.Base64Content = &v
		a.FileName = emb.attr("filename")
		a.MimeType = emb.attr("mimeCode")
	}
	if ext := n.firstChild(NamespaceCAC, "ExternalReference"); ext != nil {
		a.ExternalReference = ext.childText(NamespaceCBC, "URI")
	}
	return a
}

func parseFloatString(s string) (float64, error) {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidNumber, s)
	}
	if err := checkFinite("number", v); err != nil {
		return 0, err
	}
	return v, nil
}

func parseIntString(s string) (int, error) {
	s = strings.TrimSpace(s)
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidNumber, s)
	}
	return v, nil
}
