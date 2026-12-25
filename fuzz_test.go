package ublinvoice

import "testing"

// FuzzParse reads arbitrary bytes: the reader never panics, and a document it reads is written again
// without a panic.
func FuzzParse(f *testing.F) {
	f.Add([]byte(validInvoiceXML()))
	f.Add([]byte(`<?xml version="1.0"?><Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>INV-1</cbc:ID></Invoice>`))
	f.Add([]byte(`<?xml version="1.0"?><CreditNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>CN-1</cbc:ID></CreditNote>`))
	f.Add([]byte(`<!DOCTYPE x [<!ENTITY a "b">]><Invoice/>`))
	f.Add([]byte(`<Invoice><unclosed>`))
	reader := NewReader(WithMaxBytes(128*1024), WithMaxDepth(32), WithMaxElements(2000))
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := reader.Parse(data)
		if err != nil || doc == nil {
			return
		}
		generator := NewGenerator()
		switch doc.Kind {
		case DocumentInvoice:
			_, _ = generator.Invoice(doc.Invoice)
		case DocumentCreditNote:
			_, _ = generator.CreditNote(doc.CreditNote)
		case DocumentDebitNote:
			_, _ = generator.DebitNote(doc.DebitNote)
		}
	})
}

// FuzzFormatNumber writes any text that is a decimal, with any count of places: the result holds
// digits, a point and a minus, and nothing else.
func FuzzFormatNumber(f *testing.F) {
	f.Add("1.005", 2)
	f.Add("-12345.6789", 2)
	f.Add("0.1200500", 0)
	f.Add("1234", -2)
	f.Fuzz(func(t *testing.T, text string, decimals int) {
		if len(text) > 64 {
			text = text[:64]
		}
		value, err := ParseDecimal(text)
		if err != nil {
			return
		}
		decimals = max(-8, min(24, decimals))
		for _, r := range FormatNumberFixed(value, decimals) {
			if (r < '0' || r > '9') && r != '.' && r != '-' {
				t.Fatalf("%q at %d gave %q", text, decimals, FormatNumberFixed(value, decimals))
			}
		}
	})
}
