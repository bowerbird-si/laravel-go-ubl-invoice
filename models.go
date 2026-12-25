// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License).

package ublinvoice

import (
	"os"
	"strings"
	"time"
)

// DefaultPaymentMeansCodeAttributes returns the default XML attributes used on
// cbc:PaymentMeansCode, matching NumNum\UBL\PaymentMeans in PHP.
func DefaultPaymentMeansCodeAttributes() []XMLAttr {
	return []XMLAttr{
		{Name: "listID", Value: "UN/ECE 4461"},
		{Name: "listName", Value: "Payment Means"},
		{Name: "listURI", Value: "http://docs.oasis-open.org/ubl/os-UBL-2.0-update/cl/gc/default/PaymentMeansCode-2.0.gc"},
	}
}

// DefaultTaxCategoryIDAttributes returns the default XML attributes used on
// cbc:ID inside cac:TaxCategory, matching NumNum\UBL\TaxCategory in PHP.
func DefaultTaxCategoryIDAttributes() []XMLAttr {
	return []XMLAttr{
		{Name: "schemeID", Value: UNCL5305SchemeID},
		{Name: "schemeName", Value: "Duty or tax or fee category"},
	}
}

// Invoice represents an OASIS UBL 2.1 Invoice document, corresponding to
// NumNum\UBL\Invoice in PHP.
type Invoice struct {
	UBLVersionID                 *string
	CustomizationID              *string
	ProfileID                    *string
	ID                           *string
	CopyIndicator                *bool
	IssueDate                    *time.Time
	IssueTime                    *time.Time
	DueDate                      *time.Time
	InvoiceTypeCode              *int
	Note                         *string
	TaxPointDate                 *time.Time
	DocumentCurrencyCode         *string
	TaxCurrencyCode              *string
	AccountingCostCode           *string
	BuyerReference               *string
	InvoicePeriod                *InvoicePeriod
	OrderReference               *OrderReference
	BillingReference             *BillingReference
	ContractDocumentReference    *ContractDocumentReference
	DespatchDocumentReference    *DespatchDocumentReference
	ReceiptDocumentReference     *ReceiptDocumentReference
	AdditionalDocumentReferences []*AdditionalDocumentReference
	OriginatorDocumentReference  *OriginatorDocumentReference
	ProjectReference             *ProjectReference
	AccountingSupplierParty      *AccountingParty
	AccountingCustomerParty      *AccountingParty
	PayeeParty                   *PayeeParty
	Delivery                     *Delivery
	PaymentMeans                 []*PaymentMeans
	PaymentTerms                 *PaymentTerms
	AllowanceCharges             []*AllowanceCharge
	TaxTotal                     *TaxTotal
	LegalMonetaryTotal           *LegalMonetaryTotal
	InvoiceLines                 []*InvoiceLine
}

// NewInvoice constructs an Invoice with the same defaults as PHP's new Invoice():
// UBLVersionID "2.1", CustomizationID "1.0", InvoiceTypeCode 380, and
// DocumentCurrencyCode "EUR".
func NewInvoice() *Invoice {
	return &Invoice{
		UBLVersionID:         Ptr("2.1"),
		CustomizationID:      Ptr("1.0"),
		InvoiceTypeCode:      Ptr(InvoiceTypeInvoice),
		DocumentCurrencyCode: Ptr("EUR"),
	}
}

// Validate checks required Invoice fields before XML serialization, matching
// PHP Invoice::validate().
func (inv *Invoice) Validate() error {
	if inv == nil {
		return validationErr("invoice", "invoice is nil")
	}
	if inv.ID == nil {
		return validationErr("ID", "Missing invoice id")
	}
	if inv.IssueDate == nil {
		return validationErr("IssueDate", "Invalid invoice issueDate")
	}
	if inv.InvoiceTypeCode == nil {
		return validationErr("InvoiceTypeCode", "Missing invoice invoiceTypeCode")
	}
	if inv.AccountingSupplierParty == nil {
		return validationErr("AccountingSupplierParty", "Missing invoice accountingSupplierParty")
	}
	if inv.AccountingCustomerParty == nil {
		return validationErr("AccountingCustomerParty", "Missing invoice accountingCustomerParty")
	}
	if inv.InvoiceLines == nil {
		return validationErr("InvoiceLines", "Missing invoice lines")
	}
	if inv.LegalMonetaryTotal == nil {
		return validationErr("LegalMonetaryTotal", "Missing invoice LegalMonetaryTotal")
	}
	return nil
}

