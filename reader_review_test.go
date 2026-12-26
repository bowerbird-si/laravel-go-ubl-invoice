package ublinvoice_test

// What a review of the reader found before the first release: a scan that read the input once per
// opening of a comment, an instruction or a CDATA section that never ends; a set of the names of the
// attributes made before the limit on them was checked; and a tab, a line feed or a carriage return
// written in an attribute value, which XML makes a space. What it found in the limits and in the
// errors of a source is in `limits_test.go`.

import (
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// A comment, an instruction or a CDATA section that never ends is refused at once: the scan for a
// reference to a surrogate ends at the first of them, and the tokenizer refuses the document as
// unfinished. Before, every opening in the file read the input to its end once more, so that 40,000
// openings took 256 ms, 117 ms and 103 ms for the three. The guard is absolute and wide, for a slow
// runner and for the race detector: at a millisecond, the ratio of ten times the openings moves with
// one collection of the garbage.
func TestReadingTimeWhenAConstructNeverEnds(t *testing.T) {
	const openings = 1_000_000
	const limit = 10 * time.Second
	reader := ublinvoice.NewReader()
	for _, opening := range []string{"<!--", "<?", "<![CDATA["} {
		data := []byte(invoiceWith(strings.Repeat(opening, openings)))
		bestRead(func() time.Duration {
			start := time.Now()
			_, err := reader.Parse(data)
			if err == nil {
				t.Fatalf("%q never ends: the document is read", opening)
			}
			refused := time.Since(start)
			t.Logf("%q: %d openings in %v", opening, openings, refused)
			if refused >= limit {
				t.Fatalf("%q: %d openings took %v, the limit is %v", opening, openings, refused, limit)
			}
			return refused
		})
	}
}

// The construct that never ends ends the scan for what comes after it only: a reference to a surrogate
// before it is still named, and one after it is not, because the document is unfinished.
func TestAReferenceToASurrogateAroundAnUnfinishedConstruct(t *testing.T) {
	const reference = "the document holds a character reference that is not valid"
	for _, opening := range []string{"<!--", "<?", "<![CDATA["} {
		if err := mustError(t, invoiceWith("&#xD800;"+opening)); !strings.Contains(err.Error(), reference) {
			t.Fatalf("before %q: got %v", opening, err)
		}
		if err := mustError(t, invoiceWith(opening+" &#xD800;")); strings.Contains(err.Error(), reference) {
			t.Fatalf("after %q: got %v", opening, err)
		}
	}
}

// A tag with more attributes than one element may have is refused by the limit before the names of
// its attributes are kept. Over the tokenizer, a tag is refused in the order of the Rust port: the
// declarations in scope, the text of the tag, a duplicate name, a name that is not a name, the count,
// and the elements and the depth last. What the tokenizer refuses while it reads the whole tag comes
// first, where the Rust port names the missing whitespace or the count.
func TestATagWithMoreThanOneFaultNamesTheFirstFault(t *testing.T) {
	const attributes = "ublinvoice: XML attribute count exceeds limit: more than 64 attributes on one element"
	const notAName = "the document has a name that is not an XML name"
	const twice = "malformed attribute: two attributes with one name"
	for _, c := range []struct{ tag, want string }{
		// The 65th attribute is the limit, whatever comes after it: the names are not kept past it.
		{rootStart + declarations(64) + ` a="1"/>`, attributes},
		{rootStart + declarations(64) + ` p1="1" b="2"/>`, attributes},
		{rootStart + declarations(64) + ` p:x="1"/>`, attributes},
		// A name that is not a name and a duplicate are named before the count, when they are the
		// 65th attribute themselves.
		{rootStart + declarations(62) + ` a="1" 1a="1" b="2"/>`, notAName},
		{rootStart + declarations(62) + ` a="1" a="2" b="3"/>`, twice},
		{rootStart + declarations(61) + ` a="1" b="2" 1a="1" c="3"/>`, notAName},
		{rootStart + declarations(61) + ` a="1" b="2" b="3" c="4"/>`, twice},
		// More declarations than one element may have attributes is the limit, before the text of the tag.
		{rootStart + declarations(70) + ` a="1"b="2"/>`, attributes},
		// A missing space before an attribute comes before an undeclared prefix.
		{rootStart + ` a="1"b="2" p:x="3"/>`, "malformed attribute: no whitespace before an attribute"},
		{rootStart + `><a b="1"b="2" p:x="3"/></Invoice>`, "malformed attribute: no whitespace before an attribute"},
		// The tokenizer reads the whole tag before the port sees it, and refuses an attribute name
		// that is not an XML name itself: that is named before the missing whitespace (the Rust port
		// names the whitespace) and before the count on the 65th attribute (the Rust port the count).
		{rootStart + ` a="1"1a="2"/>`, notAName},
		{rootStart + declarations(64) + ` 1a="1"/>`, notAName},
		{rootStart + declarations(64) + ` a="1"b="2" 1a="1"/>`, notAName},
		// The limit is named before an undeclared prefix, a reserved prefix and a namespace name that
		// is not a URI on an attribute past it.
		{rootStart + declarations(70) + ` xmlns:z="a b"/>`, attributes},
		// More than 256 declarations in scope comes before all of that.
		{rootStart + declarations(300) + ` a="1"b="2"/>`, "more than 256 namespace declarations in scope"},
	} {
		if err := mustError(t, c.tag); !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%.120s: got %v, want %q", c.tag, err, c.want)
		}
	}
}

