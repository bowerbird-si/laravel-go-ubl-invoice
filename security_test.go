package ublinvoice_test

// Security and resource-bound tests for untrusted XML parsing and generation: the same cases as the
// Rust port's `tests/security.rs`, and what a corpus of mutated documents showed the two readers.

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

const (
	nsInvoice = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	rootStart = `<Invoice xmlns="` + nsInvoice + `"`
	nsCBC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	nsCAC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
)

// parse reads a document with a new reader.
func parse(xml string) (*ublinvoice.Document, error) {
	return ublinvoice.NewReader().Parse([]byte(xml))
}

// mustError gives the error of reading `xml`, which has to fail.
func mustError(t *testing.T, xml string) error {
	t.Helper()
	_, err := parse(xml)
	if err == nil {
		t.Fatalf("the document is read: %.120s", xml)
	}
	return err
}

// invoiceWith gives an invoice with `inner` as the children of its root.
func invoiceWith(inner string) string {
	return rootStart + ` xmlns:cbc="` + nsCBC + `" xmlns:cac="` + nsCAC + `">` + inner + `</Invoice>`
}

func TestRejectsXXEDoctypeAndExternalEntity(t *testing.T) {
	xxe := `<?xml version="1.0"?>
<!DOCTYPE foo [
  <!ENTITY xxe SYSTEM "file:///etc/passwd">
]>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>&xxe;</cbc:ID>
</Invoice>`
	err := mustError(t, xxe)
	if !errors.Is(err, ublinvoice.ErrUnsafeXML) {
		t.Fatalf("got %v", err)
	}
}

func TestRejectsBillionLaughsEntityExpansion(t *testing.T) {
	bomb := `<?xml version="1.0"?>
<!DOCTYPE lolz [
  <!ENTITY lol "lol">
  <!ENTITY lol2 "&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;">
]>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>&lol2;</cbc:ID>
</Invoice>`
	err := mustError(t, bomb)
	if !errors.Is(err, ublinvoice.ErrUnsafeXML) {
		t.Fatalf("got %v", err)
	}
}

func TestRejectsUnknownCustomEntityReferenceWithoutDoctype(t *testing.T) {
	err := mustError(t, invoiceWith("<cbc:ID>&secret;</cbc:ID>"))
	if !errors.Is(err, ublinvoice.ErrMalformedXML) || !strings.Contains(err.Error(), "a reference to an entity that is not defined") {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatalf("the error repeats the document: %v", err)
	}
}

func TestRejectsDisallowedControlCharacterReference(t *testing.T) {
	for _, reference := range []string{"&#0;", "&#1;", "&#xB;", "&#xFFFE;", "&#xFFFF;"} {
		err := mustError(t, invoiceWith("<cbc:ID>"+reference+"</cbc:ID>"))
		if !strings.Contains(err.Error(), "a character that XML 1.0 does not allow") {
			t.Fatalf("%s: got %v", reference, err)
		}
		// The same reference in an attribute value.
		err = mustError(t, invoiceWith(`<cbc:ID a="`+reference+`"/>`))
		if !strings.Contains(err.Error(), "a character that XML 1.0 does not allow") {
			t.Fatalf("%s in an attribute: got %v", reference, err)
		}
	}
}

func TestEnforcesMaxBytesLimit(t *testing.T) {
	reader := ublinvoice.NewReader(ublinvoice.WithMaxBytes(64))
	_, err := reader.Parse([]byte(strings.Repeat(rootStart+">", 4)))
	if !errors.Is(err, ublinvoice.ErrInputTooLarge) {
		t.Fatalf("got %v", err)
	}
}

func TestEnforcesMaxDepthLimit(t *testing.T) {
	reader := ublinvoice.NewReader(ublinvoice.WithMaxDepth(8))
	xml := rootStart + ">" + strings.Repeat("<a>", 15) + strings.Repeat("</a>", 15) + "</Invoice>"
	_, err := reader.Parse([]byte(xml))
	if !errors.Is(err, ublinvoice.ErrDepthLimitExceeded) || !strings.Contains(err.Error(), "depth exceeds 8") {
		t.Fatalf("got %v", err)
	}
}

func TestEnforcesMaxElementsLimit(t *testing.T) {
	reader := ublinvoice.NewReader(ublinvoice.WithMaxElements(10))
	xml := rootStart + ">" + strings.Repeat("<x/>", 20) + "</Invoice>"
	_, err := reader.Parse([]byte(xml))
	if !errors.Is(err, ublinvoice.ErrElementLimitExceeded) {
		t.Fatalf("got %v", err)
	}
}

func TestEnforcesMaxAttributesPerElementLimit(t *testing.T) {
	reader := ublinvoice.NewReader(ublinvoice.WithMaxAttributes(4))
	_, err := reader.Parse([]byte(rootStart + ` xmlns:cac="u" a="1" b="2" c="3"/>`))
	if !errors.Is(err, ublinvoice.ErrAttributeLimitExceeded) {
		t.Fatalf("got %v", err)
	}
}

func TestEnforcesMaxTokenBytesLimit(t *testing.T) {
	// What the three declarations of the root of `invoiceWith` count as text: the name and the value
	// of each.
	declared := len("xmlns") + len(nsInvoice) + len("xmlns:cbc") + len(nsCBC) + len("xmlns:cac") + len(nsCAC)
	reader := ublinvoice.NewReader(ublinvoice.WithMaxTokenBytes(declared + 32))
	if _, err := reader.Parse([]byte(invoiceWith("<cbc:Note>" + strings.Repeat("A", 30) + "</cbc:Note>"))); err != nil {
		t.Fatalf("the declarations and a short note are within the limit: %v", err)
	}
	xml := invoiceWith("<cbc:Note>" + strings.Repeat("A", 100) + "</cbc:Note>")
	_, err := reader.Parse([]byte(xml))
	if !errors.Is(err, ublinvoice.ErrTokenTooLarge) {
		t.Fatalf("got %v", err)
	}
	// The attributes of one element count too, and a comment is no text.
	reader = ublinvoice.NewReader(ublinvoice.WithMaxTokenBytes(declared + 40))
	if _, err := reader.Parse([]byte(invoiceWith("<!-- " + strings.Repeat("A", 100) + " --><cbc:Note/>"))); err != nil {
		t.Fatalf("a comment is no text: %v", err)
	}
	if _, err := reader.Parse([]byte(invoiceWith(`<cbc:Note a="` + strings.Repeat("A", 50) + `"/>`))); !errors.Is(err, ublinvoice.ErrTokenTooLarge) {
		t.Fatalf("attribute: got %v", err)
	}
}

func TestRejectsInvalidUTF8AndUnsupportedRoot(t *testing.T) {
	_, err := ublinvoice.NewReader().Parse([]byte{0xFF, 0xFE, 0x00})
	if !errors.Is(err, ublinvoice.ErrMalformedXML) || !strings.Contains(err.Error(), "not UTF-8") {
		t.Fatalf("got %v", err)
	}
	_, err = parse("<UnknownRoot/>")
	if !errors.Is(err, ublinvoice.ErrUnsupportedDocument) {
		t.Fatalf("got %v", err)
	}
}

func TestRefusesNonFiniteFloatsAndTextThatIsNotADecimal(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := ublinvoice.DecimalFromFloat(value); !errors.Is(err, ublinvoice.ErrInvalidNumber) {
			t.Fatalf("%v: got %v", value, err)
		}
	}
	for _, text := range []string{"INF", "1e5", "12.50secret", ""} {
		_, err := ublinvoice.ParseDecimal(text)
		if !errors.Is(err, ublinvoice.ErrInvalidDecimal) {
			t.Fatalf("%q: got %v", text, err)
		}
		if strings.Contains(err.Error(), "secret") {
			t.Fatalf("the error repeats the text: %v", err)
		}
	}
	// An amount in a document that is not a decimal is refused, and the error names the element only.
	err := mustError(t, invoiceWith(`<cac:LegalMonetaryTotal><cbc:PayableAmount>12.50secret</cbc:PayableAmount></cac:LegalMonetaryTotal>`))
	if !errors.Is(err, ublinvoice.ErrInvalidNumber) || err.Error() != "ublinvoice: invalid numeric value: cbc:PayableAmount is not a decimal number" {
		t.Fatalf("got %v", err)
	}
}