// CreditNote represents an OASIS UBL 2.1 CreditNote document, corresponding to
// NumNum\UBL\CreditNote in PHP.
type CreditNote struct {
	UBLVersionID                 *string
	CustomizationID              *string
	ProfileID                    *string
	ID                           *string
	CopyIndicator                *bool
	IssueDate                    *time.Time
	IssueTime                    *time.Time
	DueDate                      *time.Time
	CreditNoteTypeCode           *int
	Note                         *string
	TaxPointDate                 *time.Time
	DocumentCurrencyCode         *string
	TaxCurrencyCode              *string
	AccountingCostCode           *string
	BuyerReference               *string
	InvoicePeriod                *InvoicePeriod
	OrderReference               *OrderReference
	BillingReference             *BillingReference
	ContractDocumentReference    *ContractDocumentReference
	DespatchDocumentReference    *DespatchDocumentReference
	ReceiptDocumentReference     *ReceiptDocumentReference
	AdditionalDocumentReferences []*AdditionalDocumentReference
	OriginatorDocumentReference  *OriginatorDocumentReference
	ProjectReference             *ProjectReference
	AccountingSupplierParty      *AccountingParty
	AccountingCustomerParty      *AccountingParty
	PayeeParty                   *PayeeParty
	Delivery                     *Delivery
	PaymentMeans                 []*PaymentMeans
	PaymentTerms                 *PaymentTerms
	AllowanceCharges             []*AllowanceCharge
	TaxTotal                     *TaxTotal
	LegalMonetaryTotal           *LegalMonetaryTotal
	CreditNoteLines              []*CreditNoteLine
}

// NewCreditNote constructs a CreditNote with PHP's defaults: UBLVersionID "2.1",
// CustomizationID "1.0", CreditNoteTypeCode 381, and DocumentCurrencyCode "EUR".
func NewCreditNote() *CreditNote {
	return &CreditNote{
		UBLVersionID:         Ptr("2.1"),
		CustomizationID:      Ptr("1.0"),
		CreditNoteTypeCode:   Ptr(InvoiceTypeCreditNote),
		DocumentCurrencyCode: Ptr("EUR"),
	}
}

// Validate checks required CreditNote fields before XML serialization.
func (cn *CreditNote) Validate() error {
	if cn == nil {
		return validationErr("creditNote", "credit note is nil")
	}
	if cn.ID == nil {
		return validationErr("ID", "Missing invoice id")
	}
	if cn.IssueDate == nil {
		return validationErr("IssueDate", "Invalid invoice issueDate")
	}
	if cn.CreditNoteTypeCode == nil {
		return validationErr("CreditNoteTypeCode", "Missing invoice invoiceTypeCode")
	}
	if cn.AccountingSupplierParty == nil {
		return validationErr("AccountingSupplierParty", "Missing invoice accountingSupplierParty")
	}
	if cn.AccountingCustomerParty == nil {
		return validationErr("AccountingCustomerParty", "Missing invoice accountingCustomerParty")
	}
	if cn.CreditNoteLines == nil {
		return validationErr("CreditNoteLines", "Missing invoice lines")
	}
	if cn.LegalMonetaryTotal == nil {
		return validationErr("LegalMonetaryTotal", "Missing invoice LegalMonetaryTotal")
	}
	return nil
}

