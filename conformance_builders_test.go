package ublinvoice_test

// The documents of the fixtures, built from their JSON.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// --- Fixture JSON -> Go model builders ---

func buildInvoiceFromFixture(t *testing.T, m map[string]any) *ublinvoice.Invoice {
	t.Helper()
	inv := ublinvoice.NewInvoice()
	applyCommonDocFields(t, inv, m)
	if lines, ok := m["invoice_lines"].([]any); ok {
		inv.InvoiceLines = make([]*ublinvoice.InvoiceLine, 0, len(lines))
		for _, raw := range lines {
			inv.InvoiceLines = append(inv.InvoiceLines, buildInvoiceLineFromFixture(t, raw.(map[string]any)))
		}
	}
	return inv
}

func buildCreditNoteFromFixture(t *testing.T, m map[string]any) *ublinvoice.CreditNote {
	t.Helper()
	base := ublinvoice.NewInvoice()
	base.InvoiceTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeCreditNote)
	applyCommonDocFields(t, base, m)
	cn := &ublinvoice.CreditNote{
		UBLVersionID:                 base.UBLVersionID,
		CustomizationID:              base.CustomizationID,
		ProfileID:                    base.ProfileID,
		ID:                           base.ID,
		CopyIndicator:                base.CopyIndicator,
		IssueDate:                    base.IssueDate,
		IssueTime:                    base.IssueTime,
		DueDate:                      base.DueDate,
		CreditNoteTypeCode:           base.InvoiceTypeCode,
		Note:                         base.Note,
		TaxPointDate:                 base.TaxPointDate,
		DocumentCurrencyCode:         base.DocumentCurrencyCode,
		TaxCurrencyCode:              base.TaxCurrencyCode,
		AccountingCostCode:           base.AccountingCostCode,
		BuyerReference:               base.BuyerReference,
		InvoicePeriod:                base.InvoicePeriod,
		OrderReference:               base.OrderReference,
		BillingReference:             base.BillingReference,
		ContractDocumentReference:    base.ContractDocumentReference,
		DespatchDocumentReference:    base.DespatchDocumentReference,
		ReceiptDocumentReference:     base.ReceiptDocumentReference,
		AdditionalDocumentReferences: base.AdditionalDocumentReferences,
		OriginatorDocumentReference:  base.OriginatorDocumentReference,
		ProjectReference:             base.ProjectReference,
		AccountingSupplierParty:      base.AccountingSupplierParty,
		AccountingCustomerParty:      base.AccountingCustomerParty,
		PayeeParty:                   base.PayeeParty,
		Delivery:                     base.Delivery,
		PaymentMeans:                 base.PaymentMeans,
		PaymentTerms:                 base.PaymentTerms,
		AllowanceCharges:             base.AllowanceCharges,
		TaxTotal:                     base.TaxTotal,
		LegalMonetaryTotal:           base.LegalMonetaryTotal,
	}
	if lines, ok := m["credit_note_lines"].([]any); ok {
		cn.CreditNoteLines = make([]*ublinvoice.CreditNoteLine, 0, len(lines))
		for _, raw := range lines {
			il := buildInvoiceLineFromFixture(t, raw.(map[string]any))
			qty := il.InvoicedQuantity
			if q, ok := raw.(map[string]any)["credited_quantity"]; ok {
				qty = optDecimal(q)
			}
			cn.CreditNoteLines = append(cn.CreditNoteLines, &ublinvoice.CreditNoteLine{
				ID:                  il.ID,
				CreditedQuantity:    qty,
				LineExtensionAmount: il.LineExtensionAmount,
				UnitCode:            il.UnitCode,
				UnitCodeListID:      il.UnitCodeListID,
				TaxTotal:            il.TaxTotal,
				InvoicePeriod:       il.InvoicePeriod,
				OrderLineReference:  il.OrderLineReference,
				Note:                il.Note,
				Item:                il.Item,
				Price:               il.Price,
				AccountingCostCode:  il.AccountingCostCode,
				AccountingCost:      il.AccountingCost,
				AllowanceCharges:    il.AllowanceCharges,
			})
		}
	}
	return cn
}

