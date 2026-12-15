package ublinvoice_test

import (
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	// Matches candidate IBAN strings (2-letter country + 2 digits + 11..30 alphanumerics).
	ibanCandidateRe = regexp.MustCompile(`\b[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}\b`)

	// Matches Belgian VAT / enterprise numbers:
	// - BE followed by 10 digits (optionally separated by spaces/dots/hyphens), e.g. BE0123.456.789
	// - Standalone dotted Belgian enterprise format 0xxx.xxx.xxx or 1xxx.xxx.xxx
	// - Peppol 0208:0xxxxxxxxx / 0208:1xxxxxxxxx
	belgianEnterpriseRe = regexp.MustCompile(`(?i)\b(?:BE[ .-]?)?([01][0-9]{3}[ .-]?[0-9]{3}[ .-]?[0-9]{3})\b`)
)

// TestNoChecksumValidIdentifiersInRepository enforces strict synthetic test data:
// no checksum-valid IBAN or checksum-valid Belgian enterprise/VAT number may appear
// anywhere in fixtures, tests, docs, or source files.
func TestNoChecksumValidIdentifiersInRepository(t *testing.T) {
	skipDirs := map[string]bool{
		".git":    true,
		"vendor":  true,
		".agents": true,
		".claude": true,
	}

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".go", ".md", ".toml", ".json", ".xml", ".txt", ".yml", ".yaml":
		default:
			return nil
		}
		// Skip git/kit checksum files that contain commit hashes or tool digests.
		if d.Name() == "go.sum" || d.Name() == "kit.toml" {
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(raw)

		// Check IBAN candidates.
		for _, match := range ibanCandidateRe.FindAllString(text, -1) {
			if isValidIBAN(match) {
				t.Errorf("%s contains checksum-valid IBAN %q (use check digits 00 instead)", path, match)
			}
		}

		// Check Belgian enterprise / VAT numbers.
		for _, sub := range belgianEnterpriseRe.FindAllStringSubmatch(text, -1) {
			full := sub[0]
			digits := stripNonDigits(sub[1])
			if len(digits) != 10 {
				continue
			}
			// Only flag when prefixed with BE, dotted, or in a clear 10-digit enterprise context
			// (avoid false positives on unrelated timestamps/hashes/random hex).
			hasBE := strings.HasPrefix(strings.ToUpper(full), "BE")
			hasSep := strings.ContainsAny(sub[1], ".- ")
			if !hasBE && !hasSep {
				// Still flag pure 10-digit strings starting with 0 or 1 if they appear in XML/JSON/Go
				// unless inside a longer hex/commit token (word boundary already enforced).
				if ext != ".go" && ext != ".xml" && ext != ".json" && ext != ".md" && ext != ".toml" {
					continue
				}
			}
			if isValidBelgianEnterpriseNumber(digits) {
				t.Errorf("%s contains checksum-valid Belgian enterprise/VAT number %q (use mod-97 invalid placeholder such as BE0000000000)", path, full)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}
}

func TestSyntheticDataValidators(t *testing.T) {
	// Verify synthetic placeholders used in tests are checksum-invalid.
	invalidIBANs := []string{
		"BE00000000000000",
		"NL00TEST0000000000",
		"DE00000000000000000000",
	}
	for _, iban := range invalidIBANs {
		if isValidIBAN(iban) {
			t.Fatalf("synthetic IBAN %q unexpectedly passed mod-97 check", iban)
		}
	}
	invalidBE := []string{"0000000000", "0000000100", "0000000200"}
	for _, num := range invalidBE {
		if isValidBelgianEnterpriseNumber(num) {
			t.Fatalf("synthetic Belgian number %q unexpectedly passed mod-97 check", num)
		}
	}

	// Dynamically compute a checksum-valid IBAN and Belgian enterprise number at
	// runtime (never stored as literals) to prove the scanner catches real values.
	prefix := int64(12345678)
	beCheck := 97 - (prefix % 97)
	validBE := strconv.FormatInt(prefix, 10) + func() string {
		s := strconv.FormatInt(beCheck, 10)
		if len(s) == 1 {
			return "0" + s
		}
		return s
	}()
	if !isValidBelgianEnterpriseNumber(validBE) {
		t.Fatalf("expected dynamically computed Belgian number to pass validator")
	}

	// Compute valid check digits for synthetic country ZZ + 12 zeroes:
	// rearranged = 000000000000 + Z(35) + Z(35) + 00
	base := "000000000000" + "3535" + "00"
	n, _ := new(big.Int).SetString(base, 10)
	rem := new(big.Int).Mod(n, big.NewInt(97)).Int64()
	checkDigits := 98 - rem
	cd := strconv.FormatInt(checkDigits, 10)
	if len(cd) == 1 {
		cd = "0" + cd
	}
	validIBAN := "ZZ" + cd + "000000000000"
	if !isValidIBAN(validIBAN) {
		t.Fatalf("expected dynamically computed IBAN to pass validator")
	}
}

func isValidIBAN(iban string) bool {
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}
	// Check digits 00, 01, 99 are never valid in ISO 13616.
	if iban[2] == '0' && iban[3] == '0' {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	var expanded strings.Builder
	for i := 0; i < len(rearranged); i++ {
		c := rearranged[i]
		if c >= '0' && c <= '9' {
			expanded.WriteByte(c)
		} else if c >= 'A' && c <= 'Z' {
			expanded.WriteString(strconv.Itoa(int(c-'A') + 10))
		} else {
			return false
		}
	}
	n, ok := new(big.Int).SetString(expanded.String(), 10)
	if !ok {
		return false
	}
	mod := new(big.Int).Mod(n, big.NewInt(97))
	return mod.Int64() == 1
}

func isValidBelgianEnterpriseNumber(digits string) bool {
	if len(digits) != 10 {
		return false
	}
	prefix, err := strconv.ParseInt(digits[:8], 10, 64)
	if err != nil {
		return false
	}
	check, err := strconv.ParseInt(digits[8:], 10, 64)
	if err != nil {
		return false
	}
	// Belgian KBO / VAT check: check == 97 - (prefix % 97) (range 01..97; 00 is always invalid).
	expected := 97 - (prefix % 97)
	return check == expected
}

func stripNonDigits(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
