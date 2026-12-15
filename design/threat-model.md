# Threat model: `laravel-go-ubl-invoice`

## Scope and trust boundaries

`laravel-go-ubl-invoice` builds and parses OASIS UBL 2.1 (including EN 16931 and Peppol BIS Billing 3.0) XML documents: `Invoice`, `CreditNote`, and `DebitNote`.

| Boundary | Input | Trust level |
| --- | --- | --- |
| XML reader (`Reader.Parse`, `Reader.ParseReader`, `laravelublinvoice.Service.ParseUpload`) | Raw UBL XML from trading partners, Peppol access points, HTTP uploads, or email attachments | **Untrusted** |
| XML generator (`Generator.Invoice`, `CreditNote`, `DebitNote`) | Application-constructed Go structs | Trusted, except optional `Attachment.FilePath` and user-supplied text/attributes |
| Laravel HTTP response helper (`laravelublinvoice.Service.XMLResponse`) | Generated UBL XML and caller-supplied download filename | Untrusted filename characters; trusted XML bytes |

## Threats and mitigations

### 1. XML External Entity (XXE) and DTD expansion ("billion laughs")

- **Threat:** Malicious XML containing `<!DOCTYPE ...>` or `<!ENTITY ...>` can attempt local file disclosure, SSRF, or exponential memory expansion.
- **Mitigation:** `Reader` uses Go's `encoding/xml.Decoder` in `Strict = true` mode with `Entity = map[string]string{}` (only the five predefined XML entities and numeric character references are allowed) and explicitly rejects any `xml.Directive` token with `ErrUnsafeXML` before processing further tokens. No external network or filesystem entity resolution is possible.

### 2. Resource exhaustion (memory and CPU DoS)

- **Threat:** Oversized XML uploads, deeply nested elements, millions of empty elements, massive attribute lists, or multi-gigabyte text/attachment nodes can exhaust memory or CPU.
- **Mitigation:** `Reader` enforces five independent bounds via `Limits` (`DefaultLimits()`):
  - `MaxBytes` (default 10 MiB): enforced up front on byte slices and via a streaming `countingReader` on `io.Reader` so excess bytes are never buffered (`ErrInputTooLarge`).
  - `MaxDepth` (default 64): enforced on every start element (`ErrDepthLimitExceeded`).
  - `MaxElements` (default 100,000): bounds total element count (`ErrElementLimitExceeded`).
  - `MaxAttributes` (default 64): bounds attribute count per element (`ErrAttributeLimitExceeded`).
  - `MaxTokenBytes` (default 5 MiB): bounds any single text, attribute value, comment, or processing instruction token (`ErrTokenTooLarge`).
- **Laravel upload adapter:** Checks `upload.Size` against `Limits.MaxBytes` before opening and enforces streaming `MaxBytes` while reading.

### 3. XML injection during generation

- **Threat:** Unescaped `<`, `>`, `&`, `"`, or control characters in invoice fields (party names, notes, item descriptions, attributes) could break XML well-formedness or inject elements/attributes.
- **Mitigation:** `xmlWriter` escapes all element character data (`&`, `<`, `>`, `"`, `\r`) and attribute values (`&`, `<`, `>`, `"`, `\r`, `\n`, `\t`). Element tag names and attribute names in core serialization are fixed constants, except caller-supplied `XMLAttr` slices on `LegalEntity`, `Item`, `PaymentMeans`, and `TaxCategory` which callers control.

### 4. Arbitrary file read and OOM via `Attachment.FilePath`

- **Threat:** If an application populates `Attachment.FilePath` from untrusted user input, serializing the invoice could read arbitrary server files, block on a FIFO/device, or exhaust memory on a large file.
- **Mitigation:**
  - `Reader` never populates `Attachment.FilePath` from XML input; parsed embedded binaries only populate `Base64Content`, `FileName`, and `MimeType`.
  - `Generator` supports disabling filesystem reads altogether via `WithAllowFileAttachments(false)` (`ErrAttachmentIO`). In the Laravel adapter, `Config.AllowFileAttachments` defaults to `false`, requiring explicit opt-in before `Attachment.FilePath` can read local files.
  - When enabled, `Generator` rejects NUL bytes in `FilePath`, checks `os.Stat` to require a regular file (`Mode().IsRegular()`), and bounds reads to `MaxAttachmentBytes` (default 25 MiB) using `io.LimitReader` (`ErrAttachmentTooLarge`).
  - Applications must never pass untrusted user-controlled paths to `Attachment.FilePath`; use `Base64Content` with validated bytes instead.

### 5. HTTP response header injection (Laravel adapter)

- **Threat:** A caller-supplied filename containing CR/LF, quotes, or path separators in `Content-Disposition` could corrupt headers or mislead browsers.
- **Mitigation:** The Laravel adapter sanitizes download filenames to printable ASCII (stripping directory components, non-ASCII bytes, control characters, quotes, and backslashes) and sets `Content-Type: application/xml; charset=utf-8` plus `X-Content-Type-Options: nosniff`.

### 6. Non-finite floating-point values

- **Threat:** `NaN` or `±Inf` amounts or quantities produce invalid UBL decimals (`NaN`, `Inf`).
- **Mitigation:** Both `Generator` and `Reader` reject non-finite floats with `ErrInvalidNumber`.

## Verification

- Unit tests in `reader_test.go` exercise XXE/DOCTYPE rejection, billion laughs rejection, and every resource limit (`MaxBytes`, `MaxDepth`, `MaxElements`, `MaxAttributes`, `MaxTokenBytes`).
- Go fuzz targets `FuzzParse` and `FuzzFormatNumber` in `fuzz_test.go` with committed seed corpus under `testdata/fuzz/`.
- `synthetic_data_test.go` scans the repository to ensure no checksum-valid IBAN or Belgian enterprise number appears in tests, fixtures, or docs.
