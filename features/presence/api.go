package presence

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA presence endpoints.
type API struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *API {
	return &API{client: client}
}

func (a *API) Set(ctx context.Context, session string, request SetRequest) error {
	return a.client.Post(ctx, sessionPath(session), request, nil, nil)
}

func (a *API) List(ctx context.Context, session string) ([]ChatPresence, error) {
	var result []ChatPresence

	err := a.client.Get(ctx, sessionPath(session), &result, nil)

	return result, err
}

func (a *API) Get(ctx context.Context, session, chatID string) (*ChatPresence, error) {
	var result *ChatPresence

	err := a.client.Get(ctx, chatPath(session, chatID), &result, nil)

	return result, err
}

func (a *API) Subscribe(ctx context.Context, session, chatID string) error {
	return a.client.Post(ctx, chatPath(session, chatID)+"/subscribe", nil, nil, nil)
}

func sessionPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/presence"
}

func chatPath(session, chatID string) string {
	return sessionPath(session) + "/" + apipath.Segment(chatID)
}