// DebitNote represents an OASIS UBL 2.1 DebitNote document, corresponding to
// NumNum\UBL\DebitNote in PHP.
type DebitNote struct {
	UBLVersionID                 *string
	CustomizationID              *string
	ProfileID                    *string
	ID                           *string
	CopyIndicator                *bool
	IssueDate                    *time.Time
	IssueTime                    *time.Time
	DueDate                      *time.Time
	DebitNoteTypeCode            *int
	Note                         *string
	TaxPointDate                 *time.Time
	DocumentCurrencyCode         *string
	TaxCurrencyCode              *string
	AccountingCostCode           *string
	BuyerReference               *string
	InvoicePeriod                *InvoicePeriod
	OrderReference               *OrderReference
	BillingReference             *BillingReference
	ContractDocumentReference    *ContractDocumentReference
	DespatchDocumentReference    *DespatchDocumentReference
	ReceiptDocumentReference     *ReceiptDocumentReference
	AdditionalDocumentReferences []*AdditionalDocumentReference
	OriginatorDocumentReference  *OriginatorDocumentReference
	ProjectReference             *ProjectReference
	AccountingSupplierParty      *AccountingParty
	AccountingCustomerParty      *AccountingParty
	PayeeParty                   *PayeeParty
	Delivery                     *Delivery
	PaymentMeans                 []*PaymentMeans
	PaymentTerms                 *PaymentTerms
	AllowanceCharges             []*AllowanceCharge
	TaxTotal                     *TaxTotal
	LegalMonetaryTotal           *LegalMonetaryTotal
	DebitNoteLines               []*DebitNoteLine
}

// NewDebitNote constructs a DebitNote with PHP's defaults: UBLVersionID "2.1",
// CustomizationID "1.0", DebitNoteTypeCode 383, and DocumentCurrencyCode "EUR".
func NewDebitNote() *DebitNote {
	return &DebitNote{
		UBLVersionID:         Ptr("2.1"),
		CustomizationID:      Ptr("1.0"),
		DebitNoteTypeCode:    Ptr(InvoiceTypeDebitNote),
		DocumentCurrencyCode: Ptr("EUR"),
	}
}

// Validate checks required DebitNote fields before XML serialization.
func (dn *DebitNote) Validate() error {
	if dn == nil {
		return validationErr("debitNote", "debit note is nil")
	}
	if dn.ID == nil {
		return validationErr("ID", "Missing invoice id")
	}
	if dn.IssueDate == nil {
		return validationErr("IssueDate", "Invalid invoice issueDate")
	}
	if dn.DebitNoteTypeCode == nil {
		return validationErr("DebitNoteTypeCode", "Missing invoice invoiceTypeCode")
	}
	if dn.AccountingSupplierParty == nil {
		return validationErr("AccountingSupplierParty", "Missing invoice accountingSupplierParty")
	}
	if dn.AccountingCustomerParty == nil {
		return validationErr("AccountingCustomerParty", "Missing invoice accountingCustomerParty")
	}
	if dn.DebitNoteLines == nil {
		return validationErr("DebitNoteLines", "Missing invoice lines")
	}
	if dn.LegalMonetaryTotal == nil {
		return validationErr("LegalMonetaryTotal", "Missing invoice LegalMonetaryTotal")
	}
	return nil
}

// AccountingParty wraps a supplier or customer Party, matching NumNum\UBL\AccountingParty.
type AccountingParty struct {
	SupplierAssignedAccountID *string
	Party                     *Party
	AccountingContact         *Contact
}

// Party describes a business party, matching NumNum\UBL\Party.
type Party struct {
	Name                          *string
	PartyIdentificationID         *string
	PartyIdentificationSchemeID   *string
	PartyIdentificationSchemeName *string
	PostalAddress                 *Address
	PhysicalLocation              *Address
	Contact                       *Contact
	PartyTaxScheme                *PartyTaxScheme
	LegalEntity                   *LegalEntity
	EndpointID                    *string
	EndpointIDSchemeID            *string
}

// PayeeParty describes a separate payment recipient, matching NumNum\UBL\PayeeParty.
type PayeeParty struct {
	PartyIdentificationID           *string
	PartyIdentificationSchemeID     *string
	PartyName                       *string
	PartyLegalEntityCompanyID       *string
	PartyLegalEntityCompanySchemeID *string
}

// Address describes a postal or physical address, matching NumNum\UBL\Address.
type Address struct {
	StreetName           *string
	AdditionalStreetName *string
	BuildingNumber       *string
	CityName             *string
	PostalZone           *string
	CountrySubentity     *string
	AddressLines         []*AddressLine
	Country              *Country
}

// AddressLine holds one free-form address line, matching NumNum\UBL\AddressLine.
type AddressLine struct {
	Line *string
}

