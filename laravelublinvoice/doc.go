// Package laravelublinvoice integrates github.com/bowerbird-si/laravel-go-ubl-invoice
// with Laravel for Go (go.laravel.com).
//
// Register [Package] on your Laravel application to configure default currency,
// attachment size limits, and untrusted XML parsing limits, then resolve [*Service]
// from requests with [From] to generate XML download responses and parse uploaded
// UBL invoices, credit notes, and debit notes.
package laravelublinvoice