func buildDebitNoteFromFixture(t *testing.T, m map[string]any) *ublinvoice.DebitNote {
	t.Helper()
	base := ublinvoice.NewInvoice()
	base.InvoiceTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeDebitNote)
	applyCommonDocFields(t, base, m)
	dn := &ublinvoice.DebitNote{
		UBLVersionID:                 base.UBLVersionID,
		CustomizationID:              base.CustomizationID,
		ProfileID:                    base.ProfileID,
		ID:                           base.ID,
		CopyIndicator:                base.CopyIndicator,
		IssueDate:                    base.IssueDate,
		IssueTime:                    base.IssueTime,
		DueDate:                      base.DueDate,
		DebitNoteTypeCode:            base.InvoiceTypeCode,
		Note:                         base.Note,
		TaxPointDate:                 base.TaxPointDate,
		DocumentCurrencyCode:         base.DocumentCurrencyCode,
		TaxCurrencyCode:              base.TaxCurrencyCode,
		AccountingCostCode:           base.AccountingCostCode,
		BuyerReference:               base.BuyerReference,
		InvoicePeriod:                base.InvoicePeriod,
		OrderReference:               base.OrderReference,
		BillingReference:             base.BillingReference,
		ContractDocumentReference:    base.ContractDocumentReference,
		DespatchDocumentReference:    base.DespatchDocumentReference,
		ReceiptDocumentReference:     base.ReceiptDocumentReference,
		AdditionalDocumentReferences: base.AdditionalDocumentReferences,
		OriginatorDocumentReference:  base.OriginatorDocumentReference,
		ProjectReference:             base.ProjectReference,
		AccountingSupplierParty:      base.AccountingSupplierParty,
		AccountingCustomerParty:      base.AccountingCustomerParty,
		PayeeParty:                   base.PayeeParty,
		Delivery:                     base.Delivery,
		PaymentMeans:                 base.PaymentMeans,
		PaymentTerms:                 base.PaymentTerms,
		AllowanceCharges:             base.AllowanceCharges,
		TaxTotal:                     base.TaxTotal,
		LegalMonetaryTotal:           base.LegalMonetaryTotal,
	}
	if lines, ok := m["debit_note_lines"].([]any); ok {
		dn.DebitNoteLines = make([]*ublinvoice.DebitNoteLine, 0, len(lines))
		for _, raw := range lines {
			il := buildInvoiceLineFromFixture(t, raw.(map[string]any))
			qty := il.InvoicedQuantity
			if q, ok := raw.(map[string]any)["debited_quantity"]; ok {
				qty = optDecimal(q)
			}
			dn.DebitNoteLines = append(dn.DebitNoteLines, &ublinvoice.DebitNoteLine{
				ID:                  il.ID,
				DebitedQuantity:     qty,
				LineExtensionAmount: il.LineExtensionAmount,
				UnitCode:            il.UnitCode,
				UnitCodeListID:      il.UnitCodeListID,
				TaxTotal:            il.TaxTotal,
				InvoicePeriod:       il.InvoicePeriod,
				OrderLineReference:  il.OrderLineReference,
				Note:                il.Note,
				Item:                il.Item,
				Price:               il.Price,
				AccountingCostCode:  il.AccountingCostCode,
				AccountingCost:      il.AccountingCost,
				AllowanceCharges:    il.AllowanceCharges,
			})
		}
	}
	return dn
}

