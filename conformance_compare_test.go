package ublinvoice_test

// What the port writes and reads, compared with what PHP writes and reads: the same comparison as the
// Rust port makes, so that the two ports agree on every fixture.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// residualDifferences gives the lines of PHP's document that differ from the port's, line by line,
// after what the port does on purpose is taken out of PHP's document:
//   - the document references in the order of the schemas (PHP writes despatch after contract);
//   - a DebitNote's buyer reference, originator reference and project reference, which the schema has no
//     place for and the port leaves out;
//   - the account of a payment mandate (the port writes cac:PayerFinancialAccount);
//   - on a credit note line and a debit note line the tax total after the allowances and charges;
//   - cbc:DurationMeasure, the days between the dates in the port;
//   - the classified tax category's exemption reason, written when it is set;
//   - the currency of the payment terms amount, the currency of the call in the port;
//   - the children of the root in another order.
func residualDifferences(php, port string) [][2]string {
	php = decodeHighReferences(php)
	php = dropSchemaLessReferences(php)
	php = renameMandateAccount(php)
	php = classifiedReasonsAsPHP(php)
	php = moveLineTaxTotalUp(php)
	php = paymentTermsCurrency(php)
	port = paymentTermsCurrency(port)
	port = classifiedReasonsAsPHP(port)
	return pairedLines(joinLines(rootChildrenByTag(php)), joinLines(rootChildrenByTag(port)))
}

// pairedLines gives the pairs of lines that differ; a missing line is the empty string.
func pairedLines(php, port string) [][2]string {
	var differences [][2]string
	left, right := splitLines(php), splitLines(port)
	count := max(len(left), len(right))
	for i := range count {
		var a, b string
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		if a != b && !(strings.Contains(a, "<cbc:DurationMeasure") && strings.Contains(b, "<cbc:DurationMeasure")) {
			differences = append(differences, [2]string{a, b})
		}
	}
	return differences
}

func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func joinLines(lines []string) string { return strings.Join(lines, "\n") }

// decodeHighReferences writes the characters above U+007F that PHP writes as references in attributes.
func decodeHighReferences(xml string) string {
	var out strings.Builder
	copied := 0
	for position := 0; position < len(xml); {
		offset := strings.Index(xml[position:], "&#")
		if offset < 0 {
			break
		}
		start := position + offset
		digitsStart := start + 2
		base := 10
		if digitsStart < len(xml) && xml[digitsStart] == 'x' {
			base, digitsStart = 16, digitsStart+1
		}
		end := strings.IndexByte(xml[digitsStart:], ';')
		if end < 0 {
			break
		}
		digits := xml[digitsStart : digitsStart+end]
		code, err := strconv.ParseUint(digits, base, 32)
		if err == nil && code > 0x7F {
			out.WriteString(xml[copied:start])
			out.WriteRune(rune(code))
			copied = digitsStart + end + 1
		}
		position = digitsStart + end
	}
	out.WriteString(xml[copied:])
	return out.String()
}

// dropSchemaLessReferences takes the references out of PHP's document that the schema of a debit note
// or of a credit note has no place for, and the buyer reference of a debit note.
func dropSchemaLessReferences(xml string) string {
	var dropped []string
	switch {
	case strings.Contains(xml, "<DebitNote"):
		dropped = []string{"cac:OriginatorDocumentReference", "cac:ProjectReference"}
	case strings.Contains(xml, "<CreditNote"):
		dropped = []string{"cac:ProjectReference"}
	default:
		return xml
	}
	var kept []string
	skipping := ""
	for _, line := range splitLines(xml) {
		if skipping != "" {
			if line == skipping {
				skipping = ""
			}
			continue
		}
		tag := strings.TrimLeft(line, " ")
		tag = strings.TrimPrefix(tag, "<")
		isDropped := false
		for _, name := range dropped {
			if strings.HasPrefix(tag, name) {
				isDropped = true
			}
		}
		if isDropped {
			if !strings.HasSuffix(line, "/>") {
				skipping = " </" + tag[:strings.IndexAny(tag, " >")] + ">"
			}
			continue
		}
		if strings.Contains(xml, "<DebitNote") && strings.HasPrefix(line, " <cbc:BuyerReference") && strings.HasSuffix(line, "</cbc:BuyerReference>") {
			continue
		}
		kept = append(kept, line)
	}
	return joinLines(kept)
}

// renameMandateAccount names the account of a payment mandate in PHP's document as the schema does.
func renameMandateAccount(xml string) string {
	if !strings.Contains(xml, "<cac:PaymentMandate") {
		return xml
	}
	var lines []string
	open := -1
	for _, line := range splitLines(xml) {
		leading := len(line) - len(strings.TrimLeft(line, " "))
		trimmed := strings.TrimLeft(line, " ")
		starts := open < 0 && strings.HasPrefix(trimmed, "<cac:PaymentMandate")
		if starts || open >= 0 {
			line = strings.ReplaceAll(line, "cac:PayeeFinancialAccount", "cac:PayerFinancialAccount")
		}
		if starts {
			if strings.HasSuffix(line, "/>") {
				open = -1
			} else {
				open = leading
			}
		} else if open == leading && strings.HasPrefix(trimmed, "</cac:PaymentMandate>") {
			open = -1
		}
		lines = append(lines, line)
	}
	return joinLines(lines)
}