// securityInvoice gives a complete invoice: an ID, an issue date, two parties, a monetary total, one
// line with an item and a price, and `references` as its document references.
func securityInvoice(references ...*ublinvoice.AdditionalDocumentReference) *ublinvoice.Invoice {
	issueDate := time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)
	return &ublinvoice.Invoice{
		ID:                      ublinvoice.Ptr("INV-SEC-1"),
		IssueDate:               &issueDate,
		InvoiceTypeCode:         ublinvoice.Ptr(ublinvoice.InvoiceTypeInvoice),
		AccountingSupplierParty: &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Acme Example BV")}},
		AccountingCustomerParty: &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Beta Example NV")}},
		LegalMonetaryTotal:      &ublinvoice.LegalMonetaryTotal{PayableAmount: dec("100")},
		InvoiceLines: []*ublinvoice.InvoiceLine{{
			ID: ublinvoice.Ptr("1"), InvoicedQuantity: dec("1"), LineExtensionAmount: dec("100"),
			Item:  &ublinvoice.Item{Name: ublinvoice.Ptr("Service")},
			Price: &ublinvoice.Price{PriceAmount: dec("100")},
		}},
		AdditionalDocumentReferences: references,
	}
}

func TestGeneratorCanDisableAndBoundFileAttachments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synthetic.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.4\n12345678901234567890\n%%EOF\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inv := securityInvoice(&ublinvoice.AdditionalDocumentReference{
		ID:         ublinvoice.Ptr("DOC-1"),
		Attachment: &ublinvoice.Attachment{FilePath: ublinvoice.Ptr(path)},
	})
	_, err := ublinvoice.NewGenerator(ublinvoice.WithAllowFileAttachments(false)).Invoice(inv)
	if !errors.Is(err, ublinvoice.ErrFileAttachmentsDisabled) {
		t.Fatalf("got %v", err)
	}
	_, err = ublinvoice.NewGenerator(ublinvoice.WithMaxAttachmentBytes(8)).Invoice(inv)
	if !errors.Is(err, ublinvoice.ErrAttachmentTooLarge) {
		t.Fatalf("got %v", err)
	}
}

func TestAttachmentFromBytesAndBase64Roundtrip(t *testing.T) {
	attachment := &ublinvoice.Attachment{
		Base64Content: ublinvoice.Ptr("JVBERi0xLjQKJSVFT0YK"), FileName: ublinvoice.Ptr("synthetic.pdf"), MimeType: ublinvoice.Ptr("application/pdf"),
	}
	decoded, err := attachment.DecodedBytes()
	if err != nil || string(decoded) != "%PDF-1.4\n%%EOF\n" {
		t.Fatalf("got %q, %v", decoded, err)
	}
	// RFC 4648 with padding: a length that is not a multiple of four, padding in the wrong place,
	// or a character that is not base64.
	for _, text := range []string{"!!!", "abc", "====", "A===", "YQ", "AA=A", "YWJj=", "YWJj=A", "_w==", "é=="} {
		if _, err := (&ublinvoice.Attachment{Base64Content: ublinvoice.Ptr(text)}).DecodedBytes(); !errors.Is(err, ublinvoice.ErrInvalidBase64) {
			t.Fatalf("%q: got %v", text, err)
		}
	}
	// Spaces, tabs, line feeds and carriage returns are skipped, as in a document that wraps lines.
	for _, text := range []string{"YWJj ", "YW Jj", "YWJj\t\n", " YWJj "} {
		if decoded, err := (&ublinvoice.Attachment{Base64Content: ublinvoice.Ptr(text)}).DecodedBytes(); err != nil || string(decoded) != "abc" {
			t.Fatalf("%q: got %q, %v", text, decoded, err)
		}
	}
	// Text that is not base64 is refused where PHP writes it as it is.
	inv := securityInvoice(&ublinvoice.AdditionalDocumentReference{
		ID: ublinvoice.Ptr("DOC-1"),
		Attachment: &ublinvoice.Attachment{
			Base64Content: ublinvoice.Ptr("not base64!"), FileName: ublinvoice.Ptr("a.txt"), MimeType: ublinvoice.Ptr("text/plain"),
		},
	})
	if _, err := ublinvoice.GenerateInvoice(inv); !errors.Is(err, ublinvoice.ErrInvalidBase64) {
		t.Fatalf("got %v", err)
	}
}

// The time to read a document grows with its size: the same invoice with ten times the lines takes
// less than forty times as long. A reader that looked at every line again for each line would take a
// hundred.
func TestReadingTimeGrowsWithTheDocument(t *testing.T) {
	const head = `<?xml version="1.0"?><Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="` + nsCBC + `" xmlns:cac="` + nsCAC + `">`
	const line = `<cac:InvoiceLine><cbc:ID>1</cbc:ID><cbc:InvoicedQuantity unitCode="H87">2</cbc:InvoicedQuantity><cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount><cac:Item><cbc:Name>Advisory hours</cbc:Name></cac:Item><cac:Price><cbc:PriceAmount currencyID="EUR">50.00</cbc:PriceAmount></cac:Price></cac:InvoiceLine>`
	reader := ublinvoice.NewReader(ublinvoice.WithLimits(ublinvoice.Limits{MaxElements: 1_000_000, MaxBytes: 64 << 20, MaxTokenBytes: 64 << 20}))
	read := func(lines int) time.Duration {
		data := []byte(head + strings.Repeat(line, lines) + "</Invoice>")
		return bestRead(func() time.Duration {
			start := time.Now()
			document, err := reader.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			parsed = document
			return time.Since(start)
		})
	}
	read(500)
	small, large := read(2_000), read(20_000)
	t.Logf("2,000 lines in %v; 20,000 in %v (%.1f times)", small, large, ratio(large, small))
	if large >= 40*small {
		t.Fatalf("ten times the lines took %v against %v", large, small)
	}
}

var parsed *ublinvoice.Document

func ratio(large, small time.Duration) float64 { return float64(large) / float64(small) }

// bestRead gives the shortest of three readings of `read`, with the garbage collected before each. The
// time tests read their documents as bytes made before the reading: a copy of the text inside the
// reading is as long as the reading itself when the reading takes a millisecond.
func bestRead(read func() time.Duration) time.Duration {
	best := time.Hour
	for i := 0; i < 3; i++ {
		runtime.GC()
		if d := read(); d < best {
			best = d
		}
	}
	return best
}

// A text with a comment in it after every character is read in time that grows with its length: the
// text was joined to what came before after every comment.
func TestReadingTimeGrowsWithCommentsInText(t *testing.T) {
	read := func(pieces int) time.Duration {
		data := []byte(invoiceWith("<cbc:Note>" + strings.Repeat("a<!-- c -->", pieces) + "</cbc:Note>"))
		return bestRead(func() time.Duration {
			start := time.Now()
			document, err := ublinvoice.NewReader().Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			parsed = document
			return time.Since(start)
		})
	}
	read(2_000)
	small, large := read(10_000), read(100_000)
	t.Logf("10,000 comments in %v; 100,000 in %v (%.1f times)", small, large, ratio(large, small))
	if large >= 40*small {
		t.Fatalf("ten times the comments took %v against %v", small, large)
	}
}

// What the generator refuses in an attribute list: a name that is no XML name, two with one name,
// one the schema does not declare, and a character XML 1.0 does not allow in the value. Every error
// names the element.
func TestAttributeErrorsNameTheElement(t *testing.T) {
	writeWith := func(attributes ...ublinvoice.XMLAttr) (string, error) {
		inv := securityInvoice()
		category := ublinvoice.NewTaxCategory()
		category.ID, category.Percent = ublinvoice.Ptr("S"), dec("21")
		category.IDAttributes = attributes
		category.TaxScheme = &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
		inv.TaxTotal = &ublinvoice.TaxTotal{
			TaxAmount: dec("21"),
			TaxSubTotals: []*ublinvoice.TaxSubTotal{{
				TaxableAmount: dec("100"), TaxAmount: dec("21"), TaxCategory: category,
			}},
		}
		return ublinvoice.GenerateInvoice(inv)
	}
	xml, err := writeWith(ublinvoice.XMLAttr{Name: "schemeID", Value: "UNCL5305"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(xml, `<cbc:ID schemeID="UNCL5305">S</cbc:ID>`) {
		t.Fatalf("a declared attribute is written: %s", xml)
	}
	for _, c := range []struct {
		attributes []ublinvoice.XMLAttr
		message    string
	}{
		{[]ublinvoice.XMLAttr{{Name: "a b", Value: "x"}}, "cbc:ID has an attribute name that is not an XML name without a prefix"},
		{[]ublinvoice.XMLAttr{{Name: "x:schemeID", Value: "x"}}, "cbc:ID has an attribute name that is not an XML name without a prefix"},
		{[]ublinvoice.XMLAttr{{Name: "xmlns", Value: "x"}}, "cbc:ID has an attribute name that is not an XML name without a prefix"},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a"}, {Name: "schemeName", Value: "b"}, {Name: "schemeID", Value: "c"}},
			"cbc:ID has two attributes with the same name"},
		{[]ublinvoice.XMLAttr{{Name: "lang", Value: "en"}}, "cbc:ID has no attribute lang in UBL 2.1"},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a\x0bb"}}, "cbc:ID contains a character XML 1.0 does not allow (U+000B)"},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a\x01b"}}, "cbc:ID contains a character XML 1.0 does not allow (U+0001)"},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a\ufffeb"}}, "cbc:ID contains a character XML 1.0 does not allow (U+FFFE)"},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a\ufffdb"}}, ""},
		{[]ublinvoice.XMLAttr{{Name: "schemeID", Value: "a\x7fb"}}, ""},
	} {
		_, err := writeWith(c.attributes...)
		if c.message == "" {
			// A character XML 1.0 allows is written, also when it is one the standard discourages.
			if err != nil {
				t.Fatalf("got %v", err)
			}
			continue
		}
		if err == nil || !strings.HasSuffix(err.Error(), c.message) {
			t.Fatalf("got %v, want an error ending with %q", err, c.message)
		}
	}
}