func applyCommonDocFields(t *testing.T, inv *ublinvoice.Invoice, m map[string]any) {
	t.Helper()
	if v, ok := m["ubl_version_id"]; ok {
		inv.UBLVersionID = optStr(v)
	}
	if v, ok := m["customization_id"]; ok {
		inv.CustomizationID = optStr(v)
	}
	if v, ok := m["profile_id"]; ok {
		inv.ProfileID = optStr(v)
	}
	if v, ok := m["id"]; ok {
		inv.ID = optStr(v)
	}
	if v, ok := m["copy_indicator"]; ok && v != nil {
		b := v.(bool)
		inv.CopyIndicator = &b
	}
	if v, ok := m["issue_date"]; ok {
		inv.IssueDate = parseDateField(t, v)
	}
	if v, ok := m["issue_time"]; ok {
		inv.IssueTime = parseTimeField(t, v)
	}
	if v, ok := m["due_date"]; ok {
		inv.DueDate = parseDateField(t, v)
	}
	if v, ok := m["invoice_type_code"]; ok {
		inv.InvoiceTypeCode = optInt(v)
	}
	if v, ok := m["note"]; ok {
		inv.Note = optStr(v)
	}
	if v, ok := m["tax_point_date"]; ok {
		inv.TaxPointDate = parseDateField(t, v)
	}
	if v, ok := m["document_currency_code"]; ok {
		inv.DocumentCurrencyCode = optStr(v)
	}
	if v, ok := m["tax_currency_code"]; ok {
		inv.TaxCurrencyCode = optStr(v)
	}
	if v, ok := m["accounting_cost_code"]; ok {
		inv.AccountingCostCode = optStr(v)
	}
	if v, ok := m["buyer_reference"]; ok {
		inv.BuyerReference = optStr(v)
	}
	if v, ok := m["invoice_period"].(map[string]any); ok {
		inv.InvoicePeriod = buildInvoicePeriodFromFixture(t, v)
	}
	if v, ok := m["order_reference"].(map[string]any); ok {
		inv.OrderReference = &ublinvoice.OrderReference{
			ID:           optStr(v["id"]),
			SalesOrderID: optStr(v["sales_order_id"]),
			IssueDate:    parseDateField(t, v["issue_date"]),
		}
	}
	if v, ok := m["billing_reference"].(map[string]any); ok {
		br := &ublinvoice.BillingReference{}
		if idr, ok := v["invoice_document_reference"].(map[string]any); ok {
			br.InvoiceDocumentReference = &ublinvoice.InvoiceDocumentReference{
				OriginalInvoiceID: optStr(idr["original_invoice_id"]),
				IssueDate:         parseDateField(t, idr["issue_date"]),
			}
		}
		inv.BillingReference = br
	}
	if v, ok := m["contract_document_reference"].(map[string]any); ok {
		inv.ContractDocumentReference = &ublinvoice.ContractDocumentReference{ID: optStr(v["id"])}
	}
	if v, ok := m["despatch_document_reference"].(map[string]any); ok {
		inv.DespatchDocumentReference = &ublinvoice.DespatchDocumentReference{ID: optStr(v["id"])}
	}
	if v, ok := m["receipt_document_reference"].(map[string]any); ok {
		inv.ReceiptDocumentReference = &ublinvoice.ReceiptDocumentReference{ID: optStr(v["id"])}
	}
	if v, ok := m["originator_document_reference"].(map[string]any); ok {
		inv.OriginatorDocumentReference = &ublinvoice.OriginatorDocumentReference{ID: optStr(v["id"])}
	}
	if v, ok := m["project_reference"].(map[string]any); ok {
		inv.ProjectReference = &ublinvoice.ProjectReference{ID: optStr(v["id"])}
	}
	if arr, ok := m["additional_document_references"].([]any); ok {
		for _, raw := range arr {
			rm := raw.(map[string]any)
			adr := &ublinvoice.AdditionalDocumentReference{
				ID:                  optStr(rm["id"]),
				DocumentType:        optStr(rm["document_type"]),
				DocumentTypeCode:    optStr(rm["document_type_code"]),
				DocumentDescription: optStr(rm["document_description"]),
			}
			if attm, ok := rm["attachment"].(map[string]any); ok {
				att := &ublinvoice.Attachment{
					Base64Content:     optStr(attm["base64_content"]),
					FileName:          optStr(attm["file_name"]),
					MimeType:          optStr(attm["mime_type"]),
					ExternalReference: optStr(attm["external_reference"]),
					FilePath:          optStr(attm["file_path"]),
				}
				if syn, ok := attm["synthetic_pdf_file"].(string); ok && syn != "" {
					p := filepath.Join(conformanceDir, "assets", syn)
					att.FilePath = &p
				}
				adr.Attachment = att
			}
			inv.AdditionalDocumentReferences = append(inv.AdditionalDocumentReferences, adr)
		}
	}
	if v, ok := m["accounting_supplier_party"].(map[string]any); ok {
		inv.AccountingSupplierParty = buildAccountingPartyFromFixture(v)
	}
	if v, ok := m["accounting_customer_party"].(map[string]any); ok {
		inv.AccountingCustomerParty = buildAccountingPartyFromFixture(v)
	}
	if v, ok := m["payee_party"].(map[string]any); ok {
		inv.PayeeParty = &ublinvoice.PayeeParty{
			PartyIdentificationID:           optStr(v["party_identification_id"]),
			PartyIdentificationSchemeID:     optStr(v["party_identification_scheme_id"]),
			PartyName:                       optStr(v["party_name"]),
			PartyLegalEntityCompanyID:       optStr(v["party_legal_entity_company_id"]),
			PartyLegalEntityCompanySchemeID: optStr(v["party_legal_entity_company_scheme_id"]),
		}
	}
	if v, ok := m["delivery"].(map[string]any); ok {
		del := &ublinvoice.Delivery{
			ActualDeliveryDate: parseDateField(t, v["actual_delivery_date"]),
		}
		if dl, ok := v["delivery_location"].(map[string]any); ok {
			del.DeliveryLocation = buildAddressFromFixture(dl)
		}
		if dp, ok := v["delivery_party"].(map[string]any); ok {
			del.DeliveryParty = buildPartyFromFixture(dp)
		}
		inv.Delivery = del
	}
	if arr, ok := m["payment_means"].([]any); ok {
		for _, raw := range arr {
			inv.PaymentMeans = append(inv.PaymentMeans, buildPaymentMeansFromFixture(t, raw.(map[string]any)))
		}
	}
	if v, ok := m["payment_terms"].(map[string]any); ok {
		pt := &ublinvoice.PaymentTerms{
			Note:                      optStr(v["note"]),
			SettlementDiscountPercent: optDecimal(v["settlement_discount_percent"]),
			Amount:                    optDecimal(v["amount"]),
		}
		if sp, ok := v["settlement_period"].(map[string]any); ok {
			pt.SettlementPeriod = &ublinvoice.SettlementPeriod{
				StartDate: parseDateField(t, sp["start_date"]),
				EndDate:   parseDateField(t, sp["end_date"]),
			}
		}
		inv.PaymentTerms = pt
	}
	if arr, ok := m["allowance_charges"].([]any); ok {
		for _, raw := range arr {
			inv.AllowanceCharges = append(inv.AllowanceCharges, buildAllowanceChargeFromFixture(raw.(map[string]any)))
		}
	}
	if v, ok := m["tax_total"].(map[string]any); ok {
		inv.TaxTotal = buildTaxTotalFromFixture(v)
	}
	if v, ok := m["legal_monetary_total"].(map[string]any); ok {
		lmt := ublinvoice.NewLegalMonetaryTotal()
		if x, ok := v["line_extension_amount"]; ok {
			lmt.LineExtensionAmount = optDecimal(x)
		}
		if x, ok := v["tax_exclusive_amount"]; ok {
			lmt.TaxExclusiveAmount = optDecimal(x)
		}
		if x, ok := v["tax_inclusive_amount"]; ok {
			lmt.TaxInclusiveAmount = optDecimal(x)
		}
		if x, ok := v["allowance_total_amount"]; ok {
			lmt.AllowanceTotalAmount = optDecimal(x)
		}
		if x, ok := v["charge_total_amount"]; ok {
			lmt.ChargeTotalAmount = optDecimal(x)
		}
		if x, ok := v["prepaid_amount"]; ok {
			lmt.PrepaidAmount = optDecimal(x)
		}
		if x, ok := v["payable_rounding_amount"]; ok {
			lmt.PayableRoundingAmount = optDecimal(x)
		}
		if x, ok := v["payable_amount"]; ok {
			lmt.PayableAmount = optDecimal(x)
		}
		inv.LegalMonetaryTotal = lmt
	}
}

