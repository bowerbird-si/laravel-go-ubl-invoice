package ublinvoice_test

// The snippets of docs/peppol-and-en16931.md and of "The currency" in docs/getting-started.md,
// compiled and run: the statements of each block are the statements of a function here. The same
// snippets as the Rust port's `tests/docs_snippets.rs`.

import (
	"math"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// snippetParties gives two parties, for the snippets that are not about them.
func snippetParties() (*ublinvoice.AccountingParty, *ublinvoice.AccountingParty) {
	return &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("S")}},
		&ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("C")}}
}

// completed gives the invoice of a snippet everything a document needs around it.
func completed(invoice *ublinvoice.Invoice, supplier, customer *ublinvoice.AccountingParty) *ublinvoice.Invoice {
	invoice.ID = ublinvoice.Ptr("INV-1")
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 15)
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{PayableAmount: ublinvoice.Ptr(ublinvoice.Zero())}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		LineExtensionAmount: ublinvoice.Ptr(ublinvoice.Zero()),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Advisory hours")},
	}}
	return invoice
}

// writtenInEUR gives the XML that the generator writes for a completed invoice of a snippet.
func writtenInEUR(t *testing.T, invoice *ublinvoice.Invoice, supplier, customer *ublinvoice.AccountingParty) string {
	t.Helper()
	xml, err := ublinvoice.GenerateInvoice(completed(invoice, supplier, customer), ublinvoice.WithCurrency("EUR"))
	if err != nil {
		t.Fatal(err)
	}
	return xml
}

// "The currency" of docs/getting-started.md: writes an invoice in USD. Its amounts and its document
// currency say so.
func invoiceInUSD(invoice *ublinvoice.Invoice) (string, error) {
	invoice.DocumentCurrencyCode = ublinvoice.Ptr("USD")
	return ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("USD"))
}

func TestTheCurrencySnippet(t *testing.T) {
	supplier, customer := snippetParties()
	xml, err := invoiceInUSD(completed(ublinvoice.NewInvoice(), supplier, customer))
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"<cbc:DocumentCurrencyCode>USD</cbc:DocumentCurrencyCode>", `<cbc:PayableAmount currencyID="USD">`} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	if strings.Contains(xml, `currencyID="EUR"`) {
		t.Errorf("no amount is in EUR:\n%s", xml)
	}
	// The currency argument alone does not set the document currency: EUR there, USD on the amounts.
	xml = writtenInEUR(t, ublinvoice.NewInvoice(), supplier, customer)
	onlyAmounts, err := ublinvoice.GenerateInvoice(completed(ublinvoice.NewInvoice(), supplier, customer), ublinvoice.WithCurrency("USD"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(onlyAmounts, "<cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>") || !strings.Contains(onlyAmounts, `currencyID="USD"`) {
		t.Errorf("the currency of the call is on the amounts only:\n%s", onlyAmounts)
	}
	if !strings.Contains(xml, "<cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>") || !strings.Contains(xml, `currencyID="EUR"`) {
		t.Errorf("in EUR:\n%s", xml)
	}
}

// Identifiers: a document in one of these formats starts with a customization identifier and a
// profile identifier, and the type code says what it is.
func identifiers() *ublinvoice.Invoice {
	invoice := ublinvoice.NewInvoice()
	invoice.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	invoice.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	invoice.InvoiceTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeInvoice)
	invoice.BuyerReference = ublinvoice.Ptr("BUYER-PO-2026")
	return invoice
}

func TestIdentifiersSnippet(t *testing.T) {
	supplier, customer := snippetParties()
	xml := writtenInEUR(t, identifiers(), supplier, customer)
	for _, wanted := range []string{
		"<cbc:CustomizationID>urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0</cbc:CustomizationID>",
		"<cbc:ProfileID>urn:fdc:peppol.eu:2017:poacc:billing:01:1.0</cbc:ProfileID>",
		"<cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>",
		"<cbc:BuyerReference>BUYER-PO-2026</cbc:BuyerReference>",
	} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	// The fields are written in the order of the schema, whatever order they are set in.
	if strings.Index(xml, "<cbc:BuyerReference>") < strings.Index(xml, "<cbc:InvoiceTypeCode>") ||
		strings.Index(xml, "<cbc:ProfileID>") > strings.Index(xml, "<cbc:InvoiceTypeCode>") {
		t.Errorf("not in the order of the schema:\n%s", xml)
	}
	// The invoice example of the PHP package puts the supplier's account ID on the supplier party,
	// where the schema has no place for it. The port refuses that document.
	invoice := completed(identifiers(), supplier, customer)
	invoice.AccountingSupplierParty.SupplierAssignedAccountID = ublinvoice.Ptr("SUPPLIER-001")
	_, err := ublinvoice.GenerateInvoice(invoice)
	if err == nil || !strings.Contains(err.Error(), "AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has") {
		t.Fatalf("the supplier's account ID on the supplier party: got %v", err)
	}
	// The customer party has the element.
	supplier.SupplierAssignedAccountID = nil
	invoice = completed(identifiers(), supplier, customer)
	invoice.AccountingCustomerParty.SupplierAssignedAccountID = ublinvoice.Ptr("SUPPLIER-001")
	xml, err = ublinvoice.GenerateInvoice(invoice)
	if err != nil || !strings.Contains(xml, "<cbc:SupplierAssignedAccountID>SUPPLIER-001</cbc:SupplierAssignedAccountID>") {
		t.Fatalf("the supplier's account ID on the customer party: %v\n%s", err, xml)
	}
}

