package laravelublinvoice_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
	"github.com/bowerbird-si/laravel-go-ubl-invoice/laravelublinvoice"
)

func sampleInvoice() *ublinvoice.Invoice {
	inv := ublinvoice.NewInvoice()
	inv.ID = ublinvoice.Ptr("INV-2026-0001")
	inv.IssueDate = ublinvoice.Date(2026, time.December, 15)
	inv.AccountingSupplierParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
	}
	inv.AccountingCustomerParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
	}
	inv.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	inv.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(121))
	line := ublinvoice.NewInvoiceLine()
	line.ID = ublinvoice.Ptr("1")
	line.InvoicedQuantity = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(1))
	line.LineExtensionAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100))
	line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Advisory hours")}
	line.Price = &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(100))}
	inv.InvoiceLines = []*ublinvoice.InvoiceLine{line}
	return inv
}

func sampleCreditNote() *ublinvoice.CreditNote {
	cn := ublinvoice.NewCreditNote()
	cn.ID = ublinvoice.Ptr("CN-2026-0001")
	cn.IssueDate = ublinvoice.Date(2026, time.December, 15)
	cn.AccountingSupplierParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
	}
	cn.AccountingCustomerParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
	}
	cn.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	cn.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(50))
	line := ublinvoice.NewCreditNoteLine()
	line.ID = ublinvoice.Ptr("1")
	line.CreditedQuantity = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(1))
	line.LineExtensionAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(50))
	line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Refund")}
	line.Price = &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(50))}
	cn.CreditNoteLines = []*ublinvoice.CreditNoteLine{line}
	return cn
}

func sampleDebitNote() *ublinvoice.DebitNote {
	dn := ublinvoice.NewDebitNote()
	dn.ID = ublinvoice.Ptr("DN-2026-0001")
	dn.IssueDate = ublinvoice.Date(2026, time.December, 15)
	dn.AccountingSupplierParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Supplier BV")},
	}
	dn.AccountingCustomerParty = &ublinvoice.AccountingParty{
		Party: &ublinvoice.Party{Name: ublinvoice.Ptr("Example Customer NV")},
	}
	dn.LegalMonetaryTotal = ublinvoice.NewLegalMonetaryTotal()
	dn.LegalMonetaryTotal.PayableAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(25))
	line := ublinvoice.NewDebitNoteLine()
	line.ID = ublinvoice.Ptr("1")
	line.DebitedQuantity = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(1))
	line.LineExtensionAmount = ublinvoice.Ptr(ublinvoice.DecimalFromInt64(25))
	line.Item = &ublinvoice.Item{Name: ublinvoice.Ptr("Fee")}
	line.Price = &ublinvoice.Price{PriceAmount: ublinvoice.Ptr(ublinvoice.DecimalFromInt64(25))}
	dn.DebitNoteLines = []*ublinvoice.DebitNoteLine{line}
	return dn
}

func newTestApp(t *testing.T, routes func(*routing.Router), packages ...laravel.Package) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: packages,
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) { routes(route) },
		},
	})
}

type uploadForm struct {
	UBL *web.Upload `json:"ubl"`
}

func TestPackageRegistrationAndResponses(t *testing.T) {
	pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.CurrencyID = "USD"
		cfg.Limits.MaxDepth = 32
	})

	client := newTestApp(t, func(route *routing.Router) {
		route.Get("/invoice", func(r *web.Request) *web.Response {
			svc := laravelublinvoice.From(r)
			res, err := svc.InvoiceResponse("../inv-2026-0001.xml\r\nX-Evil: 1", sampleInvoice())
			if err != nil {
				return web.Fail(err)
			}
			return res
		})
		route.Get("/credit-note", func(r *web.Request) *web.Response {
			svc := laravelublinvoice.FromContext(r.Context())
			res, err := svc.CreditNoteResponse("credit.xml", sampleCreditNote())
			if err != nil {
				return web.Fail(err)
			}
			return res
		})
		route.Get("/debit-note", func(r *web.Request) *web.Response {
			svc := laravelublinvoice.From(r)
			res, err := svc.DebitNoteResponse("", sampleDebitNote())
			if err != nil {
				return web.Fail(err)
			}
			return res
		})
	}, pkg)

	res := client.Get("/invoice").AssertOK()
	if got := res.Header.Get("Content-Type"); got != "application/xml; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want application/xml; charset=utf-8", got)
	}
	if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := res.Header.Get("Content-Disposition"); got != `attachment; filename="inv-2026-0001.xmlX-Evil: 1"` {
		t.Fatalf("Content-Disposition = %q, unexpected sanitization", got)
	}
	if !strings.Contains(res.Body, `currencyID="USD"`) {
		t.Fatalf("expected configured USD currency in XML body:\n%s", res.Body)
	}

	cnRes := client.Get("/credit-note").AssertOK()
	if got := cnRes.Header.Get("Content-Disposition"); got != `attachment; filename="credit.xml"` {
		t.Fatalf("Content-Disposition = %q, want credit.xml", got)
	}
	if !strings.Contains(cnRes.Body, "<CreditNote ") {
		t.Fatalf("expected CreditNote root:\n%s", cnRes.Body)
	}

	dnRes := client.Get("/debit-note").AssertOK()
	if got := dnRes.Header.Get("Content-Disposition"); got != "" {
		t.Fatalf("expected empty Content-Disposition for inline DebitNote, got %q", got)
	}
	if !strings.Contains(dnRes.Body, "<DebitNote ") {
		t.Fatalf("expected DebitNote root:\n%s", dnRes.Body)
	}
}