func buildAccountingPartyFromFixture(m map[string]any) *ublinvoice.AccountingParty {
	ap := &ublinvoice.AccountingParty{
		SupplierAssignedAccountID: optStr(m["supplier_assigned_account_id"]),
	}
	if p, ok := m["party"].(map[string]any); ok {
		ap.Party = buildPartyFromFixture(p)
	}
	if c, ok := m["accounting_contact"].(map[string]any); ok {
		ap.AccountingContact = buildContactFromFixture(c)
	}
	return ap
}

func buildPartyFromFixture(m map[string]any) *ublinvoice.Party {
	p := &ublinvoice.Party{
		Name:                          optStr(m["name"]),
		PartyIdentificationID:         optStr(m["party_identification_id"]),
		PartyIdentificationSchemeID:   optStr(m["party_identification_scheme_id"]),
		PartyIdentificationSchemeName: optStr(m["party_identification_scheme_name"]),
		EndpointID:                    optStr(m["endpoint_id"]),
		EndpointIDSchemeID:            optStr(m["endpoint_id_scheme_id"]),
	}
	if a, ok := m["postal_address"].(map[string]any); ok {
		p.PostalAddress = buildAddressFromFixture(a)
	}
	if a, ok := m["physical_location"].(map[string]any); ok {
		p.PhysicalLocation = buildAddressFromFixture(a)
	}
	if pts, ok := m["party_tax_scheme"].(map[string]any); ok {
		x := &ublinvoice.PartyTaxScheme{
			RegistrationName: optStr(pts["registration_name"]),
			CompanyID:        optStr(pts["company_id"]),
		}
		if ts, ok := pts["tax_scheme"].(map[string]any); ok {
			x.TaxScheme = buildTaxSchemeFromFixture(ts)
		}
		p.PartyTaxScheme = x
	}
	if le, ok := m["legal_entity"].(map[string]any); ok {
		p.LegalEntity = &ublinvoice.LegalEntity{
			RegistrationName:           optStr(le["registration_name"]),
			CompanyID:                  optStr(le["company_id"]),
			CompanyIDAttributes:        buildAttrsFromFixture(le["company_id_attributes"]),
			CompanyLegalForm:           optStr(le["company_legal_form"]),
			CompanyLegalFormAttributes: buildAttrsFromFixture(le["company_legal_form_attributes"]),
		}
	}
	if c, ok := m["contact"].(map[string]any); ok {
		p.Contact = buildContactFromFixture(c)
	}
	return p
}