// Participant addresses: the address and its scheme, with a numeric scheme of four digits.
func participantAddresses() (*ublinvoice.Party, *ublinvoice.Party) {
	supplier := &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("0000000000"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		Name:               ublinvoice.Ptr("Acme Example BV"),
	}
	customer := &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("BE0000000001"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeBelgiumVATNumber),
		Name:               ublinvoice.Ptr("Beta Example NV"),
	}
	return supplier, customer
}

func TestParticipantAddressesSnippet(t *testing.T) {
	supplier, customer := participantAddresses()
	xml := writtenInEUR(t, ublinvoice.NewInvoice(),
		&ublinvoice.AccountingParty{Party: supplier}, &ublinvoice.AccountingParty{Party: customer})
	for _, wanted := range []string{
		`<cbc:EndpointID schemeID="0208">0000000000</cbc:EndpointID>`,
		`<cbc:EndpointID schemeID="9925">BE0000000001</cbc:EndpointID>`,
	} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	// A numeric scheme is written with four digits.
	_, other := snippetParties()
	xml = writtenInEUR(t, ublinvoice.NewInvoice(),
		&ublinvoice.AccountingParty{Party: &ublinvoice.Party{EndpointID: ublinvoice.Ptr("1"), EndpointIDSchemeID: ublinvoice.Ptr("208")}}, other)
	if !strings.Contains(xml, `schemeID="0208"`) {
		t.Errorf("a numeric scheme has four digits:\n%s", xml)
	}
}

// Attributes: the tax category and the payment means carry the attributes that are the defaults of
// the PHP package, unless the document takes them off.
func attributes() (*ublinvoice.TaxCategory, *ublinvoice.PaymentMeans) {
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = amount(21)
	category.TaxScheme = &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}

	payment := ublinvoice.NewPaymentMeans()
	payment.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
	return category, payment
}

func TestAttributesSnippet(t *testing.T) {
	supplier, customer := snippetParties()
	category, payment := attributes()
	invoice := completed(ublinvoice.NewInvoice(), supplier, customer)
	invoice.PaymentMeans = []*ublinvoice.PaymentMeans{payment}
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount:    amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{TaxableAmount: amount(100), TaxAmount: amount(21), TaxCategory: category}},
	}
	xml, err := ublinvoice.GenerateInvoice(invoice)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"<cbc:PaymentMeansCode>58</cbc:PaymentMeansCode>", "<cbc:ID>S</cbc:ID>"} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	for _, unwanted := range []string{"schemeID=", "schemeName=", "listID=", "listName=", "listURI="} {
		if strings.Contains(xml, unwanted) {
			t.Errorf("the empty attribute lists leave %s off:\n%s", unwanted, xml)
		}
	}
	// The defaults of the PHP package carry the attributes.
	defaults := ublinvoice.NewTaxCategory()
	defaults.ID, defaults.Percent, defaults.TaxScheme = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate), amount(21), &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	means := ublinvoice.NewPaymentMeans()
	means.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	invoice = completed(ublinvoice.NewInvoice(), supplier, customer)
	invoice.PaymentMeans = []*ublinvoice.PaymentMeans{means}
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount:    amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{TaxableAmount: amount(100), TaxAmount: amount(21), TaxCategory: defaults}},
	}
	xml, err = ublinvoice.GenerateInvoice(invoice)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{
		`<cbc:ID schemeID="UNCL5305" schemeName="Duty or tax or fee category">S</cbc:ID>`,
		`<cbc:PaymentMeansCode listID="UN/ECE 4461" listName="Payment Means" listURI="http://docs.oasis-open.org/ubl/os-UBL-2.0-update/cl/gc/default/PaymentMeansCode-2.0.gc">58</cbc:PaymentMeansCode>`,
	} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	// An attribute the schema does not declare on the element is refused, with the element and the
	// attribute.
	category, _ = attributes()
	category.IDAttributes = []ublinvoice.XMLAttr{{Name: "lang", Value: "en"}}
	invoice = completed(ublinvoice.NewInvoice(), supplier, customer)
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount:    amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{TaxableAmount: amount(100), TaxAmount: amount(21), TaxCategory: category}},
	}
	_, err = ublinvoice.GenerateInvoice(invoice)
	if err == nil || !strings.Contains(err.Error(), "cbc:ID has no attribute lang in UBL 2.1") {
		t.Fatalf("an attribute the schema does not declare: got %v", err)
	}
}

