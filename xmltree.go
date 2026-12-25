// Provenance: the limits and the refusals are those of the Rust port of num-num/ubl-invoice, on Go's
// encoding/xml tokens.

package ublinvoice

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// MaxNamespaceDeclarations is the most namespace declarations that may be in scope at one time: the
// declarations of an element and of every element that contains it. A document has a handful in scope,
// whatever their number in all: some libraries declare a namespace again on every element.
const MaxNamespaceDeclarations = 256

const xmlNamespace = "http://www.w3.org/XML/1998/namespace"

// xmlNode is one element of the document as the reader keeps it: the namespace URI and the local name,
// the attributes without a prefix, and the text. An empty element, or one that holds whitespace only,
// has no text.
type xmlNode struct {
	space    string
	local    string
	rawSpace string // the prefix as it is written, to match the closing tag
	attrs    []XMLAttr
	text     string
	hasText  bool
	children []*xmlNode
}

// child is the first child with that name, as PHP's reader reads it.
func (n *xmlNode) child(space, local string) *xmlNode {
	for _, c := range n.children {
		if c.space == space && c.local == local {
			return c
		}
	}
	return nil
}

func (n *xmlNode) childrenNamed(space, local string) []*xmlNode {
	var out []*xmlNode
	for _, c := range n.children {
		if c.space == space && c.local == local {
			out = append(out, c)
		}
	}
	return out
}

// childText is the text of the first child with that name when it holds any; an empty element, or
// one that holds whitespace only, reads as nothing, as in PHP's parser.
func (n *xmlNode) childText(space, local string) *string {
	c := n.child(space, local)
	if c == nil || !c.hasText {
		return nil
	}
	s := c.text
	return &s
}

// textOf gives the text of the element itself when it holds any.
func (n *xmlNode) textOf() *string {
	if !n.hasText {
		return nil
	}
	s := n.text
	return &s
}

func (n *xmlNode) textValue(space, local string) string {
	c := n.child(space, local)
	if c == nil {
		return ""
	}
	return c.text
}

func (n *xmlNode) attr(name string) *string {
	for _, a := range n.attrs {
		if a.Name == name {
			v := a.Value
			return &v
		}
	}
	return nil
}

func (n *xmlNode) attrValue(name string) (string, bool) {
	if v := n.attr(name); v != nil {
		return *v, true
	}
	return "", false
}

// utf8BOM is the byte order mark that may come before the XML declaration.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

type nsBinding struct {
	prefix, uri string
}

// treeReader builds the tree of a document within the limits, and refuses what PHP's parser takes.
type treeReader struct {
	dec      *xml.Decoder
	data     []byte
	limits   Limits
	bindings []nsBinding // in scope, the latest last
	// The declarations each open element added, to take them out of the scope when it closes.
	openDeclarations []int
	elements         int
	textBytes        int
	seenToken        bool
}

func newTreeReader(data []byte, limits Limits) *treeReader {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	// Only the five entities of XML are known: any other reference is an error.
	dec.Entity = map[string]string{}
	return &treeReader{
		dec:      dec,
		data:     data,
		limits:   limits,
		bindings: []nsBinding{{prefix: "xml", uri: xmlNamespace}},
	}
}

func (r *treeReader) parseError(reason string) error {
	return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, r.dec.InputOffset())
}

const (
	reasonUndeclaredPrefix = "the document uses a namespace prefix that is not declared"
	reasonReservedPrefix   = "the document binds a reserved namespace prefix"
	reasonOutsideRoot      = "the document has content outside the root element"
	reasonForbiddenChar    = "the document holds a character that XML 1.0 does not allow"
	reasonUnknownEntity    = "the document holds a reference to an entity that is not defined"
	reasonInvalidReference = "the document holds a character reference that is not valid"
	reasonNotUTF8          = "the input is not UTF-8 text"
	reasonCDataEnd         = "`]]>` in character data is not well-formed XML"
)