func buildAddressFromFixture(m map[string]any) *ublinvoice.Address {
	a := &ublinvoice.Address{
		StreetName:           optStr(m["street_name"]),
		AdditionalStreetName: optStr(m["additional_street_name"]),
		BuildingNumber:       optStr(m["building_number"]),
		CityName:             optStr(m["city_name"]),
		PostalZone:           optStr(m["postal_zone"]),
		CountrySubentity:     optStr(m["country_subentity"]),
	}
	if lines, ok := m["address_lines"].([]any); ok {
		// Every item of the list is a line; its text is there only when the item holds one.
		for _, raw := range lines {
			line := &ublinvoice.AddressLine{}
			if v, ok := raw.(map[string]any); ok {
				line.Line = optStr(v["line"])
			}
			a.AddressLines = append(a.AddressLines, line)
		}
	}
	if c, ok := m["country"].(map[string]any); ok {
		a.Country = &ublinvoice.Country{
			IdentificationCode: optStr(c["identification_code"]),
			ListID:             optStr(c["list_id"]),
		}
	}
	return a
}

func buildContactFromFixture(m map[string]any) *ublinvoice.Contact {
	return &ublinvoice.Contact{
		ID:             optStr(m["id"]),
		Name:           optStr(m["name"]),
		Telephone:      optStr(m["telephone"]),
		Telefax:        optStr(m["telefax"]),
		ElectronicMail: optStr(m["electronic_mail"]),
	}
}

func buildTaxSchemeFromFixture(m map[string]any) *ublinvoice.TaxScheme {
	return &ublinvoice.TaxScheme{
		ID:           optStr(m["id"]),
		Name:         optStr(m["name"]),
		TaxTypeCode:  optStr(m["tax_type_code"]),
		CurrencyCode: optStr(m["currency_code"]),
	}
}

func buildPaymentMeansFromFixture(t *testing.T, m map[string]any) *ublinvoice.PaymentMeans {
	t.Helper()
	pm := ublinvoice.NewPaymentMeans()
	if v, ok := m["payment_means_code"]; ok {
		pm.PaymentMeansCode = optStr(v)
	}
	if v, ok := m["payment_means_code_attributes"]; ok {
		pm.PaymentMeansCodeAttributes = buildAttrsFromFixture(v)
	}
	pm.PaymentDueDate = parseDateField(t, m["payment_due_date"])
	pm.InstructionID = optStr(m["instruction_id"])
	pm.InstructionNote = optStr(m["instruction_note"])
	pm.PaymentID = optStr(m["payment_id"])
	if pfa, ok := m["payee_financial_account"].(map[string]any); ok {
		pm.PayeeFinancialAccount = buildPFAFromFixture(pfa)
	}
	if mand, ok := m["payment_mandate"].(map[string]any); ok {
		pm.PaymentMandate = &ublinvoice.PaymentMandate{ID: optStr(mand["id"])}
		if pfa, ok := mand["payee_financial_account"].(map[string]any); ok {
			pm.PaymentMandate.PayeeFinancialAccount = buildPFAFromFixture(pfa)
		}
	}
	return pm
}

