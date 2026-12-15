package ublinvoice

import "bytes"

// xmlWriter produces indented XML matching PHP's Sabre\Xml\Writer (libxml2
// XMLWriter with setIndent(true), default 1-space indent, <?xml version="1.0"?>\n,
// self-closing empty elements, and trailing newline).
type xmlWriter struct {
	buf   bytes.Buffer
	stack []xmlElemState
}

type xmlElemState struct {
	name        string
	openTagOpen bool
	hasChildren bool
	hasText     bool
}

func newXMLWriter() *xmlWriter {
	w := &xmlWriter{}
	w.buf.WriteString("<?xml version=\"1.0\"?>\n")
	return w
}

func (w *xmlWriter) startElement(name string, attrs ...XMLAttr) {
	depth := len(w.stack)
	if depth > 0 {
		parent := &w.stack[depth-1]
		if parent.openTagOpen {
			w.buf.WriteByte('>')
			parent.openTagOpen = false
		}
		if !parent.hasText {
			w.buf.WriteByte('\n')
			w.writeIndent(depth)
		}
		parent.hasChildren = true
	}

	w.buf.WriteByte('<')
	w.buf.WriteString(name)
	for _, attr := range attrs {
		w.buf.WriteByte(' ')
		w.buf.WriteString(attr.Name)
		w.buf.WriteString(`="`)
		writeEscapedAttr(&w.buf, attr.Value)
		w.buf.WriteByte('"')
	}

	w.stack = append(w.stack, xmlElemState{
		name:        name,
		openTagOpen: true,
	})
}

func (w *xmlWriter) text(s string) {
	if len(w.stack) == 0 {
		return
	}
	top := &w.stack[len(w.stack)-1]
	if top.openTagOpen {
		w.buf.WriteByte('>')
		top.openTagOpen = false
	}
	writeEscapedText(&w.buf, s)
	top.hasText = true
}

func (w *xmlWriter) endElement() {
	if len(w.stack) == 0 {
		return
	}
	depth := len(w.stack) - 1
	top := w.stack[depth]
	w.stack = w.stack[:depth]

	if top.openTagOpen {
		w.buf.WriteString("/>")
	} else {
		if top.hasChildren && !top.hasText {
			w.buf.WriteByte('\n')
			w.writeIndent(depth)
		}
		w.buf.WriteString("</")
		w.buf.WriteString(top.name)
		w.buf.WriteByte('>')
	}

	if depth == 0 {
		w.buf.WriteByte('\n')
	}
}

func (w *xmlWriter) writeElement(name string, value *string, attrs ...XMLAttr) {
	w.startElement(name, attrs...)
	if value != nil {
		w.text(*value)
	}
	w.endElement()
}

func (w *xmlWriter) writeElementText(name, value string, attrs ...XMLAttr) {
	w.startElement(name, attrs...)
	w.text(value)
	w.endElement()
}

func (w *xmlWriter) writeIndent(depth int) {
	for i := 0; i < depth; i++ {
		w.buf.WriteByte(' ')
	}
}

func (w *xmlWriter) String() string {
	return w.buf.String()
}

// writeEscapedText escapes XML character data like PHP Sabre\Xml / libxml2
// XMLWriter::text(): '&', '<', '>', '"', and '\r'. Single quotes stay unescaped.
func writeEscapedText(b *bytes.Buffer, s string) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\r':
			b.WriteString("&#13;")
		default:
			b.WriteByte(s[i])
		}
	}
}

// writeEscapedAttr escapes XML attribute values like libxml2 XMLWriter::writeAttribute():
// '&', '<', '>', '"', '\r', '\n', and '\t'.
func writeEscapedAttr(b *bytes.Buffer, s string) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\r':
			b.WriteString("&#13;")
		case '\n':
			b.WriteString("&#10;")
		case '\t':
			b.WriteString("&#9;")
		default:
			b.WriteByte(s[i])
		}
	}
}

// phpEmptyString matches PHP's `empty($str)` on a nullable string:
// true when nil, "", or "0".
func phpEmptyString(s *string) bool {
	return s == nil || *s == "" || *s == "0"
}

// phpNotNullLoose matches PHP's `$str != null` on a nullable string:
// false when nil or "", true otherwise (including "0").
func phpNotNullLoose(s *string) bool {
	return s != nil && *s != ""
}
