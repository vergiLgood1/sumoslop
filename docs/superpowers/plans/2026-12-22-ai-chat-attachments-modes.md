# AI Chat Attachments, Modes, and Composer Toolbar Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add real file attachments (text/code, text PDF, images), `Auto`/`Tanpa berpikir`/`Low`/`Medium`/`High` AI modes, `supports_vision`, and a composer toolbar on `/dashboard/ai/chat`, while preserving the existing uncommitted `web/src/components/chat` folder move.

**Architecture:** Upload files through a session-authenticated multipart console endpoint into a temporary PostgreSQL `ai_attachments` table (15-minute TTL, 5 MB/file, 3 files/message). Extract text/PDF text server-side; pass chat attachment IDs to `/api/v1/ai/playground/chat`, inject labeled text blocks plus image content parts into the provider request, and forward `reasoning_effort`. The gateway accepts `reasoning_effort` but rejects attachments. The composer hosts attachment chips, model picker, and mode picker.

**Tech Stack:** Go 1.27, chi v5, pgx v5, PostgreSQL 18, `github.com/ledongthuc/pdf`, React 19, Vite, TypeScript, TanStack Query, Base UI, Tailwind 4, Vitest, Bun 1.4+.

**Spec:** `docs/superpowers/specs/2026-12-22-ai-chat-attachments-modes-design.md`

## Global Constraints

- Wire JSON is `snake_case`; money is integer IDR; timestamps are UTC RFC3339.
- `/api/v1/*` responses use `{ success, time, total?, data }`; `/v1/*` uses OpenAI shapes and no envelope.
- Code, comments, and technical docs are English; user-facing errors and UI copy are Indonesian.
- Prompts, messages, completions, attachment content, API keys, and `Authorization` are never stored in logs/audit or usage rows.
- Attachments are temporary user files only: TTL 15 minutes, max 5 MB per file, max 3 per message; no server-side chat history.
- Upload endpoints are console/session only, never gateway; non-streaming only; fake AI provider remains default.
- Server validates pricing, holds, debits, attachment ownership/expiry, vision support, and reasoning effort.
- Preserve existing uncommitted work in `web/src/components/chat` (moved from `chat-03`) and import updates.
- Commit on `main` after each green task. Do not push or deploy.

## Review Focus

- **Attachment-only message:** user sends a ready attachment with an empty draft; UI enables send, backend accepts blank last user content only with attachments, and provider receives a non-empty labeled text block.
- **Image on non-vision model:** image upload/send or switching to a non-vision model must show an Indonesian warning, disable send, skip provider/hold, and never silently drop the image.
- **Expired/foreign attachment on retry or regenerate:** backend rejects with 422/404 without leaking data or creating a hold; UI keeps draft and chips so the user can remove/replace them.
- **Oversized, unsupported, corrupt, or textless-scan PDF:** upload returns 422 Indonesian field error, stores no row, creates no hold, and does not forward content.
- **Upload/remove error state:** send stays disabled while an upload is pending or an error chip exists; removing an unsuccessful local upload does not call delete; preview URLs are revoked when removed/cleared.

---

## File Structure

```
api/
├── migrations/000006_ai_attachments.{up,down}.sql
├── internal/ai/
│   ├── types.go, store.go, validate.go, sweeper.go
│   ├── attachments.go, attachments_test.go, attachments_integration_test.go
│   ├── chat.go, chat_integration_test.go, models_integration_test.go
│   ├── fake.go, fake_test.go, sumopod.go, sumopod_test.go
├── internal/httpapi/
│   ├── router.go
│   └── handlers/{ai.go,gateway.go,ai_test.go,gateway_test.go}
web/src/
├── lib/api-client.ts, lib/api-client.test.ts
├── features/ai/api/{types.ts,service.ts,service.test.ts,queries.ts}
├── features/ai/components/ai-chat.tsx, ai-chat.test.tsx
├── components/chat/{composer.tsx,conversation.tsx}
└── routes/pages/ai/{chat.tsx,chat.test.tsx}
docs/...
api/openapi.yaml
README.md
```

---

### Task 1: Schema, `supports_vision` model flag, and test reset