func buildPFAFromFixture(m map[string]any) *ublinvoice.PayeeFinancialAccount {
	pfa := &ublinvoice.PayeeFinancialAccount{
		ID:   optStr(m["id"]),
		Name: optStr(m["name"]),
	}
	if fib, ok := m["financial_institution_branch"].(map[string]any); ok {
		pfa.FinancialInstitutionBranch = &ublinvoice.FinancialInstitutionBranch{ID: optStr(fib["id"])}
	}
	return pfa
}

func buildAllowanceChargeFromFixture(m map[string]any) *ublinvoice.AllowanceCharge {
	ac := &ublinvoice.AllowanceCharge{
		AllowanceChargeReasonCode: optStr(m["allowance_charge_reason_code"]),
		AllowanceChargeReason:     optStr(m["allowance_charge_reason"]),
		MultiplierFactorNumeric:   optDecimal(m["multiplier_factor_numeric"]),
		BaseAmount:                optDecimal(m["base_amount"]),
		Amount:                    optDecimal(m["amount"]),
	}
	if b, ok := m["charge_indicator"].(bool); ok {
		ac.ChargeIndicator = b
	}
	if tc, ok := m["tax_category"].(map[string]any); ok {
		ac.TaxCategory = buildTaxCategoryFromFixture(tc)
	}
	return ac
}

func buildTaxTotalFromFixture(m map[string]any) *ublinvoice.TaxTotal {
	tt := &ublinvoice.TaxTotal{TaxAmount: optDecimal(m["tax_amount"])}
	if subs, ok := m["tax_sub_totals"].([]any); ok {
		for _, raw := range subs {
			sm := raw.(map[string]any)
			st := &ublinvoice.TaxSubTotal{
				TaxableAmount: optDecimal(sm["taxable_amount"]),
				TaxAmount:     optDecimal(sm["tax_amount"]),
				Percent:       optDecimal(sm["percent"]),
			}
			if tc, ok := sm["tax_category"].(map[string]any); ok {
				st.TaxCategory = buildTaxCategoryFromFixture(tc)
			}
			tt.TaxSubTotals = append(tt.TaxSubTotals, st)
		}
	}
	return tt
}

func buildTaxCategoryFromFixture(m map[string]any) *ublinvoice.TaxCategory {
	tc := ublinvoice.NewTaxCategory()
	tc.ID = optStr(m["id"])
	if v, ok := m["id_attributes"]; ok {
		tc.IDAttributes = buildAttrsFromFixture(v)
	}
	tc.Name = optStr(m["name"])
	tc.Percent = optDecimal(m["percent"])
	tc.TaxExemptionReason = optStr(m["tax_exemption_reason"])
	tc.TaxExemptionReasonCode = optStr(m["tax_exemption_reason_code"])
	if ts, ok := m["tax_scheme"].(map[string]any); ok {
		tc.TaxScheme = buildTaxSchemeFromFixture(ts)
	}
	return tc
}

func buildInvoicePeriodFromFixture(t *testing.T, m map[string]any) *ublinvoice.InvoicePeriod {
	t.Helper()
	return &ublinvoice.InvoicePeriod{
		StartDate:       parseDateField(t, m["start_date"]),
		EndDate:         parseDateField(t, m["end_date"]),
		DescriptionCode: optInt(m["description_code"]),
	}
}

