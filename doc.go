// Package ublinvoice is a Go port of num-num/ubl-invoice v2.4.1 for building
// and reading OASIS UBL 2.1 invoices, credit notes and debit notes: the XML that
// EN 16931 and Peppol BIS Billing 3.0 use.
//
// The package depends only on the Go standard library. Its generator writes
// every element in the order of the UBL 2.1 schemas and keeps amounts as exact
// decimals. It differs from the PHP package where that output breaks the
// schemas or loses the digits of a float; the README lists the differences.
// Its reader takes untrusted XML: no DTD, and limits on bytes, nesting depth,
// element count, attributes and text.
//
// For Laravel for Go, import the laravelublinvoice subpackage.
package ublinvoice