**Files:**
- Create: `api/migrations/000006_ai_attachments.up.sql`, `api/migrations/000006_ai_attachments.down.sql`
- Modify: `api/internal/ai/types.go`, `api/internal/ai/store.go`, `api/internal/ai/billing_integration_test.go`, `api/internal/store/storetest/lock.go`
- Include: `docs/superpowers/specs/2026-12-22-ai-chat-attachments-modes-design.md`, `docs/superpowers/plans/2026-12-22-ai-chat-attachments-modes.md`
- Test: `api/internal/ai/models_integration_test.go`

**Interfaces:**
- Produces `ai.Model.SupportsVision bool` with JSON field `supports_vision`.
- Produces tables/columns: `ai_attachments` and `ai_models.supports_vision`; seeds `gpt-4o-mini = true`, `deepseek-v4-flash = false`, `qwen3.7-flash = false`.
- Produces reset truncation including `ai_attachments`.
- Fixture `newBillingFixture` inserts `test-model` with `supports_vision = true`.

- [ ] **Step 1: Write failing integration test**

Add `TestListActiveModelsIncludesVisionFlag` in `api/internal/ai/models_integration_test.go`: call `newBillingFixture(t, 0)`, `svc.ListActiveModels(ctx)`, find `test-model`, assert `SupportsVision == true`.

- [ ] **Step 2: Run test to verify failure**

Run: `cd api && make migrate-up && go test -tags integration ./internal/ai -run TestListActiveModelsIncludesVisionFlag -v`  
Expected: FAIL because `supports_vision` column/field does not exist.

- [ ] **Step 3: Implement migration and model field**

`000006_ai_attachments.up.sql` adds `supports_vision boolean NOT NULL DEFAULT false` to `ai_models`, updates seeded `gpt-4o-mini` to true, and creates `ai_attachments` exactly as the spec database section (check `kind`, size, timestamps, `(user_id, expires_at)` index). `000006_ai_attachments.down.sql` drops `ai_attachments`, then drops the column.

Update `modelColumns` and `scanModel` to select/scan `supports_vision`. Add `SupportsVision bool json:"supports_vision"` to `Model`. Update `newBillingFixture` insert to include `supports_vision, true`. Add `ai_attachments` to `storetest.Reset` truncate list.

- [ ] **Step 4: Verify passes**

Run: `cd api && make migrate-up && go test ./... && go test -tags integration ./internal/ai -run TestListActiveModelsIncludesVisionFlag -v`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/migrations/000006_ai_attachments.* api/internal/ai/types.go api/internal/ai/store.go api/internal/ai/billing_integration_test.go api/internal/ai/models_integration_test.go api/internal/store/storetest/lock.go docs/superpowers/specs/2026-12-22-ai-chat-attachments-modes-design.md docs/superpowers/plans/2026-12-22-ai-chat-attachments-modes.md
git commit -m "feat(api): add attachment schema and model vision flag"
```

---

### Task 2: Attachment types, validation, classification, and PDF extraction

**Files:**
- Modify: `api/go.mod`, `api/go.sum`, `api/internal/ai/types.go`, `api/internal/ai/validate.go`
- Create: `api/internal/ai/attachments.go`
- Test: `api/internal/ai/validate_test.go`, `api/internal/ai/attachments_test.go`

**Interfaces:**
- Produces constants: `AttachmentKindText = "text"`, `AttachmentKindPDF = "pdf"`, `AttachmentKindImage = "image"`, `AttachmentTTL = 15 * time.Minute`, `MaxAttachmentBytes = 5 << 20`, `MaxAttachmentsPerMessage = 3`, `ImagePromptTokens = 256`.
- Produces `type Attachment struct { ID uuid.UUID; UserID uuid.UUID; Filename string; MimeType string; Kind string; SizeBytes int; Content []byte; TextContent string; CreatedAt time.Time; ExpiresAt time.Time }` and `type ImagePart struct { MimeType string; Data []byte }` in `types.go`.
- Extends `ChatInput` with `Attachments []string json:"attachments,omitempty"` and `ReasoningEffort *string json:"reasoning_effort,omitempty"`.
- Extends `ChatRequest` with `ReasoningEffort *string` and `Images []ImagePart`.
- Produces `ValidateAttachmentFilename(raw string) string`, `ClassifyAttachment(data []byte) (kind, mimeType, text string, err error)` in `attachments.go`. Errors are `*ValidationError` with `CodeInvalidRequest`, field `file`.
- `ValidateChatInput` enforces: max 3 unique valid UUID attachments, only allowed with final `user` message, blank final user content allowed only when attachments exist, and `reasoning_effort` only `none|low|medium|high` when non-nil.

- [ ] **Step 1: Write failing unit tests**

In `validate_test.go` add cases: valid attachments + `reasoning_effort: "low"`; blank last user content with attachments accepted; blank last user without attachments still rejected; reject 4 attachments, invalid UUID, duplicate ID, attachments when final role is assistant, invalid/empty `reasoning_effort`.

In `attachments_test.go` add `TestClassifyAttachmentText`, `TestClassifyAttachmentImages` (PNG/JPEG/WebP/GIF magic bytes), `TestClassifyAttachmentPDF` (minimal valid PDF with text `Halo PDF`), `TestClassifyAttachmentRejectsTextlessPDF` (valid PDF with empty content stream → field error `PDF tidak memiliki teks yang dapat dibaca`), `TestClassifyAttachmentRejectsCorruptUnsupportedEmptyAndOversize` (corrupt PDF → `PDF rusak atau terenkripsi`; NUL binary → `tipe file tidak didukung`; empty → `file kosong`; 5 MB + 1 → `ukuran file maksimal 5 MB`), and `TestValidateAttachmentFilename` (path stripped, blank → `lampiran`, >255 runes truncated).

- [ ] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/ai -run 'TestValidateChatInput|TestClassifyAttachment|TestValidateAttachmentFilename' -v`  
Expected: FAIL/compile errors for missing fields/functions.

