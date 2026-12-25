package ublinvoice_test

import ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"

// dec gives a pointer to the decimal written in text, for the tests.
func dec(text string) *ublinvoice.Decimal {
	d, err := ublinvoice.ParseDecimal(text)
	if err != nil {
		panic(err)
	}
	return &d
}