// classifiedReasonsAsPHP leaves the exemption reason out everywhere but under a code: the port writes
// a reason when it has one and nothing when it has none; PHP writes one only under a code.
func classifiedReasonsAsPHP(xml string) string {
	var kept []string
	open := -1
	hasCode := false
	for _, line := range splitLines(xml) {
		leading := len(line) - len(strings.TrimLeft(line, " "))
		trimmed := strings.TrimLeft(line, " ")
		drop := false
		if open >= 0 {
			if leading == open && strings.HasPrefix(trimmed, "</cac:ClassifiedTaxCategory>") {
				open = -1
			} else {
				hasCode = hasCode || strings.HasPrefix(trimmed, "<cbc:TaxExemptionReasonCode")
				if trimmed == "<cbc:TaxExemptionReason/>" || (!hasCode && strings.HasPrefix(trimmed, "<cbc:TaxExemptionReason>")) {
					drop = true
				}
			}
		} else if strings.HasPrefix(trimmed, "<cac:ClassifiedTaxCategory") {
			open, hasCode = leading, false
		}
		if !drop {
			kept = append(kept, line)
		}
	}
	return joinLines(kept)
}

// paymentTermsCurrency leaves the currency of the payment terms amount out: the port writes the
// currency of the call, PHP always EUR.
func paymentTermsCurrency(xml string) string {
	var lines []string
	inTerms := false
	for _, line := range splitLines(xml) {
		trimmed := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trimmed, "<cac:PaymentTerms") {
			inTerms = true
		} else if strings.HasPrefix(trimmed, "</cac:PaymentTerms>") {
			inTerms = false
		}
		if inTerms && strings.HasPrefix(trimmed, "<cbc:Amount ") {
			if from := strings.Index(line, `currencyID="`); from >= 0 {
				from += len(`currencyID="`)
				if to := strings.IndexByte(line[from:], '"'); to >= 0 {
					line = line[:from] + "X" + line[from+to:]
				}
			}
		}
		lines = append(lines, line)
	}
	return joinLines(lines)
}

// moveLineTaxTotalUp puts the tax total of a credit note line or of a debit note line of PHP's
// document before its allowances and charges, as the schema has it and the port writes it.
func moveLineTaxTotalUp(xml string) string {
	lines := splitLines(xml)
	for index := 0; index < len(lines); index++ {
		closes := lines[index] == " </cac:CreditNoteLine>" || lines[index] == " </cac:DebitNoteLine>"
		if !closes {
			continue
		}
		start := 0
		for earlier := index - 1; earlier >= 0; earlier-- {
			if strings.HasPrefix(lines[earlier], " <cac:") {
				start = earlier
				break
			}
		}
		allowance, total := -1, -1
		for later := start + 1; later < index; later++ {
			if allowance < 0 && lines[later] == "  <cac:AllowanceCharge>" {
				allowance = later
			}
			if allowance >= 0 && total < 0 && lines[later] == "  <cac:TaxTotal>" {
				total = later
			}
		}
		if allowance >= 0 && total >= 0 {
			totalEnd := index
			for later := total + 1; later < index; later++ {
				if lines[later] == "  </cac:TaxTotal>" {
					totalEnd = later + 1
					break
				}
			}
			block := append([]string(nil), lines[total:totalEnd]...)
			without := append(append([]string(nil), lines[:total]...), lines[totalEnd:]...)
			lines = append(append(append([]string(nil), without[:allowance]...), block...), without[allowance:]...)
		}
	}
	return joinLines(lines)
}

// rootChildrenByTag gives the document with the children of its root sorted by tag: PHP writes the
// references in another order than the port.
func rootChildrenByTag(xml string) []string {
	lines := splitLines(xml)
	var outside []string
	type block struct{ tag, text string }
	var blocks []block
	var current *block
	for index, line := range lines {
		opensChild := strings.HasPrefix(line, " <")
		if opensChild || index == 0 || index+1 == len(lines) {
			if current != nil {
				blocks = append(blocks, *current)
				current = nil
			}
			if opensChild {
				tag := strings.TrimPrefix(strings.TrimLeft(line, " "), "<")
				tag = strings.FieldsFunc(tag, func(r rune) bool { return r == ' ' || r == '>' })[0]
				current = &block{tag: tag, text: line}
			} else {
				outside = append(outside, line)
			}
		} else if current != nil {
			current.text += "\n" + line
		} else {
			outside = append(outside, line)
		}
	}
	if current != nil {
		blocks = append(blocks, *current)
	}
	sort.SliceStable(blocks, func(i, j int) bool { return blocks[i].tag < blocks[j].tag })
	for _, b := range blocks {
		outside = append(outside, splitLines(b.text)...)
	}
	return outside
}

// numberOnly reports whether two lines differ in nothing but a number.
func numberOnly(php, port string) bool {
	phpHead, phpNumber, phpTail, ok := splitNumberLine(php)
	if !ok {
		return false
	}
	portHead, portNumber, portTail, ok := splitNumberLine(port)
	return ok && phpHead == portHead && phpTail == portTail && phpNumber != portNumber &&
		numeric(phpNumber) && numeric(portNumber)
}

func splitNumberLine(line string) (head, number, tail string, ok bool) {
	open := strings.IndexByte(line, '>')
	if open < 0 {
		return "", "", "", false
	}
	close := strings.LastIndex(line[open:], "</")
	if close < 0 {
		return "", "", "", false
	}
	close += open
	return line[:open+1], line[open+1 : close], line[close:], true
}