- [ ] **Step 3: Implement types, validation, and extraction**

Add dependency with `cd api && go get github.com/ledongthuc/pdf@latest && go mod tidy`. Implement classification magic checks before UTF-8 text detection; text kind uses `text/plain`; PDF uses `extractPDFText` with `pdf.NewReader(bytes.NewReader(data), int64(len(data)))` and `GetPlainText`, rejecting read errors and blank extracted text. Reject UTF-8 with NUL or disallowed control bytes.

- [ ] **Step 4: Verify passes**

Run: `cd api && go test ./internal/ai -v`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/go.mod api/go.sum api/internal/ai/types.go api/internal/ai/validate.go api/internal/ai/validate_test.go api/internal/ai/attachments.go api/internal/ai/attachments_test.go
git commit -m "feat(api): classify and extract chat attachments"
```

---

### Task 3: Attachment persistence, expiry sweep, and console endpoints

**Files:**
- Modify: `api/internal/ai/attachments.go`, `api/internal/ai/sweeper.go`, `api/internal/httpapi/handlers/ai.go`, `api/internal/httpapi/router.go`, `api/openapi.yaml`
- Test: `api/internal/ai/attachments_integration_test.go`, `api/internal/httpapi/handlers/ai_test.go`

**Interfaces:**
- Produces on `*ai.Service`:
  - `UploadAttachment(ctx context.Context, userID uuid.UUID, filename string, data []byte) (Attachment, error)`
  - `DeleteAttachment(ctx context.Context, userID, attachmentID uuid.UUID) error`
- Extends handler `AIService` with those two methods.
- Produces routes `POST /api/v1/ai/attachments` and `DELETE /api/v1/ai/attachments/{id}` under session auth.
- Upload response `201` data: `{id, filename, mime_type, kind, size_bytes, expires_at}`. Delete response `200` data: `{id, deleted: true}`.
- `SweepExpired` deletes rows from `ai_attachments` where `expires_at <= now()` while keeping its hold-count return value.

- [ ] **Step 1: Write failing tests**

Integration tests in `attachments_integration_test.go`:
- `TestAttachmentUploadPersistsAndDeletes`: upload UTF-8 text and PNG image; assert returned kind/MIME/size/expiry ~15 min, DB stores extracted text or image bytes, filename basename sanitized; delete removes row; deleting unknown or another user's ID returns `ai.ErrNotFound`.
- `TestAttachmentExpiryIsLazyAndSwept`: upload two files, set one `expires_at` in past; `DeleteAttachment` on expired returns `ai.ErrNotFound`; `SweepExpired` returns 0 holds and DB count shows expired row removed, fresh row retained.

Handler tests in `ai_test.go` add fields/methods to `fakeAIService` and:
- `TestAIAttachmentUploadAndDelete`: multipart field `file` returns 201 envelope with snake_case fields; delete returns `{id, deleted: true}`; missing file and >5 MB return 422; service `ErrNotFound` maps 404.
- Extend session test to cover attachment route requiring 401.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/httpapi/handlers -run TestAIAttachment -v`  
Expected: FAIL/compile errors.