func buildInvoiceLineFromFixture(t *testing.T, m map[string]any) *ublinvoice.InvoiceLine {
	t.Helper()
	l := ublinvoice.NewInvoiceLine()
	l.ID = optStr(m["id"])
	l.Note = optStr(m["note"])
	l.InvoicedQuantity = optDecimal(m["invoiced_quantity"])
	l.LineExtensionAmount = optDecimal(m["line_extension_amount"])
	if v, ok := m["unit_code"]; ok {
		l.UnitCode = optStr(v)
	}
	l.UnitCodeListID = optStr(m["unit_code_list_id"])
	l.AccountingCostCode = optStr(m["accounting_cost_code"])
	l.AccountingCost = optStr(m["accounting_cost"])
	if ip, ok := m["invoice_period"].(map[string]any); ok {
		l.InvoicePeriod = buildInvoicePeriodFromFixture(t, ip)
	}
	if olr, ok := m["order_line_reference"].(map[string]any); ok {
		l.OrderLineReference = &ublinvoice.OrderLineReference{LineID: optStr(olr["line_id"])}
	}
	if acs, ok := m["allowance_charges"].([]any); ok {
		for _, raw := range acs {
			l.AllowanceCharges = append(l.AllowanceCharges, buildAllowanceChargeFromFixture(raw.(map[string]any)))
		}
	}
	if tt, ok := m["tax_total"].(map[string]any); ok {
		l.TaxTotal = buildTaxTotalFromFixture(tt)
	}
	if im, ok := m["item"].(map[string]any); ok {
		l.Item = buildItemFromFixture(im)
	}
	if pm, ok := m["price"].(map[string]any); ok {
		p := ublinvoice.NewPrice()
		p.PriceAmount = optDecimal(pm["price_amount"])
		p.BaseQuantity = optDecimal(pm["base_quantity"])
		if v, ok := pm["unit_code"]; ok {
			p.UnitCode = optStr(v)
		}
		p.UnitCodeListID = optStr(pm["unit_code_list_id"])
		if ac, ok := pm["allowance_charge"].(map[string]any); ok {
			p.AllowanceCharge = buildAllowanceChargeFromFixture(ac)
		}
		l.Price = p
	}
	return l
}

func buildItemFromFixture(m map[string]any) *ublinvoice.Item {
	item := &ublinvoice.Item{
		Description:                          optStr(m["description"]),
		Name:                                 optStr(m["name"]),
		BuyersItemIdentification:             optStr(m["buyers_item_identification"]),
		SellersItemIdentification:            optStr(m["sellers_item_identification"]),
		StandardItemIdentification:           optStr(m["standard_item_identification"]),
		StandardItemIdentificationAttributes: buildAttrsFromFixture(m["standard_item_identification_attributes"]),
	}
	if oc, ok := m["origin_country"].(map[string]any); ok {
		item.OriginCountry = &ublinvoice.Country{
			IdentificationCode: optStr(oc["identification_code"]),
			ListID:             optStr(oc["list_id"]),
		}
	}
	if rawCC, exists := m["commodity_classification"]; exists && rawCC != nil {
		cc := &ublinvoice.CommodityClassification{}
		if ccm, ok := rawCC.(map[string]any); ok {
			cc.ItemClassificationCode = optStr(ccm["item_classification_code"])
			cc.ItemClassificationListID = optStr(ccm["item_classification_list_id"])
			cc.ItemClassificationListVersionID = optStr(ccm["item_classification_list_version_id"])
		}
		item.CommodityClassification = cc
	}
	if ctcm, ok := m["classified_tax_category"].(map[string]any); ok {
		ctc := &ublinvoice.ClassifiedTaxCategory{
			ID:                     optStr(ctcm["id"]),
			Name:                   optStr(ctcm["name"]),
			Percent:                optDecimal(ctcm["percent"]),
			TaxExemptionReason:     optStr(ctcm["tax_exemption_reason"]),
			TaxExemptionReasonCode: optStr(ctcm["tax_exemption_reason_code"]),
			SchemeID:               optStr(ctcm["scheme_id"]),
			SchemeName:             optStr(ctcm["scheme_name"]),
		}
		if ts, ok := ctcm["tax_scheme"].(map[string]any); ok {
			ctc.TaxScheme = buildTaxSchemeFromFixture(ts)
		}
		// The scheme attributes come as id_attributes in the fixtures, named as PHP names them.
		if attrs, ok := ctcm["id_attributes"].(map[string]any); ok {
			ctc.SchemeID, ctc.SchemeName = optStr(attrs["schemeID"]), optStr(attrs["schemeName"])
		}
		item.ClassifiedTaxCategory = ctc
	}
	if props, ok := m["additional_item_properties"].([]any); ok {
		for _, raw := range props {
			pm := raw.(map[string]any)
			item.AdditionalItemProperties = append(item.AdditionalItemProperties, &ublinvoice.AdditionalItemProperty{
				Name:  optStr(pm["name"]),
				Value: optStr(pm["value"]),
			})
		}
	}
	return item
}

func buildAttrsFromFixture(v any) []ublinvoice.XMLAttr {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []any:
		if len(x) == 0 {
			return []ublinvoice.XMLAttr{}
		}
	case map[string]any:
		if len(x) == 0 {
			return []ublinvoice.XMLAttr{}
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]ublinvoice.XMLAttr, 0, len(keys))
		for _, k := range keys {
			out = append(out, ublinvoice.Attr(k, strVal(x[k])))
		}
		return out
	}
	return nil
}

