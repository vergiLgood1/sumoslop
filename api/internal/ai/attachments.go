package ai

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

func (s *Service) resolveAttachments(ctx context.Context, userID uuid.UUID, ids []string) ([]Attachment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	out := make([]Attachment, 0, len(ids))
	for _, raw := range ids {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, validation(CodeInvalidRequest, "attachments", "lampiran tidak ditemukan atau kedaluwarsa")
		}
		var a Attachment
		err = s.pool.QueryRow(ctx, `SELECT id, user_id, filename, mime_type, kind, size_bytes,
			content, COALESCE(text_content, ''), created_at, expires_at
			FROM ai_attachments
			WHERE id = $1 AND user_id = $2 AND expires_at > now()`, id, userID).
			Scan(&a.ID, &a.UserID, &a.Filename, &a.MimeType, &a.Kind, &a.SizeBytes,
				&a.Content, &a.TextContent, &a.CreatedAt, &a.ExpiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, validation(CodeInvalidRequest, "attachments", "lampiran tidak ditemukan atau kedaluwarsa")
		}
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func applyAttachments(messages []ChatMessage, attachments []Attachment) ([]ChatMessage, []ImagePart) {
	if len(attachments) == 0 {
		return messages, nil
	}
	idx := -1
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			idx = i
			break
		}
	}
	if idx == -1 {
		return messages, nil
	}
	out := append([]ChatMessage(nil), messages...)
	blocks := make([]string, 0, len(attachments))
	images := make([]ImagePart, 0, len(attachments))
	imageLabels := make([]string, 0, len(attachments))
	for _, a := range attachments {
		if a.Kind == AttachmentKindImage {
			images = append(images, ImagePart{MimeType: a.MimeType, Data: a.Content})
			imageLabels = append(imageLabels, "Lampiran: "+a.Filename)
			continue
		}
		blocks = append(blocks, "Lampiran: "+a.Filename+"\n"+a.TextContent)
	}
	parts := make([]string, 0, len(blocks)+1)
	if strings.TrimSpace(out[idx].Content) != "" {
		parts = append(parts, out[idx].Content)
	}
	parts = append(parts, blocks...)
	if len(parts) == 0 && len(imageLabels) > 0 {
		parts = imageLabels
	}
	if len(parts) > 0 {
		out[idx].Content = strings.Join(parts, "\n\n")
	}
	return out, images
}

// UploadAttachment classifies, extracts, and stores a temporary file owned by the caller.
func (s *Service) UploadAttachment(ctx context.Context, userID uuid.UUID, filename string, data []byte) (Attachment, error) {
	kind, mimeType, text, err := ClassifyAttachment(data)
	if err != nil {
		return Attachment{}, err
	}
	a := Attachment{
		UserID:      userID,
		Filename:    ValidateAttachmentFilename(filename),
		MimeType:    mimeType,
		Kind:        kind,
		SizeBytes:   len(data),
		TextContent: text,
	}
	if kind == AttachmentKindImage {
		a.Content = append([]byte(nil), data...)
	}
	err = s.pool.QueryRow(ctx, `INSERT INTO ai_attachments
		(user_id, filename, mime_type, kind, size_bytes, content, text_content, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), now() + interval '15 minutes')
		RETURNING id, created_at, expires_at`,
		userID, a.Filename, a.MimeType, a.Kind, a.SizeBytes, a.Content, a.TextContent,
	).Scan(&a.ID, &a.CreatedAt, &a.ExpiresAt)
	if err != nil {
		return Attachment{}, err
	}
	return a, nil
}

// DeleteAttachment removes one unexpired attachment owned by the caller.
func (s *Service) DeleteAttachment(ctx context.Context, userID, attachmentID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM ai_attachments
		WHERE id = $1 AND user_id = $2 AND expires_at > now()`, attachmentID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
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
