package ublinvoice

import (
	"testing"
)

func FuzzParse(f *testing.F) {
	inv := buildSyntheticInvoice()
	if xmlStr, err := GenerateInvoice(inv); err == nil {
		f.Add([]byte(xmlStr))
	}
	f.Add([]byte(`<?xml version="1.0"?><Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>1</cbc:ID></Invoice>`))
	f.Add([]byte(`<?xml version="1.0"?><CreditNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>1</cbc:ID></CreditNote>`))
	f.Add([]byte(`<?xml version="1.0"?><DebitNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>1</cbc:ID></DebitNote>`))
	f.Add([]byte(`<!DOCTYPE x [<!ENTITY a "b">]><Invoice/>`))
	f.Add([]byte(`<Invoice><unclosed>`))

	reader := NewReader(
		WithMaxBytes(128*1024),
		WithMaxDepth(32),
		WithMaxElements(2000),
	)

	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := reader.Parse(data)
		if err != nil || doc == nil {
			return
		}
		// Never panic when validating or re-generating a parsed document.
		gen := NewGenerator()
		switch doc.Kind {
		case DocumentInvoice:
			_, _ = gen.Invoice(doc.Invoice)
		case DocumentCreditNote:
			_, _ = gen.CreditNote(doc.CreditNote)
		case DocumentDebitNote:
			_, _ = gen.DebitNote(doc.DebitNote)
		}
	})
}

func FuzzFormatNumber(f *testing.F) {
	f.Add(0.0, 2)
	f.Add(1.005, 2)
	f.Add(-12345.6789, 2)
	f.Add(0.1200500, 0)

	f.Fuzz(func(t *testing.T, v float64, decimals int) {
		if decimals < 0 {
			decimals = 0
		}
		if decimals > 12 {
			decimals = 12
		}
		_ = FormatNumber(v)
		_ = FormatNumberFixed(v, decimals)
	})
}