// Country describes an ISO 3166-1 alpha-2 country, matching NumNum\UBL\Country.
type Country struct {
	IdentificationCode *string
	ListID             *string
}

// Contact describes a party contact person, matching NumNum\UBL\Contact.
type Contact struct {
	ID             *string
	Name           *string
	Telephone      *string
	Telefax        *string
	ElectronicMail *string
}

// LegalEntity describes a party's legal registration, matching NumNum\UBL\LegalEntity.
type LegalEntity struct {
	RegistrationName           *string
	CompanyID                  *string
	CompanyIDAttributes        []XMLAttr
	CompanyLegalForm           *string
	CompanyLegalFormAttributes []XMLAttr
}

// CompanyIDSchemeID returns the schemeID attribute value from CompanyIDAttributes,
// matching PHP LegalEntity::getCompanyIdSchemeId().
func (le *LegalEntity) CompanyIDSchemeID() *string {
	if le == nil {
		return nil
	}
	if v, ok := AttrValue(le.CompanyIDAttributes, "schemeID"); ok {
		return &v
	}
	return nil
}

// PartyTaxScheme describes a party's tax registration, matching NumNum\UBL\PartyTaxScheme.
type PartyTaxScheme struct {
	RegistrationName *string
	CompanyID        *string
	TaxScheme        *TaxScheme
}

// Validate checks that TaxScheme is present, matching PHP PartyTaxScheme::validate().
func (pts *PartyTaxScheme) Validate() error {
	if pts == nil || pts.TaxScheme == nil {
		return validationErr("TaxScheme", "Missing TaxScheme")
	}
	return nil
}

// TaxScheme identifies a tax scheme such as VAT, matching NumNum\UBL\TaxScheme.
type TaxScheme struct {
	ID           *string
	Name         *string
	TaxTypeCode  *string
	CurrencyCode *string
}

// Delivery describes delivery date, location, and party, matching NumNum\UBL\Delivery.
type Delivery struct {
	ActualDeliveryDate *time.Time
	DeliveryLocation   *Address
	DeliveryParty      *Party
}

// PaymentMeans describes payment instructions, matching NumNum\UBL\PaymentMeans.
type PaymentMeans struct {
	PaymentMeansCode           *string
	PaymentMeansCodeAttributes []XMLAttr
	PaymentDueDate             *time.Time
	InstructionID              *string
	InstructionNote            *string
	PaymentID                  *string
	PayeeFinancialAccount      *PayeeFinancialAccount
	PaymentMandate             *PaymentMandate
}

// NewPaymentMeans constructs a PaymentMeans with PHP's defaults:
// PaymentMeansCode "1" and DefaultPaymentMeansCodeAttributes().
func NewPaymentMeans() *PaymentMeans {
	return &PaymentMeans{
		PaymentMeansCode:           Ptr(UNCL4461InstrumentNotDefined),
		PaymentMeansCodeAttributes: DefaultPaymentMeansCodeAttributes(),
	}
}

// PayeeFinancialAccount describes the payee bank account, matching
// NumNum\UBL\PayeeFinancialAccount.
type PayeeFinancialAccount struct {
	ID                         *string
	Name                       *string
	FinancialInstitutionBranch *FinancialInstitutionBranch
}

// FinancialInstitutionBranch identifies a bank branch (for example BIC), matching
// NumNum\UBL\FinancialInstitutionBranch.
type FinancialInstitutionBranch struct {
	ID *string
}

// PaymentMandate describes a direct-debit mandate, matching NumNum\UBL\PaymentMandate.
type PaymentMandate struct {
	ID                    *string
	PayeeFinancialAccount *PayeeFinancialAccount
}

// PaymentTerms describes payment terms and optional early-settlement discount,
// matching NumNum\UBL\PaymentTerms.
type PaymentTerms struct {
	Note                      *string
	SettlementDiscountPercent *Decimal
	Amount                    *Decimal
	SettlementPeriod          *SettlementPeriod
}

// SettlementPeriod describes a settlement period, matching NumNum\UBL\SettlementPeriod.
type SettlementPeriod struct {
	StartDate *time.Time
	EndDate   *time.Time
}