// declarations gives `count` namespace declarations, ` xmlns:p1="urn:p1"` and so on.
func declarations(count int) string {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		out.WriteString(" xmlns:p" + itoa(i) + `="urn:p` + itoa(i) + `"`)
	}
	return out.String()
}

func itoa(n int) string { return strconv.Itoa(n) }

// wrapperOpen gives an element that stays open, with the default namespace and 63 more declarations:
// 64 attributes, the most one element may have.
func wrapperOpen() string {
	return `<cac:InvoicePeriod xmlns="urn:x"` + declarations(63) + `>`
}

// declaredInScope gives a document with `wrappers` such elements open inside each other and `inner`
// in the innermost. Three give the most declarations in scope: the root's 64 and three times 64.
func declaredInScope(wrappers int, inner string) string {
	xml := rootStart + ` xmlns:cbc="urn:cbc" xmlns:cac="urn:cac"` + declarations(61) + ">"
	xml += strings.Repeat(wrapperOpen(), wrappers)
	xml += inner
	xml += strings.Repeat("</cac:InvoicePeriod>", wrappers)
	return xml + "</Invoice>"
}

// Namespace declarations are attributes of their element, and the declarations in scope at one time
// are capped, so that a lookup of a namespace walks at most that many bindings. Their number in the
// document is not capped: a library may declare a namespace again on every element.
func TestNamespaceDeclarationsAreAttributesAndAreCapped(t *testing.T) {
	// 64 attributes, the default namespace among them: the most one element may have.
	if _, err := parse(rootStart + declarations(63) + "/>"); err != nil {
		t.Fatalf("64 attributes on one element: %v", err)
	}
	// One declaration more is one attribute more.
	_, err := parse(rootStart + declarations(64) + "/>")
	if !errors.Is(err, ublinvoice.ErrAttributeLimitExceeded) || !strings.Contains(err.Error(), "more than 64 attributes") {
		t.Fatalf("65 attributes on one element: got %v", err)
	}
	// More than the cap on one element is that cap, not an unknown prefix.
	_, err = parse(rootStart + declarations(300) + "/>")
	if !errors.Is(err, ublinvoice.ErrNamespaceLimitExceeded) || !strings.Contains(err.Error(), "more than 256 namespace declarations in scope") {
		t.Fatalf("300 declarations on one element: got %v", err)
	}

	// 256 in scope: the root's 64 and three wrappers with 64 each.
	if _, err := parse(declaredInScope(3, "<cbc:Note/>")); err != nil {
		t.Fatalf("256 declarations in scope: %v", err)
	}
	// One declaration more, on a note inside them: 257.
	_, err = parse(declaredInScope(3, `<cbc:Note xmlns:n="urn:n"/>`))
	if !errors.Is(err, ublinvoice.ErrNamespaceLimitExceeded) {
		t.Fatalf("257 declarations in scope: got %v", err)
	}
	// The declarations of an element leave the scope when it closes: after the three wrappers a
	// note may declare 64 again.
	after := strings.Replace(declaredInScope(3, ""), "</Invoice>", "<cbc:Note"+declarations(63)+"/></Invoice>", 1)
	if _, err := parse(after); err != nil {
		t.Fatalf("64 declarations after the wrappers closed: %v", err)
	}

	// The document may declare more than the cap in all: 1,000 lines with a declaration on every
	// element, never more than three in scope.
	line := `<cac:InvoiceLine xmlns:cac="` + nsCAC + `"><cbc:ID xmlns:cbc="` + nsCBC + `">1</cbc:ID>` +
		`<cbc:LineExtensionAmount xmlns:cbc="` + nsCBC + `" currencyID="EUR">1.00</cbc:LineExtensionAmount>` +
		`<cac:Item xmlns:cac="` + nsCAC + `"><cbc:Name xmlns:cbc="` + nsCBC + `">Advisory hours</cbc:Name></cac:Item></cac:InvoiceLine>`
	document, err := parse(invoiceWith(strings.Repeat(line, 1_000)))
	if err != nil {
		t.Fatalf("1,000 lines with a declaration on every element: %v", err)
	}
	lines := document.Invoice.InvoiceLines
	if len(lines) != 1_000 || lines[999].ID == nil || *lines[999].ID != "1" ||
		lines[999].Item == nil || lines[999].Item.Name == nil || *lines[999].Item.Name != "Advisory hours" {
		t.Fatalf("%d lines; the last is not read", len(lines))
	}
}

// The time to read grows with the size of the document when its names are looked up through the
// most declarations the limits allow in scope: ten times the elements take less than forty times as
// long.
func TestReadingTimeGrowsWithDeclarations(t *testing.T) {
	attributes := ""
	for i := 1; i <= 61; i++ {
		attributes += ` p` + itoa(i) + `="x"`
	}
	read := func(notes int) time.Duration {
		data := []byte(declaredInScope(3, strings.Repeat("<cbc:Note"+attributes+"/>", notes)))
		return bestRead(func() time.Duration {
			start := time.Now()
			document, err := ublinvoice.NewReader().Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			parsed = document
			return time.Since(start)
		})
	}
	read(500)
	small, large := read(1_000), read(10_000)
	t.Logf("1,000 elements in %v; 10,000 in %v (%.1f times)", small, large, ratio(large, small))
	if large >= 40*small {
		t.Fatalf("ten times the elements took %v against %v", small, large)
	}
}

// A document whose namespace names are long: two declarations of 4 MB, the same name or two that
// differ in their last byte, and elements with 32 attributes in each of the two namespaces. Two
// namespaces are compared by what they are and never by the bytes of their names: 200 of these
// elements cost under a second over the declarations alone, where hashing the bytes of the name for
// every attribute cost 3.4 seconds, and ten times the elements take less than forty times as long.
func TestReadingTimeDoesNotDependOnTheLengthOfANamespaceName(t *testing.T) {
	name := strings.Repeat("a", 4*1024*1024)
	attributes := ""
	for i := 1; i <= 32; i++ {
		attributes += ` p:a` + itoa(i) + `="x" q:b` + itoa(i) + `="x"`
	}
	element := "<cbc:Note" + attributes + "/>"
	for _, c := range []struct{ p, q string }{{"a", "a"}, {"a", "b"}} {
		document := func(elements int) string {
			return rootStart + ` xmlns:cbc="` + nsCBC + `" xmlns:p="urn:x:` + name + c.p + `" xmlns:q="urn:x:` + name + c.q +
				`">` + element + strings.Repeat(element, elements) + "</Invoice>"
		}
		read := func(elements int) time.Duration {
			xml := document(elements)
			if len(xml) >= 10*1024*1024 {
				t.Fatalf("%d bytes: over the limit of the input", len(xml))
			}
			start := time.Now()
			parsedDocument, err := parse(xml)
			if err != nil {
				t.Fatal(err)
			}
			parsed = parsedDocument
			return time.Since(start)
		}
		// The declarations alone, and 200 elements more.
		alone, heavy := read(0), read(200)
		if heavy-alone >= time.Second {
			t.Fatalf("200 elements with 64 attributes in namespaces of 4 MB took %v against %v for the declarations alone", heavy, alone)
		}
		small, large := read(100), read(1_000)
		if large >= 40*small {
			t.Fatalf("ten times the elements took %v against %v", small, large)
		}
	}
}

// A character reference and a CDATA section outside the root element are markup, which is allowed
// only inside it. A comment, a processing instruction and plain whitespace are allowed there.
func TestReferenceAndCDataOutsideTheRootAreRefused(t *testing.T) {
	document, err := ublinvoice.GenerateInvoice(securityInvoice())
	if err != nil {
		t.Fatal(err)
	}
	end := strings.TrimRight(document, " \t\r\n")
	for _, trailing := range []string{"&#32;", "&#65;", "<![CDATA[ ]]>", "&amp;", "<!--", "<?pi"} {
		err := mustError(t, end+trailing)
		if !strings.HasPrefix(err.Error(), "ublinvoice: malformed XML: ") {
			t.Fatalf("%q after the root: got %v", trailing, err)
		}
	}
	for _, allowed := range []string{" ", "\n", "<!-- a comment -->", "<?pi data?>"} {
		if _, err := parse(end + allowed); err != nil {
			t.Fatalf("%q after the root: %v", allowed, err)
		}
	}
}

