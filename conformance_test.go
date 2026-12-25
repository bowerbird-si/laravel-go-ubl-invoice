package ublinvoice_test

// The cases of the PHP package with PHP's answers, generated in the pinned image by the Rust port and
// copied here by `scripts/kit parity sync`. The tests compare what the port writes and reads with what
// PHP writes and reads, in the same way as the Rust port's tests.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

const conformanceDir = "testdata/conformance"

// fixtureCases gives the cases of a group with their input and what PHP answered.
// numberFormatterValue gives the number of a formatter case as PHP receives it: an integer in the case
// is an integer in PHP too, and a float comes through `DecimalFromFloat`, as in the Rust port's test.
func numberFormatterValue(v any) (ublinvoice.Decimal, bool) {
	number, ok := v.(json.Number)
	if !ok {
		return decimalOf(v)
	}
	if integer, err := strconv.ParseInt(number.String(), 10, 64); err == nil {
		return ublinvoice.DecimalFromInt64(integer), true
	}
	f, err := number.Float64()
	if err != nil {
		return ublinvoice.Decimal{}, false
	}
	d, err := ublinvoice.DecimalFromFloat(f)
	return d, err == nil
}

// numberFormatterOptions gives the decimals and the separators of a formatter case. A separator the case
// does not give is nil, PHP's default; one it gives is passed on, an empty string too.
func numberFormatterOptions(input map[string]any) (decimals *int, decimalSeparator, thousandsSeparator *string) {
	if input["decimals"] != nil {
		decimals = optInt(input["decimals"])
	}
	if given, ok := input["decimal_separator"].(string); ok {
		decimalSeparator = ublinvoice.Ptr(given)
	}
	if given, ok := input["thousands_separator"].(string); ok {
		thousandsSeparator = ublinvoice.Ptr(given)
	}
	return decimals, decimalSeparator, thousandsSeparator
}

func fixtureCases(t *testing.T, group string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(conformanceDir, group+".json"))
	if err != nil {
		t.Fatalf("read %s: %v", group, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	// Numbers keep the digits they are written with.
	decoder.UseNumber()
	var fixture struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatalf("read %s: %v", group, err)
	}
	return fixture.Cases
}

func caseField(c map[string]any, name string) map[string]any {
	value, _ := c[name].(map[string]any)
	return value
}

func textOf(v any) string {
	s, _ := v.(string)
	return s
}