// Validate checks that at least one of StartDate or EndDate is set (BR-CO-19),
// matching PHP SettlementPeriod::validate().
func (sp *SettlementPeriod) Validate() error {
	if sp == nil || (sp.StartDate == nil && sp.EndDate == nil) {
		return validationErr("SettlementPeriod", "Missing startDate or endDate - at least one is required (BR-CO-19)")
	}
	return nil
}

// AllowanceCharge describes a document-level, line-level, or price-level
// discount (ChargeIndicator false) or charge (ChargeIndicator true), matching
// NumNum\UBL\AllowanceCharge.
type AllowanceCharge struct {
	ChargeIndicator           bool
	AllowanceChargeReasonCode *string
	AllowanceChargeReason     *string
	MultiplierFactorNumeric   *Decimal
	BaseAmount                *Decimal
	Amount                    *Decimal
	TaxCategory               *TaxCategory
}

// TaxTotal holds document or line tax totals, matching NumNum\UBL\TaxTotal.
type TaxTotal struct {
	TaxAmount    *Decimal
	TaxSubTotals []*TaxSubTotal
}

// Validate checks that TaxAmount is set and finite, matching PHP TaxTotal::validate().
func (tt *TaxTotal) Validate() error {
	if tt == nil || tt.TaxAmount == nil {
		return validationErr("TaxAmount", "Missing taxtotal taxamount")
	}
	return nil
}

// TaxSubTotal holds one tax category subtotal, matching NumNum\UBL\TaxSubTotal.
type TaxSubTotal struct {
	TaxableAmount *Decimal
	TaxAmount     *Decimal
	TaxCategory   *TaxCategory
	Percent       *Decimal
}

// Validate checks required fields on TaxSubTotal, matching PHP TaxSubTotal::validate().
func (ts *TaxSubTotal) Validate() error {
	if ts == nil {
		return validationErr("TaxSubTotal", "tax subtotal is nil")
	}
	if ts.TaxableAmount == nil {
		return validationErr("TaxableAmount", "Missing taxsubtotal taxableAmount")
	}
	if ts.TaxAmount == nil {
		return validationErr("TaxAmount", "Missing taxsubtotal taxamount")
	}
	if ts.TaxCategory == nil {
		return validationErr("TaxCategory", "Missing taxsubtotal taxcategory")
	}
	return nil
}

// TaxCategory describes a tax category under TaxSubtotal or AllowanceCharge,
// matching NumNum\UBL\TaxCategory.
type TaxCategory struct {
	ID                     *string
	IDAttributes           []XMLAttr
	Name                   *string
	Percent                *Decimal
	TaxScheme              *TaxScheme
	TaxExemptionReason     *string
	TaxExemptionReasonCode *string
}

// NewTaxCategory constructs a TaxCategory with DefaultTaxCategoryIDAttributes().
func NewTaxCategory() *TaxCategory {
	return &TaxCategory{
		IDAttributes: DefaultTaxCategoryIDAttributes(),
	}
}

// EffectiveID returns ID if non-empty, otherwise infers UNCL5305StandardRate ("S")
// when Percent > 0 or UNCL5305ZeroRatedGoods ("Z") when Percent <= 0, matching
// PHP TaxCategory::getId().
func (tc *TaxCategory) EffectiveID() *string {
	if tc == nil {
		return nil
	}
	if tc.ID != nil && *tc.ID != "" && *tc.ID != "0" {
		return tc.ID
	}
	// Note: in PHP `!empty("0")` is false! Wait: in SimpleInvoiceTest.php line 114,
	// `setId(0)` sets `$this->id = "0"` and `percent = .21`. In PHP `!empty("0")` is false,
	// so PHP falls through to Percent > 0 -> "S"! Match PHP's exact `!empty($this->id)` rule.
	if tc.Percent != nil {
		return Ptr(effectiveTaxCategoryID(*tc.Percent))
	}
	return nil
}

// Validate checks that EffectiveID() is non-nil, matching PHP TaxCategory::validate().
func (tc *TaxCategory) Validate() error {
	if tc == nil || tc.EffectiveID() == nil {
		return validationErr("ID", "Missing taxcategory id")
	}
	// The UBL 2.1 schema requires a tax scheme under a tax category; PHP writes the document
	// without one.
	if tc.TaxScheme == nil {
		return validationErr("TaxScheme", "Missing taxcategory taxscheme")
	}
	return nil
}