func TestParseUploadsAndSecurityLimits(t *testing.T) {
	invXML, err := ublinvoice.GenerateInvoice(sampleInvoice())
	if err != nil {
		t.Fatalf("generate invoice XML: %v", err)
	}
	cnXML, err := ublinvoice.GenerateCreditNote(sampleCreditNote())
	if err != nil {
		t.Fatalf("generate credit note XML: %v", err)
	}
	dnXML, err := ublinvoice.GenerateDebitNote(sampleDebitNote())
	if err != nil {
		t.Fatalf("generate debit note XML: %v", err)
	}

	pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.Limits.MaxBytes = 64 * 1024
	})

	client := newTestApp(t, func(route *routing.Router) {
		route.Post("/upload/invoice", func(r *web.Request) *web.Response {
			form, err := r.Bind[uploadForm]()
			if err != nil {
				return web.Fail(err)
			}
			inv, err := laravelublinvoice.From(r).ParseInvoiceUpload(form.UBL)
			if errors.Is(err, ublinvoice.ErrUnsafeXML) {
				return web.Text("unsafe xml").WithStatus(http.StatusBadRequest)
			}
			if err != nil {
				return web.Text(err.Error()).WithStatus(http.StatusUnprocessableEntity)
			}
			return web.Text(*inv.ID)
		})
		route.Post("/upload/credit-note", func(r *web.Request) *web.Response {
			form, err := r.Bind[uploadForm]()
			if err != nil {
				return web.Fail(err)
			}
			cn, err := laravelublinvoice.From(r).ParseCreditNoteUpload(form.UBL)
			if err != nil {
				return web.Text(err.Error()).WithStatus(http.StatusUnprocessableEntity)
			}
			return web.Text(*cn.ID)
		})
		route.Post("/upload/debit-note", func(r *web.Request) *web.Response {
			form, err := r.Bind[uploadForm]()
			if err != nil {
				return web.Fail(err)
			}
			dn, err := laravelublinvoice.From(r).ParseDebitNoteUpload(form.UBL)
			if err != nil {
				return web.Text(err.Error()).WithStatus(http.StatusUnprocessableEntity)
			}
			return web.Text(*dn.ID)
		})
		route.Post("/upload/small", func(r *web.Request) *web.Response {
			form, err := r.Bind[uploadForm]()
			if err != nil {
				return web.Fail(err)
			}
			_, err = laravelublinvoice.From(r).ParseUpload(form.UBL, ublinvoice.WithMaxBytes(16))
			if errors.Is(err, ublinvoice.ErrInputTooLarge) {
				return web.Text("too large").WithStatus(http.StatusRequestEntityTooLarge)
			}
			return web.Text("unexpected").WithStatus(http.StatusInternalServerError)
		})
	}, pkg)

	client.Upload("/upload/invoice", nil, webtest.File{
		Field: "ubl", Name: "invoice.xml", Content: []byte(invXML),
	}).AssertOK().AssertSee("INV-2026-0001")

	client.Upload("/upload/credit-note", nil, webtest.File{
		Field: "ubl", Name: "credit.xml", Content: []byte(cnXML),
	}).AssertOK().AssertSee("CN-2026-0001")

	client.Upload("/upload/debit-note", nil, webtest.File{
		Field: "ubl", Name: "debit.xml", Content: []byte(dnXML),
	}).AssertOK().AssertSee("DN-2026-0001")

	client.Upload("/upload/small", nil, webtest.File{
		Field: "ubl", Name: "invoice.xml", Content: []byte(invXML),
	}).AssertStatus(http.StatusRequestEntityTooLarge)

	xxe := `<?xml version="1.0"?><!DOCTYPE x [<!ENTITY e SYSTEM "file:///etc/passwd">]><Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"/>`
	client.Upload("/upload/invoice", nil, webtest.File{
		Field: "ubl", Name: "xxe.xml", Content: []byte(xxe),
	}).AssertStatus(http.StatusBadRequest).AssertSee("unsafe xml")
}

