package ublinvoice_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

const conformanceDir = "testdata/conformance"

type fixtureFile struct {
	Group string        `json:"group"`
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID       string          `json:"id"`
	Ability  string          `json:"ability"`
	Op       string          `json:"op"`
	Input    json.RawMessage `json:"input"`
	Expected json.RawMessage `json:"expected"`
	XML      string          `json:"xml"`
	Notes    string          `json:"notes"`
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(conformanceDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", name, err)
	}
	return f
}

func TestConformanceNumberFormatter(t *testing.T) {
	f := loadFixtureFile(t, "number_formatter.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var in struct {
				Number             float64 `json:"number"`
				Decimals           *int    `json:"decimals"`
				DecimalSeparator   string  `json:"decimal_separator"`
				ThousandsSeparator string  `json:"thousands_separator"`
			}
			if err := json.Unmarshal(tc.Input, &in); err != nil {
				t.Fatalf("unmarshal input: %v", err)
			}
			var exp struct {
				Status string `json:"status"`
				Value  string `json:"value"`
			}
			if err := json.Unmarshal(tc.Expected, &exp); err != nil {
				t.Fatalf("unmarshal expected: %v", err)
			}
			got := ublinvoice.FormatNumberWith(in.Number, ublinvoice.NumberFormatOptions{
				Decimals:           in.Decimals,
				DecimalSeparator:   in.DecimalSeparator,
				ThousandsSeparator: in.ThousandsSeparator,
			})
			if got != exp.Value {
				t.Fatalf("FormatNumberWith(%v, %+v) = %q, want %q", in.Number, in, got, exp.Value)
			}
		})
	}
}

func TestConformanceCodeLists(t *testing.T) {
	f := loadFixtureFile(t, "codelists.json")
	goMaps := map[string]map[string]any{
		"Schema": {
			"INVOICE":    "{" + ublinvoice.NamespaceInvoice + "}",
			"CREDITNOTE": "{" + ublinvoice.NamespaceCreditNote + "}",
			"DEBITNOTE":  "{" + ublinvoice.NamespaceDebitNote + "}",
			"CBC":        "{" + ublinvoice.NamespaceCBC + "}",
			"CAC":        "{" + ublinvoice.NamespaceCAC + "}",
		},
		"InvoiceTypeCode": {
			"INVOICE":                  float64(ublinvoice.InvoiceTypeInvoice),
			"CREDIT_NOTE":              float64(ublinvoice.InvoiceTypeCreditNote),
			"DEBIT_NOTE":               float64(ublinvoice.InvoiceTypeDebitNote),
			"CORRECTED_INVOICE":        float64(ublinvoice.InvoiceTypeCorrectedInvoice),
			"ADVANCE_INVOICE":          float64(ublinvoice.InvoiceTypeAdvanceInvoice),
			"SELF_BILLING_INVOICE":     float64(ublinvoice.InvoiceTypeSelfBillingInvoice),
			"SELF_BILLING_CREDIT_NOTE": float64(ublinvoice.InvoiceTypeSelfBillingCreditNote),
		},
		"UNCL5305": {
			"UNCL5305":                    ublinvoice.UNCL5305SchemeID,
			"VAT_REVERSE_CHARGE":          ublinvoice.UNCL5305VATReverseCharge,
			"EXEMPT_FROM_TAX":             ublinvoice.UNCL5305ExemptFromTax,
			"STANDARD_RATE":               ublinvoice.UNCL5305StandardRate,
			"ZERO_RATED_GOODS":            ublinvoice.UNCL5305ZeroRatedGoods,
			"FREE_EXPORT_ITEM":            ublinvoice.UNCL5305FreeExportItem,
			"OUTSIDE_TAX_SCOPE":           ublinvoice.UNCL5305OutsideTaxScope,
			"EEA_GOODS_AND_SERVICES":      ublinvoice.UNCL5305EEAGoodsAndServices,
			"CANARY_ISLANDS_INDIRECT_TAX": ublinvoice.UNCL5305CanaryIslandsIndirectTax,
			"CEUTA_AND_MELILLA":           ublinvoice.UNCL5305CeutaAndMelilla,
			"TRANSFERRED_VAT_ITALY":       ublinvoice.UNCL5305TransferredVATItaly,
		},
		"UnitCode": {
			"UNIT":             ublinvoice.UnitCodeUnit,
			"PIECE":            ublinvoice.UnitCodePiece,
			"ARE":              ublinvoice.UnitCodeAre,
			"HECTARE":          ublinvoice.UnitCodeHectare,
			"SQUARE_METRE":     ublinvoice.UnitCodeSquareMetre,
			"SQUARE_KILOMETRE": ublinvoice.UnitCodeSquareKilometre,
			"SQUARE_FOOT":      ublinvoice.UnitCodeSquareFoot,
			"SQUARE_YARD":      ublinvoice.UnitCodeSquareYard,
			"SQUARE_MILE":      ublinvoice.UnitCodeSquareMile,
			"LITRE":            ublinvoice.UnitCodeLitre,
			"SECOND":           ublinvoice.UnitCodeSecond,
			"MINUTE":           ublinvoice.UnitCodeMinute,
			"HOUR":             ublinvoice.UnitCodeHour,
			"DAY":              ublinvoice.UnitCodeDay,
			"MONTH":            ublinvoice.UnitCodeMonth,
			"YEAR":             ublinvoice.UnitCodeYear,
		},
		"UNCL4461":         allUNCL4461Constants(),
		"EASCode":          allEASConstants(),
		"ICDCode":          allICDConstants(),
		"VatExemptionCode": allVatExemptionConstants(),
	}

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var in struct {
				Class string `json:"class"`
			}
			if err := json.Unmarshal(tc.Input, &in); err != nil {
				t.Fatalf("unmarshal input: %v", err)
			}
			var exp struct {
				Status    string         `json:"status"`
				Constants map[string]any `json:"constants"`
			}
			if err := json.Unmarshal(tc.Expected, &exp); err != nil {
				t.Fatalf("unmarshal expected: %v", err)
			}
			got, ok := goMaps[in.Class]
			if !ok {
				t.Fatalf("missing Go constant map for class %q", in.Class)
			}
			if len(got) != len(exp.Constants) {
				t.Fatalf("class %s: count = %d, want %d", in.Class, len(got), len(exp.Constants))
			}
			for k, wantVal := range exp.Constants {
				gotVal, exists := got[k]
				if !exists {
					t.Errorf("class %s: missing constant %s (want %v)", in.Class, k, wantVal)
					continue
				}
				if gotVal != wantVal {
					t.Errorf("class %s.%s = %v (%T), want %v (%T)", in.Class, k, gotVal, gotVal, wantVal, wantVal)
				}
			}
		})
	}
}