// A character reference holds digits only. `&#+65;` and `&#x+41;` are refused in text as in an
// attribute value.
func TestCharacterReferencesHoldDigitsOnly(t *testing.T) {
	for _, c := range []struct{ reference, text string }{
		{"&#65;", "A"}, {"&#x41;", "A"}, {"&#x2b;", "+"}, {"&#43;", "+"}, {"&#0041;", ")"}, {"&#x0041;", "A"},
	} {
		document, err := parse(invoiceWith(`<cbc:ID a="x">` + c.reference + `</cbc:ID>`))
		if err != nil || document.Invoice.ID == nil || *document.Invoice.ID != c.text {
			t.Fatalf("%s: got %v, %v", c.reference, document.Invoice.ID, err)
		}
	}
	// Only a lowercase x marks a hexadecimal reference: with an upper-case one the reference is to an
	// entity of that name, and no entity is defined.
	if err := mustError(t, invoiceWith("<cbc:ID>&#X41;</cbc:ID>")); !strings.Contains(err.Error(), "a character reference that is not valid") {
		t.Fatalf("&#X41;: got %v", err)
	}
	for _, reference := range []string{"&#+65;", "&#x+41;", "&#;", "&#x;", "&#xG;", "&#xZ;", "&#999999999;", "&#xD800;", "&#x110000;"} {
		err := mustError(t, invoiceWith("<cbc:ID>"+reference+"</cbc:ID>"))
		if !strings.HasPrefix(err.Error(), "ublinvoice: malformed XML: the document holds a character reference that is not valid (byte ") {
			t.Fatalf("%s: got %v", reference, err)
		}
		mustError(t, rootStart+` a="`+reference+`"/>`)
	}
	// Without the semicolon it is not a reference at all: the parser refuses the document.
	mustError(t, invoiceWith("<cbc:ID>&#65</cbc:ID>"))
	// The five entities of XML are known, in text as in an attribute value; any other name is not.
	for _, c := range []struct{ reference, text string }{{"&amp;", "&"}, {"&lt;", "<"}, {"&gt;", ">"}, {"&quot;", `"`}, {"&apos;", "'"}} {
		document, err := parse(invoiceWith(`<cbc:ID a="` + c.reference + `">` + c.reference + `</cbc:ID>`))
		if err != nil || *document.Invoice.ID != c.text {
			t.Fatalf("%s: got %v, %v", c.reference, document.Invoice.ID, err)
		}
	}
	// A reference that is not decoded stands as text in a CDATA section, a comment or an instruction.
	for _, inner := range []string{
		"<cbc:Note><![CDATA[&#xD800; &amp; &#0;]]></cbc:Note>", "<!-- &#xD800; -->", "<?pi &#xD800; ?>", "<!-- &#+65; -->",
	} {
		if _, err := parse(invoiceWith(inner)); err != nil {
			t.Fatalf("%s: %v", inner, err)
		}
	}
}

// A parse error names the byte offset, also for one found in an attribute or a namespace, and says
// what went wrong without repeating the document.
func TestParseErrorsNameAByteOffset(t *testing.T) {
	malformed := "ublinvoice: malformed XML: "
	for _, c := range []struct{ xml, reason string }{
		{rootStart + ` a=="1"/>`, "malformed attribute"},
		{rootStart + ` a="1" b=>`, "malformed attribute"},
		{rootStart + ` a="&#+65;"/>`, "the document holds a character reference that is not valid"},
		{rootStart + ` a="&foo;"/>`, "the document holds a reference to an entity that is not defined"},
		{rootStart + ` a="&#0;"/>`, "the document holds a character that XML 1.0 does not allow"},
		{rootStart + ` a="&#xD800;"/>`, "the document holds a character reference that is not valid"},
		{rootStart + " a=\"\x01\"/>", "the document holds a character that XML 1.0 does not allow"},
		{rootStart + ` a="<"/>`, "an attribute value with a < in it"},
		{rootStart + ` a="x<y"/>`, "an attribute value with a < in it"},
		{rootStart + ` a="1"b="2"/>`, "malformed attribute: no whitespace before an attribute"},
		{invoiceWith(`<cbc:ID x:y="1">INV-1</cbc:ID>`), "the document uses a namespace prefix that is not declared"},
		{rootStart + `><x:cbc/>`, "the document uses a namespace prefix that is not declared"},
		{rootStart + `><cbc:ID a:b="1"/></Invoice>`, "the document uses a namespace prefix that is not declared"},
		{strings.TrimSuffix(invoiceWith("<cbc:ID>text</cbc:ID>"), "</Invoice>"), "the document ends inside an element"},
		{invoiceWith("<cbc:ID>&secret;</cbc:ID>"), "the document holds a reference to an entity that is not defined"},
		{invoiceWith("<cbc:ID>&#xZ;</cbc:ID>"), "the document holds a character reference that is not valid"},
		{invoiceWith(`<cbc:ID a="&#xB;">INV-1</cbc:ID>`), "the document holds a character that XML 1.0 does not allow"},
		{invoiceWith("<!-- a -- b -->"), "a comment with a -- in it, or a <!- that opens none"},
		{rootStart + "><1a/></Invoice>", "the document has a name that is not an XML name"},
		{rootStart + "><a:/></Invoice>", "the document has a name that is not an XML name"},
		{rootStart + ` xmlns:a:q="u"/>`, "the document has a name that is not an XML name"},
		{rootStart + "><a b/></Invoice>", "malformed attribute"},
		{rootStart + "><a b=c/></Invoice>", "malformed attribute"},
		{rootStart + "><a></b></Invoice>", "the document has a closing tag that does not match its opening tag"},
		{rootStart + "></a></Invoice>", "the document has a closing tag that does not match its opening tag"},
		{"</Invoice>", "the document has a closing tag without an opening tag"},
		{rootStart + "/><a/>", "the document has more than one root element"},
		// `<!-->` opens a comment that nothing closes.
		{invoiceWith("<!-->"), "the document ends inside an element"},
		{invoiceWith("<!x>"), ""},
	} {
		if c.reason == "" {
			// A directive is refused as unsafe, with the offset.
			err := mustError(t, c.xml)
			if !errors.Is(err, ublinvoice.ErrUnsafeXML) || !strings.Contains(err.Error(), " (byte ") {
				t.Fatalf("got %v", err)
			}
			continue
		}
		err := mustError(t, c.xml)
		message := err.Error()
		if !errors.Is(err, ublinvoice.ErrMalformedXML) {
			t.Fatalf("%q: got %v", c.reason, err)
		}
		if !strings.HasPrefix(message, malformed+c.reason) {
			t.Fatalf("%q: got %v", c.reason, err)
		}
		at := strings.LastIndex(message, " (byte ")
		if at < 0 || !strings.HasSuffix(message, ")") {
			t.Fatalf("%q: no offset in %v", c.reason, err)
		}
		offset, err := strconv.Atoi(message[at+len(" (byte ") : len(message)-1])
		if err != nil || offset <= 0 || offset > len(c.xml) {
			t.Fatalf("%q: offset in %v", c.reason, err)
		}
	}
}

// The byte order mark may come before the declaration, and nowhere else is it content.
func TestByteOrderMarkBeforeTheDeclarationIsRead(t *testing.T) {
	const bom = "\ufeff"
	for _, head := range []string{bom, bom + "<?xml version=\"1.0\"?>", bom + "<?xml version=\"1.0\" encoding=\"utf-8\"?>", bom + "\n", bom + "\r\n"} {
		if _, err := parse(head + invoiceWith("")); err != nil {
			t.Fatalf("%q: %v", head, err)
		}
	}
	for _, xml := range []string{"\n" + bom + invoiceWith(""), " " + bom + invoiceWith(""), "<?xml version=\"1.0\"?>" + bom + invoiceWith(""), bom + bom + invoiceWith("")} {
		mustError(t, xml)
	}
	// A document with a mark is written back without it.
	document, err := parse(bom + invoiceWith("<cbc:ID>INV-1</cbc:ID>"))
	if err != nil {
		t.Fatal(err)
	}
	if document.Invoice.ID == nil || *document.Invoice.ID != "INV-1" {
		t.Fatalf("the ID is not read")
	}
}