func numeric(text string) bool {
	digit := false
	for i := 0; i < len(text); i++ {
		b := text[i]
		if b >= '0' && b <= '9' {
			digit = true
		} else if b != '.' && b != '-' && b != 'E' && b != '+' {
			return false
		}
	}
	return digit
}

// firstDifference describes the first line of PHP's document that differs from the port's.
func firstDifference(php, port string) string {
	differences := residualDifferences(php, port)
	if len(differences) == 0 {
		return fmt.Sprintf("PHP has %d lines, the port has %d", len(splitLines(php)), len(splitLines(port)))
	}
	return fmt.Sprintf("PHP %s | the port %s", short(differences[0][0]), short(differences[0][1]))
}

func short(line string) string {
	runes := []rune(line)
	if len(runes) > 90 {
		return string(runes[:90]) + "…"
	}
	return line
}

// sameXML reports whether PHP's document and the port's are the same once what the port does on
// purpose is taken out.
func sameXML(php, port string) bool { return len(residualDifferences(php, port)) == 0 }

// headerView holds the header fields of a document of any kind, for the dump.
type headerView struct {
	ublVersionID, customizationID, profileID, id     *string
	copyIndicator                                    *bool
	issueDate, issueTime, dueDate, taxPointDate      *time.Time
	typeCode                                         *int
	note, documentCurrencyCode, taxCurrencyCode      *string
	accountingCostCode, buyerReference               *string
	invoicePeriod                                    *ublinvoice.InvoicePeriod
	orderReference                                   *ublinvoice.OrderReference
	billingReference                                 *ublinvoice.BillingReference
	contract, despatch, receipt, originator, project *string
	additionalDocumentReferences                     []*ublinvoice.AdditionalDocumentReference
	supplier, customer                               *ublinvoice.AccountingParty
	payee                                            *ublinvoice.PayeeParty
	delivery                                         *ublinvoice.Delivery
	paymentMeans                                     []*ublinvoice.PaymentMeans
	paymentTerms                                     *ublinvoice.PaymentTerms
	allowanceCharges                                 []*ublinvoice.AllowanceCharge
	taxTotal                                         *ublinvoice.TaxTotal
	legalMonetaryTotal                               *ublinvoice.LegalMonetaryTotal
	lines                                            []lineView
}

// lineView holds the fields of a line of any kind.
type lineView struct {
	id, note, unitCode, unitCodeListID *string
	quantity, lineExtensionAmount      *ublinvoice.Decimal
	accountingCostCode, accountingCost *string
	invoicePeriod                      *ublinvoice.InvoicePeriod
	orderLineReference                 *ublinvoice.OrderLineReference
	allowanceCharges                   []*ublinvoice.AllowanceCharge
	taxTotal                           *ublinvoice.TaxTotal
	item                               *ublinvoice.Item
	price                              *ublinvoice.Price
}

func lineOf(id, note, unitCode, unitCodeListID *string, quantity, lineExtensionAmount *ublinvoice.Decimal,
	accountingCostCode, accountingCost *string, invoicePeriod *ublinvoice.InvoicePeriod,
	orderLineReference *ublinvoice.OrderLineReference, allowanceCharges []*ublinvoice.AllowanceCharge,
	taxTotal *ublinvoice.TaxTotal, item *ublinvoice.Item, price *ublinvoice.Price) lineView {
	return lineView{id, note, unitCode, unitCodeListID, quantity, lineExtensionAmount, accountingCostCode,
		accountingCost, invoicePeriod, orderLineReference, allowanceCharges, taxTotal, item, price}
}