// ClassifiedTaxCategory describes an item's tax classification, matching
// NumNum\UBL\ClassifiedTaxCategory.
type ClassifiedTaxCategory struct {
	ID                     *string
	Name                   *string
	Percent                *Decimal
	TaxScheme              *TaxScheme
	TaxExemptionReason     *string
	TaxExemptionReasonCode *string
	SchemeID               *string
	SchemeName             *string
}

// EffectiveID returns ID if non-empty (by PHP's !empty semantics), otherwise
// infers "S" when Percent > 0 or "Z" when Percent <= 0, matching PHP
// ClassifiedTaxCategory::getId().
func (ctc *ClassifiedTaxCategory) EffectiveID() *string {
	if ctc == nil {
		return nil
	}
	if ctc.ID != nil && *ctc.ID != "" && *ctc.ID != "0" {
		return ctc.ID
	}
	if ctc.Percent != nil {
		return Ptr(effectiveTaxCategoryID(*ctc.Percent))
	}
	return nil
}

// Validate checks that EffectiveID() is non-nil, matching PHP
// ClassifiedTaxCategory::validate().
func (ctc *ClassifiedTaxCategory) Validate() error {
	if ctc == nil || ctc.EffectiveID() == nil {
		return validationErr("ID", "Missing taxcategory id")
	}
	// The UBL 2.1 schema requires a tax scheme under a classified tax category; PHP writes the
	// document without one.
	if ctc.TaxScheme == nil {
		return validationErr("TaxScheme", "Missing taxcategory taxscheme")
	}
	return nil
}

// LegalMonetaryTotal holds the document monetary totals, matching
// NumNum\UBL\LegalMonetaryTotal.
type LegalMonetaryTotal struct {
	LineExtensionAmount   *Decimal
	TaxExclusiveAmount    *Decimal
	TaxInclusiveAmount    *Decimal
	AllowanceTotalAmount  *Decimal
	ChargeTotalAmount     *Decimal
	PrepaidAmount         *Decimal
	PayableAmount         *Decimal
	PayableRoundingAmount *Decimal
}

// NewLegalMonetaryTotal constructs a LegalMonetaryTotal with PHP's zero defaults
// for LineExtensionAmount, TaxExclusiveAmount, TaxInclusiveAmount, and PayableAmount.
func NewLegalMonetaryTotal() *LegalMonetaryTotal {
	return &LegalMonetaryTotal{
		LineExtensionAmount: Ptr(decimalZero),
		TaxExclusiveAmount:  Ptr(decimalZero),
		TaxInclusiveAmount:  Ptr(decimalZero),
		PayableAmount:       Ptr(decimalZero),
	}
}

// InvoiceLine describes one invoice line, matching NumNum\UBL\InvoiceLine.
type InvoiceLine struct {
	ID                  *string
	InvoicedQuantity    *Decimal
	LineExtensionAmount *Decimal
	UnitCode            *string
	UnitCodeListID      *string
	TaxTotal            *TaxTotal
	InvoicePeriod       *InvoicePeriod
	OrderLineReference  *OrderLineReference
	Note                *string
	Item                *Item
	Price               *Price
	AccountingCostCode  *string
	AccountingCost      *string
	AllowanceCharges    []*AllowanceCharge
}

// NewInvoiceLine constructs an InvoiceLine with UnitCode defaulted to UnitCodeUnit ("C62").
func NewInvoiceLine() *InvoiceLine {
	return &InvoiceLine{
		UnitCode: Ptr(UnitCodeUnit),
	}
}

// CreditNoteLine describes one credit note line, matching NumNum\UBL\CreditNoteLine.
type CreditNoteLine struct {
	ID                  *string
	CreditedQuantity    *Decimal
	LineExtensionAmount *Decimal
	UnitCode            *string
	UnitCodeListID      *string
	TaxTotal            *TaxTotal
	InvoicePeriod       *InvoicePeriod
	OrderLineReference  *OrderLineReference
	Note                *string
	Item                *Item
	Price               *Price
	AccountingCostCode  *string
	AccountingCost      *string
	AllowanceCharges    []*AllowanceCharge
}

