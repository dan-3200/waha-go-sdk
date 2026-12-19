package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultMaxBodyBytes = 1 << 20

type handler struct {
	secret       []byte
	onMessage    func(context.Context, MessageEvent) error
	deduplicator Deduplicator
	maxBodyBytes int64
}

// NewHandler receives signed WAHA message events as an http.Handler.
func NewHandler(opts Options) (http.Handler, error) {
	if strings.TrimSpace(opts.Secret) == "" {
		return nil, errors.New("waha webhooks: HMAC secret is required")
	}

	if opts.OnMessage == nil {
		return nil, errors.New("waha webhooks: message callback is required")
	}

	if opts.MaxBodyBytes < 0 {
		return nil, errors.New("waha webhooks: body limit must be nonnegative")
	}

	if opts.Deduplicator == nil {
		opts.Deduplicator = NewMemoryDeduplicator(24 * time.Hour)
	}

	if opts.MaxBodyBytes == 0 {
		opts.MaxBodyBytes = defaultMaxBodyBytes
	}

	return &handler{
		secret:       []byte(opts.Secret),
		onMessage:    opts.OnMessage,
		deduplicator: opts.Deduplicator,
		maxBodyBytes: opts.MaxBodyBytes,
	}, nil
}

// ServeHTTP validates the incoming WAHA webhook and dispatches supported message events.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.maxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			http.Error(w, "webhook body too large", http.StatusRequestEntityTooLarge)

			return
		}

		http.Error(w, "could not read webhook body", http.StatusBadRequest)

		return
	}

	if !h.validSignature(r.Header, body) {
		http.Error(w, "invalid webhook signature", http.StatusUnauthorized)

		return
	}

	h.handleEvent(w, r.Context(), body)
}

func (h *handler) validSignature(headers http.Header, body []byte) bool {
	if !strings.EqualFold(headers.Get("X-Webhook-Hmac-Algorithm"), "sha512") {
		return false
	}

	signature, err := hex.DecodeString(headers.Get("X-Webhook-Hmac"))
	if err != nil || len(signature) != sha512.Size {
		return false
	}

	mac := hmac.New(sha512.New, h.secret)
	_, _ = mac.Write(body)

	return hmac.Equal(signature, mac.Sum(nil))
}

func (h *handler) handleEvent(w http.ResponseWriter, ctx context.Context, body []byte) {
	var envelope struct {
		Event string `json:"event"`
		MessageEvent
		Payload json.RawMessage `json:"payload"`
	}

	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Event == "" {
		http.Error(w, "invalid webhook event", http.StatusBadRequest)

		return
	}

	if envelope.Event != "message" {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	event := envelope.MessageEvent
	err := json.Unmarshal(envelope.Payload, &event.Message)
	if err != nil || event.ID == "" || event.Session == "" || event.Message.ID == "" {
		http.Error(w, "invalid message event", http.StatusBadRequest)

		return
	}

	key := MessageKey{Session: event.Session, ID: event.Message.ID}
	if err := h.deduplicator.Do(ctx, key, func() error {
		return h.onMessage(ctx, event)
	}); err != nil {
		http.Error(w, "could not process webhook event", http.StatusServiceUnavailable)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
