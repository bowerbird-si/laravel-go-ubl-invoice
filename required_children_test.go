package ublinvoice_test

// Every child that the UBL 2.1 schemas require of the elements the port writes is refused when it
// is not set, or written. `requiredChildren` in schema_tables_test.go comes from the schemas: every
// element the port writes with a child of `minOccurs="1"`, and for each of those children one case
// here shows what the port does without it. The same test as the Rust port's
// `tests/required_children.rs`.

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// jsonDocument reads a document of a case as the fixtures are read, with the digits of every number.
func jsonDocument(text string) map[string]any {
	var document map[string]any
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(&document); err != nil {
		panic(err)
	}
	return document
}

// jsonList reads a list of a case.
func jsonList(text string) []any {
	var list []any
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(&list); err != nil {
		panic(err)
	}
	return list
}

func linesOf(kind string) string {
	switch kind {
	case "CreditNote":
		return "credit_note_lines"
	case "DebitNote":
		return "debit_note_lines"
	default:
		return "invoice_lines"
	}
}

// requiredDocument gives a complete document of the kind, with one line that has an item and a price.
func requiredDocument(kind string) map[string]any {
	return jsonDocument(fmt.Sprintf(`{
		"id": "INV-1", "issue_date": "2026-01-15", "invoice_type_code": 380, "document_currency_code": "EUR",
		"accounting_supplier_party": { "party": { "name": "Acme Example BV" } },
		"accounting_customer_party": { "party": { "name": "Beta Example NV" } },
		"legal_monetary_total": { "payable_amount": 1 },
		"%s": [{ "id": "1", "line_extension_amount": 1, "item": { "name": "Advisory hours" }, "price": { "price_amount": 1 } }]
	}`, linesOf(kind)))
}

func changedDocument(kind string, change func(document map[string]any)) map[string]any {
	document := requiredDocument(kind)
	change(document)
	return document
}

// invoiceChanged gives an invoice changed so that the element has no required child.
func invoiceChanged(change func(document map[string]any)) map[string]any {
	return changedDocument("Invoice", change)
}

// lineWithout gives the document of the kind without one field of its line.
func lineWithout(kind, field string) map[string]any {
	return changedDocument(kind, func(document map[string]any) {
		line := document[linesOf(kind)].([]any)[0].(map[string]any)
		delete(line, field)
	})
}

// objectAt gives the object at a path of fields of a document.
func objectAt(document map[string]any, path ...string) map[string]any {
	for _, field := range path {
		document = document[field].(map[string]any)
	}
	return document
}

// firstEntry gives the first entry of a list of a document.
func firstEntry(document map[string]any, field string) map[string]any {
	return document[field].([]any)[0].(map[string]any)
}

// taxCategoryJSON is a tax category with a scheme, as the text of a case: the generator requires
// its ID and its scheme.
func taxCategoryJSON() string {
	return `{ "id": "S", "percent": 21, "tax_scheme": { "id": "VAT" }, "id_attributes": [] }`
}

// What the port does with a document in which the element is there and the required child is not set.
type unset struct {
	// The generator refuses the document, with this message.
	refused string
	// The element is written. It holds `child`: as `<child/>` when `text` is empty, and otherwise as
	// the one that ends with `text` in it.
	written     bool
	child, text string
	// The element itself is written only when the child has a value, so it never comes without one.
	onlyWithValue bool
}

func refused(message string) unset     { return unset{refused: message} }
func written(child, text string) unset { return unset{written: true, child: child, text: text} }
func onlyWithValue() unset             { return unset{onlyWithValue: true} }

// One required child of one element, and a document in which it is not set.
type requiredChildCase struct {
	parent, child, op string
	document          map[string]any
	unset
}

