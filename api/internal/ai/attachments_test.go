package ai

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func pdfWithStream(stream string) []byte {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, obj := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n", len(objs)+1)
	b.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func testPDFWithText(text string) []byte {
	return pdfWithStream("BT /F1 12 Tf 10 100 Td (" + text + ") Tj ET")
}

func testPDFWithoutText() []byte {
	return pdfWithStream("")
}

func assertClassificationError(t *testing.T, err error, wantMsg, wantField string) {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err=%v type=%T, want *ValidationError", err, err)
	}
	if ve.Code != CodeInvalidRequest {
		t.Fatalf("code=%q want %q", ve.Code, CodeInvalidRequest)
	}
	if got := ve.Fields[wantField]; got != wantMsg {
		t.Fatalf("field %q=%q want %q", wantField, got, wantMsg)
	}
}

func TestClassifyAttachmentText(t *testing.T) {
	kind, mimeType, text, err := ClassifyAttachment([]byte("halo dunia\nfunc main() {}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if kind != AttachmentKindText || mimeType != "text/plain" || text != "halo dunia\nfunc main() {}\n" {
		t.Fatalf("kind=%q mime=%q text=%q", kind, mimeType, text)
	}
}

func TestClassifyAttachmentImages(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"png", append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("rest")...), "image/png"},
		{"jpeg", append([]byte{0xff, 0xd8, 0xff, 0xe0}, []byte("rest")...), "image/jpeg"},
		{"gif", []byte("GIF89a-rest"), "image/gif"},
		{"webp", []byte("RIFF\x10\x00\x00\x00WEBPVP8 rest"), "image/webp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind, mimeType, text, err := ClassifyAttachment(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			if kind != AttachmentKindImage || mimeType != tc.want || text != "" {
				t.Fatalf("kind=%q mime=%q text=%q", kind, mimeType, text)
			}
		})
	}
}

func TestClassifyAttachmentPDF(t *testing.T) {
	kind, mimeType, text, err := ClassifyAttachment(testPDFWithText("Halo PDF"))
	if err != nil {
		t.Fatal(err)
	}
	if kind != AttachmentKindPDF || mimeType != "application/pdf" {
		t.Fatalf("kind=%q mime=%q", kind, mimeType)
	}
	if !strings.Contains(text, "Halo PDF") {
		t.Fatalf("text=%q missing PDF content", text)
	}
}

func TestClassifyAttachmentRejectsTextlessPDF(t *testing.T) {
	_, _, _, err := ClassifyAttachment(testPDFWithoutText())
	assertClassificationError(t, err, "PDF tidak memiliki teks yang dapat dibaca", "file")
}

func TestClassifyAttachmentRejectsCorruptUnsupportedEmptyAndOversize(t *testing.T) {
	_, _, _, err := ClassifyAttachment([]byte("%PDF-1.4\nnot a real pdf"))
	assertClassificationError(t, err, "PDF rusak atau terenkripsi", "file")

	_, _, _, err = ClassifyAttachment([]byte("abc\x00def"))
	assertClassificationError(t, err, "tipe file tidak didukung", "file")

	_, _, _, err = ClassifyAttachment([]byte{})
	assertClassificationError(t, err, "file kosong", "file")

	oversize := bytes.Repeat([]byte("a"), MaxAttachmentBytes+1)
	_, _, _, err = ClassifyAttachment(oversize)
	assertClassificationError(t, err, "ukuran file maksimal 5 MB", "file")
}

func TestValidateAttachmentFilename(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"../../etc/passwd", "passwd"},
		{`C:\fakepath\catatan.txt`, "catatan.txt"},
		{"  ", "lampiran"},
		{"", "lampiran"},
		{strings.Repeat("é", 300) + ".txt", strings.Repeat("é", 255)},
	}
	for _, tc := range cases {
		if got := ValidateAttachmentFilename(tc.raw); got != tc.want {
			t.Fatalf("ValidateAttachmentFilename(%q)=%q want %q", tc.raw, got, tc.want)
		}
	}
}

func TestApplyAttachmentsInjectsTextBlocksAndImages(t *testing.T) {
	messages := []ChatMessage{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "tolong"},
	}
	atts := []Attachment{
		{Filename: "catatan.txt", Kind: AttachmentKindText, MimeType: "text/plain", TextContent: "isi catatan"},
		{Filename: "dok.pdf", Kind: AttachmentKindPDF, MimeType: "application/pdf", TextContent: "Halo PDF"},
		{Filename: "foto.png", Kind: AttachmentKindImage, MimeType: "image/png", Content: []byte("png-bytes")},
	}
	out, images := applyAttachments(messages, atts)
	if len(out) != 2 {
		t.Fatalf("messages len=%d", len(out))
	}
	want := "tolong\n\nLampiran: catatan.txt\nisi catatan\n\nLampiran: dok.pdf\nHalo PDF"
	if out[1].Content != want {
		t.Fatalf("content=%q want %q", out[1].Content, want)
	}
	if messages[1].Content != "tolong" {
		t.Fatalf("input mutated: %q", messages[1].Content)
	}
	if len(images) != 1 || images[0].MimeType != "image/png" || string(images[0].Data) != "png-bytes" {
		t.Fatalf("images=%+v", images)
	}

	blank := []ChatMessage{{Role: "user", Content: "  "}}
	onlyImage := []Attachment{{Filename: "foto.png", Kind: AttachmentKindImage, MimeType: "image/png", Content: []byte("x")}}
	out, images = applyAttachments(blank, onlyImage)
	if out[0].Content != "Lampiran: foto.png" {
		t.Fatalf("image-only content=%q", out[0].Content)
	}
	if len(images) != 1 {
		t.Fatalf("image-only images=%d", len(images))
	}

	same, noImages := applyAttachments(blank, nil)
	if same[0].Content != "  " || len(noImages) != 0 {
		t.Fatalf("no attachments changed: %+v images=%d", same, len(noImages))
	}
}
