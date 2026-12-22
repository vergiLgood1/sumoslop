//go:build integration

package ai_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/store"
)

func integrationPDFWithText(text string) []byte {
	stream := "BT /F1 12 Tf 10 100 Td (" + text + ") Tj ET"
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

func TestPlaygroundChatWithTextPDFAndMode(t *testing.T) {
	var seen ai.ChatRequest
	var called bool
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		called = true
		seen = req
		return ai.ChatResponse{Content: "jawaban", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	textAtt, err := svc.UploadAttachment(ctx, userID, "catatan.txt", []byte("isi catatan"))
	if err != nil {
		t.Fatal(err)
	}
	pdfAtt, err := svc.UploadAttachment(ctx, userID, "dok.pdf", integrationPDFWithText("Halo PDF"))
	if err != nil {
		t.Fatal(err)
	}
	high := "high"
	in := chatInput()
	in.Messages = []ai.ChatMessage{{Role: "system", Content: "sys"}, {Role: "user", Content: "tolong baca"}}
	in.Attachments = []string{textAtt.ID.String(), pdfAtt.ID.String()}
	in.ReasoningEffort = &high
	res, err := svc.PlaygroundChat(ctx, userID, in)
	if err != nil {
		t.Fatal(err)
	}
	if !called || res.Content != "jawaban" {
		t.Fatalf("provider called=%v result=%+v", called, res)
	}
	if seen.ReasoningEffort == nil || *seen.ReasoningEffort != "high" {
		t.Fatalf("reasoning effort=%v", seen.ReasoningEffort)
	}
	if len(seen.Messages) != 2 || len(seen.Images) != 0 {
		t.Fatalf("seen messages=%+v images=%d", seen.Messages, len(seen.Images))
	}
	content := seen.Messages[1].Content
	if !strings.Contains(content, "tolong baca") ||
		!strings.Contains(content, "Lampiran: catatan.txt\nisi catatan") ||
		!strings.Contains(content, "Lampiran: dok.pdf\n") || !strings.Contains(content, "Halo PDF") {
		t.Fatalf("content=%q", content)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments WHERE user_id = $1`, userID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("attachments remaining=%d want 2", count)
	}
}

func TestPlaygroundChatWithImageOnVisionModel(t *testing.T) {
	var seen ai.ChatRequest
	var failNext bool
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		seen = req
		if failNext {
			return ai.ChatResponse{}, ai.ErrUpstream
		}
		return ai.ChatResponse{Content: "terlihat", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	pngData := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("pixel-bytes")...)
	imgAtt, err := svc.UploadAttachment(ctx, userID, "foto.png", pngData)
	if err != nil {
		t.Fatal(err)
	}
	in := chatInput()
	in.Messages[0].Content = "lihat gambar"
	in.Attachments = []string{imgAtt.ID.String()}
	if _, err := svc.PlaygroundChat(ctx, userID, in); err != nil {
		t.Fatal(err)
	}
	if len(seen.Images) != 1 || seen.Images[0].MimeType != "image/png" || !bytes.Equal(seen.Images[0].Data, pngData) {
		t.Fatalf("images=%+v", seen.Images)
	}
	countAttachments := func() int {
		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_attachments WHERE id = $1`, imgAtt.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	if got := countAttachments(); got != 1 {
		t.Fatalf("after success attachments=%d", got)
	}
	failNext = true
	if _, err := svc.PlaygroundChat(ctx, userID, in); !errors.Is(err, ai.ErrUpstream) {
		t.Fatalf("failure err=%v", err)
	}
	if got := countAttachments(); got != 1 {
		t.Fatalf("after failure attachments=%d", got)
	}
}

func TestPlaygroundChatAttachmentOnlyMessage(t *testing.T) {
	var seen ai.ChatRequest
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		seen = req
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, _, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	att, err := svc.UploadAttachment(ctx, userID, "catatan.txt", []byte("isi penting"))
	if err != nil {
		t.Fatal(err)
	}
	in := chatInput()
	in.Messages = []ai.ChatMessage{{Role: "user", Content: ""}}
	in.Attachments = []string{att.ID.String()}
	if _, err := svc.PlaygroundChat(ctx, userID, in); err != nil {
		t.Fatal(err)
	}
	if len(seen.Messages) != 1 || !strings.Contains(seen.Messages[0].Content, "Lampiran: catatan.txt\nisi penting") {
		t.Fatalf("messages=%+v", seen.Messages)
	}
}

func TestPlaygroundChatRejectsImageOnNonVisionModel(t *testing.T) {
	var calls int
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		calls++
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE ai_models SET supports_vision = false WHERE id = 'test-model'`); err != nil {
		t.Fatal(err)
	}
	pngData := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, []byte("pixel-bytes")...)
	imgAtt, err := svc.UploadAttachment(ctx, userID, "foto.png", pngData)
	if err != nil {
		t.Fatal(err)
	}
	in := chatInput()
	in.Attachments = []string{imgAtt.ID.String()}
	_, err = svc.PlaygroundChat(ctx, userID, in)
	var ve *ai.ValidationError
	if !errors.As(err, &ve) || ve.Code != ai.CodeUnsupportedParameter {
		t.Fatalf("err=%v", err)
	}
	if calls != 0 {
		t.Fatalf("provider calls=%d", calls)
	}
	var usageCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage`).Scan(&usageCount); err != nil {
		t.Fatal(err)
	}
	if usageCount != 0 {
		t.Fatalf("usage rows=%d", usageCount)
	}
	if balance := walletBalance(t, pool, userID); balance != 5000 {
		t.Fatalf("balance=%d", balance)
	}
}

func TestPlaygroundChatRejectsMissingForeignAndExpiredAttachment(t *testing.T) {
	var calls int
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		calls++
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	other, err := store.CreateUser(ctx, pool, store.CreateUserInput{
		Email: "other-chat@example.com", Name: "Other", PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := svc.UploadAttachment(ctx, other.ID, "asing.txt", []byte("asing"))
	if err != nil {
		t.Fatal(err)
	}
	expired, err := svc.UploadAttachment(ctx, userID, "lama.txt", []byte("lama"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_attachments SET expires_at = now() - interval '1 minute' WHERE id = $1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{uuid.New().String(), foreign.ID.String(), expired.ID.String()} {
		in := chatInput()
		in.Attachments = []string{id}
		_, err := svc.PlaygroundChat(ctx, userID, in)
		var ve *ai.ValidationError
		if !errors.As(err, &ve) || ve.Fields["attachments"] == "" {
			t.Fatalf("id=%s err=%v", id, err)
		}
	}
	if calls != 0 {
		t.Fatalf("provider calls=%d", calls)
	}
	var usageCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage`).Scan(&usageCount); err != nil {
		t.Fatal(err)
	}
	if usageCount != 0 {
		t.Fatalf("usage rows=%d", usageCount)
	}
	if balance := walletBalance(t, pool, userID); balance != 5000 {
		t.Fatalf("balance=%d", balance)
	}
}

func TestGatewayChatRejectsAttachmentsAcceptsReasoning(t *testing.T) {
	var calls int
	var seen ai.ChatRequest
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		calls++
		seen = req
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	key, err := svc.CreateKey(ctx, userID, "prod")
	if err != nil {
		t.Fatal(err)
	}
	withAtt := chatInput()
	withAtt.Attachments = []string{uuid.New().String()}
	_, err = svc.GatewayChat(ctx, key.APIKey, withAtt, "")
	var ve *ai.ValidationError
	if !errors.As(err, &ve) || ve.Code != ai.CodeUnsupportedParameter {
		t.Fatalf("attachments err=%v", err)
	}
	if calls != 0 {
		t.Fatalf("provider calls=%d", calls)
	}
	var usageCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ai_usage`).Scan(&usageCount); err != nil {
		t.Fatal(err)
	}
	if usageCount != 0 {
		t.Fatalf("usage rows=%d", usageCount)
	}

	medium := "medium"
	ok := chatInput()
	ok.ReasoningEffort = &medium
	if _, err := svc.GatewayChat(ctx, key.APIKey, ok, ""); err != nil {
		t.Fatal(err)
	}
	if seen.ReasoningEffort == nil || *seen.ReasoningEffort != "medium" {
		t.Fatalf("reasoning=%v", seen.ReasoningEffort)
	}
}
