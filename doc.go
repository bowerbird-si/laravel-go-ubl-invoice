// Package ublinvoice is a Go port of num-num/ubl-invoice v2.4.1 for building
// and reading OASIS UBL 2.1, EN 16931, and Peppol BIS Billing 3.0 invoices,
// credit notes, and debit notes.
//
// The core package depends only on the Go standard library. It generates XML
// matching num-num/ubl-invoice and parses untrusted UBL XML with bounded byte
// size, nesting depth, element count, attribute count, and token size.
//
// For Laravel for Go integration, import the laravelublinvoice subpackage.
package ublinvoice