func TestConfigValidation(t *testing.T) {
	cfg := laravelublinvoice.DefaultConfig()
	cfg.CurrencyID = ""
	if err := cfg.Validate(); !errors.Is(err, ublinvoice.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty currency, got %v", err)
	}

	cfg = laravelublinvoice.DefaultConfig()
	cfg.Limits.MaxDepth = -1
	if err := cfg.Validate(); !errors.Is(err, ublinvoice.ErrValidation) {
		t.Fatalf("expected ErrValidation for negative MaxDepth, got %v", err)
	}

	if _, err := laravelublinvoice.ParseUpload(nil); !errors.Is(err, ublinvoice.ErrMalformedXML) {
		t.Fatalf("expected ErrMalformedXML for nil upload, got %v", err)
	}
}

func TestAllowFileAttachmentsDefaultDisabledAndOptIn(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "terms.pdf")
	if err := os.WriteFile(tmpFile, []byte("%PDF-1.4\n%test\n"), 0o600); err != nil {
		t.Fatalf("write temp pdf: %v", err)
	}

	makeInv := func() *ublinvoice.Invoice {
		inv := sampleInvoice()
		inv.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{
			{
				ID: ublinvoice.Ptr("TERMS-1"),
				Attachment: &ublinvoice.Attachment{
					FilePath: ublinvoice.Ptr(tmpFile),
				},
			},
		}
		return inv
	}

	defaultClient := newTestApp(t, func(route *routing.Router) {
		route.Get("/disabled", func(r *web.Request) *web.Response {
			_, err := laravelublinvoice.From(r).Invoice(makeInv())
			if errors.Is(err, ublinvoice.ErrFileAttachmentsDisabled) {
				return web.Text("attachments disabled").WithStatus(http.StatusForbidden)
			}
			return web.Text("unexpected").WithStatus(http.StatusInternalServerError)
		})
	}, laravelublinvoice.New())

	defaultClient.Get("/disabled").AssertStatus(http.StatusForbidden).AssertSee("attachments disabled")

	optInPkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.AllowFileAttachments = true
	})
	optInClient := newTestApp(t, func(route *routing.Router) {
		route.Get("/enabled", func(r *web.Request) *web.Response {
			xmlStr, err := laravelublinvoice.From(r).Invoice(makeInv())
			if err != nil {
				return web.Fail(err)
			}
			return web.Text(xmlStr)
		})
	}, optInPkg)

	res := optInClient.Get("/enabled").AssertOK()
	if !strings.Contains(res.Body, `mimeCode="application/pdf"`) {
		t.Fatalf("expected PDF attachment when AllowFileAttachments=true:\n%s", res.Body)
	}
}

