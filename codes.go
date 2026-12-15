// Provenance: ported from num-num/ubl-invoice v2.4.1 (MIT License).

package ublinvoice

// Invoice type codes from UNCL 1001, matching NumNum\UBL\InvoiceTypeCode in PHP.
const (
	// InvoiceTypeInvoice is commercial invoice (UNCL 1001 code 380).
	InvoiceTypeInvoice = 380
	// InvoiceTypeCreditNote is credit note (UNCL 1001 code 381).
	InvoiceTypeCreditNote = 381
	// InvoiceTypeDebitNote is debit note (UNCL 1001 code 383).
	InvoiceTypeDebitNote = 383
	// InvoiceTypeCorrectedInvoice is corrected invoice (UNCL 1001 code 384).
	InvoiceTypeCorrectedInvoice = 384
	// InvoiceTypeAdvanceInvoice is prepayment / advance invoice (UNCL 1001 code 386).
	InvoiceTypeAdvanceInvoice = 386
	// InvoiceTypeSelfBillingInvoice is self-billed invoice (UNCL 1001 code 389).
	InvoiceTypeSelfBillingInvoice = 389
	// InvoiceTypeSelfBillingCreditNote is self-billed credit note (UNCL 1001 code 261).
	InvoiceTypeSelfBillingCreditNote = 261
)

// UN/ECE Recommendation 20 unit codes, matching NumNum\UBL\UnitCode in PHP.
const (
	// UnitCodeUnit represents one unit (C62).
	UnitCodeUnit = "C62"
	// UnitCodePiece represents one piece (H87).
	UnitCodePiece = "H87"
	// UnitCodeAre represents one are (ARE).
	UnitCodeAre = "ARE"
	// UnitCodeHectare represents one hectare (HAR).
	UnitCodeHectare = "HAR"
	// UnitCodeSquareMetre represents square metre (MTK).
	UnitCodeSquareMetre = "MTK"
	// UnitCodeSquareKilometre represents square kilometre (KMK).
	UnitCodeSquareKilometre = "KMK"
	// UnitCodeSquareFoot represents square foot (FTK).
	UnitCodeSquareFoot = "FTK"
	// UnitCodeSquareYard represents square yard (YDK).
	UnitCodeSquareYard = "YDK"
	// UnitCodeSquareMile represents square mile (MIK).
	UnitCodeSquareMile = "MIK"
	// UnitCodeLitre represents litre (LTR).
	UnitCodeLitre = "LTR"
	// UnitCodeSecond represents second (SEC).
	UnitCodeSecond = "SEC"
	// UnitCodeMinute represents minute (MIN).
	UnitCodeMinute = "MIN"
	// UnitCodeHour represents hour (HUR).
	UnitCodeHour = "HUR"
	// UnitCodeDay represents day (DAY).
	UnitCodeDay = "DAY"
	// UnitCodeMonth represents month (MON).
	UnitCodeMonth = "MON"
	// UnitCodeYear represents year (ANN).
	UnitCodeYear = "ANN"
)

// Duty or tax or fee category codes (UNCL 5305), matching NumNum\UBL\UNCL5305 in PHP.
const (
	// UNCL5305SchemeID is the scheme identifier "UNCL5305".
	UNCL5305SchemeID = "UNCL5305"
	// UNCL5305VATReverseCharge is VAT reverse charge (AE).
	UNCL5305VATReverseCharge = "AE"
	// UNCL5305ExemptFromTax is exempt from tax (E).
	UNCL5305ExemptFromTax = "E"
	// UNCL5305StandardRate is standard rate (S).
	UNCL5305StandardRate = "S"
	// UNCL5305ZeroRatedGoods is zero-rated goods (Z).
	UNCL5305ZeroRatedGoods = "Z"
	// UNCL5305FreeExportItem is free export item, tax not charged (G).
	UNCL5305FreeExportItem = "G"
	// UNCL5305OutsideTaxScope is services outside scope of tax (O).
	UNCL5305OutsideTaxScope = "O"
	// UNCL5305EEAGoodsAndServices is VAT exempt for EEA intra-community supply (K).
	UNCL5305EEAGoodsAndServices = "K"
	// UNCL5305CanaryIslandsIndirectTax is Canary Islands general indirect tax (L).
	UNCL5305CanaryIslandsIndirectTax = "L"
	// UNCL5305CeutaAndMelilla is tax for production, services and importation in Ceuta and Melilla (M).
	UNCL5305CeutaAndMelilla = "M"
	// UNCL5305TransferredVATItaly is transferred VAT in Italy (B).
	UNCL5305TransferredVATItaly = "B"
)

