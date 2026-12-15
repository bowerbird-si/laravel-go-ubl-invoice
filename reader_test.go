package ublinvoice

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReaderRejectsUnsafeXMLDirectives(t *testing.T) {
	payloads := []struct {
		name string
		xml  string
	}{
		{
			name: "xxe_doctype",
			xml: `<?xml version="1.0"?>
<!DOCTYPE foo [ <!ENTITY xxe SYSTEM "file:///etc/passwd"> ]>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:ID>&xxe;</cbc:ID></Invoice>`,
		},
		{
			name: "billion_laughs",
			xml: `<?xml version="1.0"?>
<!DOCTYPE lolz [
  <!ENTITY lol "lol">
  <!ENTITY lol2 "&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;">
]>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"><cbc:ID xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">&lol2;</cbc:ID></Invoice>`,
		},
	}

	for _, tc := range payloads {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.xml))
			if !errors.Is(err, ErrUnsafeXML) {
				t.Fatalf("expected ErrUnsafeXML, got %v", err)
			}
		})
	}
}

func TestReaderEnforcesResourceLimits(t *testing.T) {
	t.Run("max_bytes_slice", func(t *testing.T) {
		_, err := Parse([]byte("<Invoice/>"), WithMaxBytes(5))
		if !errors.Is(err, ErrInputTooLarge) {
			t.Fatalf("expected ErrInputTooLarge, got %v", err)
		}
	})

	t.Run("max_bytes_stream", func(t *testing.T) {
		data := strings.Repeat(" ", 1024) + "<Invoice/>"
		_, err := ParseReader(strings.NewReader(data), WithMaxBytes(128))
		if !errors.Is(err, ErrInputTooLarge) {
			t.Fatalf("expected ErrInputTooLarge, got %v", err)
		}
	})

	t.Run("max_depth", func(t *testing.T) {
		var b bytes.Buffer
		b.WriteString(`<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2">`)
		for i := 0; i < 40; i++ {
			b.WriteString("<a>")
		}
		for i := 0; i < 40; i++ {
			b.WriteString("</a>")
		}
		b.WriteString("</Invoice>")

		_, err := Parse(b.Bytes(), WithMaxDepth(16))
		if !errors.Is(err, ErrDepthLimitExceeded) {
			t.Fatalf("expected ErrDepthLimitExceeded, got %v", err)
		}
	})

	t.Run("max_elements", func(t *testing.T) {
		var b bytes.Buffer
		b.WriteString(`<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2">`)
		for i := 0; i < 50; i++ {
			b.WriteString("<a/>")
		}
		b.WriteString("</Invoice>")

		_, err := Parse(b.Bytes(), WithMaxElements(10))
		if !errors.Is(err, ErrElementLimitExceeded) {
			t.Fatalf("expected ErrElementLimitExceeded, got %v", err)
		}
	})

	t.Run("max_attributes", func(t *testing.T) {
		var b bytes.Buffer
		b.WriteString(`<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"`)
		for i := 0; i < 15; i++ {
			b.WriteString(` a`)
			b.WriteByte(byte('a' + i))
			b.WriteString(`="1"`)
		}
		b.WriteString("/>")

		_, err := Parse(b.Bytes(), WithMaxAttributes(5))
		if !errors.Is(err, ErrAttributeLimitExceeded) {
			t.Fatalf("expected ErrAttributeLimitExceeded, got %v", err)
		}
	})

	t.Run("max_token_bytes", func(t *testing.T) {
		xmlStr := `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"><cbc:Note>` + strings.Repeat("x", 500) + `</cbc:Note></Invoice>`
		_, err := Parse([]byte(xmlStr), WithMaxTokenBytes(100))
		if !errors.Is(err, ErrTokenTooLarge) {
			t.Fatalf("expected ErrTokenTooLarge, got %v", err)
		}
	})
}

func TestReaderRejectsUnsupportedAndMalformedXML(t *testing.T) {
	if _, err := Parse([]byte("<NotUBL/>")); !errors.Is(err, ErrUnsupportedDocument) {
		t.Fatalf("expected ErrUnsupportedDocument, got %v", err)
	}
	if _, err := Parse([]byte("<Invoice><unclosed>")); !errors.Is(err, ErrMalformedXML) {
		t.Fatalf("expected ErrMalformedXML, got %v", err)
	}
	if _, err := Parse([]byte("")); !errors.Is(err, ErrMalformedXML) {
		t.Fatalf("expected ErrMalformedXML for empty input, got %v", err)
	}
}

func TestReaderSupportsCustomNamespacePrefixes(t *testing.T) {
	xmlStr := `<?xml version="1.0" encoding="UTF-8"?>
<inv:Invoice xmlns:inv="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
             xmlns:b="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
             xmlns:a="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2">
  <b:UBLVersionID>2.1</b:UBLVersionID>
  <b:ID>PREFIX-1</b:ID>
  <b:IssueDate>2026-12-15</b:IssueDate>
  <b:DocumentCurrencyCode>EUR</b:DocumentCurrencyCode>
  <a:AccountingSupplierParty>
    <a:Party>
      <a:PartyName><b:Name>Example Supplier</b:Name></a:PartyName>
    </a:Party>
  </a:AccountingSupplierParty>
</inv:Invoice>`

	inv, err := ParseInvoice([]byte(xmlStr))
	if err != nil {
		t.Fatalf("ParseInvoice with custom prefixes failed: %v", err)
	}
	if inv.ID == nil || *inv.ID != "PREFIX-1" {
		t.Fatalf("ID = %v, want PREFIX-1", inv.ID)
	}
	if inv.AccountingSupplierParty == nil || inv.AccountingSupplierParty.Party == nil || inv.AccountingSupplierParty.Party.Name == nil || *inv.AccountingSupplierParty.Party.Name != "Example Supplier" {
		t.Fatalf("unexpected supplier: %+v", inv.AccountingSupplierParty)
	}
}