// The service applies its configuration: the currency on every amount, and the limits of the reader.
// The same cases as the Rust port's `tests/adapter.rs`.
func TestServiceAppliesItsConfiguration(t *testing.T) {
	service, err := laravelublinvoice.NewService(laravelublinvoice.Config{
		CurrencyID:         "USD",
		MaxAttachmentBytes: ublinvoice.DefaultMaxAttachmentBytes,
		Limits:             ublinvoice.Limits{MaxDepth: 32},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := service.Reader().Limits().MaxDepth; got != 32 {
		t.Fatalf("MaxDepth = %d, want 32", got)
	}
	xml, err := service.Invoice(sampleInvoice())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(xml, `currencyID="USD"`) {
		t.Fatalf("the currency of the configuration is not written:\n%s", xml)
	}
	parsed, err := service.ParseInvoice([]byte(xml))
	if err != nil || parsed.ID == nil || *parsed.ID != "INV-2026-0001" {
		t.Fatalf("the invoice is not read back: %v", err)
	}
}

// A path of an attachment is refused while file attachments are off, the default in the adapter.
func TestAdapterDisablesFileAttachmentsByDefault(t *testing.T) {
	service, err := laravelublinvoice.NewService(laravelublinvoice.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	invoice := sampleInvoice()
	invoice.AdditionalDocumentReferences = []*ublinvoice.AdditionalDocumentReference{{
		ID:         ublinvoice.Ptr("DOC-1"),
		Attachment: &ublinvoice.Attachment{FilePath: ublinvoice.Ptr("/etc/hosts")},
	}}
	_, err = service.Invoice(invoice)
	if !errors.Is(err, ublinvoice.ErrFileAttachmentsDisabled) {
		t.Fatalf("file attachments must be disabled by default in the adapter: got %v", err)
	}
}

// The service writes and reads credit notes and debit notes, in the currency of a call too.
func TestServiceGeneratesAndParsesCreditAndDebitNotes(t *testing.T) {
	service, err := laravelublinvoice.NewService(laravelublinvoice.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	creditXML, err := service.CreditNote(sampleCreditNote())
	if err != nil {
		t.Fatal(err)
	}
	note, err := service.ParseCreditNote([]byte(creditXML))
	if err != nil || note.ID == nil || *note.ID != "CN-2026-0001" {
		t.Fatalf("the credit note: %v", err)
	}
	debitXML, err := service.DebitNote(sampleDebitNote(), ublinvoice.WithCurrency("USD"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(debitXML, `currencyID="USD"`) {
		t.Fatalf("the currency of the call is not written:\n%s", debitXML)
	}
	debit, err := service.ParseDebitNote([]byte(debitXML))
	if err != nil || debit.ID == nil || *debit.ID != "DN-2026-0001" {
		t.Fatalf("the debit note: %v", err)
	}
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

func TestRecipe3ReadAnUploadedInvoice(t *testing.T) {
	invoiceXML, err := ublinvoice.GenerateInvoice(sampleInvoice())
	if err != nil {
		t.Fatal(err)
	}
	creditXML, err := ublinvoice.GenerateCreditNote(sampleCreditNote())
	if err != nil {
		t.Fatal(err)
	}
	pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.Limits.MaxBytes = 2 * 1024 * 1024
		cfg.Limits.MaxDepth = 32
		cfg.Limits.MaxElements = 20_000
	})
	client := newTestApp(t, func(route *routing.Router) {
		route.Post("/invoices", func(r *web.Request) *web.Response {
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
		})
	}, pkg)

	client.Upload("/invoices", nil, webtest.File{
		Field: "ubl", Name: "invoice.xml", Content: []byte(invoiceXML),
	}).AssertOK().AssertSee("INV-2026-0001")
	// A credit note sent to an invoice endpoint, and a document with a DOCTYPE.
	client.Upload("/invoices", nil, webtest.File{
		Field: "ubl", Name: "credit.xml", Content: []byte(creditXML),
	}).AssertStatus(http.StatusUnprocessableEntity).AssertSee("not an invoice")
	client.Upload("/invoices", nil, webtest.File{
		Field: "ubl", Name: "xxe.xml", Content: []byte(`<?xml version="1.0"?><!DOCTYPE Invoice [<!ENTITY a "b">]><Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"/>`),
	}).AssertStatus(http.StatusBadRequest).AssertSee("refused")
}

// "Register in Laravel for Go" of docs/getting-started.md: the package with its configuration, and the
// service in a route that writes the document as a download.
func TestRegisterInLaravelSnippet(t *testing.T) {
	pkg := laravelublinvoice.New(func(cfg *laravelublinvoice.Config) {
		cfg.CurrencyID = "EUR"
		cfg.Limits.MaxDepth = 32
		cfg.AllowFileAttachments = false
	})
	invoice := sampleInvoice()
	client := newTestApp(t, func(route *routing.Router) {
		route.Get("/invoices/latest", func(r *web.Request) *web.Response {
			service := laravelublinvoice.From(r)
			response, err := service.InvoiceResponse("invoice.xml", invoice)
			if err != nil {
				return web.Fail(err)
			}
			return response
		})
	}, pkg)
	res := client.Get("/invoices/latest").AssertOK()
	if got := res.Header.Get("Content-Disposition"); got != `attachment; filename="invoice.xml"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
	if !strings.Contains(res.Body, `currencyID="EUR"`) {
		t.Fatalf("the currency of the configuration is not written:\n%s", res.Body)
	}
	// The service has the configuration it is built with.
	service, err := laravelublinvoice.NewService(laravelublinvoice.Config{
		CurrencyID:         "EUR",
		MaxAttachmentBytes: ublinvoice.DefaultMaxAttachmentBytes,
		Limits:             ublinvoice.Limits{MaxDepth: 32},
	})
	if err != nil || service.Config().Limits.MaxDepth != 32 || service.Config().AllowFileAttachments {
		t.Fatalf("the configuration of the service: %+v, %v", service.Config(), err)
	}
}

// A `Config` with one limit set keeps the other limits, and a negative limit is refused.
func TestConfigWithOneLimitKeepsTheOtherLimits(t *testing.T) {
	config := laravelublinvoice.DefaultConfig()
	config.Limits = ublinvoice.Limits{MaxDepth: 32}
	service, err := laravelublinvoice.NewService(config)
	if err != nil {
		t.Fatal(err)
	}
	want := ublinvoice.DefaultLimits()
	want.MaxDepth = 32
	if got := service.Reader().Limits(); got != want {
		t.Fatalf("the service reads with %+v, want %+v", got, want)
	}
	config.Limits = ublinvoice.Limits{MaxElements: -1}
	if err := config.Validate(); !errors.Is(err, ublinvoice.ErrValidation) {
		t.Fatalf("a negative limit: got %v", err)
	}
}
