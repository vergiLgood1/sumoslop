//go:build integration

package ai_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/ai"
	"sumoslop/api/internal/audit"
	"sumoslop/api/internal/store"
)

type providerFunc func(context.Context, ai.ChatRequest) (ai.ChatResponse, error)

func (f providerFunc) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	return f(ctx, req)
}

func newChatFixture(t *testing.T, balance int64, p ai.Provider) (*ai.Service, *store.Pool, uuid.UUID, ai.Model) {
	t.Helper()
	_, pool, userID, model := newBillingFixture(t, balance)
	svc := ai.NewService(pool, p, audit.NewService(pool))
	return svc, pool, userID, model
}

func chatInput() ai.ChatInput {
	return ai.ChatInput{
		Model:    "test-model",
		Messages: []ai.ChatMessage{{Role: "user", Content: "halo"}},
	}
}

func TestChatSuccessSettlesAndReturnsPublicModel(t *testing.T) {
	var seenModel string
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		seenModel = req.Model
		return ai.ChatResponse{Content: "jawaban", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, model := newChatFixture(t, 5000, p)
	ctx := context.Background()

	result, err := svc.PlaygroundChat(ctx, userID, chatInput())
	if err != nil {
		t.Fatal(err)
	}
	if seenModel != model.UpstreamModel {
		t.Fatalf("upstream model=%q", seenModel)
	}
	if result.Model != model.ID || result.Content != "jawaban" || result.FinishReason != "stop" ||
		result.PromptTokens != 100 || result.CompletionTokens != 50 || result.Cost != 200 {
		t.Fatalf("result=%+v", result)
	}
	if result.ID == uuid.Nil || result.Created.Location() != time.UTC {
		t.Fatalf("id=%s created=%v", result.ID, result.Created)
	}
	if got := walletBalance(t, pool, userID); got != 4800 {
		t.Fatalf("balance=%d", got)
	}
	var channel string
	var keyID *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT channel, api_key_id FROM ai_usage WHERE id = $1`, result.ID).
		Scan(&channel, &keyID); err != nil {
		t.Fatal(err)
	}
	if channel != ai.ChannelPlayground || keyID != nil {
		t.Fatalf("channel=%q key=%v", channel, keyID)
	}
}

func TestChatGatewayRecordsKeyAndIdempotencyReplay(t *testing.T) {
	var calls atomic.Int32
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		calls.Add(1)
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx := context.Background()
	key, err := svc.CreateKey(ctx, userID, "prod")
	if err != nil {
		t.Fatal(err)
	}

	first, err := svc.GatewayChat(ctx, key.APIKey, chatInput(), "retry-key")
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls=%d", calls.Load())
	}
	if _, err := svc.GatewayChat(ctx, key.APIKey, chatInput(), "retry-key"); !errors.Is(err, ai.ErrIdempotencyReused) {
		t.Fatalf("replay err=%v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("replay called provider: calls=%d", calls.Load())
	}
	if got := walletBalance(t, pool, userID); got != 4800 {
		t.Fatalf("balance=%d", got)
	}
	var channel string
	var keyID *uuid.UUID
	var lastUsed *time.Time
	if err := pool.QueryRow(ctx, `SELECT channel, api_key_id FROM ai_usage WHERE id = $1`, first.ID).
		Scan(&channel, &keyID); err != nil {
		t.Fatal(err)
	}
	if channel != ai.ChannelAPI || keyID == nil || *keyID != key.ID {
		t.Fatalf("channel=%q key=%v", channel, keyID)
	}
	if err := pool.QueryRow(ctx, `SELECT last_used_at FROM ai_api_keys WHERE id = $1`, key.ID).Scan(&lastUsed); err != nil {
		t.Fatal(err)
	}
	if lastUsed == nil {
		t.Fatal("last_used_at not updated")
	}
}

func TestChatInsufficientBalanceSkipsProvider(t *testing.T) {
	var calls atomic.Int32
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		calls.Add(1)
		return ai.ChatResponse{}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 100, p)
	_, err := svc.PlaygroundChat(context.Background(), userID, chatInput())
	if !errors.Is(err, ai.ErrInsufficientBalance) {
		t.Fatalf("err=%v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("provider called %d times", calls.Load())
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM ai_usage`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("usage rows=%d", count)
	}
}

