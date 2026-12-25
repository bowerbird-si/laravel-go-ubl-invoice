package ublinvoice_test

// The order of what the port writes is the order of the UBL 2.1 schemas (`xsdSequences` in
// schema_tables_test.go): PHP writes the document references of an invoice in another order, which
// the invoice schema refuses. The same test as the Rust port's `tests/xsd_order.rs`.

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The target namespaces of the document schemas, each the default namespace of its document.
var documentNamespaces = map[string]string{
	"Invoice":    nsInvoice,
	"CreditNote": "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2",
	"DebitNote":  "urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2",
}

// The target namespaces of the two component schemas, with the prefixes bound to them.
var componentNamespaces = map[string]string{
	"xmlns:cbc": nsCBC,
	"xmlns:cac": nsCAC,
}

func sequenceOf(name string) ([]string, bool) {
	for _, entry := range xsdSequences {
		if entry.element == name {
			return strings.Fields(entry.sequence), true
		}
	}
	return nil, false
}

// childPosition gives, where the schema has `child` under `element`, the sequence of the element and
// the place of the child in it.
func childPosition(element, child string) (sequence []string, index int, ok bool) {
	sequence, ok = sequenceOf(element)
	if !ok {
		return nil, 0, false
	}
	for i, allowed := range sequence {
		if strings.TrimSuffix(allowed, "*") == child {
			return sequence, i, true
		}
	}
	return nil, 0, false
}

// An element that is open, with for each child written so far where the schema has it.
type openElement struct {
	name     string
	children []schemaChild
}

type schemaChild struct {
	index int
	name  string
}

func showMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%q: %q", key, m[key]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func sameStringMaps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if other, ok := b[key]; !ok || other != value {
			return false
		}
	}
	return true
}

// checkSchemaOrder walks a document and gives what is wrong with the order, the number and the
// namespace of its elements, and the elements of the table that it has.
func checkSchemaOrder(xml, root string) (errors []string, found map[string]bool) {
	found = map[string]bool{}
	var open []openElement
	expected := map[string]string{"xmlns": documentNamespaces[root]}
	for prefix, namespace := range componentNamespaces {
		expected[prefix] = namespace
	}
	started := false
	rest := xml
	for {
		start := strings.IndexByte(rest, '<')
		if start < 0 {
			break
		}
		end := strings.IndexByte(rest[start:], '>')
		if end < 0 {
			break
		}
		token := rest[start+1 : start+end]
		rest = rest[start+end+1:]
		if strings.HasPrefix(token, "?") {
			continue
		}
		if name, closing := strings.CutPrefix(token, "/"); closing {
			last := len(open) - 1
			if last < 0 {
				errors = append(errors, "</"+name+"> closes nothing")
				continue
			}
			if open[last].name != name {
				errors = append(errors, "</"+name+"> closes <"+open[last].name+">")
			}
			open = open[:last]
			continue
		}

		empty := strings.HasSuffix(token, "/")
		words := strings.Fields(token)
		name := strings.TrimSuffix(words[0], "/")
		if len(open) == 0 {
			if started || name != root {
				errors = append(errors, "the document starts with <"+name+"> and not with <"+root+">")
			}
			started = true
			declared := map[string]string{}
			for _, word := range words[1:] {
				n, value, has := strings.Cut(strings.TrimSuffix(word, "/"), "=")
				if has && strings.HasPrefix(n, "xmlns") {
					declared[n] = strings.Trim(value, `"`)
				}
			}
			if !sameStringMaps(declared, expected) {
				errors = append(errors, "the root declares "+showMap(declared)+" and not "+showMap(expected))
			}
		} else {
			parent := &open[len(open)-1]
			found[parent.name] = true
			sequence, index, ok := childPosition(parent.name, name)
			switch {
			case !ok:
				if _, hasChildren := sequenceOf(parent.name); hasChildren {
					errors = append(errors, "<"+name+"> is not a child of <"+parent.name+"> in the schema")
				} else {
					errors = append(errors, "<"+name+"> is written under <"+parent.name+">, which has no element children in the schema")
				}
				open = append(open, openElement{name: name})
				continue
			}
			if n := len(parent.children); n > 0 && index < parent.children[n-1].index {
				errors = append(errors, "<"+name+"> comes after <"+parent.children[n-1].name+"> in the document and before it in the schema")
			}
			if !strings.HasSuffix(sequence[index], "*") {
				for _, child := range parent.children {
					if child.name == name {
						errors = append(errors, "<"+name+"> is written more than once under <"+parent.name+">")
					}
				}
			}
			parent.children = append(parent.children, schemaChild{index: index, name: name})
		}

		if !empty {
			open = append(open, openElement{name: name})
		}
	}
	if len(open) > 0 {
		errors = append(errors, fmt.Sprintf("%d elements are not closed", len(open)))
	}
	return errors, found
}

