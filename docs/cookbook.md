# Cookbook

Recipes for an invoice with an embedded PDF, a credit note for an earlier invoice, an upload read in Laravel, and classifying parse errors.

The functions of the recipes are the code of [cookbook_test.go](../cookbook_test.go) and, for recipe 3, of [laravelublinvoice/package_test.go](../laravelublinvoice/package_test.go), which compile and run them. `amount` is a small function of those files that gives an amount from a whole number:

```go
// amount gives an amount from a whole number. With cents it comes from its digits:
// ublinvoice.ParseDecimal("19.99").
func amount(whole int64) *ublinvoice.Decimal {
	return ublinvoice.Ptr(ublinvoice.DecimalFromInt64(whole))
}
```

The package writes UBL 2.1 XML; it does not check the rules of EN 16931 or of Peppol, so validate a document before you send it.

## Recipe 1: An invoice with an embedded PDF

**Goal:** Build an invoice that carries the customization and profile identifiers of Peppol BIS Billing 3.0 and a PDF attachment held in memory, then read the attachment back.

**Code:**

```go
// Recipe 1: an invoice with the customization and profile identifiers of Peppol BIS Billing 3.0 and
// a PDF attachment held in memory. It reads the attachment back and gives the XML.
func buildInvoiceWithPDF(pdf []byte) (string, error) {
	vat := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	address := &ublinvoice.Address{
		StreetName: ublinvoice.Ptr("Example Street 1"),
		CityName:   ublinvoice.Ptr("Exampleville"),
		PostalZone: ublinvoice.Ptr("9999"),
		Country:    &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")},
	}
	supplier := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("0000000000"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		Name:               ublinvoice.Ptr("Acme Example BV"),
		PostalAddress:      address,
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000000"),
			TaxScheme: vat,
		},
		LegalEntity: &ublinvoice.LegalEntity{RegistrationName: ublinvoice.Ptr("Acme Example BV")},
	}}
	customer := &ublinvoice.AccountingParty{Party: &ublinvoice.Party{
		EndpointID:         ublinvoice.Ptr("BE0000000001"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeBelgiumVATNumber),
		Name:               ublinvoice.Ptr("Beta Example NV"),
		PostalAddress:      address,
	}}
	payment := ublinvoice.NewPaymentMeans()
	payment.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	payment.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
	payment.PayeeFinancialAccount = &ublinvoice.PayeeFinancialAccount{
		ID: ublinvoice.Ptr("BE00000000000000"),
		FinancialInstitutionBranch: &ublinvoice.FinancialInstitutionBranch{
			ID: ublinvoice.Ptr("EXMPXX00"),
		},
	}
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = amount(21)
	category.TaxScheme = vat

	invoice := ublinvoice.NewInvoice()
	invoice.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	invoice.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	invoice.ID = ublinvoice.Ptr("INV-2026-1001")
	invoice.IssueDate = ublinvoice.Date(2026, time.February, 1)
	invoice.DueDate = ublinvoice.Date(2026, time.March, 3)
	invoice.BuyerReference = ublinvoice.Ptr("PO-2026-1001")
	invoice.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{{
		ID: ublinvoice.Ptr("INV-2026-1001"),
		Attachment: &ublinvoice.Attachment{
			Base64Content: ublinvoice.Ptr(base64.StdEncoding.EncodeToString(pdf)),
			FileName:      ublinvoice.Ptr("INV-2026-1001.pdf"),
			MimeType:      ublinvoice.Ptr("application/pdf"),
		},
	}}
	invoice.AccountingSupplierParty = supplier
	invoice.AccountingCustomerParty = customer
	invoice.PaymentMeans = []*ublinvoice.PaymentMeans{payment}
	invoice.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: amount(100),
			TaxAmount:     amount(21),
			TaxCategory:   category,
		}},
	}
	invoice.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: amount(100),
		TaxExclusiveAmount:  amount(100),
		TaxInclusiveAmount:  amount(121),
		PayableAmount:       amount(121),
	}
	invoice.InvoiceLines = []*ublinvoice.InvoiceLine{{
		ID:                  ublinvoice.Ptr("1"),
		InvoicedQuantity:    amount(1),
		UnitCode:            ublinvoice.Ptr(ublinvoice.UnitCodeUnit),
		LineExtensionAmount: amount(100),
		Item: &ublinvoice.Item{
			Name: ublinvoice.Ptr("Platform subscription"),
			ClassifiedTaxCategory: &ublinvoice.ClassifiedTaxCategory{
				ID:        ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate),
				Percent:   amount(21),
				TaxScheme: vat,
			},
		},
		Price: &ublinvoice.Price{PriceAmount: amount(100)},
	}}

	xml, err := ublinvoice.GenerateInvoice(invoice, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		return "", err
	}
	parsed, err := ublinvoice.ParseInvoice([]byte(xml))
	if err != nil {
		return "", err
	}
	decoded, err := parsed.AdditionalDocumentReferences[0].Attachment.DecodedBytes()
	if err != nil {
		return "", err
	}
	if !bytes.Equal(decoded, pdf) {
		return "", fmt.Errorf("the attachment came back as other bytes")
	}
	return xml, nil
}
```

