# UBL Invoice for Laravel for Go

Go port of `num-num/ubl-invoice` v2.4.1 for building and reading OASIS UBL 2.1 invoices, credit notes and debit notes: the XML that EN 16931 and Peppol BIS Billing 3.0 use.

The root package `ublinvoice` (`github.com/bowerbird-si/laravel-go-ubl-invoice`) uses only the standard library. The `laravelublinvoice` package is the adapter for Laravel for Go, with a package to register, a configuration, a service and responses.

The port writes every element in the order of the UBL 2.1 schemas. It does not check the rules of EN 16931 or of Peppol, and nothing on these pages is legal or tax advice: run a validator, and decide the codes and amounts of a real invoice yourself.

## Reading order

| If you want to... | Read |
| --- | --- |
| Install the module and generate your first invoice | [Getting started](getting-started.md) |
| Set the identifiers and attributes of Peppol BIS Billing 3.0 and EN 16931 | [Peppol and EN 16931](peppol-and-en16931.md) |
| Copy working recipes for invoices, credit notes, uploads and errors | [Cookbook](cookbook.md) |
| Look up configuration, limits, errors, and code lists | [Reference](reference.md) |
| Move existing PHP `num-num/ubl-invoice` code to Go | [Migrating from PHP](migrating-from-php.md) |
| Diagnose validation failures and XML parsing errors | [Troubleshooting](troubleshooting.md) |
| Review XXE protection, reader bounds, and attachment rules | [Security](security.md) |

Community package, not affiliated with Laravel.