func optStr(v any) *string {
	if v == nil {
		return nil
	}
	s := strVal(v)
	return &s
}

func strVal(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(v)
	}
}

// optDecimal reads an amount of a fixture: a number by the digits it is written with, and text as an
// xsd:decimal.
func optDecimal(v any) *ublinvoice.Decimal {
	if v == nil {
		return nil
	}
	if d, ok := decimalOf(v); ok {
		return &d
	}
	return nil
}

// decimalOf gives the Decimal of a number or of text. A number is read by its digits; when they are
// not those of an xsd:decimal, as in 1e+23, the float is converted.
func decimalOf(v any) (ublinvoice.Decimal, bool) {
	switch x := v.(type) {
	case json.Number:
		if d, err := ublinvoice.ParseDecimal(x.String()); err == nil {
			return d, true
		}
		f, err := x.Float64()
		if err != nil {
			return ublinvoice.Decimal{}, false
		}
		d, err := ublinvoice.DecimalFromFloat(f)
		return d, err == nil
	case string:
		d, err := ublinvoice.ParseDecimal(x)
		return d, err == nil
	}
	return ublinvoice.Decimal{}, false
}

// optInt gives the whole number PHP's `(int)` cast reads from a JSON value: a number, or the start of
// a numeric string ("386" is 386 and "abc" is 0).
func optInt(v any) *int {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case json.Number:
		i, err := strconv.Atoi(x.String())
		if err != nil {
			f, _ := x.Float64()
			i = int(f)
		}
		return &i
	case string:
		trimmed := strings.Trim(x, " \t\n\r\x0b\x0c")
		if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
			i := int(f)
			return &i
		}
		end := 0
		for end < len(trimmed) && (trimmed[end] >= '0' && trimmed[end] <= '9' || (end == 0 && (trimmed[0] == '+' || trimmed[0] == '-'))) {
			end++
		}
		i, _ := strconv.Atoi(trimmed[:end])
		return &i
	}
	return nil
}

func parseDateField(t *testing.T, v any) *time.Time {
	t.Helper()
	if v == nil {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", strVal(v))
	if err != nil {
		// A date that does not exist: the port has no document for it, as PHP's exception is its error.
		panic(buildError{err: fmt.Errorf("ublinvoice: invalid date or time value: %q is not a date", strVal(v))})
	}
	return &parsed
}

// parseTimeField gives the time PHP's parser reads from a case. It also takes `7:5:3` and `24:00:00`,
// which the port's own parser refuses, so that the port gets the same clock time.
func parseTimeField(t *testing.T, v any) *time.Time {
	t.Helper()
	if v == nil {
		return nil
	}
	text := strVal(v)
	if hour, minute, second, ok := phpClock(text); ok {
		parsed := time.Date(2000, time.January, 1, hour, minute, second, 0, time.UTC)
		return &parsed
	}
	panic(buildError{err: fmt.Errorf("ublinvoice: invalid date or time value: %q is not a time", text)})
}

// phpClock gives the clock time of a text as PHP reads it: `H:M:S` without padding, where an hour of
// 24 is the next midnight, and a minute or a second left out is 0.
func phpClock(text string) (int, int, int, bool) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) > 3 {
		return 0, 0, 0, false
	}
	numbers := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 || n > 255 {
			return 0, 0, 0, false
		}
		numbers[i] = n
	}
	hour, minute, second := numbers[0], numbers[1], numbers[2]
	// The port takes a minute and a second up to 59; 24 is the next midnight, where its seconds roll.
	if minute > 59 || second > 59 || hour > 24 {
		return 0, 0, 0, false
	}
	return hour % 24, minute, second, true
}

func minimalValidInvoice() *ublinvoice.Invoice {
	inv := ublinvoice.NewInvoice()
	inv.ID = ublinvoice.Ptr("INV-1")
	inv.IssueDate = ublinvoice.Date(2026, time.January, 15)
	inv.AccountingSupplierParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Supplier")}}
	inv.AccountingCustomerParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Customer")}}
	inv.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	inv.InvoiceLines = []*ublinvoice.InvoiceLine{ublinvoice.NewInvoiceLine()}
	return inv
}