// NewCreditNoteLine constructs a CreditNoteLine with UnitCode defaulted to UnitCodeUnit ("C62").
func NewCreditNoteLine() *CreditNoteLine {
	return &CreditNoteLine{
		UnitCode: Ptr(UnitCodeUnit),
	}
}

// DebitNoteLine describes one debit note line, matching NumNum\UBL\DebitNoteLine.
type DebitNoteLine struct {
	ID                  *string
	DebitedQuantity     *Decimal
	LineExtensionAmount *Decimal
	UnitCode            *string
	UnitCodeListID      *string
	TaxTotal            *TaxTotal
	InvoicePeriod       *InvoicePeriod
	OrderLineReference  *OrderLineReference
	Note                *string
	Item                *Item
	Price               *Price
	AccountingCostCode  *string
	AccountingCost      *string
	AllowanceCharges    []*AllowanceCharge
}

// NewDebitNoteLine constructs a DebitNoteLine with UnitCode defaulted to UnitCodeUnit ("C62").
func NewDebitNoteLine() *DebitNoteLine {
	return &DebitNoteLine{
		UnitCode: Ptr(UnitCodeUnit),
	}
}

// Item describes an invoiced product or service, matching NumNum\UBL\Item.
type Item struct {
	Description                          *string
	Name                                 *string
	BuyersItemIdentification             *string
	SellersItemIdentification            *string
	StandardItemIdentification           *string
	StandardItemIdentificationAttributes []XMLAttr
	CommodityClassification              *CommodityClassification
	ClassifiedTaxCategory                *ClassifiedTaxCategory
	OriginCountry                        *Country
	AdditionalItemProperties             []*AdditionalItemProperty
}

// CommodityClassification holds an item classification code, matching
// NumNum\UBL\CommodityClassification.
type CommodityClassification struct {
	ItemClassificationCode          *string
	ItemClassificationListID        *string
	ItemClassificationListVersionID *string
}

// AdditionalItemProperty holds one name/value property of an Item, matching
// NumNum\UBL\AdditionalItemProperty.
type AdditionalItemProperty struct {
	Name  *string
	Value *string
}

// Price describes an item's unit price, matching NumNum\UBL\Price.
type Price struct {
	PriceAmount     *Decimal
	BaseQuantity    *Decimal
	UnitCode        *string
	UnitCodeListID  *string
	AllowanceCharge *AllowanceCharge
}

// NewPrice constructs a Price with UnitCode defaulted to UnitCodeUnit ("C62").
func NewPrice() *Price {
	return &Price{
		UnitCode: Ptr(UnitCodeUnit),
	}
}

// InvoicePeriod describes a billing period, matching NumNum\UBL\InvoicePeriod.
type InvoicePeriod struct {
	StartDate       *time.Time
	EndDate         *time.Time
	DescriptionCode *int
}

// Validate checks that at least one of StartDate, EndDate, or DescriptionCode is set,
// matching PHP InvoicePeriod::validate().
func (ip *InvoicePeriod) Validate() error {
	if ip == nil || (ip.DescriptionCode == nil && ip.StartDate == nil && ip.EndDate == nil) {
		return validationErr("InvoicePeriod", "Missing startDate or endDate or descriptionCode")
	}
	return nil
}

// OrderReference links to a purchase order, matching NumNum\UBL\OrderReference.
type OrderReference struct {
	ID           *string
	SalesOrderID *string
	IssueDate    *time.Time
}

// OrderLineReference links a line to an order line, matching NumNum\UBL\OrderLineReference.
type OrderLineReference struct {
	LineID *string
}

// Validate checks that LineID is set, matching PHP OrderLineReference::validate().
func (olr *OrderLineReference) Validate() error {
	if olr == nil || olr.LineID == nil {
		return validationErr("LineID", "Missing OrderLineReference LineID")
	}
	return nil
}

// BillingReference links to a preceding invoice, matching NumNum\UBL\BillingReference.
type BillingReference struct {
	InvoiceDocumentReference *InvoiceDocumentReference
}