// read gives the root of the document.
func (r *treeReader) read() (*xmlNode, error) {
	var stack []*xmlNode
	var pending []byte
	var root *xmlNode
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		defer func() { pending = pending[:0] }()
		if len(bytes.TrimSpace(pending)) == 0 {
			r.textBytes -= len(pending)
			return nil
		}
		if len(stack) == 0 {
			return r.parseError(reasonOutsideRoot)
		}
		top := stack[len(stack)-1]
		top.text += string(pending)
		top.hasText = true
		return nil
	}
	hold := func(text []byte, offset int64) error {
		if !utf8.Valid(text) {
			return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
		}
		if !isXMLCharacterData(string(text)) {
			return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
		}
		if len(stack) == 0 {
			if len(bytes.TrimSpace(text)) > 0 {
				return r.parseError(reasonOutsideRoot)
			}
			return nil
		}
		r.textBytes += len(text)
		if int64(r.textBytes) > int64(r.limits.MaxTokenBytes) {
			return fmt.Errorf("%w: more than %d bytes of text", ErrTokenTooLarge, r.limits.MaxTokenBytes)
		}
		pending = append(pending, text...)
		return nil
	}
	for {
		tok, err := r.dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, r.decoderError(err, len(stack) > 0)
		}
		offset := r.dec.InputOffset()
		first := !r.seenToken
		r.seenToken = true
		switch t := tok.(type) {
		case xml.ProcInst:
			if err := flush(); err != nil {
				return nil, err
			}
			if strings.EqualFold(t.Target, "xml") {
				if !first {
					return nil, r.parseError("an XML declaration must come first in the document")
				}
				if t.Target != "xml" {
					return nil, r.parseError(reasonReservedPrefix)
				}
				if err := checkDeclaration(string(t.Inst)); err != nil {
					return nil, err
				}
			} else if !isXMLCharacterData(string(t.Inst)) {
				return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
			}
		case xml.Directive:
			return nil, fmt.Errorf("%w: XML DOCTYPE and DTD declarations are disallowed (byte %d)", ErrUnsafeXML, offset)
		case xml.Comment:
			if err := flush(); err != nil {
				return nil, err
			}
			if !isXMLCharacterData(string(t)) {
				return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
			}
		case xml.StartElement:
			if err := flush(); err != nil {
				return nil, err
			}
			node, err := r.start(t, len(stack), offset)
			if err != nil {
				return nil, err
			}
			if len(stack) == 0 {
				if root != nil {
					return nil, r.parseError("the document has more than one root element")
				}
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)
		case xml.EndElement:
			if err := flush(); err != nil {
				return nil, err
			}
			if len(stack) == 0 {
				return nil, r.parseError("the document has a closing tag without an opening tag")
			}
			top := stack[len(stack)-1]
			if top.rawSpace != t.Name.Space || top.local != t.Name.Local {
				return nil, r.parseError("the document has a closing tag that does not match its opening tag")
			}
			stack = stack[:len(stack)-1]
			declared := r.openDeclarations[len(r.openDeclarations)-1]
			r.openDeclarations = r.openDeclarations[:len(r.openDeclarations)-1]
			r.bindings = r.bindings[:len(r.bindings)-declared]
		case xml.CharData:
			if err := hold(t, offset); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(stack) > 0 {
		return nil, r.parseError("the document ends inside an element")
	}
	if root == nil {
		return nil, r.parseError("the document holds no XML element")
	}
	return root, nil
}

// checkDeclaration reads an XML declaration: only XML 1.0 in UTF-8 is read.
func checkDeclaration(inst string) error {
	rest := strings.TrimLeft(inst, " \t\r\n")
	version, encoding, ok := "", "", false
	for rest != "" {
		nameEnd := strings.IndexAny(rest, "= \t\r\n")
		if nameEnd <= 0 {
			ok = true
			break
		}
		name, after := rest[:nameEnd], rest[nameEnd:]
		after = strings.TrimLeft(after, " \t\r\n")
		if !strings.HasPrefix(after, "=") {
			ok = true
			break
		}
		after = strings.TrimLeft(after[1:], " \t\r\n")
		if after == "" || (after[0] != '"' && after[0] != '\'') {
			return fmt.Errorf("%w: malformed XML declaration", ErrMalformedXML)
		}
		end := strings.IndexByte(after[1:], after[0])
		if end < 0 {
			return fmt.Errorf("%w: malformed XML declaration", ErrMalformedXML)
		}
		value, afterValue := after[1:1+end], after[2+end:]
		switch name {
		case "version":
			version = value
		case "encoding":
			encoding = value
		}
		rest = strings.TrimLeft(afterValue, " \t\r\n")
	}
	if !ok && rest != "" {
		return fmt.Errorf("%w: malformed XML declaration", ErrMalformedXML)
	}
	unsupported := fmt.Errorf("%w: only XML 1.0 in UTF-8 is read", ErrUnsupportedXMLDeclaration)
	if version != "1.0" {
		return unsupported
	}
	if encoding != "" && !strings.EqualFold(encoding, "utf-8") && !strings.EqualFold(encoding, "utf8") {
		return unsupported
	}
	return nil
}

