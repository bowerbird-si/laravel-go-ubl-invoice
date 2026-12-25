package ublinvoice_test

// Many generated cases with PHP's answers, compared outside CI: `UBL_CONFORMANCE_DIR` names a directory
// with `cases/` and `fixtures/` in the shape the Rust port's `tests/common` reads, and
// `UBL_CONFORMANCE_REPORT` the tab-separated report the comparison appends to. `UBL_CONFORMANCE_OUT`
// is a directory for the documents the port writes, to check against the schemas. With
// `UBL_CONFORMANCE_STRICT` set, a case that is not the same, PHP's float or an error both give fails
// the test. Without the directory the tests do nothing.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

type generatedGroup struct {
	dir      string
	cases    []map[string]any
	fixtures map[string]map[string]any
}

// generated gives a group of the directory named by `UBL_CONFORMANCE_DIR`: its cases, and PHP's
// fixture for each case by id.
func generated(t *testing.T, group string) (generatedGroup, bool) {
	t.Helper()
	dir := os.Getenv("UBL_CONFORMANCE_DIR")
	if dir == "" {
		return generatedGroup{}, false
	}
	cases := loadJSONCases(t, filepath.Join(dir, "cases", group+".json"))
	byID := map[string]map[string]any{}
	for _, c := range loadJSONCases(t, filepath.Join(dir, "fixtures", group+".json")) {
		byID[textOf(c["id"])] = c
	}
	return generatedGroup{dir: dir, cases: cases, fixtures: byID}, true
}

func loadJSONCases(t *testing.T, path string) []map[string]any {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	defer file.Close()
	// Numbers keep the digits they are written with.
	decoder := json.NewDecoder(file)
	decoder.UseNumber()
	var fixture struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return fixture.Cases
}

// report appends lines to the report file; a tab or a line break inside a field becomes a space.
type report struct {
	file *os.File
}

func openReport(t *testing.T) *report {
	t.Helper()
	path := os.Getenv("UBL_CONFORMANCE_REPORT")
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open the report: %v", err)
	}
	t.Cleanup(func() { _ = file.Close() })
	return &report{file: file}
}

func (r *report) line(fields ...string) {
	if r == nil {
		return
	}
	parts := make([]string, len(fields))
	for i, field := range fields {
		parts[i] = strings.Map(func(ch rune) rune {
			if ch == '\t' || ch == '\n' || ch == '\r' {
				return ' '
			}
			return ch
		}, field)
	}
	_, _ = r.file.WriteString(strings.Join(parts, "\t") + "\n")
}

// verdict is the outcome of one case: `same`, or the name of the difference and what differs.
type verdict struct {
	name   string
	detail string
}

func same() verdict { return verdict{name: "same"} }

func differs(name, detail string) verdict {
	runes := []rune(detail)
	return verdict{name: name, detail: string(runes[:min(len(runes), 240)])}
}

// counts keeps the verdicts of a group: a strict run fails on any other than the same, PHP's float
// digits, or an error both give.
type counts map[string]int

func (c counts) add(v verdict) { c[v.name]++ }

func (c counts) strictFail(t *testing.T, group string) {
	t.Helper()
	t.Logf("%s: %v", group, map[string]int(c))
	for name, n := range c {
		if name != "same" && name != "float" && name != "both-error" {
			t.Errorf("%s: %d cases are %q", group, n, name)
		}
	}
}

func TestGeneratedNumberFormatterMatchesPHP(t *testing.T) {
	group, ok := generated(t, "number_formatter")
	if !ok {
		return
	}
	rep := openReport(t)
	all := counts{}
	for _, c := range group.cases {
		id := textOf(c["id"])
		fixture := group.fixtures[id]
		if fixture == nil {
			continue
		}
		input := caseField(c, "input")
		php := textOf(caseField(fixture, "expected")["value"])
		// An integer in the case is an integer in PHP too; only a float goes through `DecimalFromFloat`.
		value, ok := numberFormatterValue(input["number"])
		if !ok {
			all.add(differs("port-error", "ublinvoice: invalid numeric value"))
			continue
		}
		v := numberVerdict(input, value, php)
		all.add(v)
		rep.line("number", id, v.name, v.detail)
	}
	if os.Getenv("UBL_CONFORMANCE_STRICT") != "" {
		all.strictFail(t, "number")
	}
}

func numberVerdict(input map[string]any, value ublinvoice.Decimal, php string) verdict {
	decimals, separator, thousands := numberFormatterOptions(input)
	actual := ublinvoice.FormatNumberWith(value, ublinvoice.NumberFormatOptions{
		Decimals: decimals, DecimalSeparator: separator, ThousandsSeparator: thousands,
	})
	if actual == php {
		return same()
	}
	return differs("differ", fmt.Sprintf("%v gives PHP %s and the port %s", input, php, actual))
}

// buildError is what a builder panics with for a value the port has no document for, as PHP's
// exceptions are its errors: a date that does not exist.
type buildError struct{ err error }

// writeGenerated writes the document of a write case; a value a builder refuses is an error.
func writeGenerated(t *testing.T, c map[string]any) (xml string, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(buildError); ok {
				xml, err = "", e.err
				return
			}
			panic(r)
		}
	}()
	return writeCase(t, c)
}