- [ ] **Step 3: Implement persistence, handlers, routes, and OpenAPI**

`UploadAttachment` validates size/classification, sanitizes filename, inserts with `expires_at = now() + interval '15 minutes'`, stores `content` only for images and `text_content` for text/PDF. `DeleteAttachment` executes `DELETE ... WHERE id=$1 AND user_id=$2 AND expires_at > now()`, returning `ErrNotFound` when zero rows.

Handler reads multipart via `http.MaxBytesReader` capped at `ai.MaxAttachmentBytes + 64<<10`; maps missing/oversized/malformed file constraints to `*ai.ValidationError` field `file` (422) and multipart syntax errors to 400. Use `attachmentJSON` helper. Register routes in `router.go` and document both paths plus `Attachment` schema in `api/openapi.yaml`.

Update `SweepExpired` to delete expired attachments before returning hold count.

- [ ] **Step 4: Verify passes**

Run: `cd api && go test ./... && go test -tags integration ./internal/ai -run 'TestAttachment' -v`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/ai/attachments.go api/internal/ai/sweeper.go api/internal/ai/attachments_integration_test.go api/internal/httpapi/handlers/ai.go api/internal/httpapi/handlers/ai_test.go api/internal/httpapi/router.go api/openapi.yaml
git commit -m "feat(api): store and serve temporary AI attachments"
```

---

### Task 4: Chat attachment injection, vision validation, reasoning effort, and gateway rejection

**Files:**
- Modify: `api/internal/ai/attachments.go`, `api/internal/ai/chat.go`, `api/openapi.yaml`
- Test: `api/internal/ai/attachments_test.go`, `api/internal/ai/attachments_integration_test.go`, `api/internal/httpapi/handlers/ai_test.go`, `api/internal/httpapi/handlers/gateway_test.go`

**Interfaces:**
- Produces unexported helpers in `attachments.go`:
  - `resolveAttachments(ctx context.Context, userID uuid.UUID, ids []string) ([]Attachment, error)`
  - `applyAttachments(messages []ChatMessage, attachments []Attachment) ([]ChatMessage, []ImagePart)`
- `Chat` rejects gateway `attachments` with `ValidationError{Code: CodeUnsupportedParameter}` before model lookup/reserve.
- `Chat` resolves owned unexpired attachments before reserve; missing/foreign/expired → 422 field `attachments`; image with `!model.SupportsVision` → 422 `CodeUnsupportedParameter`; no hold created on failure.
- Provider request receives enriched messages, images, and `ReasoningEffort`. Attachments are not deleted after chat success/failure.

- [ ] **Step 1: Write failing tests**

Unit test `TestApplyAttachmentsInjectsTextBlocksAndImages` in `attachments_test.go`: text/PDF blocks append `Lampiran: <filename>\n<text>`; image becomes `ImagePart`; blank user content with image becomes `Lampiran: <filename>`.

Integration tests in `attachments_integration_test.go`:
- `TestPlaygroundChatWithTextPDFAndMode`: upload text + PDF; provider captures request; last user content contains both labeled blocks; `ReasoningEffort == "high"`; result settles; attachment rows still exist.
- `TestPlaygroundChatWithImageOnVisionModel`: provider captures one `ImagePart` with PNG MIME/bytes; attachment row remains after success and after provider failure.
- `TestPlaygroundChatAttachmentOnlyMessage`: last message content `""` plus uploaded text attachment succeeds and provider sees non-empty labeled content.
- `TestPlaygroundChatRejectsImageOnNonVisionModel`: set `supports_vision=false`; returns `ValidationError` code `unsupported_parameter`, provider not called, `ai_usage` row count 0.
- `TestPlaygroundChatRejectsMissingForeignAndExpiredAttachment`: foreign/expired/unknown IDs return validation field `attachments`; no provider call or usage row.
- `TestGatewayChatRejectsAttachmentsAcceptsReasoning`: gateway attachments rejected code `unsupported_parameter`; without attachments, reasoning effort forwarded.

Handler tests: fake-service `TestAIPlaygroundPassesAttachmentsAndReasoningEffort` asserts JSON decode passes `Attachments` and `ReasoningEffort`; gateway fake returning `ValidationError{Code: CodeUnsupportedParameter}` maps to 400 OpenAI error with `code: "unsupported_parameter"`.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/ai ./internal/httpapi/handlers -run 'TestApplyAttachments|TestPlaygroundChat|TestGatewayChat|TestAIPlaygroundPasses' -v`  
Expected: FAIL.