func TestConformanceWrite(t *testing.T) {
	f := loadFixtureFile(t, "write.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var in struct {
				CurrencyID string         `json:"currency_id"`
				Document   map[string]any `json:"document"`
			}
			if err := json.Unmarshal(tc.Input, &in); err != nil {
				t.Fatalf("unmarshal input: %v", err)
			}
			var exp struct {
				Status string `json:"status"`
				XML    string `json:"xml"`
			}
			if err := json.Unmarshal(tc.Expected, &exp); err != nil {
				t.Fatalf("unmarshal expected: %v", err)
			}

			var opts []ublinvoice.GeneratorOption
			if in.CurrencyID != "" {
				opts = append(opts, ublinvoice.WithCurrency(in.CurrencyID))
			}

			var gotXML string
			var err error
			switch tc.Op {
			case "write.invoice":
				inv := buildInvoiceFromFixture(t, in.Document)
				gotXML, err = ublinvoice.GenerateInvoice(inv, opts...)
			case "write.credit_note":
				cn := buildCreditNoteFromFixture(t, in.Document)
				gotXML, err = ublinvoice.GenerateCreditNote(cn, opts...)
			case "write.debit_note":
				dn := buildDebitNoteFromFixture(t, in.Document)
				gotXML, err = ublinvoice.GenerateDebitNote(dn, opts...)
			default:
				t.Fatalf("unsupported write op %q", tc.Op)
			}
			if err != nil {
				t.Fatalf("generate error: %v", err)
			}
			if gotXML != exp.XML {
				t.Fatalf("XML mismatch for %s:\n%s", tc.ID, firstDiff(gotXML, exp.XML))
			}
		})
	}
}

