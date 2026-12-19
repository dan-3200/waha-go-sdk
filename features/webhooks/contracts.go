package webhooks

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/features/server"
	"github.com/dan-3200/waha-go-sdk/features/sessions"
)

// MessageEvent is an incoming WAHA message. ID identifies the event and
// Message.ID identifies the WhatsApp message.
type MessageEvent struct {
	ID          string              `json:"id"`
	Timestamp   int64               `json:"timestamp"`
	Session     string              `json:"session"`
	Engine      string              `json:"engine"`
	Metadata    map[string]any      `json:"metadata,omitempty"`
	Message     messages.Message    `json:"payload"`
	Me          *sessions.MeInfo    `json:"me,omitempty"`
	Environment *server.Environment `json:"environment,omitempty"`
}

// MessageKey identifies a WhatsApp message within a WAHA session.
type MessageKey struct {
	Session string
	ID      string
}

// Deduplicator coordinates processing by session and message ID. A completed message must
// return nil without running process again. A failed or in-flight event must
// return an error so WAHA can retry. Implementations must be concurrency-safe.
type Deduplicator interface {
	Do(ctx context.Context, key MessageKey, process func() error) error
}

type Options struct {
	Secret string
	// OnMessage should return nil after processing or recording the event durably.
	OnMessage func(context.Context, MessageEvent) error
	// Deduplicator defaults to 24-hour deduplication in this process.
	Deduplicator Deduplicator
	// MaxBodyBytes defaults to 1 MiB when zero.
	MaxBodyBytes int64
}