// Names: a prefix and a local part that are both names, with no colon in either. The prefix xmlns
// is reserved, and a declaration `xmlns:p=""` is refused, as PHP's parser refuses it.
func TestNamesAndNamespacePrefixes(t *testing.T) {
	for _, xml := range []string{
		rootStart + "/>",
		invoiceWith("<cbc:ID>INV-1</cbc:ID>"),
		rootStart + ` xmlns:XML="urn:x"><XML:Note/></Invoice>`,
		rootStart + ` xmlns:xmlfoo="urn:x"><xmlfoo:Note xml:lang="nl"/></Invoice>`,
		rootStart + ` xmlns:xml="http://www.w3.org/XML/1998/namespace"/>`,
		// The prefix xml bound to its own namespace with the slash written as a reference.
		rootStart + ` xmlns:xml="http://www.w3.org/XML/1998&#47;namespace" xml:lang="nl"/>`,
		rootStart + ` xmlns:xml="http&#58;//www.w3.org/XML/1998/namespace"/>`,
		rootStart + ` xmlns:ä="urn:x"><ä:b/></Invoice>`,
		rootStart + ` xmlns:a.b="urn:x"><a.b:c/></Invoice>`,
		rootStart + ` xmlns:a3="urn:x"><a3:c/></Invoice>`,
		rootStart + ` a="1" A="2"/>`,
		rootStart + ` xmlns:a="u" a="1" a:b="2"/>`,
		rootStart + ` xmlns:p="u" xmlns:q="u" p:x="1"/>`,
		invoiceWith(`<p:ID xmlns:p="` + nsCBC + `">INV-1</p:ID>`),
		invoiceWith(`<p:ID xmlns:p="` + nsCBC + `" xmlns:q="` + nsCBC + `" q:x="1"/>`),
		// The prefix is declared again on an inner element, and leaves that scope with it.
		invoiceWith(`<p:ID xmlns:p="` + nsCBC + `"><p:Name xmlns:p="urn:x"/></p:ID><p:Other xmlns:p="urn:y"/>`),
		// The default namespace taken away where nothing is in it, declared again inside.
		invoiceWith(`<a xmlns:p="urn:p" xmlns=""><b xmlns=""/><c xmlns:p="urn:p"><p:x/></c></a>`),
		// The declarations of an element are in scope over its whole start tag: an attribute may come
		// before the declaration of its prefix, as libxml and expat read it.
		rootStart + ` a:b="1" a:c="2" xmlns:a="u"/>`,
		rootStart + ` a="1" a:b="2" xmlns:a="u"/>`,
		invoiceWith(`<a p:x="1" xmlns:p="urn:p"/>`),
		invoiceWith(`<a p:x="1" q:y="2" xmlns:q="urn:q" xmlns:p="urn:p"/>`),
	} {
		if _, err := parse(xml); err != nil {
			t.Fatalf("%.120s: %v", xml, err)
		}
	}
	for _, c := range []struct{ xml, reason string }{
		{rootStart + "><a:><a:/></Invoice>", "a name that is not an XML name"},
		{rootStart + "><:a/></Invoice>", "a name that is not an XML name"},
		{rootStart + "><1a/></Invoice>", "a name that is not an XML name"},
		{rootStart + "><a::b/></Invoice>", "a name that is not an XML name"},
		{rootStart + ` xmlns:="u"/>`, "a name that is not an XML name"},
		{rootStart + ` a:="1"/>`, "a name that is not an XML name"},
		{rootStart + ` :a="1"/>`, "a name that is not an XML name"},
		{rootStart + ` xmlns:xmlns="u"/>`, "the document declares a namespace prefix or name that is reserved"},
		{rootStart + ` xmlns:xml="urn:x"/>`, "the document declares a namespace prefix or name that is reserved"},
		{rootStart + ` xmlns:foo="http://www.w3.org/XML/1998/namespace"/>`, "the document declares a namespace prefix or name that is reserved"},
		{rootStart + ` xmlns:foo="http://www.w3.org/2000/xmlns/"/>`, "the document declares a namespace prefix or name that is reserved"},
		{`<Invoice xmlns="http://www.w3.org/2000/xmlns/"/>`, "the document declares a namespace prefix or name that is reserved"},
		{rootStart + "><xmlns:a/></Invoice>", "the namespace prefix xmlns, which is reserved"},
		{rootStart + ` xmlns:a="u"><a:b xmlns="http://www.w3.org/2000/xmlns/"/></Invoice>`, "the document declares a namespace prefix or name that is reserved"},
		// A prefix declared to no namespace, used or not.
		{rootStart + ` xmlns:p=""/>`, "an empty namespace name"},
		{rootStart + ` xmlns:p="" xmlns:q="urn:q"/>`, "an empty namespace name"},
		{invoiceWith(`<a xmlns:p=""/>`), "an empty namespace name"},
		{rootStart + ` xmlns:p=""><p:b/></Invoice>`, "an empty namespace name"},
		{rootStart + ` xmlns:p="urn:p"><a xmlns:p=""/></Invoice>`, "an empty namespace name"},
		{rootStart + ` xmlns:p="u"><p:b><p:c xmlns:p=""/></p:b></Invoice>`, "an empty namespace name"},
		{rootStart + ` xmlns:p="u"><a xmlns:p="" p:x="1"/></Invoice>`, "an empty namespace name"},
		{rootStart + ` xmlns:p="u" p:x="1" xmlns:p=""/>`, "malformed attribute: two attributes with one name"},
		// Only the declarations of the element itself count for its attributes.
		{rootStart + `><a xmlns:p="urn:p"/><a p:x="1"/></Invoice>`, "a namespace prefix that is not declared"},
		{invoiceWith(`<a p:x="1"><b xmlns:p="urn:p"/></a>`), "a namespace prefix that is not declared"},
		{invoiceWith(`<a p:x="1" q:y="2" xmlns:p="urn:p"/>`), "a namespace prefix that is not declared"},
		{rootStart + ` a:b="1" xmlns:c="urn:x"/>`, "a namespace prefix that is not declared"},
		{rootStart + ` p:x="1"/>`, "a namespace prefix that is not declared"},
		{rootStart + `><a:b/></Invoice>`, "a namespace prefix that is not declared"},
		{rootStart + ` xmlns:p="u" xmlns:p="v"/>`, "malformed attribute: two attributes with one name"},
	} {
		if c.reason == "" {
			if _, err := parse(c.xml); err != nil {
				t.Fatalf("%.120s: %v", c.xml, err)
			}
			continue
		}
		err := mustError(t, c.xml)
		if !strings.Contains(err.Error(), c.reason) {
			t.Fatalf("%.120s: got %v, want %q", c.xml, err, c.reason)
		}
	}
}

// The name and the value of a namespace declaration are text of the document: they count towards
// the limit on text like every attribute. Without that, a long namespace name was read for free.
func TestANamespaceDeclarationCountsTowardsTheTextLimit(t *testing.T) {
	const head = `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="` + nsCBC + `" xmlns:cac="` + nsCAC + `"`
	limit := ublinvoice.Limits{MaxTokenBytes: 1_024}
	short := ublinvoice.Limits{MaxTokenBytes: 2_400}
	declaration := ` xmlns:p="` + strings.Repeat("a", 2_000) + `"`
	if _, err := ublinvoice.NewReader(ublinvoice.WithLimits(short)).Parse([]byte(head + declaration + "/>")); err != nil {
		t.Fatalf("the declaration is less text than the limit allows: %v", err)
	}
	_, err := ublinvoice.NewReader(ublinvoice.WithLimits(limit)).Parse([]byte(head + declaration + "/>"))
	if !errors.Is(err, ublinvoice.ErrTokenTooLarge) || !strings.Contains(err.Error(), "more than 1024 bytes of text") {
		t.Fatalf("the declaration is more text than the limit allows: got %v", err)
	}
	// The same for the default namespace, and for the name of the prefix.
	_, err = ublinvoice.NewReader(ublinvoice.WithLimits(limit)).Parse([]byte(`<Invoice xmlns="` + strings.Repeat("a", 2_000) + `"/>`))
	if !errors.Is(err, ublinvoice.ErrTokenTooLarge) {
		t.Fatalf("the default namespace is more text than the limit allows: got %v", err)
	}
}