// Payment means codes (UNCL 4461), matching NumNum\UBL\UNCL4461 in PHP.
const (
	UNCL4461InstrumentNotDefined                                     = "1"
	UNCL4461AutomatedClearingHouseCredit                             = "2"
	UNCL4461AutomatedClearingHouseDebit                              = "3"
	UNCL4461ACHDemandDebitReversal                                   = "4"
	UNCL4461ACHDemandCreditReversal                                  = "5"
	UNCL4461ACHDemandCredit                                          = "6"
	UNCL4461ACHDemandDebit                                           = "7"
	UNCL4461Hold                                                     = "8"
	UNCL4461NationalOrRegionalClearing                               = "9"
	UNCL4461InCash                                                   = "10"
	UNCL4461ACHSavingsCreditReversal                                 = "11"
	UNCL4461ACHSavingsDebitReversal                                  = "12"
	UNCL4461ACHSavingsCredit                                         = "13"
	UNCL4461ACHSavingsDebit                                          = "14"
	UNCL4461BookentryCredit                                          = "15"
	UNCL4461BookentryDebit                                           = "16"
	UNCL4461ACHDemandCashConcentrationOrDisbursementCredit           = "17"
	UNCL4461ACHDemandCashConcentrationOrDisbursementDebit            = "18"
	UNCL4461ACHDemandCorporateTradePaymentCredit                     = "19"
	UNCL4461Cheque                                                   = "20"
	UNCL4461BankersDraft                                             = "21"
	UNCL4461CertifiedBankersDraft                                    = "22"
	UNCL4461BankChequeIssuedByABankingOrSimilarEstablishment         = "23"
	UNCL4461BillOfExchangeAwaitingAcceptance                         = "24"
	UNCL4461CertifiedCheque                                          = "25"
	UNCL4461LocalCheque                                              = "26"
	UNCL4461ACHDemandCorporateTradePaymentDebit                      = "27"
	UNCL4461ACHDemandCorporateTradeExchangeCredit                    = "28"
	UNCL4461ACHDemandCorporateTradeExchangeDebit                     = "29"
	UNCL4461CreditTransfer                                           = "30"
	UNCL4461DebitTransfer                                            = "31"
	UNCL4461ACHDemandCashConcentrationOrDisbursementPlusCredit       = "32"
	UNCL4461ACHDemandCashConcentrationOrDisbursementPlusDebit        = "33"
	UNCL4461ACHPrearrangedPaymentAndDeposit                          = "34"
	UNCL4461ACHSavingsCashConcentrationOrDisbursementCredit          = "35"
	UNCL4461ACHSavingsCashConcentrationOrDisbursementDebit           = "36"
	UNCL4461ACHSavingsCorporateTradePaymentCredit                    = "37"
	UNCL4461ACHSavingsCorporateTradePaymentDebit                     = "38"
	UNCL4461ACHSavingsCorporateTradeExchangeCredit                   = "39"
	UNCL4461ACHSavingsCorporateTradeExchangeDebit                    = "40"
	UNCL4461ACHSavingsCashConcentrationOrDisbursementPlusCredit      = "41"
	UNCL4461PaymentToBankAccount                                     = "42"
	UNCL4461ACHSavingsCashConcentrationOrDisbursementPlusDebit       = "43"
	UNCL4461AcceptedBillOfExchange                                   = "44"
	UNCL4461ReferencedHomeBankingCreditTransfer                      = "45"
	UNCL4461InterbankDebitTransfer                                   = "46"
	UNCL4461HomeBankingDebitTransfer                                 = "47"
	UNCL4461BankCard                                                 = "48"
	UNCL4461DirectDebit                                              = "49"
	UNCL4461PaymentByPostgiro                                        = "50"
	UNCL4461FRNorme697TelereglementCFONB                             = "51"
	UNCL4461UrgentCommercialPayment                                  = "52"
	UNCL4461UrgentTreasuryPayment                                    = "53"
	UNCL4461CreditCard                                               = "54"
	UNCL4461DebitCard                                                = "55"
	UNCL4461Bankgiro                                                 = "56"
	UNCL4461StandingAgreement                                        = "57"
	UNCL4461SEPACreditTransfer                                       = "58"
	UNCL4461SEPADirectDebit                                          = "59"
	UNCL4461PromissoryNote                                           = "60"
	UNCL4461PromissoryNoteSignedByTheDebtor                          = "61"
	UNCL4461PromissoryNoteSignedByTheDebtorAndEndorsedByABank        = "62"
	UNCL4461PromissoryNoteSignedByTheDebtorAndEndorsedByAThirdParty  = "63"
	UNCL4461PromissoryNoteSignedByABank                              = "64"
	UNCL4461PromissoryNoteSignedByABankAndEndorsedByAnotherBank      = "65"
	UNCL4461PromissoryNoteSignedByAThirdParty                        = "66"
	UNCL4461PromissoryNoteSignedByAThirdPartyAndEndorsedByABank      = "67"
	UNCL4461OnlinePaymentService                                     = "68"
	UNCL4461BillDrawnByTheCreditorOnTheDebtor                        = "70"
	UNCL4461BillDrawnByTheCreditorOnABank                            = "74"
	UNCL4461BillDrawnByTheCreditorEndorsedByAnotherBank              = "75"
	UNCL4461BillDrawnByTheCreditorOnABankAndEndorsedByAThirdParty    = "76"
	UNCL4461BillDrawnByTheCreditorOnAThirdParty                      = "77"
	UNCL4461BillDrawnByCreditorOnThirdPartyAcceptedAndEndorsedByBank = "78"
	UNCL4461NotTransferableBankersDraft                              = "91"
	UNCL4461NotTransferableLocalCheque                               = "92"
	UNCL4461ReferenceGiro                                            = "93"
	UNCL4461UrgentGiro                                               = "94"
	UNCL4461FreeFormatGiro                                           = "95"
	UNCL4461RequestedMethodForPaymentWasNotUsed                      = "96"
	UNCL4461ClearingBetweenPartners                                  = "97"
	UNCL4461MutuallyDefined                                          = "ZZZ"
)