// requiredChildCases gives the documents in which each element is there without its required child.
func requiredChildCases() []requiredChildCase {
	var cases []requiredChildCase
	add := func(parent, child, op string, document map[string]any, outcome unset) {
		cases = append(cases, requiredChildCase{parent: parent, child: child, op: op, document: document, unset: outcome})
	}

	// The three roots: `validate()` refuses each, and the lines are new.
	for _, root := range []struct{ kind, op, lines, lineTag, monetaryTag string }{
		{"Invoice", "write.invoice", "invoice_lines", "cac:InvoiceLine", "cac:LegalMonetaryTotal"},
		{"CreditNote", "write.credit_note", "credit_note_lines", "cac:CreditNoteLine", "cac:LegalMonetaryTotal"},
		{"DebitNote", "write.debit_note", "debit_note_lines", "cac:DebitNoteLine", "cac:RequestedMonetaryTotal"},
	} {
		for _, child := range []string{
			"cbc:ID", "cbc:IssueDate", "cac:AccountingSupplierParty", "cac:AccountingCustomerParty", root.monetaryTag, root.lineTag,
		} {
			document := changedDocument(root.kind, func(document map[string]any) {
				if child == root.lineTag {
					document[root.lines] = []any{}
					return
				}
				delete(document, map[string]string{
					"cbc:ID": "id", "cbc:IssueDate": "issue_date",
					"cac:AccountingSupplierParty": "accounting_supplier_party",
					"cac:AccountingCustomerParty": "accounting_customer_party",
					root.monetaryTag:              "legal_monetary_total",
				}[child])
			})
			message := fmt.Sprintf("%s has no line; the UBL 2.1 schema requires at least one cac:%sLine", root.kind, root.kind)
			if child != root.lineTag {
				message = map[string]string{
					"cbc:ID": "Missing invoice id", "cbc:IssueDate": "Invalid invoice issueDate",
					"cac:AccountingSupplierParty": "Missing invoice accountingSupplierParty",
					"cac:AccountingCustomerParty": "Missing invoice accountingCustomerParty",
					root.monetaryTag:              "Missing invoice LegalMonetaryTotal",
				}[child]
			}
			add(root.kind, child, root.op, document, refused(message))
		}
	}

	// Written only when the child has a value.
	for _, parent := range []string{
		"cac:BuyersItemIdentification", "cac:SellersItemIdentification", "cac:StandardItemIdentification", "cac:PartyIdentification",
	} {
		add(parent, "cbc:ID", "write.invoice", invoiceChanged(func(map[string]any) {}), onlyWithValue())
	}
	add("cac:PartyName", "cbc:Name", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["accounting_supplier_party"] = jsonDocument(`{ "party": {} }`)
		document["accounting_customer_party"] = jsonDocument(`{ "party": {} }`)
	}), onlyWithValue())

	// Written with an empty value.
	add("cac:AdditionalDocumentReference", "cbc:ID", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["additional_document_references"] = jsonList(`[{ "document_type": "Terms" }]`)
	}), written("cbc:ID", ""))
	for _, c := range []struct{ parent, kind, op string }{
		{"cac:InvoiceLine", "Invoice", "write.invoice"},
		{"cac:CreditNoteLine", "CreditNote", "write.credit_note"},
		{"cac:DebitNoteLine", "DebitNote", "write.debit_note"},
	} {
		add(c.parent, "cbc:ID", c.op, lineWithout(c.kind, "id"), written("cbc:ID", ""))
	}

	// Written with the value the port gives one that is not set.
	for _, c := range []struct{ parent, kind, op string }{
		{"cac:InvoiceLine", "Invoice", "write.invoice"},
		{"cac:DebitNoteLine", "DebitNote", "write.debit_note"},
	} {
		add(c.parent, "cbc:LineExtensionAmount", c.op, lineWithout(c.kind, "line_extension_amount"), written("cbc:LineExtensionAmount", "0.00"))
	}
	add("cac:AllowanceCharge", "cbc:ChargeIndicator", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["allowance_charges"] = []any{jsonDocument(fmt.Sprintf(`{ "amount": 5, "tax_category": %s }`, taxCategoryJSON()))}
	}), written("cbc:ChargeIndicator", "false"))
	add("cac:AllowanceCharge", "cbc:Amount", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["allowance_charges"] = []any{jsonDocument(fmt.Sprintf(`{ "charge_indicator": true, "tax_category": %s }`, taxCategoryJSON()))}
	}), written("cbc:Amount", "0.00"))
	add("cac:LegalMonetaryTotal", "cbc:PayableAmount", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["legal_monetary_total"] = map[string]any{}
	}), written("cbc:PayableAmount", "0.00"))
	add("cac:RequestedMonetaryTotal", "cbc:PayableAmount", "write.debit_note", changedDocument("DebitNote", func(document map[string]any) {
		document["legal_monetary_total"] = map[string]any{}
	}), written("cbc:PayableAmount", "0.00"))
	add("cac:PaymentMeans", "cbc:PaymentMeansCode", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["payment_means"] = []any{map[string]any{}}
	}), written("cbc:PaymentMeansCode", "1"))
	add("cac:Price", "cbc:PriceAmount", "write.invoice", invoiceChanged(func(document map[string]any) {
		firstEntry(document, "invoice_lines")["price"] = map[string]any{}
	}), written("cbc:PriceAmount", "0"))

	// Refused: the schema requires the child and PHP writes the element without it.
	add("cac:AdditionalItemProperty", "cbc:Name", "write.invoice", invoiceChanged(func(document map[string]any) {
		objectAt(firstEntry(document, "invoice_lines"), "item")["additional_item_properties"] = jsonList(`[{ "value": "1" }]`)
	}), refused("Missing AdditionalItemProperty Name"))
	add("cac:AddressLine", "cbc:Line", "write.invoice", invoiceChanged(func(document map[string]any) {
		objectAt(document, "accounting_supplier_party", "party")["postal_address"] = jsonDocument(`{ "address_lines": [{}] }`)
	}), refused("Missing AddressLine Line"))
	add("cac:ClassifiedTaxCategory", "cac:TaxScheme", "write.invoice", invoiceChanged(func(document map[string]any) {
		objectAt(firstEntry(document, "invoice_lines"), "item")["classified_tax_category"] = jsonDocument(`{ "id": "S", "percent": 21 }`)
	}), refused("Missing taxcategory taxscheme"))
	for _, c := range []struct{ parent, key string }{
		{"cac:ContractDocumentReference", "contract_document_reference"},
		{"cac:DespatchDocumentReference", "despatch_document_reference"},
		{"cac:OriginatorDocumentReference", "originator_document_reference"},
		{"cac:ProjectReference", "project_reference"},
		{"cac:ReceiptDocumentReference", "receipt_document_reference"},
	} {
		add(c.parent, "cbc:ID", "write.invoice", invoiceChanged(func(document map[string]any) {
			document[c.key] = jsonDocument(`{ "id": null }`)
		}), refused("Missing "+strings.TrimPrefix(c.parent, "cac:")+" ID"))
	}
	add("cac:InvoiceDocumentReference", "cbc:ID", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["billing_reference"] = jsonDocument(`{ "invoice_document_reference": { "issue_date": "2026-01-01" } }`)
	}), refused("Missing invoicedocumentreference originalinvoiceid"))
	add("cac:InvoiceLine", "cac:Item", "write.invoice", lineWithout("Invoice", "item"), refused("Missing InvoiceLine Item"))
	add("cac:OrderLineReference", "cbc:LineID", "write.invoice", invoiceChanged(func(document map[string]any) {
		firstEntry(document, "invoice_lines")["order_line_reference"] = map[string]any{}
	}), refused("Missing OrderLineReference LineID"))
	add("cac:OrderReference", "cbc:ID", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["order_reference"] = jsonDocument(`{ "sales_order_id": "SO-1" }`)
	}), refused("Missing OrderReference ID"))
	add("cac:PartyTaxScheme", "cac:TaxScheme", "write.invoice", invoiceChanged(func(document map[string]any) {
		objectAt(document, "accounting_supplier_party", "party")["party_tax_scheme"] = jsonDocument(`{ "company_id": "BE0123456789" }`)
	}), refused("Missing TaxScheme"))
	add("cac:TaxCategory", "cac:TaxScheme", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["tax_total"] = jsonDocument(`{
			"tax_amount": 21,
			"tax_sub_totals": [{ "taxable_amount": 100, "tax_amount": 21, "tax_category": { "id": "S" } }]
		}`)
	}), refused("Missing taxcategory taxscheme"))
	add("cac:TaxSubtotal", "cbc:TaxAmount", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["tax_total"] = jsonDocument(fmt.Sprintf(`{
			"tax_amount": 21,
			"tax_sub_totals": [{ "taxable_amount": 100, "tax_category": %s }]
		}`, taxCategoryJSON()))
	}), refused("Missing taxsubtotal taxamount"))
	add("cac:TaxSubtotal", "cac:TaxCategory", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["tax_total"] = jsonDocument(`{
			"tax_amount": 21,
			"tax_sub_totals": [{ "taxable_amount": 100, "tax_amount": 21 }]
		}`)
	}), refused("Missing taxsubtotal taxcategory"))
	add("cac:TaxTotal", "cbc:TaxAmount", "write.invoice", invoiceChanged(func(document map[string]any) {
		document["tax_total"] = map[string]any{}
	}), refused("Missing taxtotal taxamount"))
	return cases
}

