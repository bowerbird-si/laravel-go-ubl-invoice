package ublinvoice_test

// What a review before the first release found in the limits and in the errors of a source: a count of
// bytes that overflowed at the largest limit, so that every stream was refused and a file was embedded
// empty; and an error of the source of a stream or of a file that errors.Is could not find.

import (
	"context"
	"encoding/base64"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ublinvoice "github.com/bowerbird-si/laravel-go-ubl-invoice"
)

// The largest limits leave room for one byte more: a stream is read to its end, and a file is embedded
// whole. Before, the count of bytes overflowed, so that nothing was read and every document refused.
func TestTheLargestLimitsLeaveRoomForOneMoreByte(t *testing.T) {
	xml := invoiceWith("<cbc:ID>INV-1</cbc:ID>")
	document, err := ublinvoice.NewReader(ublinvoice.WithMaxBytes(math.MaxInt64)).ParseReader(strings.NewReader(xml))
	if err != nil || document.Invoice.ID == nil || *document.Invoice.ID != "INV-1" {
		t.Fatalf("the largest byte limit: got %v", err)
	}
	_, err = ublinvoice.NewReader(ublinvoice.WithMaxBytes(int64(len(xml) - 1))).ParseReader(strings.NewReader(xml))
	if !errors.Is(err, ublinvoice.ErrInputTooLarge) {
		t.Fatalf("one byte under the document: got %v", err)
	}
	for _, content := range []string{"", "abc"} {
		path := filepath.Join(t.TempDir(), "a.txt")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		inv := securityInvoice(&ublinvoice.AdditionalDocumentReference{
			ID:         ublinvoice.Ptr("DOC-1"),
			Attachment: &ublinvoice.Attachment{FilePath: ublinvoice.Ptr(path)},
		})
		out, err := ublinvoice.NewGenerator(ublinvoice.WithMaxAttachmentBytes(math.MaxInt64)).Invoice(inv)
		want := ">" + base64.StdEncoding.EncodeToString([]byte(content)) + "</cbc:EmbeddedDocumentBinaryObject>"
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("the largest attachment limit, a file of %d bytes: got %v, %q", len(content), err, out)
		}
	}
}

// failingReader fails every read with its error.
type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

// The error of the source is kept as it is, under the port's own: a read that was cancelled is found
// with errors.Is, and so is a file that cannot be opened.
func TestTheErrorOfTheSourceIsKept(t *testing.T) {
	cancelled := errors.New("the read was cancelled")
	_, err := ublinvoice.NewReader().ParseReader(failingReader{cancelled})
	if !errors.Is(err, cancelled) || !errors.Is(err, ublinvoice.ErrMalformedXML) {
		t.Fatalf("a read that was cancelled: got %v", err)
	}
	_, err = ublinvoice.NewReader().ParseReader(failingReader{context.Canceled})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("the context: got %v", err)
	}
	path := filepath.Join(t.TempDir(), "not-readable.txt")
	if err := os.WriteFile(path, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	inv := securityInvoice(&ublinvoice.AdditionalDocumentReference{
		ID:         ublinvoice.Ptr("DOC-1"),
		Attachment: &ublinvoice.Attachment{FilePath: ublinvoice.Ptr(path)},
	})
	_, err = ublinvoice.GenerateInvoice(inv)
	if !errors.Is(err, fs.ErrPermission) || !errors.Is(err, ublinvoice.ErrAttachmentIO) {
		t.Fatalf("a file that cannot be opened: got %v", err)
	}
}