**How it works:**

- The PDF is encoded where it is, into `Attachment.Base64Content`; no file is read from disk. `DecodedBytes()` gives the bytes back after reading.
- The amounts are whole numbers here. An amount with cents comes from its digits: `ublinvoice.ParseDecimal("19.99")`.
- An empty `IDAttributes` leaves the `schemeID` and `schemeName` attributes off the tax category's `cbc:ID`.
- The party's tax scheme must have a scheme, and an invoice line an item. The generator refuses the document otherwise, with an error that names the element.

## Recipe 2: A credit note for an earlier invoice

**Goal:** Issue a credit note of type `381` that names the invoice it credits, through `BillingReference` and `InvoiceDocumentReference`.

**Code:**

```go
// Recipe 2: a credit note of type 381 that names the invoice it credits, through BillingReference and
// InvoiceDocumentReference. It reads the reference back and gives the XML. Without the ID of the
// credited invoice, the generator refuses the document: the schema requires it.
func buildCreditNote(creditNoteID, originalInvoiceID string) (string, error) {
	vat := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	category := ublinvoice.NewTaxCategory()
	category.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	category.IDAttributes = []ublinvoice.XMLAttr{}
	category.Percent = amount(21)
	category.TaxScheme = vat

	reference := &ublinvoice.InvoiceDocumentReference{IssueDate: ublinvoice.Date(2026, time.February, 1)}
	if originalInvoiceID != "" {
		reference.OriginalInvoiceID = ublinvoice.Ptr(originalInvoiceID)
	}
	creditNote := ublinvoice.NewCreditNote()
	creditNote.ID = ublinvoice.Ptr(creditNoteID)
	creditNote.IssueDate = ublinvoice.Date(2026, time.February, 10)
	creditNote.CreditNoteTypeCode = ublinvoice.Ptr(ublinvoice.InvoiceTypeCreditNote)
	creditNote.BillingReference = &ublinvoice.BillingReference{InvoiceDocumentReference: reference}
	creditNote.AccountingSupplierParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Acme Example BV")}}
	creditNote.AccountingCustomerParty = &ublinvoice.AccountingParty{Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Beta Example NV")}}
	creditNote.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: amount(21),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{{
			TaxableAmount: amount(100),
			TaxAmount:     amount(21),
			TaxCategory:   category,
		}},
	}
	creditNote.LegalMonetaryTotal = &ublinvoice.LegalMonetaryTotal{
		LineExtensionAmount: amount(100),
		TaxExclusiveAmount:  amount(100),
		TaxInclusiveAmount:  amount(121),
		PayableAmount:       amount(121),
	}
	creditNote.CreditNoteLines = []*ublinvoice.CreditNoteLine{{
		ID:                  ublinvoice.Ptr("1"),
		CreditedQuantity:    amount(1),
		LineExtensionAmount: amount(100),
		Item:                &ublinvoice.Item{Name: ublinvoice.Ptr("Credited subscription")},
		Price:               &ublinvoice.Price{PriceAmount: amount(100)},
	}}

	xml, err := ublinvoice.GenerateCreditNote(creditNote, ublinvoice.WithCurrency("EUR"))
	if err != nil {
		return "", err
	}
	parsed, err := ublinvoice.ParseCreditNote([]byte(xml))
	if err != nil {
		return "", err
	}
	read := parsed.BillingReference.InvoiceDocumentReference
	if read == nil || read.OriginalInvoiceID == nil || *read.OriginalInvoiceID != originalInvoiceID {
		return "", fmt.Errorf("the credited invoice is not read back")
	}
	return xml, nil
}
```

