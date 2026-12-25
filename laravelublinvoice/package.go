package laravelublinvoice

import (
	"context"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

const xmlContentType = "application/xml; charset=utf-8"

// Package installs the UBL invoice service into a Laravel for Go application.
// Its zero value installs [DefaultConfig].
type Package struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Package)(nil)

// New creates a Laravel package for UBL invoicing. Configuration callbacks
// amend [DefaultConfig] in order when the application boots.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

type serviceKey struct{}

// Register validates configuration and registers [*Service] with the Laravel
// application and request middleware.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return fmt.Errorf("laravelublinvoice: %w: nil package", ublinvoice.ErrValidation)
	}
	if app == nil {
		return fmt.Errorf("laravelublinvoice: %w: nil registrar", ublinvoice.ErrValidation)
	}
	cfg := DefaultConfig()
	for _, fn := range p.configure {
		if fn != nil {
			fn(&cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("laravelublinvoice: %w", err)
	}
	cfg = cfg.normalized()

	svc := &Service{config: cfg}
	app.Services(svc)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Prepend(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r.WithContext(context.WithValue(r.Context(), serviceKey{}, svc)))
		}))
	})
	return nil
}

// Service applies application defaults when generating UBL XML, building HTTP
// download responses, and parsing uploaded UBL XML documents.
type Service struct {
	config Config
}

// NewService constructs a standalone Service from cfg without requiring an app boot.
func NewService(cfg Config) (*Service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Service{config: cfg.normalized()}, nil
}

// From resolves the UBL invoice Service for r's application. If the application
// did not register [Package] or r is nil, From returns a Service using [DefaultConfig].
func From(r *web.Request) *Service {
	if r != nil && r.Request != nil {
		if svc, ok := r.Context().Value(serviceKey{}).(*Service); ok && svc != nil {
			return svc
		}
	}
	return &Service{config: DefaultConfig()}
}

// FromContext resolves the registered UBL invoice Service from ctx, falling back
// to [DefaultConfig] if not present in the context.
func FromContext(ctx context.Context) *Service {
	if ctx != nil {
		if svc, ok := ctx.Value(serviceKey{}).(*Service); ok && svc != nil {
			return svc
		}
	}
	return &Service{config: DefaultConfig()}
}

// Config returns a copy of the Service's effective configuration.
func (s *Service) Config() Config {
	if s == nil {
		return DefaultConfig()
	}
	return s.config.normalized()
}

// Generator returns a configured core Generator with any per-call overrides applied.
func (s *Service) Generator(opts ...ublinvoice.GeneratorOption) *ublinvoice.Generator {
	return ublinvoice.NewGenerator(s.Config().generatorOptions(opts)...)
}

// Reader returns a configured core Reader with any per-call overrides applied.
func (s *Service) Reader(opts ...ublinvoice.ReaderOption) *ublinvoice.Reader {
	return ublinvoice.NewReader(s.Config().readerOptions(opts)...)
}

// Invoice generates OASIS UBL 2.1 XML for an Invoice using application defaults.
func (s *Service) Invoice(inv *ublinvoice.Invoice, opts ...ublinvoice.GeneratorOption) (string, error) {
	return s.Generator(opts...).Invoice(inv)
}

// CreditNote generates OASIS UBL 2.1 XML for a CreditNote using application defaults.
func (s *Service) CreditNote(cn *ublinvoice.CreditNote, opts ...ublinvoice.GeneratorOption) (string, error) {
	return s.Generator(opts...).CreditNote(cn)
}

// DebitNote generates OASIS UBL 2.1 XML for a DebitNote using application defaults.
func (s *Service) DebitNote(dn *ublinvoice.DebitNote, opts ...ublinvoice.GeneratorOption) (string, error) {
	return s.Generator(opts...).DebitNote(dn)
}

// Parse parses a UBL XML byte slice using application reader limits.
func (s *Service) Parse(data []byte, opts ...ublinvoice.ReaderOption) (*ublinvoice.Document, error) {
	return s.Reader(opts...).Parse(data)
}

// ParseReader parses a UBL XML stream using application reader limits.
func (s *Service) ParseReader(r io.Reader, opts ...ublinvoice.ReaderOption) (*ublinvoice.Document, error) {
	return s.Reader(opts...).ParseReader(r)
}

// ParseInvoice reads an Invoice with application reader limits; another kind is
// ublinvoice.ErrUnsupportedDocument.
func (s *Service) ParseInvoice(data []byte, opts ...ublinvoice.ReaderOption) (*ublinvoice.Invoice, error) {
	return s.Reader(opts...).ParseInvoice(data)
}

// ParseCreditNote reads a CreditNote with application reader limits; another kind is
// ublinvoice.ErrUnsupportedDocument.
func (s *Service) ParseCreditNote(data []byte, opts ...ublinvoice.ReaderOption) (*ublinvoice.CreditNote, error) {
	return s.Reader(opts...).ParseCreditNote(data)
}

// ParseDebitNote reads a DebitNote with application reader limits; another kind is
// ublinvoice.ErrUnsupportedDocument.
func (s *Service) ParseDebitNote(data []byte, opts ...ublinvoice.ReaderOption) (*ublinvoice.DebitNote, error) {
	return s.Reader(opts...).ParseDebitNote(data)
}

