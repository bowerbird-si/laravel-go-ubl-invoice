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
	// buf holds the text while the element is open.
	buf      []byte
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
	// namespace is the identity of the namespace name: the place of the first binding in scope with
	// that name, so that two namespaces are compared by it and never by the bytes of their names.
	namespace int
}

// expandedName is the name of an attribute with a prefix: its local name, and the identity of the
// namespace its prefix is bound to.
type expandedName struct {
	namespace int
	name      string
}

// treeReader builds the tree of a document within the limits, and refuses what PHP's parser refuses.
type treeReader struct {
	dec    *xml.Decoder
	data   []byte
	limits Limits
	// The tokenizer that reads an attribute value again when the document writes a whitespace
	// character and a reference in it, over `valueSource`. Made once, and reset for each.
	valueSource  *bytes.Reader
	valueDecoder *xml.Decoder
	bindings     []nsBinding // in scope, the latest last
	// The declarations each open element added, to take them out of the scope when it closes.
	openDeclarations []int
	elements         int
	textBytes        int
	seenToken        bool
}

func newTreeReader(data []byte, limits Limits) *treeReader {
	return &treeReader{
		dec:      newDecoder(bytes.NewReader(data)),
		data:     data,
		limits:   limits,
		bindings: []nsBinding{{prefix: "xml", uri: xmlNamespace, namespace: 0}},
	}
}

// newDecoder gives the tokenizer over a document, as this port reads every one: strict, with only the
// five entities of XML known.
func newDecoder(src io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(src)
	dec.Strict = true
	// Only the five entities of XML are known: any other reference is an error.
	dec.Entity = map[string]string{}
	// libxml, which PHP reads with, takes `utf8` for UTF-8. encoding/xml asks its reader for every
	// encoding but `utf-8`: this one gives it the same bytes, and refuses all others.
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf8") {
			return input, nil
		}
		return nil, errors.New("only UTF-8 is read")
	}
	return dec
}

func (r *treeReader) parseError(reason string) error {
	return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, r.dec.InputOffset())
}

const (
	reasonUndeclaredPrefix       = "the document uses a namespace prefix that is not declared"
	reasonReservedPrefix         = "the document declares a namespace prefix or name that is reserved"
	reasonReservedPrefixInUse    = "the document uses the namespace prefix xmlns, which is reserved"
	reasonEmptyNamespace         = "the document declares a namespace prefix with an empty namespace name, which XML forbids"
	reasonNotANamespaceName      = "the document declares a namespace name that is not a URI"
	reasonAttributeTwice         = "the document has two attributes with one name in one namespace, which XML forbids"
	reasonReservedTarget         = "a processing instruction has the reserved target xml, in another case"
	reasonNotAName               = "the document has a name that is not an XML name"
	reasonOutsideRoot            = "the document has content outside the root element"
	reasonForbiddenChar          = "the document holds a character that XML 1.0 does not allow"
	reasonUnknownEntity          = "the document holds a reference to an entity that is not defined"
	reasonInvalidReference       = "the document holds a character reference that is not valid"
	reasonNotUTF8                = "the input is not UTF-8 text"
	reasonCDataEnd               = "`]]>` in character data is not well-formed XML"
	reasonMalformedAttribute     = "malformed attribute"
	reasonLtInAttribute          = "an attribute value with a < in it"
	reasonMalformedComment       = "a comment with a -- in it, or a <!- that opens none"
	reasonMalformedDeclaration   = "malformed XML declaration"
	reasonUnsupportedDeclaration = "only XML 1.0 in UTF-8 is read"
	reasonAttributeWithoutSpace  = "malformed attribute: no whitespace before an attribute"
	reasonMalformedInstruction   = "malformed processing instruction: no whitespace after its target"
	reasonIllFormed              = "ill-formed XML"
)