// holdsChild gives whether the element `parent` holds `child`: as `<child/>` when `text` is empty,
// and otherwise as the one that ends with `text` in it. The port writes one element a line, a space
// deeper than its parent.
func holdsChild(xml, parent, child, text string) bool {
	lines := strings.Split(xml, "\n")
	start := -1
	for i, line := range lines {
		if strings.HasSuffix(strings.TrimRight(line, " \t"), "<"+parent+">") {
			start = i
			break
		}
	}
	if start < 0 {
		return false
	}
	indent := func(line string) int { return len(line) - len(strings.TrimLeft(line, " \t")) }
	for _, line := range lines[start+1:] {
		if indent(line) <= indent(lines[start]) {
			break
		}
		line = strings.TrimSpace(line)
		if text == "" && line == "<"+child+"/>" {
			return true
		}
		if strings.HasPrefix(line, "<"+child) && strings.HasSuffix(line, ">"+text+"</"+child+">") {
			return true
		}
	}
	return false
}

func TestEveryRequiredChildIsRefusedOrWritten(t *testing.T) {
	cases := requiredChildCases()
	// The cases are the table: every required child of every element once.
	covered := map[string]bool{}
	for _, c := range cases {
		key := c.parent + " " + c.child
		if covered[key] {
			t.Fatalf("%s has two cases", key)
		}
		covered[key] = true
	}
	for _, row := range requiredChildren {
		for _, child := range row.children {
			if !covered[row.parent+" "+child] {
				t.Fatalf("%s without %s has no case", row.parent, child)
			}
		}
	}

	var wrong []string
	for _, c := range cases {
		xml, err := writeGenerated(t, map[string]any{"op": c.op, "input": map[string]any{"document": c.document}})
		switch {
		case c.refused != "" && err != nil && strings.HasSuffix(err.Error(), c.refused):
		case c.written && err == nil && holdsChild(xml, c.parent, c.child, c.text):
		case c.onlyWithValue && err == nil && !strings.Contains(xml, "<"+c.parent):
		case err != nil:
			wrong = append(wrong, fmt.Sprintf("%s without %s: refused: %v", c.parent, c.child, err))
		default:
			shown := strings.Split(xml, "\n")
			first := 0
			for first < len(shown) && !strings.Contains(shown[first], "<"+c.parent) {
				first++
			}
			if first+14 < len(shown) {
				shown = shown[first : first+14]
			}
			wrong = append(wrong, fmt.Sprintf("%s without %s: %s", c.parent, c.child, strings.Join(shown, " / ")))
		}
	}
	if len(wrong) > 0 {
		t.Fatalf("%s", strings.Join(wrong, "\n"))
	}
}
