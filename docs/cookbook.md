# Cookbook

End-to-end recipes for Peppol BIS Billing 3.0 invoices, credit notes, inline PDF attachments, and Laravel for Go HTTP routes.

Every recipe below is compiled and verified by tests in [`cookbook_test.go`](../cookbook_test.go) and [`laravelublinvoice/package_test.go`](../laravelublinvoice/package_test.go). All identifiers in these examples are synthetic and checksum-invalid.

## Recipe 1: Peppol BIS Billing 3.0 / EN 16931 invoice

**Goal:** Build a Peppol BIS Billing 3.0 compliant UBL 2.1 invoice with supplier and customer Peppol endpoints, VAT tax breakdown, and SEPA credit transfer instructions.

**Complete code:**

```go
package main

import (
	"fmt"
	"time"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

func buildPeppolInvoice() (string, error) {
	vatScheme := &ublinvoice.TaxScheme{ID: ublinvoice.Ptr("VAT")}
	countryBE := &ublinvoice.Country{IdentificationCode: ublinvoice.Ptr("BE")}
	address := &ublinvoice.Address{
		StreetName: ublinvoice.Ptr("Example Street 1"),
		CityName:   ublinvoice.Ptr("Example City"),
		PostalZone: ublinvoice.Ptr("9000"),
		Country:    countryBE,
	}

	supplier := &ublinvoice.Party{
		Name:               ublinvoice.Ptr("Example Supplier BV"),
		EndpointID:         ublinvoice.Ptr("0000000000"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		PostalAddress:      address,
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000000"),
			TaxScheme: vatScheme,
		},
		LegalEntity: &ublinvoice.LegalEntity{
			RegistrationName:    ublinvoice.Ptr("Example Supplier BV"),
			CompanyID:           ublinvoice.Ptr("0000000000"),
			CompanyIDAttributes: []ublinvoice.XMLAttr{ublinvoice.Attr("schemeID", ublinvoice.ICDCodeEnterpriseNumber)},
		},
	}

	customer := &ublinvoice.Party{
		Name:               ublinvoice.Ptr("Example Customer NV"),
		EndpointID:         ublinvoice.Ptr("0000000100"),
		EndpointIDSchemeID: ublinvoice.Ptr(ublinvoice.EASCodeEnterpriseNumber),
		PostalAddress:      address,
		PartyTaxScheme: &ublinvoice.PartyTaxScheme{
			CompanyID: ublinvoice.Ptr("BE0000000100"),
			TaxScheme: vatScheme,
		},
		LegalEntity: &ublinvoice.LegalEntity{
			RegistrationName: ublinvoice.Ptr("Example Customer NV"),
		},
	}

	pm := ublinvoice.NewPaymentMeans()
	pm.PaymentMeansCode = ublinvoice.Ptr(ublinvoice.UNCL4461SEPACreditTransfer)
	pm.PaymentMeansCodeAttributes = []ublinvoice.XMLAttr{}
	pm.PaymentID = ublinvoice.Ptr("INV-2026-0042")
	pm.PayeeFinancialAccount = &ublinvoice.PayeeFinancialAccount{
		ID:                         ublinvoice.Ptr("BE00000000000000"),
		FinancialInstitutionBranch: &ublinvoice.FinancialInstitutionBranch{ID: ublinvoice.Ptr("TESTBE00")},
	}

	taxCat := ublinvoice.NewTaxCategory()
	taxCat.ID = ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate)
	taxCat.IDAttributes = []ublinvoice.XMLAttr{}
	taxCat.Percent = ublinvoice.Ptr(21.0)
	taxCat.TaxScheme = vatScheme

	line := ublinvoice.NewInvoiceLine()
	line.ID = ublinvoice.Ptr("1")
	line.InvoicedQuantity = ublinvoice.Ptr(4.0)
	line.UnitCode = ublinvoice.Ptr(ublinvoice.UnitCodeHour)
	line.LineExtensionAmount = ublinvoice.Ptr(400.0)
	line.Item = &ublinvoice.Item{
		Name: ublinvoice.Ptr("Architecture review"),
		ClassifiedTaxCategory: &ublinvoice.ClassifiedTaxCategory{
			ID:        ublinvoice.Ptr(ublinvoice.UNCL5305StandardRate),
			Percent:   ublinvoice.Ptr(21.0),
			TaxScheme: vatScheme,
		},
	}
	line.Price = ublinvoice.NewPrice()
	line.Price.PriceAmount = ublinvoice.Ptr(100.0)

	inv := ublinvoice.NewInvoice()
	inv.CustomizationID = ublinvoice.Ptr("urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0")
	inv.ProfileID = ublinvoice.Ptr("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0")
	inv.ID = ublinvoice.Ptr("INV-2026-0042")
	inv.IssueDate = ublinvoice.Date(2026, time.December, 15)
	inv.DueDate = ublinvoice.Date(2027, time.January, 14)
	inv.BuyerReference = ublinvoice.Ptr("PO-2026-099")
	inv.AccountingSupplierParty = &ublinvoice.AccountingParty{Party: supplier}
	inv.AccountingCustomerParty = &ublinvoice.AccountingParty{Party: customer}
	inv.PaymentMeans = []*ublinvoice.PaymentMeans{pm}
	inv.TaxTotal = &ublinvoice.TaxTotal{
		TaxAmount: ublinvoice.Ptr(84.0),
		TaxSubTotals: []*ublinvoice.TaxSubTotal{
			{TaxableAmount: ublinvoice.Ptr(400.0), TaxAmount: ublinvoice.Ptr(84.0), TaxCategory: taxCat},
		},
	}
	inv.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	inv.LegalMonetaryTotal.LineExtensionAmount = ublinvoice.Ptr(400.0)
	inv.LegalMonetaryTotal.TaxExclusiveAmount = ublinvoice.Ptr(400.0)
	inv.LegalMonetaryTotal.TaxInclusiveAmount = ublinvoice.Ptr(484.0)
	inv.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(484.0)
	inv.InvoiceLines = []*ublinvoice.InvoiceLine{line}

	return ublinvoice.GenerateInvoice(inv)
}

func main() {
	xmlStr, err := buildPeppolInvoice()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(xmlStr) > 0)
}
```