// view gives the header and the lines of a document of any kind.
func view(document *ublinvoice.Document) headerView {
	switch document.Kind {
	case ublinvoice.DocumentInvoice:
		inv := document.Invoice
		h := headerView{
			ublVersionID: inv.UBLVersionID, customizationID: inv.CustomizationID, profileID: inv.ProfileID, id: inv.ID,
			copyIndicator: inv.CopyIndicator, issueDate: inv.IssueDate, issueTime: inv.IssueTime, dueDate: inv.DueDate,
			taxPointDate: inv.TaxPointDate, typeCode: inv.InvoiceTypeCode, note: inv.Note,
			documentCurrencyCode: inv.DocumentCurrencyCode, taxCurrencyCode: inv.TaxCurrencyCode,
			accountingCostCode: inv.AccountingCostCode, buyerReference: inv.BuyerReference, invoicePeriod: inv.InvoicePeriod,
			orderReference: inv.OrderReference, billingReference: inv.BillingReference,
			additionalDocumentReferences: inv.AdditionalDocumentReferences, supplier: inv.AccountingSupplierParty,
			customer: inv.AccountingCustomerParty, payee: inv.PayeeParty, delivery: inv.Delivery,
			paymentMeans: inv.PaymentMeans, paymentTerms: inv.PaymentTerms, allowanceCharges: inv.AllowanceCharges,
			taxTotal: inv.TaxTotal, legalMonetaryTotal: inv.LegalMonetaryTotal,
		}
		h.contract, h.despatch, h.receipt, h.originator, h.project = refID(inv.ContractDocumentReference),
			refID(inv.DespatchDocumentReference), refID(inv.ReceiptDocumentReference),
			refID(inv.OriginatorDocumentReference), refID(inv.ProjectReference)
		for _, line := range inv.InvoiceLines {
			h.lines = append(h.lines, lineOf(line.ID, line.Note, line.UnitCode, line.UnitCodeListID, line.InvoicedQuantity,
				line.LineExtensionAmount, line.AccountingCostCode, line.AccountingCost, line.InvoicePeriod,
				line.OrderLineReference, line.AllowanceCharges, line.TaxTotal, line.Item, line.Price))
		}
		return h
	case ublinvoice.DocumentCreditNote:
		note := document.CreditNote
		h := headerView{
			ublVersionID: note.UBLVersionID, customizationID: note.CustomizationID, profileID: note.ProfileID, id: note.ID,
			copyIndicator: note.CopyIndicator, issueDate: note.IssueDate, issueTime: note.IssueTime, dueDate: note.DueDate,
			taxPointDate: note.TaxPointDate, typeCode: note.CreditNoteTypeCode, note: note.Note,
			documentCurrencyCode: note.DocumentCurrencyCode, taxCurrencyCode: note.TaxCurrencyCode,
			accountingCostCode: note.AccountingCostCode, buyerReference: note.BuyerReference, invoicePeriod: note.InvoicePeriod,
			orderReference: note.OrderReference, billingReference: note.BillingReference,
			additionalDocumentReferences: note.AdditionalDocumentReferences, supplier: note.AccountingSupplierParty,
			customer: note.AccountingCustomerParty, payee: note.PayeeParty, delivery: note.Delivery,
			paymentMeans: note.PaymentMeans, paymentTerms: note.PaymentTerms, allowanceCharges: note.AllowanceCharges,
			taxTotal: note.TaxTotal, legalMonetaryTotal: note.LegalMonetaryTotal,
		}
		h.contract, h.despatch, h.receipt, h.originator, h.project = refID(note.ContractDocumentReference),
			refID(note.DespatchDocumentReference), refID(note.ReceiptDocumentReference),
			refID(note.OriginatorDocumentReference), refID(note.ProjectReference)
		for _, line := range note.CreditNoteLines {
			h.lines = append(h.lines, lineOf(line.ID, line.Note, line.UnitCode, line.UnitCodeListID, line.CreditedQuantity,
				line.LineExtensionAmount, line.AccountingCostCode, line.AccountingCost, line.InvoicePeriod,
				line.OrderLineReference, line.AllowanceCharges, line.TaxTotal, line.Item, line.Price))
		}
		return h
	default:
		note := document.DebitNote
		h := headerView{
			ublVersionID: note.UBLVersionID, customizationID: note.CustomizationID, profileID: note.ProfileID, id: note.ID,
			copyIndicator: note.CopyIndicator, issueDate: note.IssueDate, issueTime: note.IssueTime, dueDate: note.DueDate,
			taxPointDate: note.TaxPointDate, typeCode: note.DebitNoteTypeCode, note: note.Note,
			documentCurrencyCode: note.DocumentCurrencyCode, taxCurrencyCode: note.TaxCurrencyCode,
			accountingCostCode: note.AccountingCostCode, buyerReference: note.BuyerReference, invoicePeriod: note.InvoicePeriod,
			orderReference: note.OrderReference, billingReference: note.BillingReference,
			additionalDocumentReferences: note.AdditionalDocumentReferences, supplier: note.AccountingSupplierParty,
			customer: note.AccountingCustomerParty, payee: note.PayeeParty, delivery: note.Delivery,
			paymentMeans: note.PaymentMeans, paymentTerms: note.PaymentTerms, allowanceCharges: note.AllowanceCharges,
			taxTotal: note.TaxTotal, legalMonetaryTotal: note.LegalMonetaryTotal,
		}
		h.contract, h.despatch, h.receipt, h.originator, h.project = refID(note.ContractDocumentReference),
			refID(note.DespatchDocumentReference), refID(note.ReceiptDocumentReference),
			refID(note.OriginatorDocumentReference), refID(note.ProjectReference)
		for _, line := range note.DebitNoteLines {
			h.lines = append(h.lines, lineOf(line.ID, line.Note, line.UnitCode, line.UnitCodeListID, line.DebitedQuantity,
				line.LineExtensionAmount, line.AccountingCostCode, line.AccountingCost, line.InvoicePeriod,
				line.OrderLineReference, line.AllowanceCharges, line.TaxTotal, line.Item, line.Price))
		}
		return h
	}
}

// refID gives the ID of a document reference of any kind, or nothing.
func refID(reference any) *string {
	switch v := reference.(type) {
	case *ublinvoice.ContractDocumentReference:
		if v != nil {
			return v.ID
		}
	case *ublinvoice.DespatchDocumentReference:
		if v != nil {
			return v.ID
		}
	case *ublinvoice.ReceiptDocumentReference:
		if v != nil {
			return v.ID
		}
	case *ublinvoice.OriginatorDocumentReference:
		if v != nil {
			return v.ID
		}
	case *ublinvoice.ProjectReference:
		if v != nil {
			return v.ID
		}
	}
	return nil
}

