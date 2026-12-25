package ublinvoice

import (
	"strings"
	"testing"
	"unsafe"
)

// No element holds a copy of the namespace name of its declaration: the elements of one namespace
// share the one string of the binding, so a namespace of a megabyte costs one megabyte, whatever
// the number of elements in it.
func TestElementsShareTheNamespaceOfTheirDeclaration(t *testing.T) {
	long := "urn:x:" + strings.Repeat("a", 1_000_000)
	xml := `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" xmlns:p="` + long + `">` +
		strings.Repeat("<p:a/>", 2_000) +
		`<p:b xmlns:p="urn:other"/><c xmlns=""/><d/></Invoice>`
	root, err := newTreeReader([]byte(xml), DefaultLimits()).read()
	if err != nil {
		t.Fatal(err)
	}
	children := root.children
	if len(children) != 2_003 {
		t.Fatalf("%d children", len(children))
	}
	share := func(a, b *xmlNode) bool {
		return len(a.space) > 0 && len(a.space) == len(b.space) && unsafe.StringData(a.space) == unsafe.StringData(b.space)
	}
	if !share(children[0], children[1_999]) {
		t.Fatal("two elements of one namespace do not share its name")
	}
	if share(children[0], children[2_000]) {
		t.Fatal("an element of another namespace shares the name of the first")
	}
	// `xmlns=""` takes the default namespace away from the one element: it is in no namespace, and
	// the element after it is in the default namespace, the one string the root has.
	if children[2_001].space != "" {
		t.Fatalf("an element without a namespace is in %q", children[2_001].space)
	}
	if !share(root, children[2_002]) {
		t.Fatal("two elements of the default namespace do not share its name")
	}
}
