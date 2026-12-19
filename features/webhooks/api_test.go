package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testSecret = "my-secret-key"

const messageBody = `{"id":"evt_1","event":"message","session":"default","engine":"WEBJS","timestamp":1700000000000,` +
	`"payload":{"id":{"_serialized":"false_chat_msg"},"body":"Oi","from":"chat@lid"}}`

func TestSignedMessageDeduplicatesBySessionAndMessageID(t *testing.T) {
	calls := 0
	handler := newTestHandler(t, func(_ context.Context, event MessageEvent) error {
		calls++
		if event.Message.ID == "" || event.Message.Body != "Oi" || event.Message.From != "chat@lid" {
			t.Errorf("unexpected event: %+v", event)
		}

		return nil
	})

	for _, requestID := range []string{"first-delivery", "second-delivery"} {
		req := signedRequest(messageBody)
		req.Header.Set("X-Webhook-Request-Id", requestID)
		checkResponse(t, handler, req, http.StatusNoContent)
	}

	checkResponse(t, handler, signedRequest(strings.Replace(messageBody, "evt_1", "evt_2", 1)), http.StatusNoContent)
	if calls != 1 {
		t.Fatalf("callback ran %d times, want once for repeated message", calls)
	}

	checkResponse(
		t,
		handler,
		signedRequest(strings.Replace(messageBody, "false_chat_msg", "another_msg", 1)),
		http.StatusNoContent,
	)
	checkResponse(
		t,
		handler,
		signedRequest(strings.Replace(messageBody, "default", "another_session", 1)),
		http.StatusNoContent,
	)

	if calls != 3 {
		t.Fatalf("callback ran %d times, want once per distinct session and message pair", calls)
	}
}

func TestRejectsInvalidRequests(t *testing.T) {
	handler := newTestHandler(t, func(context.Context, MessageEvent) error {
		t.Error("unexpected callback")
		return nil
	})

	tampered := signedRequest(messageBody)
	tampered.Body = http.NoBody
	checkResponse(t, handler, tampered, http.StatusUnauthorized)

	algorithm := signedRequest(messageBody)
	algorithm.Header.Set("X-Webhook-Hmac-Algorithm", "sha256")
	checkResponse(t, handler, algorithm, http.StatusUnauthorized)

	unsigned := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(messageBody))
	checkResponse(t, handler, unsigned, http.StatusUnauthorized)
	checkResponse(t, handler, signedRequest(`{"event":"message"}`), http.StatusBadRequest)
	checkResponse(
		t,
		handler,
		signedRequest(`{"event":"session.status","payload":{"status":"WORKING"}}`),
		http.StatusNoContent,
	)

	method := httptest.NewRequest(http.MethodGet, "/", nil)
	checkResponse(t, handler, method, http.StatusMethodNotAllowed)
}

func TestRetriesAfterCallbackFailure(t *testing.T) {
	calls := 0
	handler := newTestHandler(t, func(context.Context, MessageEvent) error {
		calls++
		if calls == 1 {
			return errors.New("temporary failure")
		}

		return nil
	})

	checkResponse(t, handler, signedRequest(messageBody), http.StatusServiceUnavailable)
	checkResponse(t, handler, signedRequest(messageBody), http.StatusNoContent)
	checkResponse(t, handler, signedRequest(messageBody), http.StatusNoContent)
	if calls != 2 {
		t.Fatalf("callback ran %d times, want 2", calls)
	}
}

func TestConcurrentDeliveryRetriesWhileProcessing(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	handler := newTestHandler(t, func(context.Context, MessageEvent) error {
		close(started)
		<-release

		return nil
	})

	first := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(first, signedRequest(messageBody))
	}()

	<-started
	checkResponse(t, handler, signedRequest(messageBody), http.StatusServiceUnavailable)
	close(release)
	<-done

	if first.Code != http.StatusNoContent {
		t.Fatalf("first delivery status = %d", first.Code)
	}

	checkResponse(t, handler, signedRequest(messageBody), http.StatusNoContent)
}

func TestLimitAndDocumentedSignature(t *testing.T) {
	handler, err := NewHandler(Options{
		Secret: testSecret, MaxBodyBytes: 60,
		OnMessage: func(context.Context, MessageEvent) error {
			t.Error("unexpected callback")
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	checkResponse(t, handler, signedRequest(messageBody), http.StatusRequestEntityTooLarge)

	req := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(`{"event":"message","session":"default","engine":"WEBJS"}`),
	)
	req.Header.Set("X-Webhook-Hmac-Algorithm", "sha512")
	req.Header.Set(
		"X-Webhook-Hmac",
		"208f8a55dde9e05519e898b10b89bf0d0b3b0fdf11fdbf09b6b90476301b98d8097c462b2b17a6ce93b6b47a136cf2e78a33a63f6752c2c1631777076153fa89",
	)
	checkResponse(t, handler, req, http.StatusBadRequest)
}

func TestMemoryDeduplicationExpires(t *testing.T) {
	store := NewMemoryDeduplicator(time.Hour)
	key := MessageKey{Session: "default", ID: "expired"}
	store.messages[key] = time.Now().Add(-time.Minute)
	called := false
	err := store.Do(context.Background(), key, func() error {
		called = true
		return nil
	})
	if err != nil || !called {
		t.Fatalf("expired event was not processed: %v", err)
	}
}

func newTestHandler(t *testing.T, callback func(context.Context, MessageEvent) error) http.Handler {
	t.Helper()
	handler, err := NewHandler(Options{Secret: testSecret, OnMessage: callback})
	if err != nil {
		t.Fatal(err)
	}

	return handler
}

func signedRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	mac := hmac.New(sha512.New, []byte(testSecret))
	_, _ = mac.Write([]byte(body))
	req.Header.Set("X-Webhook-Hmac-Algorithm", "sha512")
	req.Header.Set("X-Webhook-Hmac", hex.EncodeToString(mac.Sum(nil)))

	return req
}

func checkResponse(t *testing.T, handler http.Handler, req *http.Request, want int) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Errorf("status = %d, want %d (body %q)", rec.Code, want, rec.Body)
	}
}