// start checks an opening or self-closing tag against the limits, binds its namespace declarations
// before any name is looked up, and builds the node.
func (r *treeReader) start(t xml.StartElement, depth int, offset int64) (*xmlNode, error) {
	r.elements++
	if r.elements > r.limits.MaxElements {
		return nil, fmt.Errorf("%w: more than %d elements (byte %d)", ErrElementLimitExceeded, r.limits.MaxElements, offset)
	}
	if depth >= r.limits.MaxDepth {
		return nil, fmt.Errorf("%w: depth exceeds %d (byte %d)", ErrDepthLimitExceeded, r.limits.MaxDepth, offset)
	}
	// The declarations of the element are counted before any name is looked up among them.
	declared := 0
	seen := make(map[xml.Name]struct{}, len(t.Attr))
	for _, a := range t.Attr {
		if _, twice := seen[a.Name]; twice {
			return nil, r.parseError("malformed attribute: two attributes with one name")
		}
		seen[a.Name] = struct{}{}
		if isDeclaration(a) {
			declared++
		}
	}
	if len(r.bindings)-1+declared > MaxNamespaceDeclarations {
		return nil, fmt.Errorf("%w: more than %d namespace declarations in scope (byte %d)", ErrNamespaceLimitExceeded, MaxNamespaceDeclarations, offset)
	}
	if len(t.Attr) > r.limits.MaxAttributes {
		return nil, fmt.Errorf("%w: more than %d attributes on one element (byte %d)", ErrAttributeLimitExceeded, r.limits.MaxAttributes, offset)
	}
	for _, a := range t.Attr {
		if isDeclaration(a) {
			prefix := a.Name.Local
			if a.Name.Space == "" {
				prefix = ""
			}
			if prefix == "xmlns" || (strings.EqualFold(prefix, "xml") && (prefix != "xml" || a.Value != xmlNamespace)) {
				return nil, r.parseError(reasonReservedPrefix)
			}
			r.bindings = append(r.bindings, nsBinding{prefix: prefix, uri: a.Value})
		}
	}
	r.openDeclarations = append(r.openDeclarations, declared)

	node := &xmlNode{rawSpace: t.Name.Space}
	space, err := r.resolveName(t.Name, offset)
	if err != nil {
		return nil, err
	}
	node.space, node.local = space, t.Name.Local
	for _, a := range t.Attr {
		if isDeclaration(a) {
			continue
		}
		if a.Name.Space != "" {
			// An attribute with a prefix is in a namespace. PHP keeps those under a name no model
			// reads, so they are dropped here; a prefix that is not declared is an error.
			uri, ok := r.lookup(a.Name.Space)
			if !ok {
				return nil, r.parseError(reasonUndeclaredPrefix)
			}
			_ = uri
			continue
		}
		if !utf8.ValidString(a.Value) {
			return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
		}
		if !isXMLCharacterData(a.Value) {
			return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
		}
		r.textBytes += len(a.Name.Local) + len(a.Value)
		if int64(r.textBytes) > int64(r.limits.MaxTokenBytes) {
			return nil, fmt.Errorf("%w: more than %d bytes of text", ErrTokenTooLarge, r.limits.MaxTokenBytes)
		}
		node.attrs = append(node.attrs, XMLAttr{Name: a.Name.Local, Value: a.Value})
	}
	return node, nil
}

func isDeclaration(a xml.Attr) bool {
	return a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns")
}