- [ ] **Step 3: Implement enrichment and validation**

Load attachments by ID with `WHERE id=$1 AND user_id=$2 AND expires_at > now()`, preserving request order; reject RowsAffected/scan not found as validation error. Clone message slice before injecting text blocks. Compose image-only label when content is blank. Check vision support after resolving attachments and before `Reserve`. Pass `ReasoningEffort` and `Images` into `ChatRequest`. Update OpenAPI `AIModel` schema with `supports_vision`, `ChatInput` schema (`attachments`, `reasoning_effort`, blank content rule), and gateway description.

- [ ] **Step 4: Verify passes**

Run: `cd api && go test ./... && go test -tags integration ./internal/ai -run 'TestPlaygroundChat|TestGatewayChat' -v`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/ai/attachments.go api/internal/ai/chat.go api/internal/ai/attachments_test.go api/internal/ai/attachments_integration_test.go api/internal/httpapi/handlers/ai_test.go api/internal/httpapi/handlers/gateway_test.go api/openapi.yaml
git commit -m "feat(api): send attachments and modes to chat providers"
```

---

### Task 5: Provider payloads for images and reasoning effort

**Files:**
- Modify: `api/internal/ai/sumopod.go`, `api/internal/ai/fake.go`
- Test: `api/internal/ai/sumopod_test.go`, `api/internal/ai/fake_test.go`

**Interfaces:**
- Sumopod request includes `reasoning_effort,omitempty`.
- With `req.Images` non-empty, the final user message is encoded as content parts: one `{type:"text", text:<message>}` then one `{type:"image_url", image_url:{url:"data:<mime>;base64,<bytes>"}}` per image. Other messages remain string content; no images keeps string content.
- `FakeProvider.Chat` adds `ImagePromptTokens` (256) per image to prompt tokens and enforces context window with that total; ignores reasoning effort.

- [ ] **Step 1: Write failing tests**

In `sumopod_test.go`:
- `TestSumopodProviderSendsReasoningEffortAndImageParts`: httptest server decodes body; assert `reasoning_effort == "high"`, system message content is string, `messages[1].content` is array with text part and `image_url` data URI matching MIME/base64.
- Extend `TestSumopodProviderOmitsUnsetOptionalFields` to assert `reasoning_effort` omitted when nil and content remains string when no images.

In `fake_test.go`:
- `TestFakeProviderCountsImagesAsPromptTokens`: one image adds 256 prompt tokens; two images add 512; content remains deterministic.
- `TestFakeProviderImageCountsTowardContextLength`: model window smaller than word count + 256 returns `ErrContextLength`.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd api && go test ./internal/ai -run 'TestSumopodProvider|TestFakeProvider' -v`  
Expected: FAIL because payload lacks new fields/parts.

- [ ] **Step 3: Implement provider changes**

Introduce `sumopodMessage` with `Content any` and content-part structs in `sumopod.go`; build `messages` and inject parts into last user message when `len(req.Images)>0`. Add `ReasoningEffort *string` to `sumopodRequest`. In `fake.go`, add image token count to `promptTokens` before context check.

- [ ] **Step 4: Verify passes**

