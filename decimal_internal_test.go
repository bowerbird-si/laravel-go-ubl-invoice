package ublinvoice

// dec gives a pointer to the decimal written in text, for the tests of this package.
func dec(text string) *Decimal {
	d, err := ParseDecimal(text)
	if err != nil {
		panic(err)
	}
	return &d
}