**How it works and pitfalls:** Assign empty slices `[]ublinvoice.XMLAttr{}` to `PaymentMeansCodeAttributes` and `TaxCategory.IDAttributes` so UBL 2.0 `listID`/`schemeID` attributes do not trigger EN 16931 Schematron errors.

## Recipe 2: Credit note referencing an original invoice

**Goal:** Issue a UBL 2.1 credit note linked to an earlier invoice via `BillingReference`.

**Complete code:**

```go
cn := ublinvoice.NewCreditNote()
cn.ID = ublinvoice.Ptr("CN-2026-0007")
cn.IssueDate = ublinvoice.Date(2026, time.December, 16)
cn.BillingReference = &ublinvoice.BillingReference{
	InvoiceDocumentReference: &ublinvoice.InvoiceDocumentReference{
		OriginalInvoiceID: ublinvoice.Ptr("INV-2026-0042"),
		IssueDate:         ublinvoice.Date(2026, time.December, 15),
	},
}
cn.AccountingSupplierParty = &ublinvoice.AccountingParty{
	Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
}
cn.AccountingCustomerParty = &ublinvoice.AccountingParty{
	Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
}
cn.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
cn.LegalMonetaryTotal.LineExtensionAmount = ublinvoice.Ptr(100.0)
cn.LegalMonetaryTotal.TaxExclusiveAmount = ublinvoice.Ptr(100.0)
cn.LegalMonetaryTotal.TaxInclusiveAmount = ublinvoice.Ptr(121.0)
cn.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(121.0)

line := ublinvoice.NewCreditNoteLine()
line.ID = ublinvoice.Ptr("1")
line.CreditedQuantity = ublinvoice.Ptr(1.0)
line.LineExtensionAmount = ublinvoice.Ptr(100.0)
line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Credit adjustment")}
line.Price = ublinvoice.NewPrice()
line.Price.PriceAmount = ublinvoice.Ptr(100.0)
cn.CreditNoteLines = []*ublinvoice.CreditNoteLine{line}

xmlStr, err := ublinvoice.GenerateCreditNote(cn)
```

**How it works and pitfalls:** `CreditNote` omits `<cbc:DueDate>` even if populated and emits `<cbc:CreditNoteTypeCode>` (`381` by default, or `261` for self-billing credit notes).

## Recipe 3: Embed an inline PDF attachment

**Goal:** Attach an in-memory PDF to an invoice without reading files from disk.

**Complete code:**

```go
pdfBase64 := base64.StdEncoding.EncodeToString(pdfBytes)
inv.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{
	{
		ID:                  ublinvoice.Ptr("INV-2026-0042"),
		DocumentDescription: ublinvoice.Ptr("Human-readable invoice PDF"),
		Attachment: &ublinvoice.Attachment{
			Base64Content: ublinvoice.Ptr(pdfBase64),
			FileName:      ublinvoice.Ptr("INV-2026-0042.pdf"),
			MimeType:      ublinvoice.Ptr("application/pdf"),
		},
	},
}
```

**How it works and pitfalls:** Both `Base64Content` and `MimeType` are required; omitting `MimeType` returns `ErrValidation`. Prefer `Base64Content` over `FilePath` whenever attachment bytes come from object storage or user uploads.

## Recipe 4: Serve and ingest UBL XML in Laravel for Go

**Goal:** Register `laravelublinvoice.Package`, return a downloadable XML invoice from a `GET` route, and accept uploaded UBL XML on a `POST` route with bounded size and depth.

**Setup:** Requires `go.laravel.com v0.3.0` and a Laravel application with routes.

**Complete code:**

```go
type uploadForm struct {
	UBL *web.Upload `json:"ubl"`
}

pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
	cfg.CurrencyID = "EUR"
	cfg.Limits.MaxBytes = 2 * 1024 * 1024
	cfg.Limits.MaxDepth = 32
})

routes := func(route *routing.Router, _ *config.Config) {
	route.Get("/invoices/sample.xml", func(r *web.Request) *web.Response {
		res, err := laravelublinvoice.From(r).InvoiceResponse("INV-2026-0001.xml", inv)
		if err != nil {
			return web.Fail(err)
		}
		return res
	})

	route.Post("/invoices/import", func(r *web.Request) *web.Response {
		form, err := r.Bind[uploadForm]()
		if err != nil {
			return web.Fail(err)
		}
		parsed, err := laravelublinvoice.From(r).ParseInvoiceUpload(form.UBL)
		if errors.Is(err, ublinvoice.ErrInputTooLarge) {
			return web.Text("XML file too large").WithStatus(http.StatusRequestEntityTooLarge)
		}
		if errors.Is(err, ublinvoice.ErrUnsafeXML) || errors.Is(err, ublinvoice.ErrMalformedXML) {
			return web.Text("invalid XML").WithStatus(http.StatusBadRequest)
		}
		if err != nil {
			return web.Fail(err)
		}
		return web.Text(*parsed.ID)
	})
}
```

**How it works and pitfalls:** `InvoiceResponse` sets `Content-Type: application/xml; charset=utf-8`, `X-Content-Type-Options: nosniff`, and strips path separators and control characters from the download filename. `ParseInvoiceUpload` checks `upload.Size` before opening and enforces streaming `MaxBytes` while decoding.
