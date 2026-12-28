# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.2.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.5.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.5.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-ubl-invoice v0.1.0
    go.laravel.com v0.5.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-ubl-invoice@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-ubl-invoice v0.2.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-26

Requires Laravel for Go 0.5 for the `laravelublinvoice` package. The root package `ublinvoice` needs no framework and imports no third-party module.

### Added

- Root package `ublinvoice`, a port of `num-num/ubl-invoice` v2.4.1: UBL 2.1 invoices, credit notes and debit notes, the XML that EN 16931 and Peppol BIS Billing 3.0 use.
- The UBL model types, seven groups of code-list constants (495 constants), `FormatNumber`, `Generator` and `Reader`.
- `Decimal`, an amount that keeps its digits with no float on the way. Text, an integer and `DecimalFromFloat` convert to it. It does no arithmetic.
- A generator that writes every element in the order of the UBL 2.1 schemas. It refuses a document without a line, a reference without ID, an address line without its line, a tax category without a scheme, an element the schema has no place for, an attribute the schema does not declare, and an attachment whose text is not base64. It does not check values, such as the number of digits of an amount.
- A reader for untrusted XML: no DTD, limits on bytes, depth, elements, attributes, namespace declarations in scope and text, typed values that must be of their type, and errors that hold no text of the document.
- Laravel for Go package `laravelublinvoice` with `Config`, `Package` and `Service`, and the examples `quickstart` and `peppol_en16931`.
- 183 PHP parity fixtures and 77 cases of a decimal reference model (`testdata/conformance/`), a test that checks the order of the written elements against the UBL 2.1 schemas, a test that goes through the schemas for every required child, a synthetic-data scan test, and fuzz targets with seed corpora (`testdata/fuzz/`).
- Documentation under `docs/` and the threat model in `design/threat-model.md`.