// Tax category codes and exemption reasons: the category that carries no tax, with its reason.
func exemptionReason() *ublinvoice.TaxCategory {
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305VATReverseCharge)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = ublinvoice.Ptr(ublinvoice.Zero())
	category.TaxExemptionReasonCode = ublinvoice.Ptr(ublinvoice.VatExemptionEUAE)
	category.TaxExemptionReason = ublinvoice.Ptr("Reverse charge")
	category.TaxScheme = &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	return category
}

func TestExemptionReasonSnippet(t *testing.T) {
	supplier, customer := snippetParties()
	invoice := completed(ublinvoice.NewInvoice(), supplier, customer)
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount:    ublinvoice.Ptr(ublinvoice.Zero()),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{TaxableAmount: amount(100), TaxAmount: ublinvoice.Ptr(ublinvoice.Zero()), TaxCategory: exemptionReason()}},
	}
	xml, err := ublinvoice.GenerateInvoice(invoice)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{
		"<cbc:ID>AE</cbc:ID>",
		"<cbc:TaxExemptionReasonCode>VATEX-EU-AE</cbc:TaxExemptionReasonCode>",
		"<cbc:TaxExemptionReason>Reverse charge</cbc:TaxExemptionReason>",
	} {
		if !strings.Contains(xml, wanted) {
			t.Errorf("the XML has not %s:\n%s", wanted, xml)
		}
	}
	parsed, err := ublinvoice.ParseInvoice([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	category := parsed.TaxTotal.TaxSubTotals[0].TaxCategory
	if category.ID == nil || *category.ID != "AE" || category.TaxExemptionReasonCode == nil || *category.TaxExemptionReasonCode != "VATEX-EU-AE" {
		t.Fatalf("the category is not read back: %+v", category)
	}
}

// "Amounts" of docs/getting-started.md: text, a whole number, and a float that is already there.
func amounts() (fromText, fromWholeNumber, fromFloat ublinvoice.Decimal, err error) {
	fromText, err = ublinvoice.ParseDecimal("19.99")
	if err != nil {
		return
	}
	fromWholeNumber = ublinvoice.DecimalFromInt64(21)
	// For a float you already have. NaN and the infinities are an error.
	fromFloat, err = ublinvoice.DecimalFromFloat(19.99)
	return
}

func TestAmountsSnippet(t *testing.T) {
	fromText, fromWholeNumber, fromFloat, err := amounts()
	if err != nil || fromText.String() != "19.99" || fromWholeNumber.String() != "21" || fromFloat.String() != "19.99" {
		t.Fatalf("%s %s %s %v", fromText, fromWholeNumber, fromFloat, err)
	}
	// 1.005 at two places is 1.01: no float is on the way.
	one := ublinvoice.DecimalFromInt64(1)
	if got := ublinvoice.FormatNumberFixed(one, 2); got != "1.00" {
		t.Fatalf("FormatNumberFixed(1, 2) = %q", got)
	}
	half, _ := ublinvoice.ParseDecimal("1.005")
	if got := ublinvoice.FormatNumberFixed(half, 2); got != "1.01" {
		t.Fatalf("FormatNumberFixed(1.005, 2) = %q", got)
	}
	for _, name := range []string{"NaN", "Inf", "+Inf"} {
		if _, err := ublinvoice.DecimalFromFloat(math.Inf(1)); err == nil {
			t.Fatalf("an infinity %s is taken", name)
		}
	}
	if _, err := ublinvoice.DecimalFromFloat(math.NaN()); err == nil {
		t.Fatal("NaN is taken")
	}
}

// "Side by side" of docs/migrating-from-php.md.
func roundtrip(supplier, customer *ublinvoice.AccountingParty, totals *ublinvoice.LegalMonetaryTotal, line *ublinvoice.InvoiceLine) (string, error) {
	invoice := ublinvoice.NewInvoice()
	invoice.ID = ublinvoice.Ptr("INV-2026-0001")
	invoice.IssueDate = ublinvoice.Date(2026, time.January, 15)
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.LegalMonetaryTotal = totals
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{line}

	return ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
}

func read(xml []byte) error {
	_, err := ublinvoice.NewReader().Parse(xml)
	return err
}

func TestSideBySideSnippet(t *testing.T) {
	supplier, customer := snippetParties()
	xml, err := roundtrip(supplier, customer,
		&ublinvoice.LegalMonetaryTotal{PayableAmount: ublinvoice.Ptr(ublinvoice.Zero())},
		&ublinvoice.InvoiceLine{ID: ublinvoice.Ptr("1"), LineExtensionAmount: ublinvoice.Ptr(ublinvoice.Zero()),
			Item: &ublinvoice.Item{Name: ublinvoice.Ptr("Advisory hours")}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(xml, "<cbc:ID>INV-2026-0001</cbc:ID>") || !strings.Contains(xml, "<cbc:IssueDate>2026-01-15</cbc:IssueDate>") {
		t.Errorf("the XML has not the ID and the issue date:\n%s", xml)
	}
	if err := read([]byte(xml)); err != nil {
		t.Fatal(err)
	}
}
