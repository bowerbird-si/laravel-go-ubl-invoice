# laravel-go-ubl-invoice

Go port of [`num-num/ubl-invoice`](https://github.com/num-num/ubl-invoice): build and read OASIS UBL 2.1, EN 16931, and Peppol BIS Billing 3.0 invoices, credit notes, and debit notes in Go and Laravel for Go.

The root package (`ublinvoice`) uses only the Go standard library and produces byte-comparable XML for the same inputs while bounding untrusted XML reads by byte size, nesting depth, element count, attribute count, and token size. The `laravelublinvoice` subpackage integrates with Laravel for Go for application configuration, upload parsing, and XML download responses.

| If you want to… | Read |
| --- | --- |
| Install the module and generate your first UBL invoice | [Getting started](getting-started.md) |
| Build invoices, credit notes, debit notes, Peppol BIS 3.0 profiles, and attachments | [Building UBL documents](building-documents.md) |
| Parse untrusted UBL XML streams and match error sentinels | [Reading UBL documents](reading-documents.md) |
| Follow end-to-end recipes for EN 16931, credit notes, and Laravel routes | [Cookbook](cookbook.md) |
| Map PHP `num-num/ubl-invoice` classes and methods to Go | [Migrating from PHP](migrating-from-php.md) |
| Diagnose validation, XML parsing, or resource-limit failures | [Troubleshooting](troubleshooting.md) |
| Review trust boundaries, XML parser limits, and attachment safety | [Security](security.md) |

See the [README](../README.md#differences-from-php) for the summary of deliberate differences from the PHP package.

Community package, not affiliated with Laravel.
