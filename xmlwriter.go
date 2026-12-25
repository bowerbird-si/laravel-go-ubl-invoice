// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License); the checks are those of the UBL 2.1
// schemas.

package ublinvoice

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// xmlWriter writes the document. It keeps the first error, so that every element is written and one
// error comes out at the end, and no text of a value goes into the error.
type xmlWriter struct {
	buf   strings.Builder
	depth int
	err   error
}

func newXMLWriter() *xmlWriter {
	w := &xmlWriter{}
	w.buf.WriteString("<?xml version=\"1.0\"?>\n")
	return w
}

// finish gives the document, or the first error the writer came on.
func (w *xmlWriter) finish() (string, error) {
	if w.err != nil {
		return "", w.err
	}
	return w.buf.String(), nil
}

func (w *xmlWriter) failed() bool {
	return w.err != nil
}

func (w *xmlWriter) fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

func (w *xmlWriter) writeIndent() {
	for range w.depth {
		w.buf.WriteByte(' ')
	}
}

// writeAttributes checks the attributes of `tag` against the schemas and writes them.
func (w *xmlWriter) writeAttributes(tag string, attrs []XMLAttr) {
	if len(attrs) == 0 || w.failed() {
		return
	}
	declared := declaredAttributes[tag]
	for _, attr := range attrs {
		if isAttributeName(attr.Name) && !slicesContains(declared, attr.Name) {
			w.fail(validationErr("", fmt.Sprintf("%s has no attribute %s in UBL 2.1", tag, attr.Name)))
			return
		}
	}
	for i, attr := range attrs {
		for _, other := range attrs[i+1:] {
			if other.Name == attr.Name {
				w.fail(validationErr("", fmt.Sprintf("%s has two attributes with the same name", tag)))
				return
			}
		}
	}
	for _, attr := range attrs {
		if !isAttributeName(attr.Name) {
			w.fail(validationErr("", fmt.Sprintf("%s has an attribute name that is not an XML name without a prefix", tag)))
			return
		}
		if code, ok := firstForbiddenChar(attr.Value); ok {
			w.fail(validationErr("", fmt.Sprintf("%s contains a character XML 1.0 does not allow (U+%04X)", tag, code)))
			return
		}
		w.buf.WriteByte(' ')
		w.buf.WriteString(attr.Name)
		w.buf.WriteString(`="`)
		escapeAttr(&w.buf, attr.Value)
		w.buf.WriteByte('"')
	}
}

func slicesContains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func (w *xmlWriter) openRoot(tag, namespace string) {
	w.writeIndent()
	w.buf.WriteByte('<')
	w.buf.WriteString(tag)
	for _, attr := range []XMLAttr{
		{Name: "xmlns", Value: namespace},
		{Name: "xmlns:cbc", Value: NamespaceCBC},
		{Name: "xmlns:cac", Value: NamespaceCAC},
	} {
		w.buf.WriteByte(' ')
		w.buf.WriteString(attr.Name)
		w.buf.WriteString(`="`)
		w.buf.WriteString(attr.Value)
		w.buf.WriteByte('"')
	}
	w.buf.WriteString(">\n")
	w.depth++
}

func (w *xmlWriter) openElement(tag string, attrs ...XMLAttr) {
	if w.failed() {
		return
	}
	w.writeIndent()
	w.buf.WriteByte('<')
	w.buf.WriteString(tag)
	w.writeAttributes(tag, attrs)
	if w.failed() {
		return
	}
	w.buf.WriteString(">\n")
	w.depth++
}

func (w *xmlWriter) closeElement(tag string) {
	if w.failed() {
		return
	}
	if w.depth > 0 {
		w.depth--
	}
	w.writeIndent()
	w.buf.WriteString("</")
	w.buf.WriteString(tag)
	w.buf.WriteString(">\n")
}

func (w *xmlWriter) emptyElement(tag string, attrs ...XMLAttr) {
	if w.failed() {
		return
	}
	w.writeIndent()
	w.buf.WriteByte('<')
	w.buf.WriteString(tag)
	w.writeAttributes(tag, attrs)
	if w.failed() {
		return
	}
	w.buf.WriteString("/>\n")
}

func (w *xmlWriter) textElement(tag, value string, attrs ...XMLAttr) {
	if w.failed() {
		return
	}
	w.writeIndent()
	w.buf.WriteByte('<')
	w.buf.WriteString(tag)
	w.writeAttributes(tag, attrs)
	if code, ok := firstForbiddenChar(value); ok {
		w.fail(validationErr("", fmt.Sprintf("%s contains a character XML 1.0 does not allow (U+%04X)", tag, code)))
		return
	}
	if w.failed() {
		return
	}
	w.buf.WriteByte('>')
	escapeText(&w.buf, value)
	w.buf.WriteString("</")
	w.buf.WriteString(tag)
	w.buf.WriteString(">\n")
}

// optionalTextElement writes the element with its text, or empty when the value is not set.
func (w *xmlWriter) optionalTextElement(tag string, value *string, attrs ...XMLAttr) {
	if value == nil {
		w.emptyElement(tag, attrs...)
		return
	}
	w.textElement(tag, *value, attrs...)
}

func escapeText(out *strings.Builder, text string) {
	for _, ch := range text {
		switch ch {
		case '&':
			out.WriteString("&amp;")
		case '<':
			out.WriteString("&lt;")
		case '>':
			out.WriteString("&gt;")
		case '"':
			out.WriteString("&quot;")
		case '\r':
			out.WriteString("&#13;")
		default:
			out.WriteRune(ch)
		}
	}
}

