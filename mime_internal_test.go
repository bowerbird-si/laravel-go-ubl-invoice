package ublinvoice

import "testing"

// The MIME type of an attachment read from a file comes from its first bytes, and from the extension
// of the file when they say nothing: the table of the Rust port, not libmagic (which PHP asks) and
// not the mime database of the host.
func TestDetectAttachmentMIME(t *testing.T) {
	for _, c := range []struct {
		path string
		data []byte
		want string
	}{
		{"doc.bin", []byte("%PDF-1.7"), "application/pdf"},
		{"img.bin", []byte("\x89PNG\r\n\x1a\n"), "image/png"},
		{"photo", []byte{0xFF, 0xD8, 0xFF, 0xE0}, "image/jpeg"},
		{"a.gif", []byte("GIF89a"), "image/gif"},
		{"a.webp", append([]byte("RIFF\x00\x00\x00\x00WEBP"), 'x'), "image/webp"},
		{"sheet.xlsx", []byte("data"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{"notes.txt", []byte("hello"), "text/plain"},
		{"UNKNOWN.TXT", []byte("hello"), "text/plain"},
		{"unknown", []byte("raw"), "application/octet-stream"},
		{"", nil, "application/octet-stream"},
	} {
		if got := detectAttachmentMIME(c.path, c.data); got != c.want {
			t.Errorf("%s with %q: got %q, want %q", c.path, c.data, got, c.want)
		}
	}
}