**Pitfalls:**

- `InvoiceDocumentReference` needs the ID of the credited invoice, written as its `cbc:ID`; the generator refuses it otherwise.
- A credit note has no `cbc:DueDate` in the UBL 2.1 schema, so the generator leaves a due date out. Give the payment date on the `PaymentMeans`.
- A self-billed credit note takes the type code `ublinvoice.InvoiceTypeSelfBillingCreditNote` (`261`).

## Recipe 3: Read an uploaded invoice in Laravel for Go

**Goal:** Read an uploaded XML file in a route, through the service of the application, and answer by what went wrong.

**Setup:** `laravelublinvoice.New(...)` is listed in `laravel.Options.Packages`, with the limits of the configuration:

```go
pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
	cfg.Limits.MaxBytes = 2 * 1024 * 1024
	cfg.Limits.MaxDepth = 32
	cfg.Limits.MaxElements = 20_000
})
```

**Code:**

```go
type uploadForm struct {
	UBL *web.Upload `json:"ubl"`
}

// Recipe 3 of the cookbook: read an uploaded invoice in a Laravel for Go route, through the service
// of the application. Its limits are those of the package's configuration.
func ingestInvoice(r *web.Request) (*ublinvoice.Invoice, error) {
	form, err := r.Bind[uploadForm]()
	if err != nil {
		return nil, err
	}
	return laravelublinvoice.From(r).ParseInvoiceUpload(form.UBL)
}

// In the route:
invoice, err := ingestInvoice(r)
switch {
case err == nil:
	return web.Text(*invoice.ID)
case errors.Is(err, ublinvoice.ErrUnsafeXML), errors.Is(err, ublinvoice.ErrInputTooLarge):
	return web.Text("refused").WithStatus(http.StatusBadRequest)
case errors.Is(err, ublinvoice.ErrUnsupportedDocument):
	return web.Text("not an invoice").WithStatus(http.StatusUnprocessableEntity)
default:
	return web.Fail(err)
}
```

**How it works:** the service refuses a `<!DOCTYPE>` declaration (`ErrUnsafeXML`), a document over the limits (`ErrInputTooLarge` and the other limit errors), a value that is not of its type (`ErrMalformedXML`, `ErrInvalidDate`, `ErrInvalidNumber`, which name the element), and another kind of root element (a credit note sent to an invoice endpoint: `ErrUnsupportedDocument`). No error holds the text of the document, so the message is safe to log. File attachments are off by default in the adapter, and the reader never reads a path from a document.

## Recipe 4: Classify a parse error

**Goal:** Map the errors of the reader to a short answer for a user or a log.

**Code:**

```go
// Recipe 4: a parse error as a short answer for a user or a log. No error holds the text of the
// document: a malformed one names the reason and the byte offset, a value of the wrong type names the
// element.
func classifyParseError(xml []byte) string {
	_, err := ublinvoice.Parse(xml)
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, ublinvoice.ErrUnsafeXML):
		return "rejected: DTD/XXE disallowed"
	case errors.Is(err, ublinvoice.ErrInputTooLarge):
		return "rejected: payload too large"
	case errors.Is(err, ublinvoice.ErrDepthLimitExceeded),
		errors.Is(err, ublinvoice.ErrElementLimitExceeded),
		errors.Is(err, ublinvoice.ErrAttributeLimitExceeded),
		errors.Is(err, ublinvoice.ErrNamespaceLimitExceeded),
		errors.Is(err, ublinvoice.ErrTokenTooLarge):
		return "rejected: XML structure limit exceeded"
	case errors.Is(err, ublinvoice.ErrUnsupportedDocument):
		return "rejected: unsupported root element"
	case errors.Is(err, ublinvoice.ErrMalformedXML),
		errors.Is(err, ublinvoice.ErrInvalidDate),
		errors.Is(err, ublinvoice.ErrInvalidNumber):
		return "rejected: malformed XML or a value of the wrong type"
	default:
		return "rejected: other UBL error"
	}
}
```

No error carries the text of the document: a malformed document names the reason and the byte offset, and a value of the wrong type names the element (`cbc:IssueDate is not a date`), so the message is safe to log.
