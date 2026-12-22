package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
)

type fakeAIService struct {
	models          []ai.Model
	modelsErr       error
	keys            []ai.APIKey
	keysErr         error
	keyWithRaw      ai.APIKeyWithRaw
	key             ai.APIKey
	createErr       error
	rotateErr       error
	revokeErr       error
	usage           []ai.Usage
	usageTotal      int
	usageErr        error
	lastPage        int
	lastLimit       int
	result          ai.ChatResult
	playgroundErr   error
	lastInput       ai.ChatInput
	playgroundCalls int

	attachment     ai.Attachment
	uploadErr      error
	deleteErr      error
	uploadCalls    int
	lastUploadUser uuid.UUID
	lastUploadName string
	lastUploadData []byte
	lastDeleteUser uuid.UUID
	lastDeleteID   uuid.UUID
}

func (f *fakeAIService) ListActiveModels(ctx context.Context) ([]ai.Model, error) {
	return f.models, f.modelsErr
}
func (f *fakeAIService) ListKeys(ctx context.Context, userID uuid.UUID) ([]ai.APIKey, error) {
	return f.keys, f.keysErr
}
func (f *fakeAIService) CreateKey(ctx context.Context, userID uuid.UUID, name string) (ai.APIKeyWithRaw, error) {
	return f.keyWithRaw, f.createErr
}
func (f *fakeAIService) RotateKey(ctx context.Context, userID, keyID uuid.UUID) (ai.APIKeyWithRaw, error) {
	return f.keyWithRaw, f.rotateErr
}
func (f *fakeAIService) RevokeKey(ctx context.Context, userID, keyID uuid.UUID) (ai.APIKey, error) {
	return f.key, f.revokeErr
}
func (f *fakeAIService) ListUsage(ctx context.Context, userID uuid.UUID, page, limit int) ([]ai.Usage, int, error) {
	f.lastPage, f.lastLimit = page, limit
	return f.usage, f.usageTotal, f.usageErr
}
func (f *fakeAIService) PlaygroundChat(ctx context.Context, userID uuid.UUID, input ai.ChatInput) (ai.ChatResult, error) {
	f.playgroundCalls++
	f.lastInput = input
	return f.result, f.playgroundErr
}
func (f *fakeAIService) UploadAttachment(ctx context.Context, userID uuid.UUID, filename string, data []byte) (ai.Attachment, error) {
	f.uploadCalls++
	f.lastUploadUser = userID
	f.lastUploadName = filename
	f.lastUploadData = data
	return f.attachment, f.uploadErr
}
func (f *fakeAIService) DeleteAttachment(ctx context.Context, userID, attachmentID uuid.UUID) error {
	f.lastDeleteUser = userID
	f.lastDeleteID = attachmentID
	return f.deleteErr
}

func fixedKey() ai.APIKey {
	return ai.APIKey{
		ID:        uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
		UserID:    fixedUser.ID,
		Name:      "produksi",
		KeyHint:   "sk-AbCd...wxyz",
		CreatedAt: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
	}
}