func compareWrite(t *testing.T, c, fixture map[string]any) verdict {
	expected := caseField(fixture, "expected")
	phpMessage, phpException := textOf(expected["message"]), textOf(expected["exception"])
	phpOK := textOf(expected["status"]) == "ok"
	actual, err := writeGenerated(t, c)
	switch {
	case phpOK && err != nil:
		return differs("port-error", err.Error())
	case phpOK:
		differences := residualDifferences(textOf(expected["xml"]), actual)
		switch {
		case len(differences) == 0:
			return same()
		case allNumberOnly(differences):
			// PHP prints the digits of its binary float here; the port prints the decimal.
			return differs("float", fmt.Sprintf("PHP %s | the port %s", differences[0][0], differences[0][1]))
		default:
			return differs("differ", firstDifference(textOf(expected["xml"]), actual))
		}
	case err != nil:
		// The port's error has its kind and the field in front of PHP's message.
		if phpMessage != "" && phpMessage == validationMessage(err) {
			return same()
		}
		return differs("both-error", fmt.Sprintf("%s: %s | port: %v", phpException, phpMessage, err))
	default:
		return differs("php-error", fmt.Sprintf("%s: %s", phpException, phpMessage))
	}
}

// validationMessage gives PHP's message from the port's validation error, which has its kind and,
// where it has one, the field in front of it.
func validationMessage(err error) string {
	message := err.Error()
	kind := "ublinvoice: validation error"
	if !strings.HasPrefix(message, kind) {
		return message
	}
	message = strings.TrimPrefix(message, kind)
	if strings.HasPrefix(message, " (") {
		if end := strings.Index(message, "): "); end >= 0 {
			message = message[end+3:]
		}
	}
	return strings.TrimPrefix(message, ": ")
}

func allNumberOnly(differences [][2]string) bool {
	for _, pair := range differences {
		if !numberOnly(pair[0], pair[1]) {
			return false
		}
	}
	return true
}

func compareRead(xml string, fixture map[string]any) verdict {
	expected := caseField(fixture, "expected")
	phpMessage, phpException := textOf(expected["message"]), textOf(expected["exception"])
	phpOK := textOf(expected["status"]) == "ok"
	document, err := ublinvoice.NewReader().Parse([]byte(xml))
	switch {
	case err != nil && phpOK:
		return differs("port-error", err.Error())
	case err != nil:
		return differs("both-error", fmt.Sprintf("%s: %s | port: %v", phpException, phpMessage, err))
	case !phpOK:
		return differs("php-error", fmt.Sprintf("%s: %s", phpException, phpMessage))
	}
	differences := compareDumps(dumpDocument(document), caseField(expected, "document"))
	var kept []string
	for _, difference := range differences {
		// PHP reads the current date and time for a document without an issue date; the port reads none.
		if !hasIssueDate(xml) && strings.HasPrefix(difference, "/issue_date:") {
			continue
		}
		// An empty CDATA section gives PHP the empty string, where an empty element gives it nothing;
		// the port reads none for both.
		if strings.HasPrefix(difference, "/note:") && strings.HasSuffix(difference, `port null against PHP ""`) {
			continue
		}
		// PHP reads a charge only from the text true; the port takes 1 and ` true ` too.
		if strings.Contains(difference, "/charge_indicator: port true against PHP false") {
			continue
		}
		kept = append(kept, difference)
	}
	if len(kept) == 0 {
		return same()
	}
	return differs("differ", strings.Join(kept[:min(len(kept), 4)], "; "))
}

func TestGeneratedWriteMatchesPHP(t *testing.T) {
	group, ok := generated(t, "write")
	if !ok {
		return
	}
	rep := openReport(t)
	outDir := os.Getenv("UBL_CONFORMANCE_OUT")
	all := counts{}
	for _, c := range group.cases {
		id := textOf(c["id"])
		fixture := group.fixtures[id]
		if fixture == nil || !strings.HasPrefix(textOf(c["op"]), "write.") {
			continue
		}
		v := compareWrite(t, c, fixture)
		if outDir != "" {
			if xml, err := writeGenerated(t, c); err == nil {
				_ = os.WriteFile(filepath.Join(outDir, id+".xml"), []byte(xml), 0o644)
			}
		}
		all.add(v)
		rep.line("write", id, textOf(c["notes"]), v.name, v.detail)
	}
	if os.Getenv("UBL_CONFORMANCE_STRICT") != "" {
		all.strictFail(t, "write")
	}
}

func TestGeneratedReadMatchesPHP(t *testing.T) {
	group, ok := generated(t, "read")
	if !ok {
		return
	}
	rep := openReport(t)
	all := counts{}
	for _, c := range group.cases {
		id := textOf(c["id"])
		fixture := group.fixtures[id]
		if fixture == nil {
			continue
		}
		var xml string
		switch textOf(c["op"]) {
		case "read.raw_xml":
			xml = textOf(caseField(c, "input")["xml"])
		case "read.from_write_case":
			// The document PHP wrote for the write case of the same id, kept with the read fixture.
			// PHP wrote none when its generator refused the case.
			xml = textOf(fixture["xml"])
			if xml == "" {
				continue
			}
		default:
			continue
		}
		v := compareRead(xml, fixture)
		all.add(v)
		rep.line("read", id, textOf(c["notes"]), v.name, v.detail)
	}
	if os.Getenv("UBL_CONFORMANCE_STRICT") != "" {
		all.strictFail(t, "read")
	}
}

// TestConformanceWriteDocuments gives the documents the port writes from the write cases of the fixtures
// to the directory named by `UBL_CONFORMANCE_OUT`, to check them against the schemas outside CI. Without
// the directory the test does nothing.
func TestConformanceWriteDocuments(t *testing.T) {
	outDir := os.Getenv("UBL_CONFORMANCE_OUT")
	if outDir == "" {
		return
	}
	for _, c := range fixtureCases(t, "write") {
		if xml, err := writeGenerated(t, c); err == nil {
			_ = os.WriteFile(filepath.Join(outDir, textOf(c["id"])+".xml"), []byte(xml), 0o644)
		}
	}
}