// ParseUpload parses a Laravel multipart upload into a UBL Document while enforcing
// MaxBytes before opening and during streaming reads.
func (s *Service) ParseUpload(upload *web.Upload, opts ...ublinvoice.ReaderOption) (*ublinvoice.Document, error) {
	if upload == nil {
		return nil, fmt.Errorf("%w: upload is nil", ublinvoice.ErrMalformedXML)
	}
	reader := s.Reader(opts...)
	limits := reader.Limits()
	if upload.Size > 0 && upload.Size > limits.MaxBytes {
		return nil, fmt.Errorf("%w: upload size %d exceeds %d-byte limit", ublinvoice.ErrInputTooLarge, upload.Size, limits.MaxBytes)
	}
	file, err := upload.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: open upload: %v", ublinvoice.ErrAttachmentIO, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("%w: stat upload: %v", ublinvoice.ErrAttachmentIO, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: upload is not a regular file", ublinvoice.ErrAttachmentIO)
	}
	if info.Size() > limits.MaxBytes {
		return nil, fmt.Errorf("%w: upload size %d exceeds %d-byte limit", ublinvoice.ErrInputTooLarge, info.Size(), limits.MaxBytes)
	}
	return reader.ParseReader(file)
}

// ParseInvoiceUpload parses a Laravel multipart upload and requires an Invoice document.
func (s *Service) ParseInvoiceUpload(upload *web.Upload, opts ...ublinvoice.ReaderOption) (*ublinvoice.Invoice, error) {
	doc, err := s.ParseUpload(upload, opts...)
	if err != nil {
		return nil, err
	}
	if doc.Kind != ublinvoice.DocumentInvoice || doc.Invoice == nil {
		return nil, fmt.Errorf("%w: expected Invoice, got %s", ublinvoice.ErrUnsupportedDocument, doc.Kind)
	}
	return doc.Invoice, nil
}

// ParseCreditNoteUpload parses a Laravel multipart upload and requires a CreditNote document.
func (s *Service) ParseCreditNoteUpload(upload *web.Upload, opts ...ublinvoice.ReaderOption) (*ublinvoice.CreditNote, error) {
	doc, err := s.ParseUpload(upload, opts...)
	if err != nil {
		return nil, err
	}
	if doc.Kind != ublinvoice.DocumentCreditNote || doc.CreditNote == nil {
		return nil, fmt.Errorf("%w: expected CreditNote, got %s", ublinvoice.ErrUnsupportedDocument, doc.Kind)
	}
	return doc.CreditNote, nil
}

// ParseDebitNoteUpload parses a Laravel multipart upload and requires a DebitNote document.
func (s *Service) ParseDebitNoteUpload(upload *web.Upload, opts ...ublinvoice.ReaderOption) (*ublinvoice.DebitNote, error) {
	doc, err := s.ParseUpload(upload, opts...)
	if err != nil {
		return nil, err
	}
	if doc.Kind != ublinvoice.DocumentDebitNote || doc.DebitNote == nil {
		return nil, fmt.Errorf("%w: expected DebitNote, got %s", ublinvoice.ErrUnsupportedDocument, doc.Kind)
	}
	return doc.DebitNote, nil
}

// InvoiceResponse generates UBL XML for inv and returns an application/xml HTTP response.
// When filename is non-empty, a sanitized attachment Content-Disposition header is set.
func (s *Service) InvoiceResponse(filename string, inv *ublinvoice.Invoice, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	body, err := s.Invoice(inv, opts...)
	if err != nil {
		return nil, err
	}
	return XMLResponse(filename, body), nil
}

// CreditNoteResponse generates UBL XML for cn and returns an application/xml HTTP response.
func (s *Service) CreditNoteResponse(filename string, cn *ublinvoice.CreditNote, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	body, err := s.CreditNote(cn, opts...)
	if err != nil {
		return nil, err
	}
	return XMLResponse(filename, body), nil
}

// DebitNoteResponse generates UBL XML for dn and returns an application/xml HTTP response.
func (s *Service) DebitNoteResponse(filename string, dn *ublinvoice.DebitNote, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	body, err := s.DebitNote(dn, opts...)
	if err != nil {
		return nil, err
	}
	return XMLResponse(filename, body), nil
}

// InvoiceResponse generates UBL XML for inv using DefaultConfig and returns an HTTP response.
func InvoiceResponse(filename string, inv *ublinvoice.Invoice, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	return From(nil).InvoiceResponse(filename, inv, opts...)
}

// CreditNoteResponse generates UBL XML for cn using DefaultConfig and returns an HTTP response.
func CreditNoteResponse(filename string, cn *ublinvoice.CreditNote, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	return From(nil).CreditNoteResponse(filename, cn, opts...)
}

// DebitNoteResponse generates UBL XML for dn using DefaultConfig and returns an HTTP response.
func DebitNoteResponse(filename string, dn *ublinvoice.DebitNote, opts ...ublinvoice.GeneratorOption) (*web.Response, error) {
	return From(nil).DebitNoteResponse(filename, dn, opts...)
}

// ParseUpload parses a Laravel upload using DefaultConfig.
func ParseUpload(upload *web.Upload, opts ...ublinvoice.ReaderOption) (*ublinvoice.Document, error) {
	return From(nil).ParseUpload(upload, opts...)
}

// XMLResponse builds an application/xml; charset=utf-8 HTTP response with
// X-Content-Type-Options: nosniff and an optional sanitized attachment filename.
func XMLResponse(filename, xmlBody string) *web.Response {
	res := web.Text(xmlBody).
		WithHeader("Content-Type", xmlContentType).
		WithHeader("X-Content-Type-Options", "nosniff")
	if clean := sanitizeFilename(filename); clean != "" {
		res = res.WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, clean))
	}
	return res
}

// sanitizeFilename strips directory paths, control characters, quotes, and
// backslashes so Content-Disposition headers cannot be injected.
func sanitizeFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(strings.TrimSpace(name))
	if name == "." || name == "/" || name == "" {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c < 0x20 || c >= 0x7f || c == '"' || c == '\\' || c == '/' || c == ';' {
			continue
		}
		b.WriteByte(c)
	}
	return strings.TrimSpace(b.String())
}
