# Security

Understand the trust boundaries, untrusted XML parser limits, attachment file safeguards, and HTTP response protections enforced by `laravel-go-ubl-invoice`.

Report security vulnerabilities privately through GitHub private vulnerability reporting as described in [SECURITY.md](../SECURITY.md). The detailed threat analysis lives in [design/threat-model.md](../design/threat-model.md).

## Untrusted XML reader limits

`Reader` treats all input XML as untrusted and enforces five independent limits (`DefaultLimits()`):

- **`MaxBytes` (default 10 MiB):** Checked before decoding byte slices and enforced incrementally on `io.Reader` streams so oversized payloads cannot exhaust memory (`ErrInputTooLarge`).
- **`MaxDepth` (default 64):** Bounds element nesting depth (`ErrDepthLimitExceeded`).
- **`MaxElements` (default 100,000):** Bounds total XML elements per document (`ErrElementLimitExceeded`).
- **`MaxAttributes` (default 64):** Bounds attributes per element (`ErrAttributeLimitExceeded`).
- **`MaxTokenBytes` (default 5 MiB):** Bounds any single text, attribute value, comment, or processing instruction token (`ErrTokenTooLarge`).

### DTD and entity expansion protection

`Reader` decodes XML with `Strict = true`, restricts entity expansion to the five predefined XML entities and numeric character references, and rejects any `<!DOCTYPE ...>` or DTD directive with `ErrUnsafeXML`. External entities (XXE) and recursive entity expansion ("billion laughs") are blocked.

## Attachment file paths

When generating XML, `Attachment.FilePath` reads a file from the local filesystem. To limit risk:

- `Reader` never populates `Attachment.FilePath` from parsed XML; decoded attachments only populate `Base64Content`, `FileName`, and `MimeType`.
- `Generator` rejects NUL bytes in `FilePath`, verifies via `os.Stat` that the target is a regular file (rejecting directories, FIFOs, and device nodes), caps reads to `MaxAttachmentBytes` (default 25 MiB, configurable with `WithMaxAttachmentBytes`), and can disable file path reads completely via `WithAllowFileAttachments(false)`.
- `laravelublinvoice.DefaultConfig()` sets `AllowFileAttachments = false` by default so web applications cannot accidentally read server files unless they explicitly opt in.

**Application responsibility:** Never copy untrusted user-supplied paths into `Attachment.FilePath`. When attaching user-provided files, read and validate them in your application layer and pass base64 data via `Attachment.Base64Content` with an explicit `Attachment.MimeType`.

## Laravel adapter protections

- `Service.ParseUpload` checks `upload.Size` and `os.File.Stat().Size()` against `Limits.MaxBytes` and requires a regular file before passing the stream to `Reader.ParseReader`.
- `XMLResponse` sets `Content-Type: application/xml; charset=utf-8` and `X-Content-Type-Options: nosniff`, and sanitizes `Content-Disposition` filenames by stripping directory segments, control characters (`\r`, `\n`, NUL), quotes, semicolons, and backslashes.

## Application responsibilities

- Validate business totals, VAT rates, IBAN/BIC formats, and Peppol participant identifiers in your domain layer before sending or booking invoices.
- Apply authentication, authorization, and rate limiting to HTTP routes that accept uploaded UBL XML or generate invoices.
- Keep `Limits` as tight as your application allows; only increase `MaxBytes` or `MaxTokenBytes` on endpoints that expect large embedded PDFs.
