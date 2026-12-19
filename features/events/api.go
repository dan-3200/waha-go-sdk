package events

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API sends WhatsApp event messages through WAHA.
type API struct {
	client *httpclient.Client
}

// New creates the Events API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Send posts an event to the destination chat and returns the resulting message.
func (a *API) Send(ctx context.Context, session string, request SendRequest) (*messages.Message, error) {
	var result *messages.Message

	path := "/api/" + apipath.Segment(session) + "/events"
	err := a.client.Post(ctx, path, request, &result, nil)

	return result, err
}