Run: `cd api && go test ./...`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/ai/sumopod.go api/internal/ai/sumopod_test.go api/internal/ai/fake.go api/internal/ai/fake_test.go
git commit -m "feat(api): forward image and reasoning payloads to providers"
```

---

### Task 6: Frontend wire types, multipart API client, and attachment service

**Files:**
- Modify: `web/src/lib/api-client.ts`, `web/src/features/ai/api/types.ts`, `web/src/features/ai/api/service.ts`, `web/src/features/ai/api/queries.ts`
- Modify model/test fixtures for new `supports_vision`: `web/src/features/ai/api/service.test.ts`, `web/src/features/ai/components/ai-chat.test.tsx`, `web/src/features/ai/components/model-table.test.tsx`, `web/src/routes/pages/ai/chat.test.tsx`
- Test: `web/src/lib/api-client.test.ts`, `web/src/features/ai/api/service.test.ts`

**Interfaces:**
- `AIModel` adds `supports_vision: boolean`.
- `Attachment = { id: string; filename: string; mime_type: string; kind: 'text'|'pdf'|'image'; size_bytes: number; expires_at: string }`.
- `ReasoningMode = 'auto'|'none'|'low'|'medium'|'high'`; `ChatInput` adds `attachments?: string[]` and `reasoning_effort?: Exclude<ReasoningMode,'auto'>`.
- `apiClient.postForm<T>(path: string, form: FormData): Promise<ApiEnvelope<T>>` sends `POST`, `credentials: 'include'`, no manual `Content-Type`, and shares envelope/401/error handling.
- `aiService.uploadAttachment(file: File): Promise<Attachment>` posts `FormData` field `file`; `aiService.deleteAttachment(id: string): Promise<void>` calls `DELETE /ai/attachments/{id}`.
- `aiMutations.uploadAttachment()` and `aiMutations.deleteAttachment()` wrap those service calls.

- [ ] **Step 1: Write failing tests**

`api-client.test.ts`: `postForm` sends FormData with credentials, no headers, parses envelope, maps 422 fields, and shares once-per-batch 401 notification. `service.test.ts`: upload posts FormData containing `file` to `/ai/attachments` and returns mapped attachment; delete uses DELETE to `/ai/attachments/att-1`; API errors propagate.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd web && bun test src/lib/api-client.test.ts src/features/ai/api/service.test.ts`  
Expected: FAIL/typecheck errors.

- [ ] **Step 3: Implement types, client helper, service, mutations**

Refactor response/error parsing in `api-client.ts` into shared private helper; add `postForm` without setting JSON content-type. Add types and service/mutation methods. Update every test model fixture with `supports_vision` (`gpt-4o-mini: true`, `qwen3.7-flash: false` or appropriate fixture values).

- [ ] **Step 4: Verify passes**