// The characters PHP's parser, libxml, takes in a namespace name, each measured: a character outside
// `!` to `~`, and `"` `%` (but an escape of two hexadecimal digits) `<` `>` `^` backtick `{` `|` `}`
// `\` are refused there. Read as it is written, a namespace name with a space in it would put every
// element of that namespace in another one, and the lines were read in none.
func TestANamespaceNameIsAURI(t *testing.T) {
	notAURI := "ublinvoice: malformed XML: the document declares a namespace name that is not a URI (byte "
	forbidden := "ublinvoice: malformed XML: the document holds a character that XML 1.0 does not allow (byte "
	bare := "<Invoice "
	shapes := []func(value string) string{
		func(value string) string { return rootStart + ` xmlns:p="` + value + `"/>` },
		func(value string) string { return rootStart + ` xmlns:p="` + value + `"><p:a/></Invoice>` },
		func(value string) string { return bare + `xmlns="` + value + `"/>` },
		func(value string) string { return invoiceWith(`<a xmlns:p="` + value + `"/>`) },
	}
	for _, c := range []struct{ value, reason string }{
		{" urn:x", notAURI}, {"urn:x ", notAURI}, {"urn:x y", notAURI},
		{"urn:x\ty", notAURI}, {"urn:x\ny", notAURI}, {"urn:x\ry", notAURI},
		{"urn:x&#9;y", notAURI}, {"urn:x&#10;y", notAURI}, {"urn:x&#13;y", notAURI}, {"urn:x&#32;y", notAURI},
		{"urn:x\u007fy", notAURI}, {"urn:x\u00e9y", notAURI}, {"urn:x\u20acy", notAURI}, {"urn:x\U0001F600y", notAURI},
		{"urn:x\u00a0y", notAURI},
		{"urn:x&quot;y", notAURI}, {"urn:x&lt;y", notAURI}, {"urn:x>y", notAURI}, {"urn:x^y", notAURI},
		{"urn:x`y", notAURI}, {"urn:x{y", notAURI}, {"urn:x|y", notAURI}, {"urn:x}y", notAURI}, {"urn:x\\y", notAURI},
		{"urn:x%y", notAURI}, {"urn:x%4y", notAURI}, {"urn:x%4gy", notAURI}, {"urn:x%", notAURI},
		// A character XML 1.0 does not allow is refused before the name is looked at.
		{"urn:x\vy", forbidden},
	} {
		for _, shape := range shapes {
			err := mustError(t, shape(c.value))
			if !strings.HasPrefix(err.Error(), c.reason) {
				t.Fatalf("%q: got %v", c.value, err)
			}
		}
	}
	// Every other character of `!` to `~` is read, an escape too. `[` and `]` are read here where
	// libxml refuses them outside the host of a URL, as in `urn:x[y`: that is the difference left in
	// a namespace name, and libxml reads `http://[::1]/y` too.
	inner := invoiceWith(`<a xmlns="{value}"/>`)
	for _, value := range []string{
		"urn:x", nsCAC, "http://example/x?q=1#f", "/", "urn:x!#$'()*+,-.:;=@_~y", "urn:x%41y", "urn:x%2fy",
		"urn:x[y", "urn:x]y", "http://[::1]/y",
	} {
		for _, xml := range []string{
			rootStart + ` xmlns:p="` + value + `"/>`,
			rootStart + ` xmlns:p="` + value + `"><p:a/></Invoice>`,
			invoiceWith(`<a xmlns:p="` + value + `"/>`),
			strings.ReplaceAll(inner, "{value}", value),
		} {
			if _, err := parse(xml); err != nil {
				t.Fatalf("%q: %.160s: %v", value, xml, err)
			}
		}
	}
	// The cac namespace with a space or a line break at its end, as a broken document has it: PHP
	// refuses the document, and so does the port, where the lines were read in none.
	for _, value := range []string{nsCAC + " ", nsCAC + "&#10;", nsCAC + "&#32;", nsCAC[:len(nsCAC)-2] + "&#45;2 "} {
		err := mustError(t, rootStart+` xmlns:cbc="`+nsCBC+`" xmlns:cac="`+value+`"><cac:InvoiceLine><cbc:ID>1</cbc:ID></cac:InvoiceLine></Invoice>`)
		if !strings.HasPrefix(err.Error(), notAURI) {
			t.Fatalf("%q: got %v", value, err)
		}
	}
}

// Two attributes may not have one name in one namespace, whatever prefixes write them: the namespace
// recommendation forbids it, and PHP's parser refuses the document.
func TestTwoAttributesMayNotHaveOneNameInOneNamespace(t *testing.T) {
	twice := "ublinvoice: malformed XML: the document has two attributes with one name in one namespace, which XML forbids (byte "
	for _, attributes := range []string{
		`xmlns:p="u:x" xmlns:q="u:x" p:a="1" q:a="2"`,
		`xmlns:p="u:x" xmlns:q="u:x" p:a="1" q:a="2" q:b="3"`,
		`p:a="1" q:a="2" xmlns:p="u:x" xmlns:q="u:x"`,
		`p:a="1" q:a="2" r:b="3" s:b="4" xmlns:p="u:x" xmlns:q="u:x" xmlns:r="u:y" xmlns:s="u:y"`,
	} {
		err := mustError(t, rootStart+" "+attributes+"/>")
		if !strings.HasPrefix(err.Error(), twice) {
			t.Fatalf("%s: got %v", attributes, err)
		}
	}
	err := mustError(t, invoiceWith(`<cbc:ID xmlns:p="u:x" xmlns:q="u:x" p:a="1" q:a="2">INV-1</cbc:ID>`))
	if !strings.HasPrefix(err.Error(), twice) {
		t.Fatalf("got %v", err)
	}
	// Two declarations of one long name, and of two that differ in the last byte: the attributes are
	// compared by what the namespaces are, which tells the two apart.
	long := strings.Repeat("a", 100_000)
	err = mustError(t, rootStart+` xmlns:p="urn:x:`+long+`" xmlns:q="urn:x:`+long+`" p:a="1" q:a="2"/>`)
	if !strings.HasPrefix(err.Error(), twice) {
		t.Fatalf("two prefixes bound to one long name: got %v", err)
	}
	if _, err := parse(rootStart + ` xmlns:p="urn:x:` + long + `" xmlns:q="urn:x:` + long + `b" p:a="1" q:a="2"/>`); err != nil {
		t.Fatalf("two long names that differ in one byte are two namespaces: %v", err)
	}
	// Another name in one namespace, one name in two namespaces, and a name without a prefix,
	// which is in no namespace.
	for _, attributes := range []string{
		`xmlns:p="u:x" xmlns:q="u:x" p:a="1" q:b="2"`,
		`xmlns:p="u:x" xmlns:q="u:y" p:a="1" q:a="2"`,
		`xmlns:p="u:x" p:a="1" a="2"`,
		`xmlns:p="u:x" p:a="1" p:b="2"`,
	} {
		if _, err := parse(rootStart + " " + attributes + "/>"); err != nil {
			t.Fatalf("%s: %v", attributes, err)
		}
	}
}