func (r *treeReader) lookup(prefix string) (string, bool) {
	for i := len(r.bindings) - 1; i >= 0; i-- {
		if r.bindings[i].prefix == prefix {
			return r.bindings[i].uri, true
		}
	}
	return "", false
}

// resolveName gives the namespace of an element: the default namespace in scope when it has no
// prefix, nothing when there is none, and the binding of its prefix otherwise.
func (r *treeReader) resolveName(name xml.Name, offset int64) (string, error) {
	switch name.Space {
	case "":
		uri, _ := r.lookup("")
		return uri, nil
	case "xmlns":
		return "", r.parseError(reasonReservedPrefix)
	}
	uri, ok := r.lookup(name.Space)
	if !ok {
		return "", r.parseError(reasonUndeclaredPrefix)
	}
	return uri, nil
}

// decoderError turns an error of encoding/xml into one with a fixed reason and the byte offset. The
// text of the parser's own error names an entity or an element of the document, so it is not repeated.
func (r *treeReader) decoderError(err error, insideElement bool) error {
	message := err.Error()
	offset := r.dec.InputOffset()
	switch {
	case strings.Contains(message, "unescaped ]]>"):
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonCDataEnd, offset)
	case strings.Contains(message, "invalid UTF-8"):
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
	case strings.Contains(message, "character entity"):
		// The reference that failed ends before the offset; its name says which of the two it is.
		reason := "malformed XML"
		if start, name, ok := failedReference(r.data, int(offset)); ok {
			reason = reasonUnknownEntity
			if strings.HasPrefix(name, "#") {
				reason = reasonInvalidReference
			}
			offset = int64(start)
		}
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, offset)
	case strings.Contains(message, "unexpected EOF"):
		if insideElement {
			return fmt.Errorf("%w: the document ends inside an element (byte %d)", ErrMalformedXML, offset)
		}
		return fmt.Errorf("%w: the document ends before the last element is closed (byte %d)", ErrMalformedXML, offset)
	default:
		return fmt.Errorf("%w: malformed XML (byte %d)", ErrMalformedXML, offset)
	}
}

// failedReference gives the reference that ends latest before `offset`, when there is one.
func failedReference(data []byte, offset int) (int, string, bool) {
	end := min(offset, len(data))
	start := bytes.LastIndexByte(data[:end], '&')
	if start < 0 {
		return 0, "", false
	}
	semi := bytes.IndexByte(data[start:], ';')
	if semi < 0 || semi > 34 {
		return 0, "", false
	}
	name := string(data[start+1 : start+semi])
	for i := 0; i < len(name); i++ {
		if !isNameChar(rune(name[i])) && name[i] != '#' && name[i] != '+' {
			return 0, "", false
		}
	}
	return start, name, true
}

// isXMLCharacterData reports whether every character is one XML allows.
func isXMLCharacterData(text string) bool {
	for _, c := range text {
		if c != '\t' && c != '\n' && c != '\r' && (c < 0x20 || c > 0xD7FF) && (c < 0xE000 || c > 0xFFFD) && c < 0x10000 {
			return false
		}
	}
	return true
}

// surrogateReferenceAt gives the offset of a reference to a surrogate, which encoding/xml reads as
// U+FFFD instead of refusing it.
func surrogateReferenceAt(data []byte) (int, bool) {
	for i := 0; i+2 < len(data); i++ {
		if data[i] != '&' || data[i+1] != '#' {
			continue
		}
		start, j := i, i+2
		base := 10
		if data[j] == 'x' || data[j] == 'X' {
			base, j = 16, j+1
		}
		value, digits := 0, 0
		for ; j < len(data); j++ {
			digit := digitValue(data[j], base)
			if digit < 0 {
				break
			}
			// Past this the value is no surrogate whatever follows, so it is not grown further.
			if value <= 0x10FFFF {
				value = value*base + digit
			}
			digits++
		}
		if digits > 0 && j < len(data) && data[j] == ';' && value >= 0xD800 && value <= 0xDFFF {
			return start, true
		}
		i = j - 1
	}
	return 0, false
}

func digitValue(c byte, base int) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case base == 16 && c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case base == 16 && c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
