package ublinvoice

import "time"

// OASIS UBL 2 XML namespace URIs, corresponding to NumNum\UBL\Schema in PHP.
const (
	// NamespaceInvoice is the OASIS UBL-2 Invoice document namespace.
	NamespaceInvoice = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	// NamespaceCreditNote is the OASIS UBL-2 CreditNote document namespace.
	NamespaceCreditNote = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"
	// NamespaceDebitNote is the OASIS UBL-2 DebitNote document namespace.
	NamespaceDebitNote = "urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2"
	// NamespaceCBC is the OASIS UBL-2 CommonBasicComponents namespace.
	NamespaceCBC = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	// NamespaceCAC is the OASIS UBL-2 CommonAggregateComponents namespace.
	NamespaceCAC = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
)

// XMLAttr is one attribute of an element, in the order of its slice, as the second argument of a
// setter in PHP gives them: TaxCategory.IDAttributes is what setId($id, $attributes) takes in PHP.
// An attribute the schema does not declare on the element is refused, with the element and the
// attribute in the error.
type XMLAttr struct {
	Name  string
	Value string
}

// Attr constructs an XMLAttr with the given name and value.
func Attr(name, value string) XMLAttr {
	return XMLAttr{Name: name, Value: value}
}

// AttrValue looks up the first attribute with the given name in attrs.
func AttrValue(attrs []XMLAttr, name string) (string, bool) {
	for _, a := range attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// Ptr returns a pointer to a copy of v. It simplifies populating optional
// fields on UBL model structs.
func Ptr[T any](v T) *T {
	return &v
}

// Date constructs a pointer to a UTC midnight time.Time for the given calendar date.
func Date(year int, month time.Month, day int) *time.Time {
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return &t
}

// TimeOfDay constructs a pointer to a UTC time.Time carrying the given clock time.
func TimeOfDay(hour, min, sec int) *time.Time {
	t := time.Date(1970, time.January, 1, hour, min, sec, 0, time.UTC)
	return &t
}