// The declaration has one shape: `version`, then `encoding`, then `standalone`, each with a quoted
// value, and nothing else. Only XML 1.0 in UTF-8 is read.
func TestTheXMLDeclarationHasOneShape(t *testing.T) {
	for _, head := range []string{
		`<?xml version="1.0"?>`, `<?xml version="1.0" ?>`, `<?xml version='1.0'?>`, `<?xml version = "1.0"?>`,
		`<?xml version="1.0" encoding="UTF-8"?>`, `<?xml version="1.0" encoding="utf-8"?>`, `<?xml version="1.0" encoding="Utf-8"?>`,
		`<?xml version="1.0" encoding="utf8"?>`, `<?xml version="1.0" encoding='utf-8'?>`, `<?xml version="1.0"  encoding="utf-8"   ?>`,
		"<?xml\tversion=\"1.0\"\nencoding=\"utf-8\"\r?>", `<?xml version="1.0" standalone="yes"?>`, `<?xml version="1.0" standalone="no"?>`,
		`<?xml version="1.0" encoding="utf-8" standalone="yes"?>`,
	} {
		if _, err := parse(head + invoiceWith("")); err != nil {
			t.Fatalf("%s: %v", head, err)
		}
	}
	malformed, unsupported := ublinvoice.ErrMalformedXML, ublinvoice.ErrUnsupportedXMLDeclaration
	for _, c := range []struct {
		xml    string
		sent   error
		reason string
	}{
		{`<?xml version="1.1"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="1.0.0"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="2.0"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="1.0" encoding="utf-16"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="1.0" encoding="ISO-8859-1"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="1.0" encoding="us-ascii"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml version="1.0" encoding="UTF-16"?>` + invoiceWith(""), unsupported, ""},
		{`<?xml?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0"encoding="utf-8"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		// XML 1.0 requires the whitespace between the parts; libxml reads this one.
		{`<?xml version="1.0" encoding="utf-8"standalone="yes"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" foo="1"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" standalone="yes" encoding="utf-8"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" standalone="maybe"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" standalone?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" encoding?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" encoding=""?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" encoding="utf-8 "?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" encoding="8utf"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0"CDATA encoding="utf-8"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0" encoding="utf-8" x?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version=1.0?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml Version="1.0"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml encoding="utf-8" version="1.0"?>` + invoiceWith(""), malformed, "malformed XML declaration"},
		{`<?xml version="1.0"?><?xml version="1.0"?>` + invoiceWith(""), malformed, "must come first"},
		{invoiceWith("") + `<?xml version="1.0"?>`, malformed, "must come first"},
		{" \ufeff" + invoiceWith(""), malformed, "content outside the root element"},
	} {
		err := mustError(t, c.xml)
		if !errors.Is(err, c.sent) || !strings.Contains(err.Error(), c.reason) {
			t.Fatalf("%.60s: got %v, want %v and %q", c.xml, err, c.sent, c.reason)
		}
	}
	// A processing instruction has a name for a target, with whitespace or nothing after it.
	for _, head := range []string{`<?pi?>`, `<?pi x?>`, `<?pi x="y"?>`, `<?pi <!-- ?>`, `<?pi a?><?pi b?>`, `<?xml-stylesheet href="a"?>`, `<?xmlversion version="1.0"?>`, `<?p-i.x_y?>`} {
		if _, err := parse(head + invoiceWith("")); err != nil {
			t.Fatalf("%s: %v", head, err)
		}
	}
	for _, c := range []struct{ head, reason string }{
		{`<?xmL version="1.0"?>`, "the reserved target xml"}, {`<?XML version="1.0"?>`, "the reserved target xml"},
		{`<?pi&amp; x?>`, "no whitespace after its target"}, {`<?pi= x?>`, "no whitespace after its target"},
		{`<?xml: x?>`, "a name that is not an XML name"}, {`<?1pi x?>`, "a name that is not an XML name"},
		{`<?p:i x?>`, "a name that is not an XML name"},
	} {
		err := mustError(t, c.head+invoiceWith(""))
		if !strings.Contains(err.Error(), c.reason) {
			t.Fatalf("%s: got %v, want %q", c.head, err, c.reason)
		}
	}
	// Forbidden characters are refused in a comment and an instruction as in text. A character XML
	// allows, as U+007F, is read.
	for _, head := range []string{"<?pi \x00?>", "<?pi \x0c?>", "<!-- \x00 -->", "<!-- \x01 -->", "<!-- \x1f -->"} {
		err := mustError(t, head+invoiceWith(""))
		if !strings.Contains(err.Error(), "a character that XML 1.0 does not allow") {
			t.Fatalf("%q: got %v", head, err)
		}
	}
	if _, err := parse("<!-- \x7f -->" + invoiceWith("")); err != nil {
		t.Fatalf("U+007F in a comment: %v", err)
	}
	for _, inner := range []string{"<cbc:Note>\x7f</cbc:Note>", "<cbc:Note>\u0085</cbc:Note>", "<!-- \x7f -->"} {
		if _, err := parse(invoiceWith(inner)); err != nil {
			t.Fatalf("%q: %v", inner, err)
		}
	}
	// Text that is not UTF-8, a surrogate or a code point past U+10FFFF written as UTF-8, is refused.
	for _, inner := range []string{
		"<cbc:Note>\x00</cbc:Note>", "<cbc:Note>\x0c</cbc:Note>", "<cbc:Note>\x1f</cbc:Note>",
		string([]byte("<cbc:Note>\xed\xa0\x80</cbc:Note>")), string([]byte("<cbc:Note>\xf4\x90\x80\x80</cbc:Note>")),
		string([]byte("<cbc:Note>\xc0\x80</cbc:Note>")), string([]byte("<cbc:Note a=\"\xff\">x</cbc:Note>")),
	} {
		err := mustError(t, invoiceWith(inner))
		if !strings.Contains(err.Error(), "a character that XML 1.0 does not allow") && !strings.Contains(err.Error(), "not UTF-8") {
			t.Fatalf("%q: got %v", inner, err)
		}
	}
}

// Text: a line feed, a carriage return and a carriage return with a line feed are one line feed, as in
// a CDATA section; a reference to a carriage return is the character; a comment or an instruction
// splits nothing.
func TestLineEndingsAndAdjacentText(t *testing.T) {
	read := func(inner string) string {
		t.Helper()
		document, err := parse(invoiceWith(inner))
		if err != nil {
			t.Fatal(err)
		}
		if document.Invoice.Note == nil {
			return ""
		}
		return *document.Invoice.Note
	}
	for _, c := range []struct{ inner, text string }{
		{"<cbc:Note>a\rb</cbc:Note>", "a\nb"}, {"<cbc:Note>a\r\nb</cbc:Note>", "a\nb"}, {"<cbc:Note>a\nb</cbc:Note>", "a\nb"},
		{"<cbc:Note><![CDATA[a\r\nb\rc]]></cbc:Note>", "a\nb\nc"},
		{"<cbc:Note>a&#13;b</cbc:Note>", "a\rb"}, {"<cbc:Note>a&#xD;&#xA;b</cbc:Note>", "a\r\nb"}, {"<cbc:Note>a&#10;b</cbc:Note>", "a\nb"},
		{"<cbc:Note>a<!-- c -->b<?pi x?>c</cbc:Note>", "abc"},
		{"<cbc:Note><![CDATA[]]>x<![CDATA[]]></cbc:Note>", "x"},
		{"<cbc:Note>\t \n\n x\ty </cbc:Note>", "\t \n\n x\ty "},
		{"<cbc:Note><![CDATA[]]></cbc:Note>", ""}, {"<cbc:Note>   </cbc:Note>", ""}, {"<cbc:Note/>", ""},
		{"<cbc:Note>a<![CDATA[]]>b</cbc:Note>", "ab"}, {"<cbc:Note><![CDATA[a]]]]><![CDATA[>]]></cbc:Note>", "a]]>"},
		{"<cbc:Note>&#93;&#93;&gt;</cbc:Note>", "]]>"},
		{"<cbc:Note>\U0001F600é\U00010000</cbc:Note>", "\U0001F600é\U00010000"},
	} {
		if got := read(c.inner); got != c.text {
			t.Fatalf("%.60s: got %q, want %q", c.inner, got, c.text)
		}
	}
}

// `cbc:ChargeIndicator` is a boolean of XML Schema, and the schema requires it. PHP reads only the
// text `true` as a charge, so `1` and ` true ` become discounts there, and an absent one too.
func TestChargeIndicatorIsABooleanOfXMLSchema(t *testing.T) {
	charge := func(indicator string) string {
		return invoiceWith(`<cac:AllowanceCharge><cbc:ChargeIndicator>` + indicator +
			`</cbc:ChargeIndicator><cbc:Amount currencyID="EUR">5.00</cbc:Amount></cac:AllowanceCharge>`)
	}
	for _, c := range []struct {
		indicator string
		isCharge  bool
	}{{"true", true}, {"1", true}, {" true ", true}, {"\ntrue\t", true}, {"false", false}, {"0", false}, {" false ", false}} {
		document, err := parse(charge(c.indicator))
		if err != nil {
			t.Fatalf("%q: %v", c.indicator, err)
		}
		charges := document.Invoice.AllowanceCharges
		if len(charges) != 1 || charges[0].ChargeIndicator != c.isCharge {
			t.Fatalf("%q: %d charges, %v", c.indicator, len(charges), charges)
		}
	}
	for _, c := range []struct{ xml, message string }{
		{charge("yes"), "cbc:ChargeIndicator is not true or false"},
		{charge("TRUE"), "cbc:ChargeIndicator is not true or false"},
		// XML whitespace only is trimmed: a no-break space before `true` is other text.
		{charge("\u00a0true"), "cbc:ChargeIndicator is not true or false"},
		{invoiceWith("<cbc:InvoiceTypeCode>\u00a0380</cbc:InvoiceTypeCode>"), "cbc:InvoiceTypeCode is not a whole number"},
		{charge(""), "cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires"},
		{charge(" "), "cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires"},
		{invoiceWith(`<cac:AllowanceCharge><cbc:Amount currencyID="EUR">5.00</cbc:Amount></cac:AllowanceCharge>`), "cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires"},
		{invoiceWith(`<cac:AllowanceCharge><cbc:ChargeIndicator/><cbc:Amount currencyID="EUR">5.00</cbc:Amount></cac:AllowanceCharge>`), "cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires"},
	} {
		err := mustError(t, c.xml)
		if !strings.HasSuffix(err.Error(), c.message) {
			t.Fatalf("got %v, want an error ending with %q", err, c.message)
		}
	}
}

// A document in a tax currency has two `cac:TaxTotal`, and nothing in UBL says which comes first:
// of more than one, the first whose amount is in the document currency is the tax total, and
// otherwise the first. PHP keeps the first, whatever its currency.
func TestTaxTotalIsTheOneInTheDocumentCurrency(t *testing.T) {
	total := func(currency, amount string) string {
		return `<cac:TaxTotal><cbc:TaxAmount currencyID="` + currency + `">` + amount + `</cbc:TaxAmount></cac:TaxTotal>`
	}
	amount := func(xml string) string {
		t.Helper()
		document, err := parse(xml)
		if err != nil {
			t.Fatal(err)
		}
		if document.Invoice.TaxTotal == nil || document.Invoice.TaxTotal.TaxAmount == nil {
			return ""
		}
		return document.Invoice.TaxTotal.TaxAmount.String()
	}
	// A total is given by its amount as the port prints it, without trailing zeros.
	plain := `<cac:TaxTotal><cbc:TaxAmount>5.00</cbc:TaxAmount></cac:TaxTotal>`
	inEUR := func(totals string) string {
		return invoiceWith("<cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>" + totals)
	}
	for _, c := range []struct {
		xml, want string
	}{
		// The document says no currency: a total without one or in another one is the first.
		{invoiceWith(total("SEK", "230.00")), "230"},
		{invoiceWith(total("SEK", "230.00") + total("USD", "23.00")), "230"},
		{invoiceWith(total("EUR", "21.00") + plain), "21"},
		// With the document currency in the document, the total in it is the one, in either order.
		{inEUR(total("SEK", "230.00") + total("EUR", "21.00")), "21"},
		{inEUR(total("EUR", "21.00") + total("SEK", "230.00")), "21"},
		// One total only is the one, whatever its currency.
		{inEUR(total("SEK", "230.00")), "230"},
		// UBL allows two totals in one currency: the first in the document currency is the one.
		{inEUR(total("EUR", "21.00") + total("EUR", "5.00")), "21"},
		// Without a document currency, a total without `currencyID` is no match: the first is the one.
		{invoiceWith(total("EUR", "21.00") + plain), "21"},
		{inEUR(plain), "5"},
	} {
		if got := amount(c.xml); got != c.want {
			t.Fatalf("%.200s: got %q, want %q", c.xml, got, c.want)
		}
	}
}

// A typed value that is not of its type is an error that names the element and never its text.
func TestTypedValuesNameTheElementAndNotTheText(t *testing.T) {
	for _, c := range []struct{ inner, message, secret string }{
		{"<cbc:IssueDate>2026-02-30</cbc:IssueDate>", "cbc:IssueDate is not a date", "2026-02-30"},
		{"<cbc:IssueDate>15/01/2026</cbc:IssueDate>", "cbc:IssueDate is not a date", "15/01/2026"},
		{"<cbc:IssueDate>2026-1-5</cbc:IssueDate>", "cbc:IssueDate is not a date", "2026-1-5"},
		{"<cbc:IssueTime>24:00:00</cbc:IssueTime>", "cbc:IssueTime is not a time", "24:00:00"},
		{"<cbc:IssueTime>7:05:03</cbc:IssueTime>", "cbc:IssueTime is not a time", "7:05:03"},
		{"<cbc:IssueTime>23:59:60</cbc:IssueTime>", "cbc:IssueTime is not a time", "23:59:60"},
		{"<cbc:InvoiceTypeCode>380secret</cbc:InvoiceTypeCode>", "cbc:InvoiceTypeCode is not a whole number", "380secret"},
		{"<cbc:InvoiceTypeCode>1.5</cbc:InvoiceTypeCode>", "cbc:InvoiceTypeCode is not a whole number", "1.5"},
		{"<cbc:InvoiceTypeCode>99999999999</cbc:InvoiceTypeCode>", "cbc:InvoiceTypeCode is not a whole number", "99999999999"},
		{"<cbc:InvoiceTypeCode>-1</cbc:InvoiceTypeCode>", "", "-1"},
		{`<cac:LegalMonetaryTotal><cbc:LineExtensionAmount currencyID="EUR">12,50</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>`, "cbc:LineExtensionAmount is not a decimal number", "12,50"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>1e5</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "1e5"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>1.005secret</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "1.005secret"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>-</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "-"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>.</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "."},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>1,234.00</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "1,234.00"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>NaN</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "NaN"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>INF</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "cbc:LineExtensionAmount is not a decimal number", "INF"},
		{"<cbc:CopyIndicator>yes</cbc:CopyIndicator>", "cbc:CopyIndicator is not true or false", "yes"},
		{"<cbc:CopyIndicator>\u00a0true</cbc:CopyIndicator>", "cbc:CopyIndicator is not true or false", "\u00a0"},
	} {
		if c.message == "" {
			// A negative code is a whole number, which the port reads.
			document, err := parse(invoiceWith(c.inner))
			if err != nil || document.Invoice.InvoiceTypeCode == nil || *document.Invoice.InvoiceTypeCode != -1 {
				t.Fatalf("%s: got %v", c.inner, err)
			}
			continue
		}
		err := mustError(t, invoiceWith(c.inner))
		if !strings.HasSuffix(err.Error(), c.message) {
			t.Fatalf("%s: got %v, want an error ending with %q", c.inner, err, c.message)
		}
		if c.secret != "yes" && strings.Contains(err.Error(), c.secret) {
			t.Fatalf("%s: the error repeats the text: %v", c.inner, err)
		}
	}
	// Whitespace of XML around a value is trimmed.
	for _, c := range []struct{ inner, field, want string }{
		{`<cbc:InvoiceTypeCode> 380 </cbc:InvoiceTypeCode>`, "type", "380"},
		{"<cbc:InvoiceTypeCode>\r\n380\t</cbc:InvoiceTypeCode>", "type", "380"},
		{`<cbc:CopyIndicator> true </cbc:CopyIndicator>`, "copy", "true"},
		{`<cbc:CopyIndicator> 0 </cbc:CopyIndicator>`, "copy", "false"},
		{`<cac:LegalMonetaryTotal><cbc:LineExtensionAmount> 12.50 </cbc:LineExtensionAmount></cac:LegalMonetaryTotal>`, "amount", "12.5"},
		{"<cac:LegalMonetaryTotal><cbc:LineExtensionAmount>\n12.50\t</cbc:LineExtensionAmount></cac:LegalMonetaryTotal>", "amount", "12.5"},
		{"<cbc:IssueDate> 2026-01-15 </cbc:IssueDate>", "date", "2026-01-15"},
	} {
		document, err := parse(invoiceWith(c.inner))
		if err != nil {
			t.Fatalf("%s: %v", c.inner, err)
		}
		inv := document.Invoice
		got := ""
		switch c.field {
		case "type":
			got = itoa(*inv.InvoiceTypeCode)
		case "copy":
			got = "false"
			if inv.CopyIndicator != nil && *inv.CopyIndicator {
				got = "true"
			}
		case "amount":
			got = inv.LegalMonetaryTotal.LineExtensionAmount.String()
		case "date":
			got = inv.IssueDate.Format("2006-01-02")
		}
		if got != c.want {
			t.Fatalf("%s: got %q, want %q", c.inner, got, c.want)
		}
	}
}

// A `Limits` with one field set keeps the other defaults, and so does the option of one field: a field
// that is zero or negative takes the default, filled in once when the reader is made.
func TestLimitsWithOneFieldSetKeepTheOtherDefaults(t *testing.T) {
	defaults := ublinvoice.DefaultLimits()
	fields := []struct {
		name        string
		set         func(l *ublinvoice.Limits, n int)
		get         func(l ublinvoice.Limits) int
		optionValue int
		option      func(n int) ublinvoice.ReaderOption
	}{
		{"MaxBytes", func(l *ublinvoice.Limits, n int) { l.MaxBytes = int64(n) }, func(l ublinvoice.Limits) int { return int(l.MaxBytes) },
			4096, func(n int) ublinvoice.ReaderOption { return ublinvoice.WithMaxBytes(int64(n)) }},
		{"MaxDepth", func(l *ublinvoice.Limits, n int) { l.MaxDepth = n }, func(l ublinvoice.Limits) int { return l.MaxDepth },
			8, ublinvoice.WithMaxDepth},
		{"MaxElements", func(l *ublinvoice.Limits, n int) { l.MaxElements = n }, func(l ublinvoice.Limits) int { return l.MaxElements },
			50, ublinvoice.WithMaxElements},
		{"MaxAttributes", func(l *ublinvoice.Limits, n int) { l.MaxAttributes = n }, func(l ublinvoice.Limits) int { return l.MaxAttributes },
			3, ublinvoice.WithMaxAttributes},
		{"MaxTokenBytes", func(l *ublinvoice.Limits, n int) { l.MaxTokenBytes = n }, func(l ublinvoice.Limits) int { return l.MaxTokenBytes },
			512, ublinvoice.WithMaxTokenBytes},
	}
	for _, f := range fields {
		for _, n := range []int{0, -1} {
			limits := ublinvoice.Limits{}
			f.set(&limits, n)
			if got := ublinvoice.NewReader(ublinvoice.WithLimits(limits)).Limits(); got != defaults {
				t.Errorf("%s = %d: the limits are %+v, want the defaults %+v", f.name, n, got, defaults)
			}
		}
		limits, want := ublinvoice.Limits{}, defaults
		f.set(&limits, 100)
		f.set(&want, 100)
		if got := ublinvoice.NewReader(ublinvoice.WithLimits(limits)).Limits(); got != want {
			t.Errorf("Limits with %s = 100: got %+v, want %+v", f.name, got, want)
		}
		want = defaults
		f.set(&want, f.optionValue)
		if got := ublinvoice.NewReader(f.option(f.optionValue)).Limits(); got != want {
			t.Errorf("the option of %s = %d: got %+v, want %+v", f.name, f.optionValue, got, want)
		}
	}
}