// dumpDocument gives what the port read, in the shape of PHP's dumpDocument().
func dumpDocument(document *ublinvoice.Document) map[string]any {
	h := view(document)
	obj := map[string]any{
		"kind":                           document.Kind.String(),
		"ubl_version_id":                 S(h.ublVersionID),
		"customization_id":               S(h.customizationID),
		"profile_id":                     S(h.profileID),
		"id":                             S(h.id),
		"copy_indicator":                 h.copyIndicator,
		"issue_date":                     D(h.issueDate),
		"issue_time":                     nil,
		"due_date":                       D(h.dueDate),
		"invoice_type_code":              I(h.typeCode),
		"note":                           S(h.note),
		"tax_point_date":                 D(h.taxPointDate),
		"document_currency_code":         S(h.documentCurrencyCode),
		"tax_currency_code":              S(h.taxCurrencyCode),
		"accounting_cost_code":           S(h.accountingCostCode),
		"buyer_reference":                S(h.buyerReference),
		"invoice_period":                 nil,
		"order_reference":                nil,
		"billing_reference":              nil,
		"contract_document_reference":    S(h.contract),
		"despatch_document_reference":    S(h.despatch),
		"receipt_document_reference":     S(h.receipt),
		"originator_document_reference":  S(h.originator),
		"project_reference":              S(h.project),
		"additional_document_references": []any{},
		"accounting_supplier_party":      nil,
		"accounting_customer_party":      nil,
		"payee_party":                    nil,
		"delivery":                       nil,
		"payment_means":                  []any{},
		"payment_terms":                  nil,
		"allowance_charges":              []any{},
		"tax_total":                      nil,
		"legal_monetary_total":           nil,
		"lines":                          []any{},
	}
	if h.issueTime != nil {
		obj["issue_time"] = h.issueTime.Format("15:04:05")
	}
	if h.invoicePeriod != nil {
		obj["invoice_period"] = dumpPeriod(h.invoicePeriod)
	}
	if h.orderReference != nil {
		obj["order_reference"] = map[string]any{
			"id": S(h.orderReference.ID), "sales_order_id": S(h.orderReference.SalesOrderID), "issue_date": D(h.orderReference.IssueDate),
		}
	}
	if h.billingReference != nil {
		reference := map[string]any{"invoice_document_reference": nil}
		if referenced := h.billingReference.InvoiceDocumentReference; referenced != nil {
			reference["invoice_document_reference"] = map[string]any{
				"original_invoice_id": S(referenced.OriginalInvoiceID), "issue_date": D(referenced.IssueDate),
			}
		}
		obj["billing_reference"] = reference
	}
	references := []any{}
	for _, reference := range h.additionalDocumentReferences {
		item := map[string]any{
			"id": S(reference.ID), "document_type_code": S(reference.DocumentTypeCode),
			"document_type": S(reference.DocumentType), "document_description": S(reference.DocumentDescription),
			"attachment": nil,
		}
		if attachment := reference.Attachment; attachment != nil {
			item["attachment"] = map[string]any{
				"base64_content": S(attachment.Base64Content), "file_name": S(attachment.FileName),
				"mime_type": S(attachment.MimeType), "external_reference": S(attachment.ExternalReference),
			}
		}
		references = append(references, item)
	}
	obj["additional_document_references"] = references
	if h.supplier != nil {
		obj["accounting_supplier_party"] = dumpAccountingParty(h.supplier)
	}
	if h.customer != nil {
		obj["accounting_customer_party"] = dumpAccountingParty(h.customer)
	}
	if h.payee != nil {
		obj["payee_party"] = map[string]any{
			"party_identification_id":              S(h.payee.PartyIdentificationID),
			"party_identification_scheme_id":       S(h.payee.PartyIdentificationSchemeID),
			"party_name":                           S(h.payee.PartyName),
			"party_legal_entity_company_id":        S(h.payee.PartyLegalEntityCompanyID),
			"party_legal_entity_company_scheme_id": S(h.payee.PartyLegalEntityCompanySchemeID),
		}
	}
	if h.delivery != nil {
		obj["delivery"] = map[string]any{
			"actual_delivery_date":         D(h.delivery.ActualDeliveryDate),
			"delivery_location_is_address": h.delivery.DeliveryLocation != nil,
			"delivery_party_is_party":      h.delivery.DeliveryParty != nil,
		}
	}
	means := []any{}
	for _, mean := range h.paymentMeans {
		item := map[string]any{
			"payment_means_code": S(mean.PaymentMeansCode), "payment_due_date": D(mean.PaymentDueDate),
			"instruction_id": S(mean.InstructionID), "instruction_note": S(mean.InstructionNote),
			"payment_id": S(mean.PaymentID), "payee_financial_account": nil, "payment_mandate": nil,
		}
		if account := mean.PayeeFinancialAccount; account != nil {
			var branch *string
			if account.FinancialInstitutionBranch != nil {
				branch = account.FinancialInstitutionBranch.ID
			}
			item["payee_financial_account"] = map[string]any{
				"id": S(account.ID), "name": S(account.Name), "financial_institution_branch_id": S(branch),
			}
		}
		if mandate := mean.PaymentMandate; mandate != nil {
			var account *string
			if mandate.PayeeFinancialAccount != nil {
				account = mandate.PayeeFinancialAccount.ID
			}
			item["payment_mandate"] = map[string]any{"id": S(mandate.ID), "payee_financial_account_id": S(account)}
		}
		means = append(means, item)
	}
	obj["payment_means"] = means
	if h.paymentTerms != nil {
		period := any(nil)
		if h.paymentTerms.SettlementPeriod != nil {
			period = map[string]any{
				"start_date": D(h.paymentTerms.SettlementPeriod.StartDate), "end_date": D(h.paymentTerms.SettlementPeriod.EndDate),
			}
		}
		obj["payment_terms"] = map[string]any{
			"note": S(h.paymentTerms.Note), "settlement_discount_percent": N(h.paymentTerms.SettlementDiscountPercent),
			"amount": N(h.paymentTerms.Amount), "settlement_period": period,
		}
	}
	charges := []any{}
	for _, charge := range h.allowanceCharges {
		charges = append(charges, dumpAllowanceCharge(charge))
	}
	obj["allowance_charges"] = charges
	if h.taxTotal != nil {
		obj["tax_total"] = dumpTaxTotal(h.taxTotal)
	}
	if h.legalMonetaryTotal != nil {
		t := h.legalMonetaryTotal
		obj["legal_monetary_total"] = map[string]any{
			"line_extension_amount": N(t.LineExtensionAmount), "tax_exclusive_amount": N(t.TaxExclusiveAmount),
			"tax_inclusive_amount": N(t.TaxInclusiveAmount), "allowance_total_amount": N(t.AllowanceTotalAmount),
			"charge_total_amount": N(t.ChargeTotalAmount), "prepaid_amount": N(t.PrepaidAmount),
			"payable_rounding_amount": N(t.PayableRoundingAmount), "payable_amount": N(t.PayableAmount),
		}
	}
	lines := []any{}
	for _, line := range h.lines {
		lines = append(lines, dumpLine(line))
	}
	obj["lines"] = lines
	return obj
}