// Validate checks that InvoiceDocumentReference is set, matching PHP BillingReference::validate().
func (br *BillingReference) Validate() error {
	if br == nil || br.InvoiceDocumentReference == nil {
		return validationErr("InvoiceDocumentReference", "Missing billingreference invoicedocumentreference")
	}
	return nil
}

// InvoiceDocumentReference identifies a referenced invoice, matching
// NumNum\UBL\InvoiceDocumentReference.
type InvoiceDocumentReference struct {
	OriginalInvoiceID *string
	IssueDate         *time.Time
}

// Validate checks that OriginalInvoiceID is set, matching PHP
// InvoiceDocumentReference::validate().
func (idr *InvoiceDocumentReference) Validate() error {
	if idr == nil || idr.OriginalInvoiceID == nil {
		return validationErr("OriginalInvoiceID", "Missing invoicedocumentreference originalinvoiceid")
	}
	return nil
}

// ContractDocumentReference links to a contract, matching NumNum\UBL\ContractDocumentReference.
type ContractDocumentReference struct {
	ID *string
}

// DespatchDocumentReference links to a despatch advice, matching NumNum\UBL\DespatchDocumentReference.
type DespatchDocumentReference struct {
	ID *string
}

// ReceiptDocumentReference links to a receipt advice, matching NumNum\UBL\ReceiptDocumentReference.
type ReceiptDocumentReference struct {
	ID *string
}

// OriginatorDocumentReference links to an originator document, matching
// NumNum\UBL\OriginatorDocumentReference.
type OriginatorDocumentReference struct {
	ID *string
}

// ProjectReference links to a project, matching NumNum\UBL\ProjectReference.
type ProjectReference struct {
	ID *string
}

// AdditionalDocumentReference attaches supporting documents or references,
// matching NumNum\UBL\AdditionalDocumentReference.
type AdditionalDocumentReference struct {
	ID                  *string
	DocumentType        *string
	DocumentTypeCode    *string
	DocumentDescription *string
	Attachment          *Attachment
}

// Attachment embeds binary data (from a file path or base64 string) and/or an
// external URI reference, matching NumNum\UBL\Attachment.
type Attachment struct {
	FilePath          *string
	ExternalReference *string
	Base64Content     *string
	FileName          *string
	MimeType          *string
}

// effectiveTaxCategoryID is the category PHP infers from a percent when the ID is empty: the
// standard rate for one above zero, zero rated goods otherwise.
func effectiveTaxCategoryID(percent Decimal) string {
	if percent.IsNegative() || percent.IsZero() {
		return UNCL5305ZeroRatedGoods
	}
	return UNCL5305StandardRate
}

// Validate checks that the property has its name, which the UBL 2.1 schema requires. PHP writes the
// property without one.
func (p *AdditionalItemProperty) Validate() error {
	if p == nil || p.Name == nil {
		return validationErr("Name", "Missing AdditionalItemProperty Name")
	}
	return nil
}

// Validate checks required Attachment fields before XML serialization, matching
// PHP Attachment::validate().
func (a *Attachment) Validate() error {
	if a == nil {
		return validationErr("Attachment", "attachment is nil")
	}
	if a.FilePath == nil && a.ExternalReference == nil && a.Base64Content == nil {
		return validationErr("Attachment", "Attachment must have a filePath, an externalReference, or a fileContent")
	}
	if a.Base64Content != nil && a.MimeType == nil {
		return validationErr("MimeType", "Using base64Content, you need to define a mimeType by also using setFileMimeType")
	}
	if a.FilePath != nil && strings.ContainsRune(*a.FilePath, '\x00') {
		return validationErr("FilePath", "Attachment filePath contains NUL byte")
	}
	if a.FilePath != nil {
		if _, err := os.Stat(*a.FilePath); err != nil {
			return validationErr("FilePath", "Attachment at filePath does not exist")
		}
	}
	return nil
}

// Validate checks that the line has its text, which the UBL 2.1 schema requires. PHP writes an empty
// cac:AddressLine.
func (al *AddressLine) Validate() error {
	if al == nil || al.Line == nil {
		return validationErr("Line", "Missing AddressLine Line")
	}
	return nil
}