func TestChatUnknownOrInactiveModel(t *testing.T) {
	svc, pool, userID, _ := newChatFixture(t, 5000, ai.NewFakeProvider())
	ctx := context.Background()
	in := chatInput()
	in.Model = "missing"
	if _, err := svc.PlaygroundChat(ctx, userID, in); !errors.Is(err, ai.ErrModelNotFound) {
		t.Fatalf("missing err=%v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ai_models SET is_active = false WHERE id = 'test-model'`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PlaygroundChat(ctx, userID, chatInput()); !errors.Is(err, ai.ErrModelNotFound) {
		t.Fatalf("inactive err=%v", err)
	}
}

func TestChatProviderFailureReleasesHold(t *testing.T) {
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{}, ai.ErrUpstream
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	_, err := svc.PlaygroundChat(context.Background(), userID, chatInput())
	if !errors.Is(err, ai.ErrUpstream) {
		t.Fatalf("err=%v", err)
	}
	if got := walletBalance(t, pool, userID); got != 5000 {
		t.Fatalf("balance=%d", got)
	}
	var status, code string
	var cost int64
	if err := pool.QueryRow(context.Background(), `SELECT status, COALESCE(failure_code,''), cost FROM ai_usage`).
		Scan(&status, &code, &cost); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureUpstream || cost != 0 {
		t.Fatalf("status=%q code=%q cost=%d", status, code, cost)
	}
	available, _, err := svc.AvailableBalance(context.Background(), userID)
	if err != nil || available != 5000 {
		t.Fatalf("available=%d err=%v", available, err)
	}
}

func TestChatContextLengthFailureReleasesHold(t *testing.T) {
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{}, ai.ErrContextLength
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	_, err := svc.PlaygroundChat(context.Background(), userID, chatInput())
	if !errors.Is(err, ai.ErrContextLength) {
		t.Fatalf("err=%v", err)
	}
	var status, code string
	if err := pool.QueryRow(context.Background(), `SELECT status, COALESCE(failure_code,'') FROM ai_usage`).
		Scan(&status, &code); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureContextLength {
		t.Fatalf("status=%q code=%q", status, code)
	}
	if got := walletBalance(t, pool, userID); got != 5000 {
		t.Fatalf("balance=%d", got)
	}
}

func TestChatInvalidProviderUsageMapsUpstream(t *testing.T) {
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		return ai.ChatResponse{Content: "ok", FinishReason: "stop", PromptTokens: 1001, CompletionTokens: 1}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	_, err := svc.PlaygroundChat(context.Background(), userID, chatInput())
	if !errors.Is(err, ai.ErrUpstream) {
		t.Fatalf("err=%v", err)
	}
	var status, code string
	if err := pool.QueryRow(context.Background(), `SELECT status, COALESCE(failure_code,'') FROM ai_usage`).
		Scan(&status, &code); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureInvalidUsage {
		t.Fatalf("status=%q code=%q", status, code)
	}
	if got := walletBalance(t, pool, userID); got != 5000 {
		t.Fatalf("balance=%d", got)
	}
}

func TestChatSettlesAfterContextCancel(t *testing.T) {
	started := make(chan struct{})
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		close(started)
		<-ctx.Done()
		// Simulate a provider returning a valid completion as the request is canceled.
		return ai.ChatResponse{Content: "telat", FinishReason: "stop", PromptTokens: 100, CompletionTokens: 50}, nil
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx, cancel := context.WithCancel(context.Background())
	type outcome struct {
		res ai.ChatResult
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		res, err := svc.PlaygroundChat(ctx, userID, chatInput())
		done <- outcome{res, err}
	}()
	<-started
	cancel()
	got := <-done
	if got.err != nil {
		t.Fatalf("settlement failed after cancel: %v", got.err)
	}
	if got.res.Cost != 200 || got.res.Content != "telat" {
		t.Fatalf("result=%+v", got.res)
	}
	if balance := walletBalance(t, pool, userID); balance != 4800 {
		t.Fatalf("balance=%d", balance)
	}
	var status string
	if err := pool.QueryRow(context.Background(), `SELECT status FROM ai_usage`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusSucceeded {
		t.Fatalf("status=%q", status)
	}
}

func TestChatFailurePersistsAfterContextCancel(t *testing.T) {
	started := make(chan struct{})
	p := providerFunc(func(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
		close(started)
		<-ctx.Done()
		return ai.ChatResponse{}, ai.ErrUpstream
	})
	svc, pool, userID, _ := newChatFixture(t, 5000, p)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := svc.PlaygroundChat(ctx, userID, chatInput())
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, ai.ErrUpstream) {
		t.Fatalf("err=%v", err)
	}
	var status, code string
	if err := pool.QueryRow(context.Background(), `SELECT status, COALESCE(failure_code,'') FROM ai_usage`).
		Scan(&status, &code); err != nil {
		t.Fatal(err)
	}
	if status != ai.StatusFailed || code != ai.FailureUpstream {
		t.Fatalf("status=%q code=%q", status, code)
	}
}

func TestChatValidationStreamRejectedBeforeReserve(t *testing.T) {
	svc, pool, userID, _ := newChatFixture(t, 5000, ai.NewFakeProvider())
	in := chatInput()
	stream := true
	in.Stream = &stream
	_, err := svc.PlaygroundChat(context.Background(), userID, in)
	var ve *ai.ValidationError
	if !errors.As(err, &ve) || ve.Code != ai.CodeUnsupportedParameter {
		t.Fatalf("err=%v", err)
	}
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM ai_usage`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("usage rows=%d", count)
	}
}
