//go:build integration

package ai_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/store"
)

func TestAttachmentUploadPersistsAndDeletes(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 0)
	ctx := context.Background()
	other, err := store.CreateUser(ctx, pool, store.CreateUserInput{
		Email: "other-attach@example.com", Name: "Other", PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}

	textData := []byte("isi catatan penting\n")
	textAtt, err := svc.UploadAttachment(ctx, userID, "../../catatan.txt", textData)
	if err != nil {
		t.Fatal(err)
	}
	if textAtt.ID == uuid.Nil {
		t.Fatal("missing attachment id")
	}
	if textAtt.Filename != "catatan.txt" || textAtt.MimeType != "text/plain" ||
		textAtt.Kind != ai.AttachmentKindText || textAtt.SizeBytes != len(textData) {
		t.Fatalf("text attachment=%+v", textAtt)
	}
	if textAtt.Content != nil || textAtt.TextContent != string(textData) {
		t.Fatalf("text payload content=%q text=%q", textAtt.Content, textAtt.TextContent)
	}
	ttl := textAtt.ExpiresAt.Sub(textAtt.CreatedAt)
	if ttl < 14*time.Minute || ttl > 16*time.Minute {
		t.Fatalf("ttl=%v", ttl)
	}
	var storedText string
	var storedContent []byte
	if err := pool.QueryRow(ctx, `SELECT text_content, content FROM ai_attachments WHERE id = $1`, textAtt.ID).
		Scan(&storedText, &storedContent); err != nil {
		t.Fatal(err)
	}
	if storedText != string(textData) || storedContent != nil {
		t.Fatalf("stored text=%q content=%v", storedText, storedContent)
	}

	pngData := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("pixel-bytes")...)
	imgAtt, err := svc.UploadAttachment(ctx, userID, "foto.png", pngData)
	if err != nil {
		t.Fatal(err)
	}
	if imgAtt.MimeType != "image/png" || imgAtt.Kind != ai.AttachmentKindImage ||
		imgAtt.Filename != "foto.png" || imgAtt.SizeBytes != len(pngData) {
		t.Fatalf("image attachment=%+v", imgAtt)
	}
	if !bytes.Equal(imgAtt.Content, pngData) || imgAtt.TextContent != "" {
		t.Fatalf("image payload content=%v text=%q", imgAtt.Content, imgAtt.TextContent)
	}
	if err := pool.QueryRow(ctx, `SELECT content FROM ai_attachments WHERE id = $1`, imgAtt.ID).Scan(&storedContent); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(storedContent, pngData) {
		t.Fatalf("stored image content mismatch")
	}

	if err := svc.DeleteAttachment(ctx, other.ID, textAtt.ID); !errors.Is(err, ai.ErrNotFound) {
		t.Fatalf("foreign delete err=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments WHERE id = $1`, textAtt.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("foreign delete removed row count=%d", count)
	}

	if err := svc.DeleteAttachment(ctx, userID, textAtt.ID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments WHERE id = $1`, textAtt.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("delete left count=%d", count)
	}
	if err := svc.DeleteAttachment(ctx, userID, textAtt.ID); !errors.Is(err, ai.ErrNotFound) {
		t.Fatalf("second delete err=%v", err)
	}
}

func TestAttachmentExpiryIsLazyAndSwept(t *testing.T) {
	svc, pool, userID, _ := newBillingFixture(t, 0)
	ctx := context.Background()
	expired, err := svc.UploadAttachment(ctx, userID, "lama.txt", []byte("lama"))
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := svc.UploadAttachment(ctx, userID, "baru.txt", []byte("baru"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_attachments SET expires_at = now() - interval '1 minute' WHERE id = $1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteAttachment(ctx, userID, expired.ID); !errors.Is(err, ai.ErrNotFound) {
		t.Fatalf("expired delete err=%v", err)
	}
	n, err := svc.SweepExpired(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("swept holds=%d want 0", n)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("remaining attachments=%d want 1", remaining)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments WHERE id = $1`, fresh.ID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatal("fresh attachment was swept")
	}
}
