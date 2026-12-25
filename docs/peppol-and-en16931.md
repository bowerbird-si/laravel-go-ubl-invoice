# Peppol BIS Billing 3.0 and EN 16931

Set the identifiers, participant addresses, tax attributes and payment means that documents in these formats carry.

This page shows how to set the fields. The package writes UBL 2.1 XML and checks it against the UBL 2.1 schemas; it does not check the rules of EN 16931 or of Peppol BIS Billing 3.0. Run a validator for those before you send a document. Which codes and amounts a real invoice needs is for you to decide: nothing here is legal or tax advice.

The statements of each block here are the statements of a function in [docs_snippets_test.go](../docs_snippets_test.go), which compiles and runs them.

## Identifiers

A document in one of these formats starts with a customization identifier and a profile identifier, and the type code says what it is:

```go
invoice := ublinvoice.NewInvoice()
invoice.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
invoice.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
invoice.InvoiceTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeInvoice)
invoice.BuyerReference = ublinvoice.Ptr("BUYER-PO-2026")
```

The port writes the fields in the order of the UBL 2.1 schema and refuses what the schema refuses. The invoice example of the PHP package puts the supplier's account ID on the supplier party, which the schema has no place for: the port refuses that document with an error that ends in `AccountingSupplierParty has no SupplierAssignedAccountID in UBL 2.1; the customer party has`. The customer party has the element (`AccountingCustomerParty.SupplierAssignedAccountID`).

## Participant addresses (`EASCode`)

`Party.EndpointID` takes the address and `Party.EndpointIDSchemeID` its scheme, a constant of the `EASCode` list. A numeric scheme is written with four digits: `0208` for the enterprise number and `9925` for the Belgian VAT number.

```go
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
```

## Attributes of the tax category and the payment means

`NewTaxCategory()` gives its `cbc:ID` the attributes `schemeID="UNCL5305"` and `schemeName="Duty or tax or fee category"`, and `NewPaymentMeans()` gives its `cbc:PaymentMeansCode` the attributes `listID`, `listName` and `listURI`. These are the defaults of the PHP package. A document that must not carry them takes an empty slice:

```go
category := ublinvoice.NewTaxCategory()
category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
category.IDAttributes = []ublinvoice.XMLAttr{}
category.Percent = amount(21)
category.TaxScheme = &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}

payment := ublinvoice.NewPaymentMeans()
payment.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
```

Here `amount` is a function of the tests that gives a `*ublinvoice.Decimal` from a whole number.

An attribute the UBL 2.1 schema does not declare on the element is refused, with the element and the attribute in the error. An identifier such as `cbc:ID` has the `scheme` attributes, a code such as `cbc:PaymentMeansCode` has the `list` attributes, and `cbc:CompanyLegalForm` has `languageID` and `languageLocaleID`.

## Tax category codes and exemption reasons

The `UNCL5305` constants are the category codes, and the `VatExemptionCode` constants are the reason codes that go with the categories that carry no tax. Set them on a `TaxCategory` or a `ClassifiedTaxCategory`:

```go
category := ublinvoice.NewTaxCategory()
category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305VATReverseCharge)
category.IDAttributes = []ublinvoice.XMLAttr{}
category.Percent = ublinvoice.Ptr(ublinvoice.Zero())
category.TaxExemptionReasonCode = ublinvoice.Ptr(ublinvoice.VatExemptionEUAE)
category.TaxExemptionReason = ublinvoice.Ptr("Reverse charge")
category.TaxScheme = &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
```

Which category and which reason apply to a sale is a question for you or your adviser.

## Credit notes and debit notes

- `GenerateCreditNote` writes `cac:CreditNoteLine` with `cbc:CreditedQuantity`, the type code in `cbc:CreditNoteTypeCode` (`381` unless you set another), and no `cbc:DueDate`, which the schema of a credit note does not have. Link the credited invoice with `BillingReference` and `InvoiceDocumentReference`.
- `GenerateDebitNote` writes `cac:RequestedMonetaryTotal` and `cac:DebitNoteLine` with `cbc:DebitedQuantity`. It has no type code, due date, buyer reference, originator document reference or project reference in the schema, and the port leaves them out.

See [cookbook_test.go](../cookbook_test.go) for a complete invoice with these identifiers, and [Migrating from PHP](migrating-from-php.md) for every difference from the PHP package.