func escapeAttr(out *strings.Builder, text string) {
	for _, ch := range text {
		switch ch {
		case '&':
			out.WriteString("&amp;")
		case '<':
			out.WriteString("&lt;")
		case '>':
			out.WriteString("&gt;")
		case '"':
			out.WriteString("&quot;")
		case '\r':
			out.WriteString("&#13;")
		case '\n':
			out.WriteString("&#10;")
		case '\t':
			out.WriteString("&#9;")
		default:
			out.WriteRune(ch)
		}
	}
}

// firstForbiddenChar gives the code point of the first character XML 1.0 does not allow in a value:
// a control character other than tab, line feed and carriage return, U+FFFE or U+FFFF. An invalid
// UTF-8 sequence is U+FFFD.
func firstForbiddenChar(value string) (rune, bool) {
	for _, ch := range value {
		if (ch < 0x20 && ch != '\t' && ch != '\n' && ch != '\r') || ch == 0xFFFE || ch == 0xFFFF {
			return ch, true
		}
	}
	return 0, false
}

// declaredAttributes are the attributes the UBL 2.1 schemas declare on the elements that take any.
var declaredAttributes = map[string][]string{
	"cbc:EmbeddedDocumentBinaryObject": {"characterSetCode", "encodingCode", "filename", "format", "mimeCode", "uri"},
	"cbc:EndpointID":                   endpointIDAttributes,
	"cbc:ID":                           idAttributes,
	"cbc:IdentificationCode":           codeAttributes,
	"cbc:CompanyID":                    idAttributes,
	"cbc:CompanyLegalForm":             {"languageID", "languageLocaleID"},
	"cbc:PaymentMeansCode":             codeAttributes,
	"cbc:ItemClassificationCode":       codeAttributes,
	"cbc:Amount":                       amountAttributes,
	"cbc:BaseAmount":                   amountAttributes,
	"cbc:TaxAmount":                    amountAttributes,
	"cbc:TaxableAmount":                amountAttributes,
	"cbc:PrepaidAmount":                amountAttributes,
	"cbc:PayableAmount":                amountAttributes,
	"cbc:TaxExclusiveAmount":           amountAttributes,
	"cbc:TaxInclusiveAmount":           amountAttributes,
	"cbc:AllowanceTotalAmount":         amountAttributes,
	"cbc:ChargeTotalAmount":            amountAttributes,
	"cbc:PayableRoundingAmount":        amountAttributes,
	"cbc:InvoicedQuantity":             quantityAttributes,
	"cbc:CreditedQuantity":             quantityAttributes,
	"cbc:DebitedQuantity":              quantityAttributes,
	"cbc:LineExtensionAmount":          amountAttributes,
	"cbc:PriceAmount":                  amountAttributes,
	"cbc:BaseQuantity":                 quantityAttributes,
	"cbc:DurationMeasure":              {"unitCode", "unitCodeListVersionID"},
}

var (
	idAttributes         = []string{"schemeAgencyID", "schemeAgencyName", "schemeDataURI", "schemeID", "schemeName", "schemeURI", "schemeVersionID"}
	endpointIDAttributes = idAttributes
	codeAttributes       = []string{"languageID", "listAgencyID", "listAgencyName", "listID", "listName", "listSchemeURI", "listURI", "listVersionID", "name"}
	amountAttributes     = []string{"currencyCodeListVersionID", "currencyID"}
	quantityAttributes   = []string{"unitCode", "unitCodeListAgencyID", "unitCodeListAgencyName", "unitCodeListID"}
)

// isAttributeName reports whether `name` is an XML name without a prefix, and not a namespace
// declaration: an attribute with a prefix is not written.
func isAttributeName(name string) bool {
	if name == "xmlns" || name == "" || !utf8.ValidString(name) {
		return false
	}
	first, size := utf8.DecodeRuneInString(name)
	if !isNameStartChar(first) {
		return false
	}
	for _, ch := range name[size:] {
		if !isNameChar(ch) {
			return false
		}
	}
	return true
}

func isNameStartChar(ch rune) bool {
	switch {
	case ch >= 'A' && ch <= 'Z', ch == '_', ch >= 'a' && ch <= 'z':
		return true
	case ch >= 0xC0 && ch <= 0xD6, ch >= 0xD8 && ch <= 0xF6, ch >= 0xF8 && ch <= 0x2FF:
		return true
	case ch >= 0x370 && ch <= 0x37D, ch >= 0x37F && ch <= 0x1FFF, ch >= 0x200C && ch <= 0x200D:
		return true
	case ch >= 0x2070 && ch <= 0x218F, ch >= 0x2C00 && ch <= 0x2FEF, ch >= 0x3001 && ch <= 0xD7FF:
		return true
	case ch >= 0xF900 && ch <= 0xFDCF, ch >= 0xFDF0 && ch <= 0xFFFD, ch >= 0x10000 && ch <= 0xEFFFF:
		return true
	}
	return false
}

func isNameChar(ch rune) bool {
	return isNameStartChar(ch) || ch == '-' || ch == '.' || ch == 0xB7 ||
		(ch >= '0' && ch <= '9') || (ch >= 0x300 && ch <= 0x36F) || (ch >= 0x203F && ch <= 0x2040)
}
