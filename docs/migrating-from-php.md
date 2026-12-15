# Migrating from PHP

Map `num-num/ubl-invoice` v2.4.1 PHP classes, fluent setters, generator methods, and reader calls to `laravel-go-ubl-invoice` in Go.

## Class and API mapping

| PHP (`NumNum\UBL\...`) | Go (`ublinvoice` / `laravelublinvoice`) |
| --- | --- |
| `Generator::invoice($inv, 'EUR')` | `ublinvoice.GenerateInvoice(inv)` or `ublinvoice.NewGenerator(ublinvoice.WithCurrency("EUR")).Invoice(inv)` |
| `Generator::creditNote($cn, 'EUR')` | `ublinvoice.GenerateCreditNote(cn)` or `gen.CreditNote(cn)` |
| `Generator::debitNote($dn, 'EUR')` | `ublinvoice.GenerateDebitNote(dn)` or `gen.DebitNote(dn)` |
| `Reader::ubl()->parse($xml)` | `ublinvoice.Parse(xmlBytes)` or `ublinvoice.NewReader(opts...).ParseReader(r)` |
| `NumberFormatter::format($n, 2)` | `ublinvoice.FormatNumberFixed(n, 2)` (or `FormatNumber(n)` for auto decimals) |
| `new Invoice()` | `ublinvoice.NewInvoice()` |
| `new CreditNote()` | `ublinvoice.NewCreditNote()` |
| `new DebitNote()` | `ublinvoice.NewDebitNote()` |
| `new InvoiceLine()` / `CreditNoteLine` / `DebitNoteLine` | `ublinvoice.NewInvoiceLine()` / `NewCreditNoteLine()` / `NewDebitNoteLine()` |
| `new Price()` / `new PaymentMeans()` / `new TaxCategory()` | `ublinvoice.NewPrice()` / `NewPaymentMeans()` / `NewTaxCategory()` |
| `InvoiceTypeCode::*`, `UnitCode::*`, `UNCL5305::*`, `UNCL4461::*`, `EASCode::*`, `ICDCode::*`, `VatExemptionCode::*` | `InvoiceType*`, `UnitCode*`, `UNCL5305*`, `UNCL4461*`, `EASCode*`, `ICDCode*`, `VatExemption*` |
| `InvalidArgumentException` | `errors.Is(err, ublinvoice.ErrValidation)` (`*ublinvoice.ValidationError`) |

## Before and after

In PHP:

```php
$invoice = (new \NumNum\UBL\Invoice())
    ->setId('INV-2026-0001')
    ->setIssueDate(new \DateTime('2026-12-15'))
    ->setAccountingSupplierParty($supplier)
    ->setAccountingCustomerParty($customer)
    ->setLegalMonetaryTotal($totals)
    ->setInvoiceLines([$line]);

$xml = \NumNum\UBL\Generator::invoice($invoice, 'EUR');
```

In Go:

```go
inv := ublinvoice.NewInvoice()
inv.ID = ublinvoice.Ptr("INV-2026-0001")
inv.IssueDate = ublinvoice.Date(2026, time.December, 15)
inv.AccountingSupplierParty = supplier
inv.AccountingCustomerParty = customer
inv.LegalMonetaryTotal = totals
inv.InvoiceLines = []*ublinvoice.InvoiceLine{line}

xmlStr, err := ublinvoice.GenerateInvoice(inv, ublinvoice.WithCurrency("EUR"))
```

## Deliberate differences

- **Concurrency-safe generator and reader:** `Generator` and `Reader` hold per-instance configuration instead of mutable global static properties (`Generator::$currencyID` / `Reader::$currencyID`).
- **Bounded untrusted XML parsing and typed decoding:** `Reader` enforces `MaxBytes`, `MaxDepth`, `MaxElements`, `MaxAttributes`, and `MaxTokenBytes`, rejects DTD/DOCTYPE directives (`ErrUnsafeXML`), and decodes directly into typed Go structs via a namespace-aware streaming reader rather than exposing Doctrine `ArrayCollection` `ReaderHelper` wrappers.
- **DebitNote and round-trip reader fields:** `Reader` parses `<cac:RequestedMonetaryTotal>` (falling back to `<cac:LegalMonetaryTotal>`) and optional `<cac:TaxTotal>` on `DebitNote`, accepts invoices without `<cac:TaxTotal>`, leaves `IssueTime` as `nil` when `<cbc:IssueTime>` is absent, parses `<cbc:CopyIndicator>` strictly as boolean, reads `unitCode` and `unitCodeListID` attributes on line quantities, reads `<cbc:PayableRoundingAmount>` into `PayableRoundingAmount`, and parses `<cac:DeliveryLocation>/<cac:Address>`, `<cac:DeliveryParty>`, `<cac:AccountingContact>`, `<cac:ProjectReference>`, `<cbc:ID>` on `Contact`, `<cbc:AdditionalItemProperty>`, and `Country.ListID`.
- **Bounded and toggleable file attachments:** `Attachment.FilePath` checks that the target is a regular file, bounds reads with `WithMaxAttachmentBytes` (default 25 MiB), detects MIME types via file extensions and magic bytes rather than `libmagic`, and can be disabled with `WithAllowFileAttachments(false)` (disabled by default in `laravelublinvoice.DefaultConfig()`).

## Migration traps

- **Use constructor helpers for PHP defaults:** A zero-value `&ublinvoice.Invoice{}` has `nil` `UBLVersionID`, `CustomizationID`, `InvoiceTypeCode`, and `DocumentCurrencyCode`. Call `NewInvoice()`, `NewCreditNote()`, `NewDebitNote()`, `NewInvoiceLine()`, `NewPrice()`, `NewPaymentMeans()`, `NewTaxCategory()`, and `NewLegalMonetaryTotal()` when you want PHP's default values.
- **Explicit empty attribute slices for EN 16931:** Leaving `PaymentMeans.PaymentMeansCodeAttributes` or `TaxCategory.IDAttributes` as `nil` emits the default UBL attributes. Set them to `[]ublinvoice.XMLAttr{}` (non-nil empty slice) to omit those attributes, matching PHP's `setPaymentMeansCode($code, [])` and `setId($id, [])`.
- **Inspect `Document.Kind` after `Parse`:** Unlike PHP's dynamic return type from `Reader::ubl()->parse()`, `Parse` returns `*Document` with `Kind` (`DocumentInvoice`, `DocumentCreditNote`, or `DocumentDebitNote`). Use `ParseInvoice`, `ParseCreditNote`, or `ParseDebitNote` when only one type is expected.
