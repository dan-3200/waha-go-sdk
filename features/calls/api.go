package calls

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API exposes WAHA's call operations.
type API struct {
	client *httpclient.Client
}

// New creates the Calls API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Reject rejects an incoming call for the specified WhatsApp session.
func (a *API) Reject(ctx context.Context, session string, request RejectRequest) error {
	path := "/api/" + apipath.Segment(session) + "/calls/reject"

	return a.client.Post(ctx, path, request, nil, nil)
}