// read gives the root of the document.
func (r *treeReader) read() (*xmlNode, error) {
	var stack []*xmlNode
	// The character data since the last comment, instruction or tag, held once and appended to the
	// element in one piece: a string that grows with every piece would make an element with many
	// comments in its text take quadratic time.
	var pending []byte
	var root *xmlNode
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		kept := len(bytes.TrimSpace(pending)) > 0
		if len(stack) == 0 {
			if kept {
				return r.parseError(reasonOutsideRoot)
			}
			r.textBytes -= len(pending)
			pending = pending[:0]
			return nil
		}
		if !kept {
			// Whitespace only is no text, as PHP's parser reads it.
			r.textBytes -= len(pending)
		} else {
			top := stack[len(stack)-1]
			top.buf = append(top.buf, pending...)
			top.hasText = true
		}
		pending = pending[:0]
		return nil
	}
	hold := func(text []byte, before, offset int64) error {
		if !utf8.Valid(text) {
			return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
		}
		if !isXMLCharacterData(string(text)) {
			return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
		}
		if len(stack) == 0 {
			// Outside the root element, whitespace as it is written is allowed, and nothing else: a
			// reference to a space or an empty CDATA section is markup there.
			if !onlySpace(r.data[before:offset]) {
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
		before := r.dec.InputOffset()
		tok, err := r.dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, r.decoderError(err, len(stack) > 0)
		}
		// What encoding/xml read for the token is between `before` and `offset` in the input.
		offset := r.dec.InputOffset()
		if text, isText := tok.(xml.CharData); isText && !r.seenToken && bytes.HasPrefix(text, utf8BOM) {
			// The byte order mark at the start of the document is no content and no token: the
			// declaration after it still comes first.
			if err := hold(text[len(utf8BOM):], before+int64(len(utf8BOM)), offset); err != nil {
				return nil, err
			}
			continue
		}
		first := !r.seenToken
		r.seenToken = true
		switch t := tok.(type) {
		case xml.ProcInst:
			if err := flush(); err != nil {
				return nil, err
			}
			if err := r.checkInstruction(t, before, offset); err != nil {
				return nil, err
			}
			if t.Target == "xml" || strings.EqualFold(t.Target, "xml") {
				if t.Target != "xml" {
					// The name xml, in any other case, is reserved for the declaration.
					return nil, r.parseError(reasonReservedTarget)
				}
				if !first {
					return nil, r.parseError("an XML declaration must come first in the document")
				}
				if err := checkDeclaration(string(t.Inst), int(offset)); err != nil {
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
			// The text of the tag is read for what the tokenizer does not check, and for the values of
			// the attributes as the document writes them. A tag is refused in the order of the Rust
			// port, so that one with more than one fault names the same: the declarations it puts in
			// scope, its text, what it names, and then the count of the elements and the depth.
			tag := r.data[before:offset]
			tagErr := r.checkStartTag(tag, before)
			if err := r.checkDeclarations(t, offset); err != nil {
				return nil, err
			}
			if tagErr != nil {
				return nil, tagErr
			}
			node, err := r.start(t, offset, tag)
			if err != nil {
				return nil, err
			}
			if err := r.checkSize(len(stack), offset); err != nil {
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
			top.text = string(top.buf)
			top.buf = nil
			stack = stack[:len(stack)-1]
			declared := r.openDeclarations[len(r.openDeclarations)-1]
			r.openDeclarations = r.openDeclarations[:len(r.openDeclarations)-1]
			r.bindings = r.bindings[:len(r.bindings)-declared]
		case xml.CharData:
			if err := hold(t, before, offset); err != nil {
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

// checkDeclaration reads the text of an XML declaration, whose error is reported at `start`, the
// byte after its `?>`. The declaration:
//
//	<?xml version="1.0" encoding="utf-8" standalone="yes" ?>
//
// in that order, each part with a quoted value, and nothing else. Another version or encoding than
// XML 1.0 in UTF-8 is refused with its own error; a declaration that is not of this shape is
// malformed.
func checkDeclaration(inst string, start int) error {
	malformed := fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonMalformedDeclaration, max(start, 0))
	unsupported := fmt.Errorf("%w: %s (byte %d)", ErrUnsupportedXMLDeclaration, reasonUnsupportedDeclaration, max(start, 0))
	rest := strings.TrimLeft(inst, xmlSpace)
	// value reads `= "value"` after a part's name, and gives what is left.
	value := func(afterName string) (string, string, bool) {
		rest := strings.TrimLeft(afterName, xmlSpace)
		if !strings.HasPrefix(rest, "=") {
			return "", "", false
		}
		rest = strings.TrimLeft(rest[1:], xmlSpace)
		if rest == "" || (rest[0] != '"' && rest[0] != '\'') {
			return "", "", false
		}
		end := strings.IndexByte(rest[1:], rest[0])
		if end < 0 {
			return "", "", false
		}
		return rest[1 : 1+end], rest[2+end:], true
	}
	// part reads `name` followed by a value, when the text starts with it.
	part := func(name string) (string, bool) {
		if !strings.HasPrefix(rest, name) {
			return "", false
		}
		quoted, after, ok := value(rest[len(name):])
		if !ok {
			return "", false
		}
		rest = after
		return quoted, true
	}
	version, ok := part("version")
	if !ok {
		return malformed
	}
	// A next part follows whitespace only.
	if rest != "" && strings.IndexByte(xmlSpace, rest[0]) < 0 {
		return malformed
	}
	rest = strings.TrimLeft(rest, xmlSpace)
	if strings.HasPrefix(rest, "encoding") {
		encoding, ok := part("encoding")
		if !ok || !isEncodingName(encoding) {
			return malformed
		}
		if !strings.EqualFold(encoding, "utf-8") && !strings.EqualFold(encoding, "utf8") {
			return unsupported
		}
		if rest != "" && strings.IndexByte(xmlSpace, rest[0]) < 0 {
			return malformed
		}
		rest = strings.TrimLeft(rest, xmlSpace)
	}
	if strings.HasPrefix(rest, "standalone") {
		standalone, ok := part("standalone")
		if !ok || (standalone != "yes" && standalone != "no") {
			return malformed
		}
		rest = strings.TrimLeft(rest, xmlSpace)
	}
	if rest != "" {
		return malformed
	}
	if version != "1.0" {
		return unsupported
	}
	return nil
}

// xmlSpace is the whitespace of XML.
const xmlSpace = " \t\r\n"

// isEncodingName reports whether a text is an encoding name as the declaration writes it: a letter,
// then letters, digits, dots, underscores and dashes.
func isEncodingName(name string) bool {
	for i := 0; i < len(name); i++ {
		c := name[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if letter || i > 0 && (c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-') {
			continue
		}
		return false
	}
	return name != ""
}

// checkInstruction reads over what encoding/xml took for a processing instruction and does not check:
// the target is a name without a colon, and whitespace or nothing follows it.
func (r *treeReader) checkInstruction(t xml.ProcInst, before, after int64) error {
	if !isNameText(t.Target) || strings.ContainsRune(t.Target, ':') {
		return r.parseErrorAt(reasonNotAName, before)
	}
	next := int(before) + 2 + len(t.Target)
	if next+2 <= int(after) && r.data[next] == '?' && r.data[next+1] == '>' {
		return nil
	}
	if next < int(after) && isSpaceByte(r.data[next]) {
		return nil
	}
	return r.parseErrorAt(reasonMalformedInstruction, before)
}

// checkStartTag reads over the text of an opening or self-closing tag, from its `<` to its `>`, as
// encoding/xml accepted it, and refuses what the grammar of XML does not allow: an attribute that does
// not follow whitespace. It holds nothing of the tag.
func (r *treeReader) checkStartTag(tag []byte, before int64) error {
	i := 1
	for i < len(tag) && isNameByte(tag[i]) {
		i++
	}
	for {
		start := i
		for i < len(tag) && isSpaceByte(tag[i]) {
			i++
		}
		if i >= len(tag) {
			return r.parseErrorAt(reasonIllFormed, before+int64(i))
		}
		if tag[i] == '>' || tag[i] == '/' {
			return nil
		}
		if i == start {
			// Whitespace before the name of an attribute, also after the name of the element.
			return r.parseErrorAt(reasonAttributeWithoutSpace, before+int64(i))
		}
		name := i
		for i < len(tag) && isNameByte(tag[i]) {
			i++
		}
		if i == name {
			return r.parseErrorAt(reasonNotAName, before+int64(name))
		}
		for i < len(tag) && isSpaceByte(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] != '=' {
			return r.parseErrorAt(reasonMalformedAttribute, before+int64(i))
		}
		for i++; i < len(tag) && isSpaceByte(tag[i]); i++ {
		}
		if i >= len(tag) || tag[i] != '"' && tag[i] != '\'' {
			return r.parseErrorAt(reasonMalformedAttribute, before+int64(i))
		}
		quote := tag[i]
		for i++; i < len(tag) && tag[i] != quote; i++ {
			if tag[i] == '<' {
				return r.parseErrorAt(reasonLtInAttribute, before+int64(i))
			}
		}
		if i >= len(tag) {
			return r.parseErrorAt(reasonIllFormed, before+int64(i))
		}
		i++
	}
}

// attributeValues walks the text of a tag that encoding/xml and checkStartTag accepted, from one
// attribute value to the next, in the order of the attributes. It holds nothing: a value stays where
// the document writes it.
type attributeValues struct {
	tag []byte
	at  int
}

// next gives the value of the next attribute as the document writes it, between its quotes, and its
// quote; ok is false when the tag has no more.
func (v *attributeValues) next() (text, quote []byte, ok bool) {
	tag, i := v.tag, v.at
	if i == 0 {
		// Over the name of the element.
		for i = 1; i < len(tag) && isNameByte(tag[i]); i++ {
		}
	}
	for ; i < len(tag) && isSpaceByte(tag[i]); i++ {
	}
	if i >= len(tag) || tag[i] == '>' || tag[i] == '/' {
		v.at = i
		return nil, nil, false
	}
	// The name of the attribute, whitespace, the `=`, whitespace.
	for ; i < len(tag) && isNameByte(tag[i]); i++ {
	}
	for ; i < len(tag) && isSpaceByte(tag[i]); i++ {
	}
	for i++; i < len(tag) && isSpaceByte(tag[i]); i++ {
	}
	quote, start := tag[i:i+1], i+1
	for i++; i < len(tag) && tag[i] != quote[0]; i++ {
	}
	v.at = i + 1
	return tag[start:i], quote, true
}

// isNameText reports whether a name is one as the ASCII part of XML writes it: a letter or an
// underscore, then letters, digits, dots, dashes and underscores, or a character outside ASCII.
func isNameText(name string) bool {
	if name == "" {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !isNameByte(name[i]) {
			return false
		}
	}
	first := name[0]
	return first >= 0x80 || first == '_' || first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z'
}

// isNameByte reports whether a byte may be in a name: a letter, a digit, `_`, `.`, `-`, `:`, or a byte
// of a character outside ASCII, whose validity encoding/xml has checked.
func isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-' || c == ':' || c >= 0x80
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
func onlySpace(text []byte) bool {
	for _, c := range text {
		if !isSpaceByte(c) {
			return false
		}
	}
	return true
}

// parseErrorAt is parseError at a byte of the input rather than at the end of the last token.
func (r *treeReader) parseErrorAt(reason string, offset int64) error {
	return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, offset)
}

// checkDeclarations refuses a tag that puts more namespace declarations in scope than
// MaxNamespaceDeclarations, before anything in it is looked up, and one that declares more prefixes
// than an element may have attributes.
func (r *treeReader) checkDeclarations(t xml.StartElement, offset int64) error {
	declared := 0
	for _, a := range t.Attr {
		if isDeclaration(a) {
			declared++
			if len(r.bindings)-1+declared > MaxNamespaceDeclarations {
				return fmt.Errorf("%w: more than %d namespace declarations in scope (byte %d)", ErrNamespaceLimitExceeded, MaxNamespaceDeclarations, offset)
			}
		}
	}
	if declared > r.limits.MaxAttributes {
		return fmt.Errorf("%w: more than %d attributes on one element (byte %d)", ErrAttributeLimitExceeded, r.limits.MaxAttributes, offset)
	}
	return nil
}

// start checks the names of a tag and of its attributes against XML, binds its namespace declarations
// before any name is looked up among them, and builds the node. `tag` is the text of the tag, for the
// values of the attributes as the document writes them. It runs after checkDeclarations and
// checkStartTag, and before checkSize.
func (r *treeReader) start(t xml.StartElement, offset int64, tag []byte) (*xmlNode, error) {
	// Every name is an XML name before anything is looked up in it.
	if !isQName(t.Name.Space, t.Name.Local) {
		return nil, r.parseError(reasonNotAName)
	}
	if t.Name.Space == "xmlns" {
		return nil, r.parseError(reasonReservedPrefixInUse)
	}
	// The attributes are taken in their order, as the Rust port takes them: two with one name, then
	// a name that is not a name, and then the count. The limit ends the loop before the set of the
	// names grows past it, so that a long tag costs no second large allocation.
	capacity := len(t.Attr)
	if limit := r.limits.MaxAttributes; limit < capacity {
		capacity = limit + 1
	}
	seen := make(map[xml.Name]struct{}, capacity)
	for count, a := range t.Attr {
		if _, twice := seen[a.Name]; twice {
			return nil, r.parseError("malformed attribute: two attributes with one name")
		}
		if !isQName(a.Name.Space, a.Name.Local) {
			return nil, r.parseError(reasonNotAName)
		}
		seen[a.Name] = struct{}{}
		if count+1 > r.limits.MaxAttributes {
			return nil, fmt.Errorf("%w: more than %d attributes on one element (byte %d)", ErrAttributeLimitExceeded, r.limits.MaxAttributes, offset)
		}
	}
	// The declarations are counted against the cap in checkDeclarations; they are bound here.
	declared := 0
	for _, a := range t.Attr {
		if !isDeclaration(a) {
			continue
		}
		declared++
		prefix := a.Name.Local
		if a.Name.Space == "" {
			prefix = ""
		}
		switch {
		case prefix == "xmlns" || a.Value == xmlnsNamespace,
			prefix == "xml" && a.Value != xmlNamespace,
			prefix != "" && prefix != "xml" && a.Value == xmlNamespace:
			return nil, r.parseError(reasonReservedPrefix)
		}
		// A prefix is not declared to no namespace. PHP's parser refuses it ("Empty XML namespace is
		// not allowed"), whether or not anything uses the prefix; `xmlns=""` takes the default
		// namespace away, as XML 1.0 says.
		if prefix != "" && a.Value == "" {
			return nil, r.parseError(reasonEmptyNamespace)
		}
		// A namespace name is a URI, as PHP's parser reads it too. Read as it is written, a name
		// with a space in it would put every element of that namespace in another one.
		if !isNamespaceName(a.Value) {
			return nil, r.parseError(reasonNotANamespaceName)
		}
		// The name and the value of a declaration are text of the document: they count towards the
		// limit on text like every attribute, so a long namespace name cannot be read for free.
		r.textBytes += len(a.Name.Space) + len(a.Name.Local) + len(a.Value)
		if int64(r.textBytes) > int64(r.limits.MaxTokenBytes) {
			return nil, fmt.Errorf("%w: more than %d bytes of text", ErrTokenTooLarge, r.limits.MaxTokenBytes)
		}
		// The value is one string, which every element in the namespace shares. A name that is in
		// scope already is the one it is there: a declaration costs at most one comparison with every
		// binding in scope, for the bytes the document wrote for it.
		identity := len(r.bindings)
		for _, binding := range r.bindings {
			if binding.uri == a.Value {
				identity = binding.namespace
				break
			}
		}
		r.bindings = append(r.bindings, nsBinding{prefix: prefix, uri: a.Value, namespace: identity})
	}
	r.openDeclarations = append(r.openDeclarations, declared)

	node := &xmlNode{rawSpace: t.Name.Space}
	// The attributes with a prefix, by the namespace and the name they expand to.
	var expanded map[expandedName]struct{}
	space, err := r.resolveName(t.Name, offset)
	if err != nil {
		return nil, err
	}
	node.space, node.local = space, t.Name.Local
	values := attributeValues{tag: tag}
	for _, a := range t.Attr {
		// Every attribute has its value in the text of the tag, a declaration too.
		written, quote, _ := values.next()
		if isDeclaration(a) {
			continue
		}
		if a.Name.Space != "" {
			// An attribute with a prefix is in a namespace. PHP keeps those under a name no model
			// reads, so they are dropped here; a prefix that is not declared is an error, and two
			// attributes may not have one name in one namespace, whatever prefixes write them.
			binding, ok := r.bindingOf(a.Name.Space)
			if !ok {
				return nil, r.parseError(reasonUndeclaredPrefix)
			}
			if a.Name.Space == "xmlns" {
				return nil, r.parseError(reasonReservedPrefixInUse)
			}
			if expanded == nil {
				expanded = map[expandedName]struct{}{}
			}
			name := expandedName{namespace: binding.namespace, name: a.Name.Local}
			if _, twice := expanded[name]; twice {
				return nil, r.parseError(reasonAttributeTwice)
			}
			expanded[name] = struct{}{}
			continue
		}
		// The value as XML reads it: references decoded, and a whitespace character written in it a
		// space, as libxml reads it, where a reference to one is the character.
		value := a.Value
		if strings.ContainsAny(value, "\t\r\n") {
			value = r.attributeValue(value, written, quote)
		}
		if !utf8.ValidString(value) {
			return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
		}
		if !isXMLCharacterData(value) {
			return nil, fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonForbiddenChar, offset)
		}
		r.textBytes += len(a.Name.Local) + len(value)
		if int64(r.textBytes) > int64(r.limits.MaxTokenBytes) {
			return nil, fmt.Errorf("%w: more than %d bytes of text", ErrTokenTooLarge, r.limits.MaxTokenBytes)
		}
		node.attrs = append(node.attrs, XMLAttr{Name: a.Name.Local, Value: value})
	}
	return node, nil
}

// checkSize refuses an element past the count and the depth the limits allow. It runs last, so that a
// tag with a fault names that fault and not a limit.
func (r *treeReader) checkSize(depth int, offset int64) error {
	r.elements++
	if r.elements > r.limits.MaxElements {
		return fmt.Errorf("%w: more than %d elements (byte %d)", ErrElementLimitExceeded, r.limits.MaxElements, offset)
	}
	if depth >= r.limits.MaxDepth {
		return fmt.Errorf("%w: depth exceeds %d (byte %d)", ErrDepthLimitExceeded, r.limits.MaxDepth, offset)
	}
	return nil
}

// attributeValue gives the value of an attribute as XML reads it: the references decoded, as the
// tokenizer did, and a tab, a line feed or a carriage return written in the value a space, as libxml
// reads it. A reference to one of those characters is the character. `written` is the value as the
// document writes it, between its `quote`, and `decoded` what the tokenizer made of it. It runs only
// for a value with one of those characters in it, and it holds on to nothing but one tokenizer, which
// every attribute of the document shares: a document of such values costs no more than its size.
func (r *treeReader) attributeValue(decoded string, written, quote []byte) string {
	if !bytes.ContainsAny(written, "\t\r\n") {
		// The characters come from references: each is the character.
		return decoded
	}
	value := make([]byte, 0, len(written))
	for i := 0; i < len(written); i++ {
		c := written[i]
		if c != '\t' && c != '\n' && c != '\r' {
			value = append(value, c)
			continue
		}
		// A carriage return and a line feed are one line end, and so one space.
		value = append(value, ' ')
		if c == '\r' && i+1 < len(written) && written[i+1] == '\n' {
			i++
		}
	}
	if !bytes.ContainsRune(value, '&') {
		// No reference in it: the value is the text as it stands now.
		return string(value)
	}
	// With a reference in it, the value is read again by the tokenizer, as every attribute value is,
	// in a tag of its own with the same quote.
	document := append([]byte("<a v="), quote...)
	document = append(document, value...)
	document = append(document, quote...)
	document = append(document, '/')
	document = append(document, '>')
	// The tokenizer is one for the whole document. It reads the two tokens of the tag, so that it is
	// at rest for the next value, and it is dropped when it fails.
	if r.valueDecoder == nil {
		r.valueSource = bytes.NewReader(document)
		r.valueDecoder = newDecoder(r.valueSource)
	} else {
		r.valueSource.Reset(document)
	}
	tok, err := r.valueDecoder.RawToken()
	if err == nil {
		_, err = r.valueDecoder.RawToken()
	}
	if err != nil {
		r.valueSource, r.valueDecoder = nil, nil
		return decoded
	}
	start, ok := tok.(xml.StartElement)
	if !ok || len(start.Attr) != 1 {
		return decoded
	}
	return start.Attr[0].Value
}

// isNamespaceName reports whether a namespace name is a URI by the characters PHP's parser, libxml,
// takes in one: every character is one of `!` to `~`, and none is `"` `<` `>` `^` backtick `{` `|`
// `}` `\`; a `%` begins an escape of two hexadecimal digits. `[` and `]` are taken here: libxml
// takes them in the host of a URL and refuses them elsewhere.
func isNamespaceName(name string) bool {
	isHex := func(c byte) bool {
		return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c == '%':
			if i+2 >= len(name) || !isHex(name[i+1]) || !isHex(name[i+2]) {
				return false
			}
			i += 2
		case c < '!' || c > '~', strings.IndexByte("\"<>^`{|}\\", c) >= 0:
			return false
		}
	}
	return true
}

// xmlnsNamespace is the namespace name that no prefix and no default namespace may be bound to.
const xmlnsNamespace = "http://www.w3.org/2000/xmlns/"

func isDeclaration(a xml.Attr) bool {
	return a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns")
}

// isQName reports whether a name as encoding/xml splits it is an XML name: a prefix and a local
// part that are both names, with no colon in either. `a:`, `:a` and `xmlns:` come out of
// encoding/xml with the colon still in the local part.
func isQName(prefix, local string) bool {
	if strings.ContainsRune(local, ':') || local == "" {
		return false
	}
	if strings.ContainsRune(prefix, ':') {
		return false
	}
	first := local[0]
	if first >= 0x80 {
		return utf8.ValidString(local)
	}
	return first == '_' || first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z'
}

func (r *treeReader) lookup(prefix string) (string, bool) {
	binding, ok := r.bindingOf(prefix)
	return binding.uri, ok
}

// bindingOf gives the latest declaration of a prefix that is in scope.
func (r *treeReader) bindingOf(prefix string) (nsBinding, bool) {
	for i := len(r.bindings) - 1; i >= 0; i-- {
		if r.bindings[i].prefix == prefix {
			return r.bindings[i], true
		}
	}
	return nsBinding{}, false
}

// resolveName gives the namespace of an element: the default namespace in scope when it has no
// prefix, nothing when there is none, and the binding of its prefix otherwise.
func (r *treeReader) resolveName(name xml.Name, offset int64) (string, error) {
	switch name.Space {
	case "":
		uri, _ := r.lookup("")
		return uri, nil
	case "xmlns":
		return "", r.parseError(reasonReservedPrefixInUse)
	}
	uri, ok := r.lookup(name.Space)
	if !ok {
		return "", r.parseError(reasonUndeclaredPrefix)
	}
	return uri, nil
}

// decoderError gives the port's error for one of encoding/xml. The message of encoding/xml is read
// for what went wrong only: it repeats text of the document, which the port's errors never do.
func (r *treeReader) decoderError(err error, insideElement bool) error {
	message := err.Error()
	offset := r.dec.InputOffset()
	reason := reasonIllFormed
	entity := ""
	switch {
	case strings.Contains(message, "unescaped ]]>"):
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonCDataEnd, offset)
	case strings.Contains(message, "invalid UTF-8"):
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reasonNotUTF8, offset)
	case strings.Contains(message, "illegal character code"):
		reason = reasonForbiddenChar
	case strings.Contains(message, "character entity"):
		entity = message[strings.LastIndex(message, "character entity")+len("character entity "):]
	case strings.Contains(message, "not allowed in comments"), strings.Contains(message, "not part of <!--"):
		reason = reasonMalformedComment
	case strings.Contains(message, "< inside quoted string"):
		reason = reasonLtInAttribute
	case strings.Contains(message, "attribute name without ="), strings.Contains(message, "unquoted or missing attribute value"):
		reason = reasonMalformedAttribute
	case strings.Contains(message, "invalid XML name"), strings.Contains(message, "attribute name in element"),
		strings.Contains(message, "element name after"), strings.Contains(message, "target name after <?"):
		reason = reasonNotAName
	case strings.Contains(message, "unexpected EOF"):
		if insideElement {
			return fmt.Errorf("%w: the document ends inside an element (byte %d)", ErrMalformedXML, offset)
		}
		// Outside an element: in a comment, an instruction, a tag or the declaration.
		return fmt.Errorf("%w: the document ends before it is complete (byte %d)", ErrMalformedXML, offset)
	}
	if entity == "" {
		return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, offset)
	}
	// A reference that encoding/xml refused. The reference ends before the offset; its name, found
	// in the input, says which of three reasons it is. The name itself is never in the error.
	reason = reasonIllFormed
	if start, name, ok := failedReference(r.data, int(offset)); ok {
		offset = int64(start)
		switch {
		case !strings.HasPrefix(name, "#"):
			reason = reasonUnknownEntity
		case forbiddenReference(name):
			reason = reasonForbiddenChar
		default:
			reason = reasonInvalidReference
		}
	}
	return fmt.Errorf("%w: %s (byte %d)", ErrMalformedXML, reason, offset)
}

// forbiddenReference reports whether a character reference `&#…;` names a character that XML 1.0
// does not allow: below a tab, between carriage return and space, or one of the two noncharacters.
func forbiddenReference(name string) bool {
	if len(name) < 4 || name[len(name)-1] != ';' {
		return false
	}
	digits := name[2 : len(name)-1]
	base := 10
	if digits != "" && (digits[0] == 'x' || digits[0] == 'X') {
		base, digits = 16, digits[1:]
	}
	value := 0
	for i := 0; i < len(digits) && i < 8; i++ {
		digit := digitValue(digits[i], base)
		if digit < 0 {
			return false
		}
		value = value*base + digit
	}
	if len(digits) > 8 {
		return false
	}
	return value < 0x20 && value != 9 && value != 10 && value != 13 || value == 0xFFFE || value == 0xFFFF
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
// U+FFFD instead of refusing it. A reference inside a CDATA section, a comment or an instruction is
// text there, and is passed over.
func surrogateReferenceAt(data []byte) (int, bool) {
	for i := 0; i+2 < len(data); i++ {
		if data[i] == '<' {
			// A comment, an instruction or a CDATA section holds references as text. One that never
			// ends makes the document unfinished, which the tokenizer refuses: the scan ends there,
			// so that a file of such openings is not read to its end once per opening.
			if end, construct := textConstruct(data, i); construct {
				if end < 0 {
					return 0, false
				}
				i = end - 1
				continue
			}
		}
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

// The openings and the ends of the three constructs that hold references as text.
var (
	cdataOpening = []byte("<![CDATA[")
	cdataEnd     = []byte("]]>")
	commentEnd   = []byte("-->")
	instEnd      = []byte("?>")
)

// textConstruct gives the offset after a construct that starts at `start` and holds references as
// text: a CDATA section, a comment or a processing instruction. It gives -1 when the construct never
// ends, and false when `start` is none of them. One pass over the input walks from each to the next:
// a construct that never ends is not walked again by the next opening in it.
func textConstruct(data []byte, start int) (int, bool) {
	var closing []byte
	switch {
	case bytes.HasPrefix(data[start:], cdataOpening):
		closing = cdataEnd
	case bytes.HasPrefix(data[start:], []byte("<!--")):
		closing = commentEnd
	case bytes.HasPrefix(data[start:], []byte("<?")):
		closing = instEnd
	default:
		return 0, false
	}
	if end := bytes.Index(data[start:], closing); end >= 0 {
		return start + end + len(closing), true
	}
	return -1, true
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