// S gives the text, or nothing when the element is not set.
func S(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// I gives the whole number, or nothing when it is not set.
func I(p *int) any {
	if p == nil {
		return nil
	}
	return json.Number(strconv.Itoa(*p))
}

// D gives the date as YYYY-MM-DD, or nothing.
func D(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format("2006-01-02")
}

// N gives the number by its digits, or nothing.
func N(d *ublinvoice.Decimal) any {
	if d == nil {
		return nil
	}
	return json.Number(d.String())
}

func dumpPeriod(period *ublinvoice.InvoicePeriod) map[string]any {
	var code any
	if period.DescriptionCode != nil {
		code = *period.DescriptionCode
	}
	return map[string]any{"start_date": D(period.StartDate), "end_date": D(period.EndDate), "description_code": code}
}

func dumpAccountingParty(party *ublinvoice.AccountingParty) map[string]any {
	obj := map[string]any{
		"supplier_assigned_account_id": S(party.SupplierAssignedAccountID), "party": nil, "accounting_contact": nil,
	}
	if party.Party != nil {
		obj["party"] = dumpParty(party.Party)
	}
	if party.AccountingContact != nil {
		obj["accounting_contact"] = dumpContact(party.AccountingContact)
	}
	return obj
}

func dumpParty(party *ublinvoice.Party) map[string]any {
	obj := map[string]any{
		"endpoint_id": S(party.EndpointID), "endpoint_id_scheme_id": S(party.EndpointIDSchemeID),
		"party_identification_id":          S(party.PartyIdentificationID),
		"party_identification_scheme_id":   S(party.PartyIdentificationSchemeID),
		"party_identification_scheme_name": S(party.PartyIdentificationSchemeName),
		"name":                             S(party.Name), "postal_address": nil, "physical_location": nil, "party_tax_scheme": nil,
		"legal_entity": nil, "contact": nil,
	}
	if party.PostalAddress != nil {
		obj["postal_address"] = dumpAddress(party.PostalAddress)
	}
	if party.PhysicalLocation != nil {
		obj["physical_location"] = dumpAddress(party.PhysicalLocation)
	}
	if scheme := party.PartyTaxScheme; scheme != nil {
		taxScheme := any(nil)
		if scheme.TaxScheme != nil {
			taxScheme = dumpTaxScheme(scheme.TaxScheme)
		}
		obj["party_tax_scheme"] = map[string]any{
			"registration_name": S(scheme.RegistrationName), "company_id": S(scheme.CompanyID), "tax_scheme": taxScheme,
		}
	}
	if entity := party.LegalEntity; entity != nil {
		var attributes any
		if len(entity.CompanyIDAttributes) > 0 {
			list := map[string]any{}
			for _, attr := range entity.CompanyIDAttributes {
				list[attr.Name] = attr.Value
			}
			attributes = list
		}
		obj["legal_entity"] = map[string]any{
			"registration_name": S(entity.RegistrationName), "company_id": S(entity.CompanyID), "company_id_attributes": attributes,
		}
	}
	if party.Contact != nil {
		obj["contact"] = dumpContact(party.Contact)
	}
	return obj
}

func dumpAddress(address *ublinvoice.Address) map[string]any {
	lines := []any{}
	for _, line := range address.AddressLines {
		lines = append(lines, S(line.Line))
	}
	country := any(nil)
	if address.Country != nil {
		country = map[string]any{"identification_code": S(address.Country.IdentificationCode), "list_id": S(address.Country.ListID)}
	}
	return map[string]any{
		"street_name": S(address.StreetName), "additional_street_name": S(address.AdditionalStreetName),
		"building_number": S(address.BuildingNumber), "city_name": S(address.CityName),
		"postal_zone": S(address.PostalZone), "country_subentity": S(address.CountrySubentity),
		"address_lines": lines, "country": country,
	}
}

// dumpContact reads no ID, as PHP's reader does.
func dumpContact(contact *ublinvoice.Contact) map[string]any {
	return map[string]any{
		"id": nil, "name": S(contact.Name), "telephone": S(contact.Telephone), "telefax": S(contact.Telefax),
		"electronic_mail": S(contact.ElectronicMail),
	}
}

func dumpTaxScheme(scheme *ublinvoice.TaxScheme) map[string]any {
	return map[string]any{
		"id": S(scheme.ID), "name": S(scheme.Name), "tax_type_code": S(scheme.TaxTypeCode), "currency_code": S(scheme.CurrencyCode),
	}
}

func dumpTaxCategory(category *ublinvoice.TaxCategory) map[string]any {
	scheme := any(nil)
	if category.TaxScheme != nil {
		scheme = dumpTaxScheme(category.TaxScheme)
	}
	return map[string]any{
		// PHP's `getId()` derives "S" or "Z" from the percent where the ID is empty: the port's EffectiveID.
		"id": S(category.EffectiveID()), "name": S(category.Name), "percent": N(category.Percent),
		"tax_exemption_reason": S(category.TaxExemptionReason), "tax_exemption_reason_code": S(category.TaxExemptionReasonCode),
		"tax_scheme": scheme,
	}
}

func dumpAllowanceCharge(charge *ublinvoice.AllowanceCharge) map[string]any {
	// A reason code that is a whole number is a number, as PHP reads it.
	code := S(charge.AllowanceChargeReasonCode)
	if charge.AllowanceChargeReasonCode != nil {
		if n, err := strconv.Atoi(strings.Trim(*charge.AllowanceChargeReasonCode, " \t\n\r")); err == nil {
			code = n
		}
	}
	category := any(nil)
	if charge.TaxCategory != nil {
		category = dumpTaxCategory(charge.TaxCategory)
	}
	return map[string]any{
		"charge_indicator": charge.ChargeIndicator, "allowance_charge_reason_code": code,
		"allowance_charge_reason": S(charge.AllowanceChargeReason), "multiplier_factor_numeric": N(charge.MultiplierFactorNumeric),
		"base_amount": N(charge.BaseAmount), "amount": N(charge.Amount), "tax_category": category,
	}
}

func dumpTaxTotal(total *ublinvoice.TaxTotal) map[string]any {
	subtotals := []any{}
	for _, subtotal := range total.TaxSubTotals {
		category := any(nil)
		if subtotal.TaxCategory != nil {
			category = dumpTaxCategory(subtotal.TaxCategory)
		}
		subtotals = append(subtotals, map[string]any{
			"taxable_amount": N(subtotal.TaxableAmount), "tax_amount": N(subtotal.TaxAmount),
			"percent": N(subtotal.Percent), "tax_category": category,
		})
	}
	return map[string]any{"tax_amount": N(total.TaxAmount), "tax_sub_totals": subtotals}
}

func dumpLine(line lineView) map[string]any {
	obj := map[string]any{
		"id": S(line.id), "note": S(line.note), "quantity": N(line.quantity), "unit_code": S(line.unitCode),
		"unit_code_list_id": S(line.unitCodeListID), "line_extension_amount": N(line.lineExtensionAmount),
		"accounting_cost_code": S(line.accountingCostCode), "accounting_cost": S(line.accountingCost),
		"invoice_period": nil, "order_line_reference": nil, "allowance_charges": []any{}, "tax_total": nil,
		"item": nil, "price": nil,
	}
	if line.invoicePeriod != nil {
		obj["invoice_period"] = dumpPeriod(line.invoicePeriod)
	}
	if line.orderLineReference != nil {
		obj["order_line_reference"] = S(line.orderLineReference.LineID)
	}
	charges := []any{}
	for _, charge := range line.allowanceCharges {
		charges = append(charges, dumpAllowanceCharge(charge))
	}
	obj["allowance_charges"] = charges
	if line.taxTotal != nil {
		obj["tax_total"] = dumpTaxTotal(line.taxTotal)
	}
	if item := line.item; item != nil {
		classification, category := any(nil), any(nil)
		if item.CommodityClassification != nil {
			cc := item.CommodityClassification
			classification = map[string]any{
				"item_classification_code":            S(cc.ItemClassificationCode),
				"item_classification_list_id":         S(cc.ItemClassificationListID),
				"item_classification_list_version_id": S(cc.ItemClassificationListVersionID),
			}
		}
		if item.ClassifiedTaxCategory != nil {
			c := item.ClassifiedTaxCategory
			scheme := any(nil)
			if c.TaxScheme != nil {
				scheme = dumpTaxScheme(c.TaxScheme)
			}
			category = map[string]any{
				"id": S(c.EffectiveID()), "name": S(c.Name), "percent": N(c.Percent), "scheme_id": S(c.SchemeID),
				"scheme_name": S(c.SchemeName), "tax_exemption_reason": S(c.TaxExemptionReason),
				"tax_exemption_reason_code": S(c.TaxExemptionReasonCode), "tax_scheme": scheme,
			}
		}
		var origin *string
		if item.OriginCountry != nil {
			origin = item.OriginCountry.IdentificationCode
		}
		obj["item"] = map[string]any{
			"description": S(item.Description), "name": S(item.Name),
			"buyers_item_identification":   S(item.BuyersItemIdentification),
			"sellers_item_identification":  S(item.SellersItemIdentification),
			"standard_item_identification": S(item.StandardItemIdentification),
			"origin_country":               S(origin), "commodity_classification": classification, "classified_tax_category": category,
			"additional_item_properties_count": len(item.AdditionalItemProperties),
		}
	}
	if price := line.price; price != nil {
		charge := any(nil)
		if price.AllowanceCharge != nil {
			charge = dumpAllowanceCharge(price.AllowanceCharge)
		}
		obj["price"] = map[string]any{
			"price_amount": N(price.PriceAmount), "base_quantity": N(price.BaseQuantity), "unit_code": S(price.UnitCode),
			"unit_code_list_id": S(price.UnitCodeListID), "allowance_charge": charge,
		}
	}
	return obj
}

// compareDumps gives what the port read differently from PHP, field by field, with every place left
// out where the port reads on purpose what PHP does not read or reads wrong (see masked).
func compareDumps(port, php map[string]any) []string {
	var differences []string
	diffValues("", port, php, &differences)
	return differences
}

func diffValues(path string, port, php any, differences *[]string) {
	if masked(path, port, php) {
		return
	}
	// PHP keeps an empty list for the attributes of a company ID when the element has none, or
	// nothing when there is no element; the port keeps nothing in both.
	if strings.HasSuffix(path, "/company_id_attributes") && noAttributes(port) && noAttributes(php) {
		return
	}
	switch p := port.(type) {
	case map[string]any:
		q, ok := php.(map[string]any)
		if !ok {
			*differences = append(*differences, fmt.Sprintf("%s: port %s against PHP %s", path, show(port), show(php)))
			return
		}
		for _, key := range sortedKeys(q) {
			if portValue, there := p[key]; there {
				diffValues(path+"/"+key, portValue, q[key], differences)
			} else {
				*differences = append(*differences, path+"/"+key+": PHP has it, the port's dump does not")
			}
		}
		for _, key := range sortedKeys(p) {
			if _, there := q[key]; !there {
				*differences = append(*differences, path+"/"+key+": the port's dump has it, PHP does not")
			}
		}
	case []any:
		q, ok := php.([]any)
		if !ok {
			*differences = append(*differences, fmt.Sprintf("%s: port %s against PHP %s", path, show(port), show(php)))
			return
		}
		if len(p) != len(q) {
			*differences = append(*differences, fmt.Sprintf("%s: %d against %d items", path, len(p), len(q)))
			return
		}
		for index := range p {
			diffValues(fmt.Sprintf("%s/%d", path, index), p[index], q[index], differences)
		}
	case json.Number:
		if toFloat(port) != toFloat(php) {
			*differences = append(*differences, fmt.Sprintf("%s: port %s against PHP %s", path, show(port), show(php)))
		}
	default:
		if !equalValues(port, php) {
			*differences = append(*differences, fmt.Sprintf("%s: port %s against PHP %s", path, show(port), show(php)))
		}
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func noAttributes(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(x) == 0
	case []any:
		return len(x) == 0
	}
	return false
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case json.Number:
		f, _ := x.Float64()
		return f
	case float64:
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	}
	return 0
}

func equalValues(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case int, int64:
		return b != nil && toFloat(a) == toFloat(b)
	}
	return false
}