// A tab, a line feed or a carriage return written in an attribute value is a space, as XML says and
// as libxml reads it; a reference to one of them is the character. PHP and the Rust port read the same.
func TestWhitespaceWrittenInAnAttributeValueIsASpace(t *testing.T) {
	// The line has a second attribute with references and written whitespace both, so that the two are
	// read one after the other in one tag. Each written whitespace character is one space: TAB and LF
	// give two, where a written CR and LF give one.
	const line = `<cac:InvoiceLine><cbc:ID>1</cbc:ID>` + `%s` +
		`<cbc:LineExtensionAmount currencyID="EUR">1.00</cbc:LineExtensionAmount>` +
		`<cac:Item><cbc:Name>Advisory hours</cbc:Name></cac:Item></cac:InvoiceLine>`
	const quantity = `<cbc:InvoicedQuantity unitCode=` + `%s` + " unitCodeListID=\"c&#10;&#13;\t\nd\">1</cbc:InvoicedQuantity>"
	for _, c := range []struct{ written, want string }{
		{"\"a\tb\"", "a b"},
		{"\"a\nb\"", "a b"},
		{"\"a\rb\"", "a b"},
		{"\"a\r\nb\"", "a b"},
		{"\"a\nb\tc\rd\"", "a b c d"},
		{"\" a\n b \"", " a  b "},
		{"\"x&amp;\ny\"", "x& y"},
		{"\"a&#9;b\"", "a\tb"},
		{"\"a&#10;b\"", "a\nb"},
		{"\"a&#13;b\"", "a\rb"},
		{"\"a&#x9;b\"", "a\tb"},
		{"\"a&#13;&#10;b\"", "a\r\nb"},
		{"\"a&#32;b\"", "a b"},
		{"\"a&#9;\nb\"", "a\t b"},
		{"'a\nb\"c'", "a b\"c"},
	} {
		element := strings.Replace(quantity, "%s", c.written, 1)
		document, err := parse(invoiceWith(strings.Replace(line, "%s", element, 1)))
		if err != nil {
			t.Fatalf("%q: %v", c.written, err)
		}
		if list := document.Invoice.InvoiceLines[0].UnitCodeListID; list == nil || *list != "c\n\r  d" {
			got := "<nil>"
			if list != nil {
				got = *list
			}
			t.Fatalf("%q: the second attribute: got %q", c.written, got)
		}
		code := document.Invoice.InvoiceLines[0].UnitCode
		if code == nil || *code != c.want {
			got := "<nil>"
			if code != nil {
				got = *code
			}
			t.Fatalf("%q: got %q, want %q", c.written, got, c.want)
		}
	}
	// The reader's own attributes are read the same way: a value written with a line break in it is
	// one with a space, also where it is compared with the text of an element.
	document, err := parse(invoiceWith(
		"<cbc:DocumentCurrencyCode>EU R</cbc:DocumentCurrencyCode>" +
			"<cac:TaxTotal><cbc:TaxAmount currencyID=\"EU\nR\">21.00</cbc:TaxAmount></cac:TaxTotal>" +
			"<cac:TaxTotal><cbc:TaxAmount currencyID=\"SEK\">230.00</cbc:TaxAmount></cac:TaxTotal>" +
			lineWithTotal))
	if err != nil {
		t.Fatal(err)
	}
	if amount := document.Invoice.TaxTotal.TaxAmount; amount == nil || amount.String() != "21" {
		t.Fatalf("the total in the document currency is not the one: %v", amount)
	}
}

// lineWithTotal completes the document of the test above.
const lineWithTotal = `<cac:LegalMonetaryTotal><cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>` +
	`<cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>` +
	`<cbc:TaxInclusiveAmount currencyID="EUR">121.00</cbc:TaxInclusiveAmount>` +
	`<cbc:PayableAmount currencyID="EUR">121.00</cbc:PayableAmount></cac:LegalMonetaryTotal>` +
	`<cac:InvoiceLine><cbc:ID>1</cbc:ID><cbc:InvoicedQuantity unitCode="H87">2</cbc:InvoicedQuantity>` +
	`<cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>` +
	`<cac:Item><cbc:Name>Advisory hours</cbc:Name></cac:Item><cac:Price><cbc:PriceAmount currencyID="EUR">50.00</cbc:PriceAmount></cac:Price></cac:InvoiceLine>`