func newAIServer(t *testing.T, fake *fakeAIService) http.Handler {
	t.Helper()
	h := handlers.NewAI(fake)
	mux := http.NewServeMux()
	auth := middleware.RequireAuth(fakeAuth{}, "sumoslop_session")
	mux.Handle("GET /api/v1/ai/models", auth(http.HandlerFunc(h.Models)))
	mux.Handle("GET /api/v1/ai/keys", auth(http.HandlerFunc(h.ListKeys)))
	mux.Handle("POST /api/v1/ai/keys", auth(http.HandlerFunc(h.CreateKey)))
	mux.Handle("POST /api/v1/ai/keys/{id}/rotate", auth(http.HandlerFunc(h.RotateKey)))
	mux.Handle("DELETE /api/v1/ai/keys/{id}", auth(http.HandlerFunc(h.RevokeKey)))
	mux.Handle("GET /api/v1/ai/usage", auth(http.HandlerFunc(h.Usage)))
	mux.Handle("POST /api/v1/ai/playground/chat", auth(http.HandlerFunc(h.Playground)))
	mux.Handle("POST /api/v1/ai/attachments", auth(http.HandlerFunc(h.UploadAttachment)))
	mux.Handle("DELETE /api/v1/ai/attachments/{id}", auth(http.HandlerFunc(h.DeleteAttachment)))
	return mux
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestAIModelsEnvelope(t *testing.T) {
	fake := &fakeAIService{models: []ai.Model{{
		ID: "gpt-4o-mini", DisplayName: "GPT-4o mini", Description: "cepat",
		ContextWindow: 128000, MaxOutputTokens: 16384,
		InputPricePer1M: 2000, OutputPricePer1M: 8000, Currency: "IDR", IsActive: true,
	}}}
	rec := httptest.NewRecorder()
	newAIServer(t, fake).ServeHTTP(rec, authedRequest("GET", "/api/v1/ai/models", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["success"] != true {
		t.Fatalf("body=%s", rec.Body)
	}
	data := body["data"].([]any)
	model := data[0].(map[string]any)
	if model["input_price_per_1m"].(float64) != 2000 || model["currency"] != "IDR" ||
		model["context_window"].(float64) != 128000 {
		t.Fatalf("model=%v", model)
	}
}

func TestAIKeyResponsesReturnRawOnlyOnce(t *testing.T) {
	key := fixedKey()
	withRaw := ai.APIKeyWithRaw{APIKey: key, Raw: "sk-raw-secret-once"}
	revokedAt := time.Date(2026, 12, 18, 11, 0, 0, 0, time.UTC)
	revoked := key
	revoked.RevokedAt = &revokedAt
	fake := &fakeAIService{keys: []ai.APIKey{key}, keyWithRaw: withRaw, key: revoked}
	srv := newAIServer(t, fake)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/keys", `{"name":"produksi"}`))
	if rec.Code != 201 {
		t.Fatalf("create code=%d body=%s", rec.Code, rec.Body)
	}
	created := decodeBody(t, rec)["data"].(map[string]any)
	if created["key"] != "sk-raw-secret-once" || created["key_hint"] != "sk-AbCd...wxyz" || created["status"] != "active" {
		t.Fatalf("created=%v", created)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/ai/keys", ""))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "sk-raw-secret-once") || strings.Contains(rec.Body.String(), `"key"`) {
		t.Fatalf("list code=%d body=%s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/keys/"+key.ID.String()+"/rotate", ""))
	if rec.Code != 200 {
		t.Fatalf("rotate code=%d body=%s", rec.Code, rec.Body)
	}
	if decodeBody(t, rec)["data"].(map[string]any)["key"] != "sk-raw-secret-once" {
		t.Fatalf("rotate body=%s", rec.Body)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/ai/keys/"+key.ID.String(), ""))
	if rec.Code != 200 {
		t.Fatalf("revoke code=%d body=%s", rec.Code, rec.Body)
	}
	revokedData := decodeBody(t, rec)["data"].(map[string]any)
	if revokedData["status"] != "revoked" {
		t.Fatalf("revoked=%v", revokedData)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/ai/keys/not-a-uuid", ""))
	if rec.Code != 404 {
		t.Fatalf("bad id code=%d", rec.Code)
	}
}

func TestAIRequiresSession(t *testing.T) {
	srv := newAIServer(t, &fakeAIService{})
	cases := []struct{ method, path string }{
		{"GET", "/api/v1/ai/models"},
		{"POST", "/api/v1/ai/attachments"},
		{"DELETE", "/api/v1/ai/attachments/11111111-1111-1111-1111-111111111111"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != 401 {
			t.Fatalf("%s %s code=%d body=%s", tc.method, tc.path, rec.Code, rec.Body)
		}
	}
}

func TestAIUsagePaginationAndShape(t *testing.T) {
	completed := time.Date(2026, 12, 18, 10, 0, 2, 0, time.UTC)
	keyID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	fake := &fakeAIService{
		usageTotal: 12,
		usage: []ai.Usage{{
			ID:      uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc"),
			ModelID: "gpt-4o-mini", Channel: "api", APIKeyID: &keyID, Status: "succeeded",
			PromptTokens: 100, CompletionTokens: 50, Cost: 1,
			CreatedAt: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC), CompletedAt: &completed,
		}},
	}
	rec := httptest.NewRecorder()
	newAIServer(t, fake).ServeHTTP(rec, authedRequest("GET", "/api/v1/ai/usage?page=2&limit=5", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["total"].(float64) != 12 || fake.lastPage != 2 || fake.lastLimit != 5 {
		t.Fatalf("body=%s page=%d limit=%d", rec.Body, fake.lastPage, fake.lastLimit)
	}
	item := body["data"].([]any)[0].(map[string]any)
	if item["total_tokens"].(float64) != 150 || item["cost"].(float64) != 1 ||
		item["api_key_id"] != keyID.String() || item["status"] != "succeeded" {
		t.Fatalf("item=%v", item)
	}

	rec = httptest.NewRecorder()
	newAIServer(t, fake).ServeHTTP(rec, authedRequest("GET", "/api/v1/ai/usage?page=0", ""))
	if rec.Code != 400 {
		t.Fatalf("bad page code=%d", rec.Code)
	}
}

func TestAIPlaygroundSuccessShape(t *testing.T) {
	fake := &fakeAIService{result: ai.ChatResult{
		ID:      uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd"),
		Created: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
		Model:   "gpt-4o-mini", Content: "halo juga", FinishReason: "stop",
		PromptTokens: 100, CompletionTokens: 50, Cost: 6,
	}}
	rec := httptest.NewRecorder()
	newAIServer(t, fake).ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/playground/chat",
		`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}`))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	data := decodeBody(t, rec)["data"].(map[string]any)
	if data["id"] != "chatcmpl-dddddddd-dddd-dddd-dddd-dddddddddddd" || data["object"] != "chat.completion" ||
		data["model"] != "gpt-4o-mini" || data["cost"].(float64) != 6 {
		t.Fatalf("data=%v", data)
	}
	usage := data["usage"].(map[string]any)
	if usage["total_tokens"].(float64) != 150 {
		t.Fatalf("usage=%v", usage)
	}
	if len(fake.lastInput.Messages) != 1 || fake.lastInput.Messages[0].Content != "halo" {
		t.Fatalf("input=%+v", fake.lastInput)
	}
}

func TestAIPlaygroundErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"balance", ai.ErrInsufficientBalance, 402, ""},
		{"model", ai.ErrModelNotFound, 404, ""},
		{"context", ai.ErrContextLength, 422, "context_length_exceeded"},
		{"upstream", ai.ErrUpstream, 502, ""},
		{"stream", &ai.ValidationError{Code: ai.CodeUnsupportedParameter, Message: "streaming tidak didukung", Fields: map[string]string{"stream": "streaming tidak didukung"}}, 422, "unsupported_parameter"},
		{"invalid usage", ai.ErrInvalidUsage, 502, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeAIService{playgroundErr: tc.err}
			rec := httptest.NewRecorder()
			newAIServer(t, fake).ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/playground/chat",
				`{"model":"gpt-4o-mini","messages":[{"role":"user","content":"halo"}]}`))
			if rec.Code != tc.status {
				t.Fatalf("code=%d want %d body=%s", rec.Code, tc.status, rec.Body)
			}
			body := decodeBody(t, rec)
			if body["success"] != false {
				t.Fatalf("body=%s", rec.Body)
			}
			if tc.code != "" {
				errs := body["errors"].(map[string]any)
				if errs["code"] != tc.code {
					t.Fatalf("errors=%v", errs)
				}
			}
		})
	}
}

func TestAIPlaygroundMalformedAndTypeErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	newAIServer(t, &fakeAIService{}).ServeHTTP(rec,
		authedRequest("POST", "/api/v1/ai/playground/chat", `{"model":`))
	if rec.Code != 400 {
		t.Fatalf("malformed code=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	newAIServer(t, &fakeAIService{}).ServeHTTP(rec,
		authedRequest("POST", "/api/v1/ai/playground/chat", `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"x"}]}]}`))
	if rec.Code != 422 {
		t.Fatalf("array content code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestAIPlaygroundRateLimit(t *testing.T) {
	fake := &fakeAIService{result: ai.ChatResult{ID: uuid.New(), Model: "m", Content: "ok"}}
	h := handlers.NewAI(fake).WithRateLimit(middleware.NewLimiter(&memCounter{}), 1)
	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/ai/playground/chat",
		middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Playground)))
	body := `{"model":"m","messages":[{"role":"user","content":"x"}]}`

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/playground/chat", body))
	if rec.Code != 200 {
		t.Fatalf("first code=%d body=%s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/playground/chat", body))
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("second code=%d retry=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if fake.playgroundCalls != 1 {
		t.Fatalf("calls=%d", fake.playgroundCalls)
	}
}

func multipartRequest(t *testing.T, field, filename string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if field != "" {
		part, err := w.CreateFormFile(field, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

func authedMultipart(method, path, contentType string, body *bytes.Buffer) *http.Request {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", contentType)
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	return req
}

func TestAIAttachmentUploadAndDelete(t *testing.T) {
	attID := uuid.MustParse("12121212-1212-1212-1212-121212121212")
	expires := time.Date(2026, 12, 22, 10, 15, 0, 0, time.UTC)
	fake := &fakeAIService{attachment: ai.Attachment{
		ID: attID, UserID: fixedUser.ID, Filename: "catatan.txt",
		MimeType: "text/plain", Kind: ai.AttachmentKindText,
		SizeBytes: 9, ExpiresAt: expires,
	}}
	srv := newAIServer(t, fake)

	body, contentType := multipartRequest(t, "file", "../../catatan.txt", []byte("halo file"))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedMultipart("POST", "/api/v1/ai/attachments", contentType, body))
	if rec.Code != 201 {
		t.Fatalf("upload code=%d body=%s", rec.Code, rec.Body)
	}
	if fake.uploadCalls != 1 || fake.lastUploadUser != fixedUser.ID ||
		fake.lastUploadName != "catatan.txt" || string(fake.lastUploadData) != "halo file" {
		t.Fatalf("upload call calls=%d user=%s name=%q data=%q",
			fake.uploadCalls, fake.lastUploadUser, fake.lastUploadName, fake.lastUploadData)
	}
	envelope := decodeBody(t, rec)
	data := envelope["data"].(map[string]any)
	if data["id"] != attID.String() || data["filename"] != "catatan.txt" ||
		data["mime_type"] != "text/plain" || data["kind"] != "text" ||
		data["size_bytes"].(float64) != 9 || data["expires_at"] != "2026-12-22T10:15:00Z" {
		t.Fatalf("upload data=%v", data)
	}
	if _, leaked := data["text_content"]; leaked {
		t.Fatalf("response leaked text_content: %v", data)
	}
	if _, hasEnvelopeTime := envelope["time"]; !hasEnvelopeTime {
		t.Fatalf("missing envelope time: %v", envelope)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/ai/attachments/"+attID.String(), ""))
	if rec.Code != 200 {
		t.Fatalf("delete code=%d body=%s", rec.Code, rec.Body)
	}
	deleted := decodeBody(t, rec)["data"].(map[string]any)
	if deleted["id"] != attID.String() || deleted["deleted"] != true {
		t.Fatalf("delete data=%v", deleted)
	}
	if fake.lastDeleteUser != fixedUser.ID || fake.lastDeleteID != attID {
		t.Fatalf("delete calls user=%s id=%s", fake.lastDeleteUser, fake.lastDeleteID)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/ai/attachments/not-a-uuid", ""))
	if rec.Code != 404 {
		t.Fatalf("bad delete id code=%d body=%s", rec.Code, rec.Body)
	}

	fake.deleteErr = ai.ErrNotFound
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/ai/attachments/"+attID.String(), ""))
	if rec.Code != 404 {
		t.Fatalf("not found delete code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestAIAttachmentUploadRejectsInvalidMultipart(t *testing.T) {
	fake := &fakeAIService{}
	srv := newAIServer(t, fake)

	body, contentType := multipartRequest(t, "", "", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedMultipart("POST", "/api/v1/ai/attachments", contentType, body))
	if rec.Code != 422 {
		t.Fatalf("missing file code=%d body=%s", rec.Code, rec.Body)
	}
	errs := decodeBody(t, rec)["errors"].(map[string]any)
	if errs["file"] != "file wajib diisi" {
		t.Fatalf("errors=%v", errs)
	}

	oversize := bytes.Repeat([]byte("a"), ai.MaxAttachmentBytes+1)
	body, contentType = multipartRequest(t, "file", "besar.txt", oversize)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedMultipart("POST", "/api/v1/ai/attachments", contentType, body))
	if rec.Code != 422 {
		t.Fatalf("oversize code=%d body=%s", rec.Code, rec.Body)
	}
	errs = decodeBody(t, rec)["errors"].(map[string]any)
	if errs["file"] != "ukuran file maksimal 5 MB" {
		t.Fatalf("errors=%v", errs)
	}
	if fake.uploadCalls != 0 {
		t.Fatalf("service called %d times", fake.uploadCalls)
	}

	req := httptest.NewRequest("POST", "/api/v1/ai/attachments", strings.NewReader("bukan multipart"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=abc")
	req.AddCookie(&http.Cookie{Name: "sumoslop_session", Value: "tok"})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("malformed code=%d body=%s", rec.Code, rec.Body)
	}
}

func TestAIPlaygroundPassesAttachmentsAndReasoningEffort(t *testing.T) {
	fake := &fakeAIService{result: ai.ChatResult{
		ID: uuid.New(), Model: "gpt-4o-mini", Content: "ok", FinishReason: "stop",
	}}
	rec := httptest.NewRecorder()
	newAIServer(t, fake).ServeHTTP(rec, authedRequest("POST", "/api/v1/ai/playground/chat",
		`{"model":"gpt-4o-mini","messages":[{"role":"user","content":""}],"attachments":["11111111-1111-1111-1111-111111111111","22222222-2222-2222-2222-222222222222"],"reasoning_effort":"low"}`))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if len(fake.lastInput.Attachments) != 2 ||
		fake.lastInput.Attachments[0] != "11111111-1111-1111-1111-111111111111" ||
		fake.lastInput.Attachments[1] != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("attachments=%v", fake.lastInput.Attachments)
	}
	if fake.lastInput.ReasoningEffort == nil || *fake.lastInput.ReasoningEffort != "low" {
		t.Fatalf("reasoning=%v", fake.lastInput.ReasoningEffort)
	}
}