// show gives a value as the differences name it.
func show(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return strconv.Quote(x)
	case bool:
		return strconv.FormatBool(x)
	case json.Number:
		return x.String()
	case int:
		return strconv.Itoa(x)
	case []any:
		return "a list"
	case map[string]any:
		return "an object"
	}
	return fmt.Sprint(v)
}

// masked reports whether a path is left out of the comparison.
func masked(path string, port, php any) bool {
	last := path
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		last = path[i+1:]
	}
	switch last {
	case "issue_time":
		// PHP fills the issue time with the clock when its test ran; the port leaves it out.
		return php == "10:30:00" && port == nil
	case "copy_indicator", "payable_rounding_amount":
		// PHP reads false for anything but the text true, and its monetary total repeats the payable
		// amount as the rounding amount.
		return true
	case "project_reference":
		// PHP's keyValue() never reads the project reference of a document.
		return true
	case "list_id":
		// ...and reads the list of a country never.
		return strings.HasSuffix(path, "/country/list_id") && php == nil
	case "accounting_contact":
		return php == nil
	}
	// PHP reads the delivery location and party, and the ID of a contact, in the wrong place or never.
	if strings.HasPrefix(path, "/delivery/") || strings.HasSuffix(path, "/contact/id") {
		return true
	}
	// The unit of a line quantity is an attribute in UBL 2.1; PHP reads only a cbc:UnitCode child.
	if last == "unit_code" || last == "unit_code_list_id" {
		return php == nil
	}
	// PHP reads no quantity of a credit note line or of a debit note line.
	return last == "quantity" && strings.HasPrefix(path, "/lines/") && php == nil
}

// hasIssueDate reports whether the document has a cbc:IssueDate with text.
func hasIssueDate(xml string) bool {
	for rest := xml; ; {
		start := strings.IndexByte(rest, '<')
		if start < 0 {
			return false
		}
		length := strings.IndexByte(rest[start:], '>')
		if length < 0 {
			return false
		}
		tag := rest[start+1 : start+length]
		rest = rest[start+length+1:]
		name := strings.Fields(tag)
		opens := len(name) > 0 && !strings.HasPrefix(name[0], "/") && strings.HasSuffix(name[0], ":IssueDate")
		textEnd := strings.Index(rest, "</")
		if opens && !strings.HasSuffix(tag, "/") && textEnd >= 0 && strings.TrimSpace(rest[:textEnd]) != "" {
			return true
		}
	}
}