func TestConformanceNumberFormatter(t *testing.T) {
	cases := fixtureCases(t, "number_formatter")
	if len(cases) != 27 {
		t.Fatalf("%d cases, want 27", len(cases))
	}
	// PHP prints the digits of its float in these cases; the port prints the exact decimal.
	portText := map[string]string{
		"nf-float-double-digits":       "100000000000000000000000.00",
		"nf-float-seventeen-places":    "0.10000000000000000",
		"nf-float-tiny-without-scale":  "0.000015",
		"nf-float-large-without-scale": "100000000000000000000000",
		"nf-float-fourteen-digits":     "3.14159265358979",
		"nf-float-sum-noise":           "0.30000000000000004",
	}
	for _, c := range cases {
		id := textOf(c["id"])
		t.Run(id, func(t *testing.T) {
			input := caseField(c, "input")
			value, ok := numberFormatterValue(input["number"])
			if !ok {
				t.Fatalf("the number is not a decimal")
			}
			decimals, decimalSeparator, thousandsSeparator := numberFormatterOptions(input)
			got := ublinvoice.FormatNumberWith(value, ublinvoice.NumberFormatOptions{
				Decimals: decimals, DecimalSeparator: decimalSeparator, ThousandsSeparator: thousandsSeparator,
			})
			want := textOf(caseField(c, "expected")["value"])
			if port, documented := portText[id]; documented {
				want = port
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

// TestDecimalMatchesTheReferenceModel runs the cases the Rust and the Go port share.
func TestDecimalMatchesTheReferenceModel(t *testing.T) {
	cases := fixtureCases(t, "decimal")
	if len(cases) != 77 {
		t.Fatalf("%d cases, want 77", len(cases))
	}
	for _, c := range cases {
		id, op := textOf(c["id"]), textOf(c["op"])
		input := caseField(c, "input")
		expected := caseField(c, "expected")
		t.Run(id, func(t *testing.T) {
			status, value := "ok", any(nil)
			switch op {
			case "decimal.parse":
				if d, err := ublinvoice.ParseDecimal(textOf(input["text"])); err == nil {
					value = d.String()
				} else {
					status = "error"
				}
			case "decimal.from_float":
				number, _ := input["number"].(json.Number)
				f, _ := number.Float64()
				if d, err := ublinvoice.DecimalFromFloat(f); err == nil {
					value = d.String()
				} else {
					status = "error"
				}
			case "decimal.format":
				if d, err := ublinvoice.ParseDecimal(textOf(input["text"])); err == nil {
					decimals, decimalSeparator, thousandsSeparator := numberFormatterOptions(input)
					value = ublinvoice.FormatNumberWith(d, ublinvoice.NumberFormatOptions{
						Decimals: decimals, DecimalSeparator: decimalSeparator, ThousandsSeparator: thousandsSeparator,
					})
				} else {
					status = "error"
				}
			case "decimal.compare":
				a, errA := ublinvoice.ParseDecimal(textOf(input["a"]))
				b, errB := ublinvoice.ParseDecimal(textOf(input["b"]))
				if errA != nil || errB != nil {
					status = "error"
				} else {
					value = a.Cmp(b)
				}
			default:
				t.Fatalf("unexpected op %q", op)
			}
			if status != textOf(expected["status"]) {
				t.Fatalf("status %q, want %q", status, expected["status"])
			}
			want := show(expected["value"])
			if status == "ok" && show(value) != want {
				t.Fatalf("got %s, want %s", show(value), want)
			}
		})
	}
}

func TestConformanceValidation(t *testing.T) {
	cases := fixtureCases(t, "validation")
	if len(cases) != 22 {
		t.Fatalf("%d cases, want 22", len(cases))
	}
	for _, c := range cases {
		id, op := textOf(c["id"]), textOf(c["op"])
		expected := caseField(c, "expected")
		t.Run(id, func(t *testing.T) {
			var err error
			input := caseField(c, "input")
			switch op {
			case "validate.invoice":
				inv := minimalValidInvoice()
				switch textOf(input["omit"]) {
				case "id":
					inv.ID = nil
				case "issue_date":
					inv.IssueDate = nil
				case "invoice_type_code":
					inv.InvoiceTypeCode = nil
				case "accounting_supplier_party":
					inv.AccountingSupplierParty = nil
				case "accounting_customer_party":
					inv.AccountingCustomerParty = nil
				case "invoice_lines":
					inv.InvoiceLines = nil
				case "legal_monetary_total":
					inv.LegalMonetaryTotal = nil
				default:
					t.Fatalf("unknown omit %q", input["omit"])
				}
				err = inv.Validate()
			case "validate.attachment":
				att := &ublinvoice.Attachment{}
				switch textOf(input["kind"]) {
				case "empty":
				case "base64_no_mime":
					att.Base64Content = ublinvoice.Ptr("SGVsbG8=")
					att.FileName = ublinvoice.Ptr("hello.txt")
				case "missing_file":
					att.FilePath = ublinvoice.Ptr("/nonexistent/ubl-conformance-missing-file.pdf")
				default:
					t.Fatalf("unknown attachment kind %q", input["kind"])
				}
				err = att.Validate()
			case "validate.billing_reference":
				err = (&ublinvoice.BillingReference{}).Validate()
			case "validate.invoice_document_reference":
				err = (&ublinvoice.InvoiceDocumentReference{}).Validate()
			case "validate.invoice_period":
				err = (&ublinvoice.InvoicePeriod{}).Validate()
			case "validate.order_line_reference":
				err = (&ublinvoice.OrderLineReference{}).Validate()
			case "validate.party_tax_scheme":
				err = (&ublinvoice.PartyTaxScheme{}).Validate()
			case "validate.settlement_period":
				err = (&ublinvoice.SettlementPeriod{}).Validate()
			case "validate.tax_category":
				err = ublinvoice.NewTaxCategory().Validate()
			case "validate.classified_tax_category":
				err = (&ublinvoice.ClassifiedTaxCategory{}).Validate()
			case "validate.tax_subtotal":
				st := &ublinvoice.TaxSubTotal{
					TaxableAmount: dec("100.00"),
					TaxAmount:     dec("21.00"),
					TaxCategory:   ublinvoice.NewTaxCategory(),
				}
				st.TaxCategory.ID = ublinvoice.Ptr("S")
				switch textOf(input["omit"]) {
				case "taxable_amount":
					st.TaxableAmount = nil
				case "tax_amount":
					st.TaxAmount = nil
				case "tax_category":
					st.TaxCategory = nil
				default:
					t.Fatalf("unknown tax_subtotal omit %q", input["omit"])
				}
				err = st.Validate()
			case "validate.tax_total":
				err = (&ublinvoice.TaxTotal{}).Validate()
			default:
				t.Fatalf("unsupported validation op %q", op)
			}
			if !errors.Is(err, ublinvoice.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
			if !strings.Contains(err.Error(), textOf(expected["message"])) {
				t.Fatalf("error %q does not contain PHP message %q", err.Error(), expected["message"])
			}
		})
	}
}

// writeCase writes the document of a write case with the port.
func writeCase(t *testing.T, c map[string]any) (string, error) {
	t.Helper()
	input := caseField(c, "input")
	document, _ := input["document"].(map[string]any)
	currency := "EUR"
	if input["currency_id"] != nil {
		currency = textOf(input["currency_id"])
	}
	opts := []ublinvoice.GeneratorOption{ublinvoice.WithCurrency(currency)}
	switch op := textOf(c["op"]); op {
	case "write.invoice":
		return ublinvoice.GenerateInvoice(buildInvoiceFromFixture(t, document), opts...)
	case "write.credit_note":
		return ublinvoice.GenerateCreditNote(buildCreditNoteFromFixture(t, document), opts...)
	case "write.debit_note":
		return ublinvoice.GenerateDebitNote(buildDebitNoteFromFixture(t, document), opts...)
	default:
		panic(buildError{err: fmt.Errorf("ublinvoice: unsupported write op %q", op)})
	}
}

func TestConformanceWrite(t *testing.T) {
	cases := fixtureCases(t, "write")
	if len(cases) != 46 {
		t.Fatalf("%d cases, want 46", len(cases))
	}
	byID := map[string]map[string]any{}
	for _, c := range cases {
		byID[textOf(c["id"])] = c
	}

	// What PHP writes and the UBL 2.1 schema refuses, or that XML 1.0 forbids: the port refuses it.
	const paymentTermsInUSD = "write-payment-terms-amount-usd"
	const classifiedReasonOnly = "write-classified-tax-exemption-reason-only"
	refused := map[string]string{
		"write-character-xml-forbids":                     "cbc:Note contains a character XML 1.0 does not allow (U+000B)",
		"write-attachment-invalid-base64":                 "invalid base64 data: base64 input length must be a multiple of 4",
		"write-address-line-without-text":                 "Missing AddressLine Line",
		"write-contract-reference-without-id":             "Missing ContractDocumentReference ID",
		"write-order-reference-without-id":                "Missing OrderReference ID",
		"write-party-tax-scheme-without-scheme":           "Missing TaxScheme",
		"write-tax-category-without-scheme":               "Missing taxcategory taxscheme",
		"write-xml-escaping-and-edge-cases":               "Missing taxcategory taxscheme",
		"write-additional-item-property-without-name":     "Missing AdditionalItemProperty Name",
		"write-invoice-line-without-item":                 "Missing InvoiceLine Item",
		"write-invoice-en16931-peppol-full":               "AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has",
		"write-debit-note-line-with-order-line-reference": "DebitNoteLine has no OrderLineReference in UBL 2.1; an invoice line and a credit note line have",
		"write-debit-note-line-with-period":               "DebitNoteLine has no InvoicePeriod in UBL 2.1; an invoice line and a credit note line have",
		// Under the delivery location too, the schema requires the line of an address line.
		"write-delivery-location-line-without-text": "Missing AddressLine Line",
		// An identifier has no list attributes in the schema; PHP writes them.
		"write-attribute-not-in-schema": "cbc:ID has no attribute listID in UBL 2.1",
		// A document without a line: the schema requires at least one, and PHP writes it.
		"write-invoice-without-lines":     "Invoice has no line; the UBL 2.1 schema requires at least one cac:InvoiceLine",
		"write-credit-note-without-lines": "CreditNote has no line; the UBL 2.1 schema requires at least one cac:CreditNoteLine",
		"write-debit-note-without-lines":  "DebitNote has no line; the UBL 2.1 schema requires at least one cac:DebitNoteLine",
	}
	for _, id := range sortedKeysString(refused) {
		message := refused[id]
		c := byID[id]
		if status := textOf(caseField(c, "expected")["status"]); status != "ok" {
			t.Fatalf("case %s: PHP wrote the document (status %q)", id, status)
		}
		_, err := writeCase(t, c)
		if err == nil || !strings.HasSuffix(err.Error(), message) {
			t.Fatalf("case %s: got %v, want an error ending with %q", id, err, message)
		}
	}

	for _, c := range cases {
		id := textOf(c["id"])
		if _, isRefused := refused[id]; isRefused || id == paymentTermsInUSD || id == classifiedReasonOnly {
			continue
		}
		expected := caseField(c, "expected")
		t.Run(id, func(t *testing.T) {
			if textOf(expected["status"]) != "ok" {
				t.Fatalf("case %s: PHP did not write the document", id)
			}
			actual, err := writeCase(t, c)
			if err != nil {
				t.Fatalf("case %s: %v", id, err)
			}
			php := textOf(expected["xml"])
			if !sameXML(php, actual) {
				t.Fatalf("case %s: %s", id, firstDifference(php, actual))
			}
		})
	}

	// The amount of the payment terms carries the currency of the call. PHP writes EUR there,
	// whatever the currency, on an invoice whose other amounts are in USD.
	c := byID[paymentTermsInUSD]
	php := textOf(caseField(c, "expected")["xml"])
	inEUR := `<cbc:Amount currencyID="EUR">50.00</cbc:Amount>`
	if !strings.Contains(php, inEUR) {
		t.Fatalf("PHP writes the amount with EUR")
	}
	actual, err := writeCase(t, c)
	if err != nil {
		t.Fatalf("%s: %v", paymentTermsInUSD, err)
	}
	if !sameXML(strings.Replace(php, inEUR, `<cbc:Amount currencyID="USD">50.00</cbc:Amount>`, 1), actual) {
		t.Fatalf("%s: %s", paymentTermsInUSD, firstDifference(php, actual))
	}

	// A classified tax category writes a reason that has no code. PHP leaves the reason out.
	c = byID[classifiedReasonOnly]
	php = textOf(caseField(c, "expected")["xml"])
	reason := "<cbc:TaxExemptionReason>Reverse charge</cbc:TaxExemptionReason>"
	if strings.Contains(php, reason) {
		t.Fatalf("PHP leaves the reason out")
	}
	actual, err = writeCase(t, c)
	if err != nil {
		t.Fatalf("%s: %v", classifiedReasonOnly, err)
	}
	if !strings.Contains(actual, reason) {
		t.Fatalf("%s: the port writes the reason", classifiedReasonOnly)
	}
	var kept []string
	for _, line := range splitLines(actual) {
		if !strings.Contains(line, reason) {
			kept = append(kept, line)
		}
	}
	if !sameXML(php, joinLines(kept)) {
		t.Fatalf("%s: %s", classifiedReasonOnly, firstDifference(php, joinLines(kept)))
	}
}

func sortedKeysString(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func TestConformanceRead(t *testing.T) {
	cases := fixtureCases(t, "read")
	if len(cases) != 80 {
		t.Fatalf("%d cases, want 80", len(cases))
	}
	reader := ublinvoice.NewReader()

	// What PHP reads and the port refuses: a DOCTYPE, another encoding than UTF-8, more depth than
	// the limit allows, and text that is not of the type the schema gives the element, where PHP
	// reads the start of the text or rolls a date over.
	refused := map[string]string{
		"read-doctype":               "ublinvoice: unsafe XML construct disallowed: XML DOCTYPE and DTD declarations are disallowed",
		"read-declaration-latin-one": "ublinvoice: unsupported XML version or encoding: only XML 1.0 in UTF-8 is read",
		"read-depth-seventy":         "ublinvoice: XML nesting depth exceeds limit: depth exceeds 64",
		// XML 1.0 requires the whitespace between the parts of the declaration; libxml reads it.
		"read-declaration-without-space": "ublinvoice: malformed XML: malformed XML declaration",
		"read-copy-indicator-yes":        "ublinvoice: malformed XML: cbc:CopyIndicator is not true or false",
		"read-charge-indicator-yes":      "ublinvoice: malformed XML: cbc:ChargeIndicator is not true or false",
		"read-charge-indicator-absent":   "ublinvoice: malformed XML: cac:AllowanceCharge has no cbc:ChargeIndicator, which the UBL 2.1 schema requires",
		"read-issue-date-impossible":     "ublinvoice: invalid date or time value: cbc:IssueDate is not a date",
		"read-issue-date-unpadded":       "ublinvoice: invalid date or time value: cbc:IssueDate is not a date",
		"read-issue-date-words":          "ublinvoice: invalid date or time value: cbc:IssueDate is not a date",
		"read-issue-time-unpadded":       "ublinvoice: invalid date or time value: cbc:IssueTime is not a time",
		"read-issue-time-midnight":       "ublinvoice: invalid date or time value: cbc:IssueTime is not a time",
		"read-type-code-with-letters":    "ublinvoice: malformed XML: cbc:InvoiceTypeCode is not a whole number",
		"read-amount-with-letters":       "ublinvoice: invalid numeric value: cbc:LineExtensionAmount is not a decimal number",
		"read-amount-exponent":           "ublinvoice: invalid numeric value: cbc:LineExtensionAmount is not a decimal number",
		"read-amount-comma":              "ublinvoice: invalid numeric value: cbc:LineExtensionAmount is not a decimal number",
	}
	// What both refuse.
	bothRefuse := map[string]bool{}
	for _, id := range []string{
		"read-cdata-end-in-content", "read-undefined-entity", "read-declaration-not-first",
		"read-declaration-other-version", "read-empty-document", "read-space-only-document",
		"read-plain-text", "read-lower-case-root", "read-other-root", "read-text-after-root",
		"read-two-roots", "read-undeclared-prefix",
		// What XML 1.0 requires, which the reader checks itself; libxml refuses each of these.
		"read-empty-namespace-prefix", "read-xml-in-another-case", "read-xmlns-prefix-in-a-name",
		"read-no-whitespace-between-attributes", "read-markup-in-attribute-value",
		"read-reference-after-the-root", "read-forbidden-character-in-comment",
		"read-double-hyphen-in-comment", "read-namespace-name-with-a-space",
		"read-namespace-name-with-a-newline", "read-attributes-one-expanded-name",
	} {
		bothRefuse[id] = true
	}
	offset := regexp.MustCompile(` \(byte \d+\)$`)

	for _, c := range cases {
		id := textOf(c["id"])
		expected := caseField(c, "expected")
		input := caseField(c, "input")
		xml := textOf(c["xml"])
		if xml == "" {
			xml = textOf(input["xml"])
		}
		t.Run(id, func(t *testing.T) {
			if message, isRefused := refused[id]; isRefused {
				if textOf(expected["status"]) != "ok" {
					t.Fatalf("case %s: PHP did not read the document", id)
				}
				_, err := reader.Parse([]byte(xml))
				if err == nil || offset.ReplaceAllString(err.Error(), "") != message {
					t.Fatalf("case %s: got %v, want %q", id, err, message)
				}
				return
			}
			document, err := reader.Parse([]byte(xml))
			if bothRefuse[id] {
				if textOf(expected["status"]) != "error" || err == nil {
					t.Fatalf("case %s: PHP and the port both refuse the document (got %v)", id, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("case %s: reader failed: %v", id, err)
			}
			if textOf(expected["status"]) == "ok" {
				// Field by field, with every place left out where the port reads on purpose what PHP
				// does not read or reads wrong (see masked).
				kept := compareDumps(dumpDocument(document), caseField(expected, "document"))
				switch id {
				// PHP cuts a reason code with a fraction to a whole number; the port keeps the text.
				case "read-reason-code-fraction":
					assertDifferences(t, id, kept, `/allowance_charges/0/allowance_charge_reason_code: port "1.5" against PHP 1`)
				// PHP reads a charge only from the text true: 1 and ` true ` are allowances there.
				case "read-charge-indicator-one", "read-charge-indicator-spaces":
					assertDifferences(t, id, kept, "/allowance_charges/0/charge_indicator: port true against PHP false")
				// Without an issue date in the document, PHP reads the current date and time, which
				// the fixture generator fixes; the port reads none.
				case "read-issue-date-empty", "read-issue-date-absent":
					assertDifferences(t, id, kept, `/issue_date: port null against PHP "2026-01-15"`)
				// The account of a payment mandate under the name of the schema: PHP reads none there.
				case "read-payment-mandate-payer-account":
					assertDifferences(t, id, kept, `/payment_means/0/payment_mandate/payee_financial_account_id: port "BE11111111111111" against PHP null`)
				// The total in the tax currency comes first: PHP keeps it; the port keeps the total in
				// the document currency.
				case "read-tax-currency-foreign-total-first":
					assertDifferences(t, id, kept, "/tax_total/tax_amount: port 21 against PHP 230",
						"/tax_total/tax_sub_totals: 1 against 0 items")
				// PHP keeps the last of two tax categories in a tax subtotal; the port keeps the first.
				case "read-tax-subtotal-two-categories":
					assertDifferences(t, id, kept, `/tax_total/tax_sub_totals/0/tax_category/id: port "A" against PHP "S"`,
						"/tax_total/tax_sub_totals/0/tax_category/percent: port 10 against PHP 21")
				default:
					if len(kept) > 0 {
						t.Fatalf("case %s: %s", id, strings.Join(kept, "; "))
					}
				}
			}

			invoice := document.Invoice
			switch id {
			// libxml refuses these and the port reads them: `xml:space` with another value than default or
			// preserve, and a processing instruction whose target begins with xml in another way than
			// xml-stylesheet and xml-model (Migrating from PHP).
			case "read-xml-space-value", "read-instruction-target-xmlversion":
				if textOf(expected["status"]) != "error" || invoice == nil || invoice.ID == nil ||
					*invoice.ID != "INV-2026-0001" || len(invoice.InvoiceLines) != 1 {
					t.Fatalf("case %s: PHP refused the document, and the port does not read it as it should", id)
				}
			// PHP throws a TypeError when cac:TaxTotal is absent; the port reads the document.
			case "read-invoice-simple":
				if invoice == nil || invoice.ID == nil || *invoice.ID != "INV-2026-0001" || invoice.TaxTotal != nil ||
					invoice.IssueTime != nil || len(invoice.InvoiceLines) != 1 {
					t.Fatalf("case %s: the invoice is not read as the port reads it", id)
				}
			// PHP fails on a DebitNote that has cac:RequestedMonetaryTotal; the port reads it.
			case "read-debit-note-simple", "read-debit-note-with-tax":
				note := document.DebitNote
				if note == nil || note.LegalMonetaryTotal == nil || note.LegalMonetaryTotal.PayableAmount == nil ||
					note.LegalMonetaryTotal.PayableAmount.String() != "90.75" || len(note.DebitNoteLines) != 1 ||
					note.DebitNoteLines[0].UnitCode == nil || *note.DebitNoteLines[0].UnitCode != "C62" {
					t.Fatalf("case %s: the debit note is not read as the port reads it", id)
				}
			// The second cac:TaxTotal of a document in a tax currency is in the tax currency. The
			// port keeps the first, as PHP does: both are in EUR on a document in USD.
			case "read-tax-currency-second-total":
				if invoice == nil {
					t.Fatalf("case %s: not an invoice", id)
				}
				assertTaxAmount(t, invoice.TaxTotal, "21")
			// Two totals in the document currency: the first is the one, as in PHP.
			case "read-tax-totals-one-currency":
				if invoice == nil {
					t.Fatalf("case %s: not an invoice", id)
				}
				assertTaxAmount(t, invoice.TaxTotal, "5")
			// PHP throws a TypeError for two cac:OrderReference; the port keeps the first.
			case "read-order-reference-twice":
				if invoice == nil || invoice.OrderReference == nil || invoice.OrderReference.ID == nil || *invoice.OrderReference.ID != "A" {
					t.Fatalf("case %s: the first order reference is not read", id)
				}
			}
		})
	}
}

func assertTaxAmount(t *testing.T, total *ublinvoice.TaxTotal, want string) {
	t.Helper()
	if total == nil || total.TaxAmount == nil || total.TaxAmount.String() != want {
		t.Fatalf("the tax amount is not %s", want)
	}
}

func assertDifferences(t *testing.T, id string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "; ") != strings.Join(want, "; ") {
		t.Fatalf("case %s: differences %q, want %q", id, got, want)
	}
}

func TestConformanceReadFields(t *testing.T) {
	cases := fixtureCases(t, "read")
	reader := ublinvoice.NewReader()
	find := func(id string) (*ublinvoice.Document, string) {
		for _, c := range cases {
			if textOf(c["id"]) == id {
				xml := textOf(c["xml"])
				if xml == "" {
					xml = textOf(caseField(c, "input")["xml"])
				}
				document, err := reader.Parse([]byte(xml))
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				return document, xml
			}
		}
		t.Fatalf("no case %s", id)
		return nil, ""
	}
	document, _ := find("read-invoice-en16931-peppol-full")
	invoice := document.Invoice
	zero := ublinvoice.Zero()
	// PayableRoundingAmount is read from its own element, where PHP reads PayableAmount.
	if rounding := invoice.LegalMonetaryTotal.PayableRoundingAmount; rounding == nil || *rounding != zero {
		t.Errorf("PayableRoundingAmount")
	}
	if len(invoice.AdditionalDocumentReferences) != 3 || len(invoice.PaymentMeans) != 2 {
		t.Errorf("the lists of the references and of the payment means")
	}
	document, _ = find("read-ubl20-commodity-code-and-tax-currency")
	invoice = document.Invoice
	if invoice.CopyIndicator == nil || !*invoice.CopyIndicator {
		t.Errorf("CopyIndicator true")
	}
	if rounding := invoice.LegalMonetaryTotal.PayableRoundingAmount; rounding == nil || rounding.String() != "0.05" {
		t.Errorf("PayableRoundingAmount 0.05")
	}
	payee := invoice.PayeeParty
	if payee == nil || payee.PartyLegalEntityCompanySchemeID == nil || *payee.PartyLegalEntityCompanySchemeID != "0208" {
		t.Errorf("the scheme of the payee's company ID")
	}
	// The unit of a quantity is an attribute in UBL 2.1; PHP reads only a cbc:UnitCode child.
	line := invoice.InvoiceLines[0]
	if line.UnitCode == nil || *line.UnitCode != "H87" || line.UnitCodeListID == nil || *line.UnitCodeListID != "UNECERec20" {
		t.Errorf("the unit of the quantity: %v %v", line.UnitCode, line.UnitCodeListID)
	}
	classification := line.Item.CommodityClassification
	if classification == nil || classification.ItemClassificationCode == nil || *classification.ItemClassificationCode != "43211500" ||
		classification.ItemClassificationListID == nil || *classification.ItemClassificationListID != "UNSPSC" ||
		classification.ItemClassificationListVersionID == nil || *classification.ItemClassificationListVersionID != "14.0" {
		t.Errorf("the CommodityCode fallback")
	}
}