// merge puts a document into another one: every field both have is kept once and every list has the
// entries of both; of two different single values the first one stays. `from` is not changed.
func merge(into, from map[string]any) {
	for key, value := range from {
		there, present := into[key]
		if !present {
			into[key] = value
			continue
		}
		switch target := there.(type) {
		case map[string]any:
			if source, ok := value.(map[string]any); ok {
				merge(target, source)
			}
		case []any:
			if source, ok := value.([]any); ok {
				into[key] = append(target, source...)
			}
		default:
			if there == nil || there == "" {
				into[key] = value
			}
		}
	}
}

// deepCopy gives a copy of a document that shares no map and no list with it.
func deepCopy(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[key] = deepCopy(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = deepCopy(item)
		}
		return out
	default:
		return value
	}
}

// asNote gives the document as a credit note or a debit note: its lines under the name the note
// takes them under. A debit note line has no invoice period and no order line reference in the
// schema, so a debit note goes without them.
func asNote(document map[string]any, note string) map[string]any {
	var lines []any
	for _, key := range []string{"invoice_lines", "credit_note_lines", "debit_note_lines"} {
		if more, ok := document[key].([]any); ok {
			for _, line := range more {
				lines = append(lines, deepCopy(line))
			}
		}
	}
	if note == "debit_note" {
		for _, raw := range lines {
			line := raw.(map[string]any)
			delete(line, "invoice_period")
			delete(line, "order_line_reference")
		}
	}
	out := deepCopy(document).(map[string]any)
	out[note+"_lines"] = lines
	return out
}

type writtenDocument struct {
	label, root, xml string
}

// schemaDocuments gives every write case of the fixtures as the three kinds of document, and all of
// them in one document that has every field a case sets, as each kind.
func schemaDocuments(t *testing.T) []writtenDocument {
	t.Helper()
	cases := fixtureCases(t, "write")
	all := map[string]any{}
	for _, c := range cases {
		merge(all, caseField(c, "input")["document"].(map[string]any))
	}
	type source struct {
		label, only string
		document    map[string]any
	}
	// A source with a kind is written as that kind only.
	sources := []source{
		{"every write case in one document", "", all},
		{"every write case in one document", "credit_note", asNote(all, "credit_note")},
		{"every write case in one document", "debit_note", asNote(all, "debit_note")},
	}
	for _, c := range cases {
		sources = append(sources, source{label: textOf(c["id"]), document: caseField(c, "input")["document"].(map[string]any)})
	}
	roots := map[string]string{"invoice": "Invoice", "credit_note": "CreditNote", "debit_note": "DebitNote"}

	var documents []writtenDocument
	for _, s := range sources {
		for _, kind := range []string{"invoice", "credit_note", "debit_note"} {
			if s.only != "" && s.only != kind {
				continue
			}
			document := s.document
			if kind != "invoice" {
				document = asNote(s.document, kind)
			}
			// What the port refuses is the business of the write conformance test.
			xml, err := writeGenerated(t, map[string]any{
				"op":    "write." + kind,
				"input": map[string]any{"document": document, "currency_id": "EUR"},
			})
			if err != nil {
				continue
			}
			documents = append(documents, writtenDocument{s.label, roots[kind], xml})
		}
	}
	return documents
}

func TestElementsFollowTheXSDSequences(t *testing.T) {
	found := map[string]bool{}
	var errors []string
	for _, document := range schemaDocuments(t) {
		wrong, seen := checkSchemaOrder(document.xml, document.root)
		for name := range seen {
			found[name] = true
		}
		for _, wrong := range wrong {
			errors = append(errors, document.label+" as "+document.root+": "+wrong)
		}
	}
	if len(errors) > 0 {
		t.Fatalf("%s", strings.Join(errors, "\n"))
	}
	var unchecked []string
	for _, entry := range xsdSequences {
		if !found[entry.element] {
			unchecked = append(unchecked, entry.element)
		}
	}
	if len(unchecked) > 0 {
		t.Fatalf("no document of the write cases has %s", strings.Join(unchecked, ", "))
	}
}