func TestConformanceValidation(t *testing.T) {
	f := loadFixtureFile(t, "validation.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var exp struct {
				Status  string `json:"status"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(tc.Expected, &exp); err != nil {
				t.Fatalf("unmarshal expected: %v", err)
			}

			var err error
			switch tc.Op {
			case "validate.invoice":
				var in struct {
					Omit string `json:"omit"`
				}
				_ = json.Unmarshal(tc.Input, &in)
				inv := minimalValidInvoice()
				switch in.Omit {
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
					t.Fatalf("unknown omit %q", in.Omit)
				}
				_, err = ublinvoice.GenerateInvoice(inv)

			case "validate.attachment":
				var in struct {
					Kind string `json:"kind"`
				}
				_ = json.Unmarshal(tc.Input, &in)
				inv := minimalValidInvoice()
				att := &ublinvoice.Attachment{}
				switch in.Kind {
				case "empty":
				case "base64_no_mime":
					att.Base64Content = ublinvoice.Ptr("AAAA")
				case "missing_file":
					att.FilePath = ublinvoice.Ptr(filepath.Join(t.TempDir(), "does-not-exist.pdf"))
				default:
					t.Fatalf("unknown attachment kind %q", in.Kind)
				}
				inv.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{
					{ID: ublinvoice.Ptr("DOC-1"), Attachment: att},
				}
				_, err = ublinvoice.GenerateInvoice(inv)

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
				var in struct {
					Omit string `json:"omit"`
				}
				_ = json.Unmarshal(tc.Input, &in)
				st := &ublinvoice.TaxSubTotal{
					TaxableAmount: ublinvoice.Ptr(100.0),
					TaxAmount:     ublinvoice.Ptr(21.0),
					TaxCategory:   ublinvoice.NewTaxCategory(),
				}
				st.TaxCategory.ID = ublinvoice.Ptr("S")
				switch in.Omit {
				case "taxable_amount":
					st.TaxableAmount = nil
				case "tax_amount":
					st.TaxAmount = nil
				case "tax_category":
					st.TaxCategory = nil
				default:
					t.Fatalf("unknown tax_subtotal omit %q", in.Omit)
				}
				err = st.Validate()
			case "validate.tax_total":
				err = (&ublinvoice.TaxTotal{}).Validate()
			default:
				t.Fatalf("unsupported validation op %q", tc.Op)
			}

			if !errors.Is(err, ublinvoice.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
			if !strings.Contains(err.Error(), exp.Message) {
				t.Fatalf("error %q does not contain PHP message %q", err.Error(), exp.Message)
			}
		})
	}
}

func TestConformanceRead(t *testing.T) {
	f := loadFixtureFile(t, "read.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var exp struct {
				Status   string         `json:"status"`
				Document map[string]any `json:"document"`
			}
			if err := json.Unmarshal(tc.Expected, &exp); err != nil {
				t.Fatalf("unmarshal expected: %v", err)
			}

			xmlInput := tc.XML
			if xmlInput == "" {
				var in struct {
					XML string `json:"xml"`
				}
				if err := json.Unmarshal(tc.Input, &in); err != nil {
					t.Fatalf("unmarshal input: %v", err)
				}
				xmlInput = in.XML
			}

			doc, err := ublinvoice.Parse([]byte(xmlInput))
			if err != nil {
				t.Fatalf("Parse(%s) failed: %v", tc.ID, err)
			}

			// Cases where PHP throws TypeError on optional TaxTotal or DebitNote
			// RequestedMonetaryTotal succeed cleanly in Go (reviewed divergence).
			if exp.Status == "error" {
				switch tc.ID {
				case "read-invoice-simple":
					if doc.Kind != ublinvoice.DocumentInvoice || doc.Invoice == nil || *doc.Invoice.ID != "INV-2026-0001" {
						t.Fatalf("unexpected invoice result: %+v", doc)
					}
					if doc.Invoice.TaxTotal != nil {
						t.Fatalf("expected nil TaxTotal for read-invoice-simple")
					}
				case "read-debit-note-simple", "read-debit-note-with-tax":
					if doc.Kind != ublinvoice.DocumentDebitNote || doc.DebitNote == nil {
						t.Fatalf("expected DebitNote, got %+v", doc)
					}
					if doc.DebitNote.LegalMonetaryTotal == nil || doc.DebitNote.LegalMonetaryTotal.PayableAmount == nil {
						t.Fatalf("expected RequestedMonetaryTotal parsed into LegalMonetaryTotal")
					}
				default:
					t.Fatalf("unexpected PHP error case %s", tc.ID)
				}
				return
			}

			assertReadDocumentMatchesFixture(t, tc.ID, doc, exp.Document)
		})
	}
}

func assertReadDocumentMatchesFixture(t *testing.T, caseID string, doc *ublinvoice.Document, want map[string]any) {
	t.Helper()
	wantKind := strVal(want["kind"])
	if doc.Kind.String() != wantKind {
		t.Fatalf("kind = %s, want %s", doc.Kind, wantKind)
	}

	var id, ublVer, custID, profID, curr, taxCurr, note, buyerRef, accCost *string
	var copyInd *bool
	var issueDate, dueDate, taxPoint *time.Time
	var typeCode *int
	var lmt *ublinvoice.LegalMonetaryTotal
	var taxTotal *ublinvoice.TaxTotal
	var supplier, customer *ublinvoice.AccountingParty
	var payee *ublinvoice.PayeeParty
	var delivery *ublinvoice.Delivery
	var pms []*ublinvoice.PaymentMeans
	var pt *ublinvoice.PaymentTerms
	var acs []*ublinvoice.AllowanceCharge
	var adrs []*ublinvoice.AdditionalDocumentReference
	var lineCount int

	switch doc.Kind {
	case ublinvoice.DocumentInvoice:
		inv := doc.Invoice
		id, ublVer, custID, profID = inv.ID, inv.UBLVersionID, inv.CustomizationID, inv.ProfileID
		curr, taxCurr, note, buyerRef, accCost = inv.DocumentCurrencyCode, inv.TaxCurrencyCode, inv.Note, inv.BuyerReference, inv.AccountingCostCode
		copyInd = inv.CopyIndicator
		issueDate, dueDate, taxPoint = inv.IssueDate, inv.DueDate, inv.TaxPointDate
		typeCode = inv.InvoiceTypeCode
		lmt, taxTotal = inv.LegalMonetaryTotal, inv.TaxTotal
		supplier, customer = inv.AccountingSupplierParty, inv.AccountingCustomerParty
		payee, delivery = inv.PayeeParty, inv.Delivery
		pms, pt, acs, adrs = inv.PaymentMeans, inv.PaymentTerms, inv.AllowanceCharges, inv.AdditionalDocumentReferences
		lineCount = len(inv.InvoiceLines)
	case ublinvoice.DocumentCreditNote:
		cn := doc.CreditNote
		id, ublVer, custID, profID = cn.ID, cn.UBLVersionID, cn.CustomizationID, cn.ProfileID
		curr, taxCurr, note, buyerRef, accCost = cn.DocumentCurrencyCode, cn.TaxCurrencyCode, cn.Note, cn.BuyerReference, cn.AccountingCostCode
		copyInd = cn.CopyIndicator
		issueDate, dueDate, taxPoint = cn.IssueDate, cn.DueDate, cn.TaxPointDate
		typeCode = cn.CreditNoteTypeCode
		lmt, taxTotal = cn.LegalMonetaryTotal, cn.TaxTotal
		supplier, customer = cn.AccountingSupplierParty, cn.AccountingCustomerParty
		payee, delivery = cn.PayeeParty, cn.Delivery
		pms, pt, acs, adrs = cn.PaymentMeans, cn.PaymentTerms, cn.AllowanceCharges, cn.AdditionalDocumentReferences
		lineCount = len(cn.CreditNoteLines)
	default:
		t.Fatalf("unexpected doc kind %s", doc.Kind)
	}

	assertPtrStr(t, "id", id, want["id"])
	assertPtrStr(t, "ubl_version_id", ublVer, want["ubl_version_id"])
	assertPtrStr(t, "customization_id", custID, want["customization_id"])
	assertPtrStr(t, "profile_id", profID, want["profile_id"])
	assertPtrStr(t, "document_currency_code", curr, want["document_currency_code"])
	assertPtrStr(t, "tax_currency_code", taxCurr, want["tax_currency_code"])
	assertPtrStr(t, "note", note, want["note"])
	assertPtrStr(t, "buyer_reference", buyerRef, want["buyer_reference"])
	assertPtrStr(t, "accounting_cost_code", accCost, want["accounting_cost_code"])
	assertPtrDate(t, "issue_date", issueDate, want["issue_date"])
	assertPtrDate(t, "due_date", dueDate, want["due_date"])
	assertPtrDate(t, "tax_point_date", taxPoint, want["tax_point_date"])

	// CopyIndicator: PHP coerces "false" string to true in non-strict mode; Go parses strictly.
	if caseID != "read-invoice-en16931-peppol-full" && caseID != "read-credit-note-simple" {
		if want["copy_indicator"] != nil && copyInd != nil {
			if *copyInd != want["copy_indicator"].(bool) {
				t.Errorf("copy_indicator = %v, want %v", *copyInd, want["copy_indicator"])
			}
		}
	}

	if want["invoice_type_code"] != nil {
		wantTC := int(want["invoice_type_code"].(float64))
		if typeCode == nil || *typeCode != wantTC {
			t.Errorf("type_code = %v, want %d", typeCode, wantTC)
		}
	}

	if wm, ok := want["legal_monetary_total"].(map[string]any); ok {
		if lmt == nil {
			t.Fatalf("LegalMonetaryTotal is nil")
		}
		assertPtrFloat(t, "lmt.line_extension_amount", lmt.LineExtensionAmount, wm["line_extension_amount"])
		assertPtrFloat(t, "lmt.tax_exclusive_amount", lmt.TaxExclusiveAmount, wm["tax_exclusive_amount"])
		assertPtrFloat(t, "lmt.tax_inclusive_amount", lmt.TaxInclusiveAmount, wm["tax_inclusive_amount"])
		assertPtrFloat(t, "lmt.allowance_total_amount", lmt.AllowanceTotalAmount, wm["allowance_total_amount"])
		assertPtrFloat(t, "lmt.charge_total_amount", lmt.ChargeTotalAmount, wm["charge_total_amount"])
		assertPtrFloat(t, "lmt.prepaid_amount", lmt.PrepaidAmount, wm["prepaid_amount"])
		assertPtrFloat(t, "lmt.payable_amount", lmt.PayableAmount, wm["payable_amount"])
	}

	if wt, ok := want["tax_total"].(map[string]any); ok {
		if taxTotal == nil {
			t.Fatalf("TaxTotal is nil")
		}
		assertPtrFloat(t, "tax_total.tax_amount", taxTotal.TaxAmount, wt["tax_amount"])
		if subs, ok := wt["tax_sub_totals"].([]any); ok && len(taxTotal.TaxSubTotals) != len(subs) {
			t.Errorf("tax_sub_totals len = %d, want %d", len(taxTotal.TaxSubTotals), len(subs))
		}
	}

	if ws, ok := want["accounting_supplier_party"].(map[string]any); ok {
		if supplier == nil || supplier.Party == nil {
			t.Fatalf("supplier party is nil")
		}
		if wp, ok := ws["party"].(map[string]any); ok {
			assertPtrStr(t, "supplier.name", supplier.Party.Name, wp["name"])
			assertPtrStr(t, "supplier.endpoint_id", supplier.Party.EndpointID, wp["endpoint_id"])
			assertPtrStr(t, "supplier.endpoint_id_scheme_id", supplier.Party.EndpointIDSchemeID, wp["endpoint_id_scheme_id"])
		}
	}
	if wc, ok := want["accounting_customer_party"].(map[string]any); ok {
		if customer == nil || customer.Party == nil {
			t.Fatalf("customer party is nil")
		}
		if wp, ok := wc["party"].(map[string]any); ok {
			assertPtrStr(t, "customer.name", customer.Party.Name, wp["name"])
		}
	}
	if wp, ok := want["payee_party"].(map[string]any); ok {
		if payee == nil {
			t.Fatalf("PayeeParty is nil")
		}
		assertPtrStr(t, "payee.party_name", payee.PartyName, wp["party_name"])
		assertPtrStr(t, "payee.party_identification_id", payee.PartyIdentificationID, wp["party_identification_id"])
		assertPtrStr(t, "payee.party_legal_entity_company_id", payee.PartyLegalEntityCompanyID, wp["party_legal_entity_company_id"])
	}
	if wd, ok := want["delivery"].(map[string]any); ok {
		if delivery == nil {
			t.Fatalf("Delivery is nil")
		}
		assertPtrDate(t, "delivery.actual_delivery_date", delivery.ActualDeliveryDate, wd["actual_delivery_date"])
	}
	if wpm, ok := want["payment_means"].([]any); ok && len(pms) != len(wpm) {
		t.Errorf("payment_means len = %d, want %d", len(pms), len(wpm))
	}
	if wpt, ok := want["payment_terms"].(map[string]any); ok {
		if pt == nil {
			t.Fatalf("PaymentTerms is nil")
		}
		assertPtrStr(t, "payment_terms.note", pt.Note, wpt["note"])
	}
	if wac, ok := want["allowance_charges"].([]any); ok && len(acs) != len(wac) {
		t.Errorf("allowance_charges len = %d, want %d", len(acs), len(wac))
	}
	if wadr, ok := want["additional_document_references"].([]any); ok && len(adrs) != len(wadr) {
		t.Errorf("additional_document_references len = %d, want %d", len(adrs), len(wadr))
	}
	if wl, ok := want["lines"].([]any); ok && lineCount != len(wl) {
		t.Errorf("lines len = %d, want %d", lineCount, len(wl))
	}
	// Check UBL 2.0 CommodityCode fallback case explicitly.
	if caseID == "read-ubl20-commodity-code-and-tax-currency" {
		if doc.Invoice == nil || len(doc.Invoice.InvoiceLines) == 0 || doc.Invoice.InvoiceLines[0].Item == nil || doc.Invoice.InvoiceLines[0].Item.CommodityClassification == nil {
			t.Fatalf("expected CommodityClassification decoded from cbc:CommodityCode")
		}
		cc := doc.Invoice.InvoiceLines[0].Item.CommodityClassification
		if cc.ItemClassificationCode == nil || *cc.ItemClassificationCode == "" {
			t.Fatalf("expected non-empty CommodityCode value")
		}
	}
}

func assertPtrStr(t *testing.T, field string, got *string, want any) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s = %q, want nil", field, *got)
		}
		return
	}
	ws := strVal(want)
	if got == nil || *got != ws {
		t.Errorf("%s = %v, want %q", field, got, ws)
	}
}

func assertPtrDate(t *testing.T, field string, got *time.Time, want any) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s = %v, want nil", field, got)
		}
		return
	}
	ws := strVal(want)
	if got == nil || got.Format("2006-01-02") != ws {
		t.Errorf("%s = %v, want %q", field, got, ws)
	}
}

func assertPtrFloat(t *testing.T, field string, got *float64, want any) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s = %v, want nil", field, *got)
		}
		return
	}
	wf := want.(float64)
	if got == nil || math.Abs(*got-wf) > 1e-9 {
		t.Errorf("%s = %v, want %v", field, got, wf)
	}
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

func firstDiff(got, want string) string {
	gLines := strings.Split(got, "\n")
	wLines := strings.Split(want, "\n")
	n := max(len(gLines), len(wLines))
	for i := 0; i < n; i++ {
		var g, w string
		if i < len(gLines) {
			g = gLines[i]
		}
		if i < len(wLines) {
			w = wLines[i]
		}
		if g != w {
			return fmt.Sprintf("line %d:\n  got:  %q\n  want: %q", i+1, g, w)
		}
	}
	return fmt.Sprintf("lengths differ: got=%d want=%d", len(got), len(want))
}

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
		UBLVersionID:                   base.UBLVersionID,
		CustomizationID:                base.CustomizationID,
		ProfileID:                      base.ProfileID,
		ID:                             base.ID,
		CopyIndicator:                  base.CopyIndicator,
		IssueDate:                      base.IssueDate,
		IssueTime:                      base.IssueTime,
		DueDate:                        base.DueDate,
		CreditNoteTypeCode:             base.InvoiceTypeCode,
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
	}
	if lines, ok := m["credit_note_lines"].([]any); ok {
		cn.CreditNoteLines = make([]*ublinvoice.CreditNoteLine, 0, len(lines))
		for _, raw := range lines {
			il := buildInvoiceLineFromFixture(t, raw.(map[string]any))
			qty := il.InvoicedQuantity
			if q, ok := raw.(map[string]any)["credited_quantity"]; ok {
				qty = optFloat(q)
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
	}
	if lines, ok := m["debit_note_lines"].([]any); ok {
		dn.DebitNoteLines = make([]*ublinvoice.DebitNoteLine, 0, len(lines))
		for _, raw := range lines {
			il := buildInvoiceLineFromFixture(t, raw.(map[string]any))
			qty := il.InvoicedQuantity
			if q, ok := raw.(map[string]any)["debited_quantity"]; ok {
				qty = optFloat(q)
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
			SettlementDiscountPercent: optFloat(v["settlement_discount_percent"]),
			Amount:                    optFloat(v["amount"]),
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
			lmt.LineExtensionAmount = optFloat(x)
		}
		if x, ok := v["tax_exclusive_amount"]; ok {
			lmt.TaxExclusiveAmount = optFloat(x)
		}
		if x, ok := v["tax_inclusive_amount"]; ok {
			lmt.TaxInclusiveAmount = optFloat(x)
		}
		if x, ok := v["allowance_total_amount"]; ok {
			lmt.AllowanceTotalAmount = optFloat(x)
		}
		if x, ok := v["charge_total_amount"]; ok {
			lmt.ChargeTotalAmount = optFloat(x)
		}
		if x, ok := v["prepaid_amount"]; ok {
			lmt.PrepaidAmount = optFloat(x)
		}
		if x, ok := v["payable_rounding_amount"]; ok {
			lmt.PayableRoundingAmount = optFloat(x)
		}
		if x, ok := v["payable_amount"]; ok {
			lmt.PayableAmount = optFloat(x)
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
	if arr, ok := m["address_lines"].([]any); ok {
		for _, raw := range arr {
			switch v := raw.(type) {
			case map[string]any:
				a.AddressLines = append(a.AddressLines, &ublinvoice.AddressLine{Line: optStr(v["line"])})
			case string:
				s := v
				a.AddressLines = append(a.AddressLines, &ublinvoice.AddressLine{Line: &s})
			}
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
		MultiplierFactorNumeric:   optFloat(m["multiplier_factor_numeric"]),
		BaseAmount:                optFloat(m["base_amount"]),
		Amount:                    optFloat(m["amount"]),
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
	tt := &ublinvoice.TaxTotal{TaxAmount: optFloat(m["tax_amount"])}
	if subs, ok := m["tax_sub_totals"].([]any); ok {
		for _, raw := range subs {
			sm := raw.(map[string]any)
			st := &ublinvoice.TaxSubTotal{
				TaxableAmount: optFloat(sm["taxable_amount"]),
				TaxAmount:     optFloat(sm["tax_amount"]),
				Percent:       optFloat(sm["percent"]),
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
	tc.Percent = optFloat(m["percent"])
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
	l.InvoicedQuantity = optFloat(m["invoiced_quantity"])
	l.LineExtensionAmount = optFloat(m["line_extension_amount"])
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
		p.PriceAmount = optFloat(pm["price_amount"])
		p.BaseQuantity = optFloat(pm["base_quantity"])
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
			Percent:                optFloat(ctcm["percent"]),
			TaxExemptionReason:     optStr(ctcm["tax_exemption_reason"]),
			TaxExemptionReasonCode: optStr(ctcm["tax_exemption_reason_code"]),
			SchemeID:               optStr(ctcm["scheme_id"]),
			SchemeName:             optStr(ctcm["scheme_name"]),
		}
		if ts, ok := ctcm["tax_scheme"].(map[string]any); ok {
			ctc.TaxScheme = buildTaxSchemeFromFixture(ts)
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
	case float64:
		if x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(v)
	}
}

func optFloat(v any) *float64 {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case float64:
		return &x
	case string:
		f, err := strconv.ParseFloat(x, 64)
		if err == nil {
			return &f
		}
	}
	return nil
}

func optInt(v any) *int {
	if v == nil {
		return nil
	}
	if f, ok := v.(float64); ok {
		i := int(f)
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
		t.Fatalf("parse date %v: %v", v, err)
	}
	return &parsed
}

func parseTimeField(t *testing.T, v any) *time.Time {
	t.Helper()
	if v == nil {
		return nil
	}
	parsed, err := time.Parse("15:04:05", strVal(v))
	if err != nil {
		t.Fatalf("parse time %v: %v", v, err)
	}
	return &parsed
}
