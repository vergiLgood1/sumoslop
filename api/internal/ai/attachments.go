package ai

import (
	"bytes"
	"io"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

const (
	AttachmentKindText  = "text"
	AttachmentKindPDF   = "pdf"
	AttachmentKindImage = "image"

	AttachmentTTL            = 15 * time.Minute
	MaxAttachmentBytes       = 5 << 20
	MaxAttachmentsPerMessage = 3
	ImagePromptTokens        = 256
)

// ValidateAttachmentFilename returns a display-only basename, never a storage path.
func ValidateAttachmentFilename(raw string) string {
	name := strings.TrimSpace(raw)
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	if name == "" || name == "." || name == "/" {
		name = "lampiran"
	}
	runes := []rune(name)
	if len(runes) > 255 {
		name = string(runes[:255])
	}
	if strings.TrimSpace(name) == "" {
		return "lampiran"
	}
	return name
}

// ClassifyAttachment detects an upload's kind and MIME type, extracting text for text and PDF files.
func ClassifyAttachment(data []byte) (kind, mimeType, text string, err error) {
	if len(data) == 0 {
		return "", "", "", validation(CodeInvalidRequest, "file", "file kosong")
	}
	if len(data) > MaxAttachmentBytes {
		return "", "", "", validation(CodeInvalidRequest, "file", "ukuran file maksimal 5 MB")
	}
	if mime, ok := detectImageMIME(data); ok {
		return AttachmentKindImage, mime, "", nil
	}
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		extracted, err := extractPDFText(data)
		if err != nil {
			return "", "", "", err
		}
		return AttachmentKindPDF, "application/pdf", extracted, nil
	}
	if isSupportedText(data) {
		return AttachmentKindText, "text/plain", string(data), nil
	}
	return "", "", "", validation(CodeInvalidRequest, "file", "tipe file tidak didukung")
}

func detectImageMIME(data []byte) (string, bool) {
	switch {
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "image/png", true
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		return "image/jpeg", true
	case len(data) >= 6 && (bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))):
		return "image/gif", true
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "image/webp", true
	default:
		return "", false
	}
}

func isSupportedText(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for _, b := range data {
		if b < 0x20 && b != '\t' && b != '\n' && b != '\r' {
			return false
		}
		if b == 0x7f {
			return false
		}
	}
	return true
}

func extractPDFText(data []byte) (text string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			text = ""
			err = validation(CodeInvalidRequest, "file", "PDF rusak atau terenkripsi")
		}
	}()
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", validation(CodeInvalidRequest, "file", "PDF rusak atau terenkripsi")
	}
	plain, err := reader.GetPlainText()
	if err != nil {
		return "", validation(CodeInvalidRequest, "file", "PDF rusak atau terenkripsi")
	}
	raw, err := io.ReadAll(plain)
	if err != nil {
		return "", validation(CodeInvalidRequest, "file", "PDF rusak atau terenkripsi")
	}
	extracted := strings.TrimSpace(string(raw))
	if extracted == "" {
		return "", validation(CodeInvalidRequest, "file", "PDF tidak memiliki teks yang dapat dibaca")
	}
	return extracted, nil
}
