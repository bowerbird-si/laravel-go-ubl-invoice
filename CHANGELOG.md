# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Added

- Framework-free Go standard-library core (`package ublinvoice`) porting `num-num/ubl-invoice` v2.4.1 for OASIS UBL 2.1, EN 16931, and Peppol BIS Billing 3.0 invoices, credit notes, and debit notes.
- Deterministic UBL XML generator (`Generator`) matching PHP `num-num/ubl-invoice` v2.4.1 output byte-for-byte, with thread-safe per-instance currency and attachment configuration (`WithCurrency`, `WithMaxAttachmentBytes`, `WithAllowFileAttachments`).
- Bounded streaming UBL XML reader (`Reader`) enforcing `MaxBytes`, `MaxDepth`, `MaxElements`, `MaxAttributes`, and `MaxTokenBytes`, rejecting DTD/`DOCTYPE` directives (`ErrUnsafeXML`), and supporting `Invoice`, `CreditNote`, and `DebitNote` round-trips.
- Full code-list constants (`Schema`, `InvoiceTypeCode`, `UNCL5305`, `UNCL4461`, `UnitCode`, `EASCode`, `ICDCode`, `VatExemptionCode`) and PHP-compatible `NumberFormatter` (`FormatNumber`, `FormatNumberFixed`, `FormatNumberWithSeparators`).
- Laravel for Go adapter (`laravelublinvoice`) with `Package` registration, upload parsing (`ParseUpload`, `ParseInvoiceUpload`, `ParseCreditNoteUpload`, `ParseDebitNoteUpload`), safe XML download responses (`InvoiceResponse`, `CreditNoteResponse`, `DebitNoteResponse`), and `AllowFileAttachments` disabled by default.
- Full PHP parity conformance suite synced with `laravel-rust-ubl-invoice` (60 PHP fixtures across 42 abilities), Go fuzz targets (`FuzzParse`, `FuzzFormatNumber`), synthetic-data repository scan test, threat model (`design/threat-model.md`), and user documentation (`docs/`).