Run: `cd web && bun test src/lib/api-client.test.ts src/features/ai/api/service.test.ts && bun run typecheck`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add web/src/lib/api-client.ts web/src/lib/api-client.test.ts web/src/features/ai/api/types.ts web/src/features/ai/api/service.ts web/src/features/ai/api/service.test.ts web/src/features/ai/api/queries.ts web/src/features/ai/components/ai-chat.test.tsx web/src/features/ai/components/model-table.test.tsx web/src/routes/pages/ai/chat.test.tsx
git commit -m "feat(web): add attachment API client and types"
```

---

### Task 7: Composer toolbar, attachment flow, modes, and conversation metadata

**Files:**
- Modify: `web/src/components/chat/composer.tsx`, `web/src/components/chat/conversation.tsx`, `web/src/features/ai/components/ai-chat.tsx`, `web/src/routes/pages/ai/chat.tsx`, `README.md`
- Test: `web/src/features/ai/components/ai-chat.test.tsx`, `web/src/routes/pages/ai/chat.test.tsx`

**Interfaces:**
- `AIChatProps` adds:
  - `onUploadAttachment: (file: File) => Promise<Attachment>`
  - `onDeleteAttachment: (id: string) => Promise<void>`
- `AIChatPage` wires mutation `mutateAsync` to those props.
- `Composer` props add `models`, `selectedModelId`, `onModelChange`, `mode`, `onModeChange`, `attachments`, `attachmentNotice`, `onAddFiles`, `onRemoveAttachment`.
- `DraftAttachment = { localId: string; filename: string; mime_type: string; kind: Attachment['kind']; size_bytes: number; status: 'uploading'|'done'|'error'; error?: string; attachment?: Attachment; previewUrl?: string }`.
- `Turn` adds `attachments?: Attachment[]`; user bubble renders attachment metadata chips.
- Mode labels: `Auto`, `Tanpa berpikir`, `Low`, `Medium`, `High`; map `auto` to omitted field, other values to same string. Model picker moves from header into composer bottom-left toolbar; header retains only mobile history/new-chat controls.
- `ChatInput` sent with `attachments` only when non-empty and `reasoning_effort` only when mode not `auto`.
- Upload limits: max 3, max 5 MB; image rejected for non-vision selected model; switching to non-vision with image chips shows `Model ini tidak mendukung gambar.` and disables send; attachment-only message allowed when at least one `done` chip; error/UPLOADING state disables send; send failure restores draft and keeps chips; success/newChat clears chips and revokes object URLs; remove of local failed/uploading chip does not call delete.

- [ ] **Step 1: Write failing UI tests**

In `ai-chat.test.tsx` add/update:
- `keeps model picker and mode picker in the composer toolbar`: model button is not inside `header`; choosing `High` makes send input include `reasoning_effort: 'high'`; default Auto omits `reasoning_effort`.
- `uploads files and sends attachment ids`: `user.upload` hidden file input labeled `Pilih file lampiran`; pending upload disables send; resolved upload shows chip and filename; send input includes `attachments: ['att-1']`; removing calls `onDeleteAttachment('att-1')`.
- `disables send on upload error and keeps chip until removed`: reject upload; error chip shown; remove does not call delete; send disabled until removed.
- `allows sending an attachment-only message`: done chip, empty draft, send enabled; `onSend` receives messages `[{role:'user', content:''}]` and attachment ID.
- `rejects images for non-vision models and warns on switch`: qwen (`supports_vision:false`) chooses PNG → `onUploadAttachment` not called and warning shown; also upload PNG on vision model then switch to qwen → warning shown and send disabled.
- `renders turn attachment metadata and reuses ids for regenerate and edit`: sent turn displays filename; regenerate sends same attachment ID; edit restores chip/draft and resending uses same ID.
- `new chat clears attachments and revokes previews`: mock `URL.createObjectURL`/`revokeObjectURL`; after new chat chips gone and revoked.

In `web/src/routes/pages/ai/chat.test.tsx`: extend fetch mock with `POST /ai/attachments` (assert FormData `file`) and `DELETE /ai/attachments/att-1`; upload file, send message, assert `/ai/playground/chat` body includes attachment ID; click remove chip and assert DELETE called.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd web && bun test src/features/ai/components/ai-chat.test.tsx src/routes/pages/ai/chat.test.tsx`  
Expected: FAIL/typecheck errors for missing props/UI.

- [ ] **Step 3: Implement composer/chat/page changes**

Move model dropdown JSX into `composer.tsx`; add mode dropdown and paperclip hidden file input. Add attachment chip bar using `Attachment`, `AttachmentGroup`, `AttachmentMedia`, `AttachmentContent`, `AttachmentTitle`, `AttachmentDescription`, `AttachmentActions`, `AttachmentAction` from `@/components/ui/attachment` with remove button labels `Hapus lampiran <filename>`. Create object URLs defensively for image previews and revoke on cleanup. Show mode/model controls in bottom toolbar; send button right. Render turn attachment chips in `conversation.tsx`. In `ai-chat.tsx`, own draft attachment state/upload orchestration, model/mode state, vision checks, send/edit/regenerate/newChat updates. Update `README.md` AI chat feature lines to mention attachments, modes, and TTL limits. Preserve existing uncommitted chat folder move.

- [ ] **Step 4: Verify passes**

Run: `cd web && bun run typecheck && bun test && bun run build`  
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add -A web/src/components/chat web/src/components/chat-03
git add web/src/features/ai/components/ai-chat.tsx web/src/features/ai/components/ai-chat.test.tsx web/src/routes/pages/ai/chat.tsx web/src/routes/pages/ai/chat.test.tsx README.md
git commit -m "feat(web): add attachment composer, AI modes, and toolbar"
```

---

## Final Verification

- [ ] Run `cd api && go vet ./... && go test ./...`
- [ ] Run integration tests with migrations applied: `cd api && make migrate-up && go test -tags integration ./...`
- [ ] Run `cd web && bun run typecheck && bun test && bun run build`
- [ ] Check `git status --short` is clean and `git log --oneline -8` shows task commits on `main`.
