package status

import (
	"context"
	"encoding/json"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WhatsApp status publishing and deletion.
type API struct {
	client *httpclient.Client
}

// New creates the status API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// SendText publishes a text status and returns any JSON response from WAHA.
func (a *API) SendText(ctx context.Context, session string, request TextRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, statusPath(session)+"/text", request, &result, nil)

	return result, err
}

// SendImage publishes an image status and returns any JSON response from WAHA.
func (a *API) SendImage(ctx context.Context, session string, request ImageRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, statusPath(session)+"/image", request, &result, nil)

	return result, err
}

// SendVoice publishes a voice status and returns any JSON response from WAHA.
func (a *API) SendVoice(ctx context.Context, session string, request VoiceRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, statusPath(session)+"/voice", request, &result, nil)

	return result, err
}

// SendVideo publishes a video status and returns any JSON response from WAHA.
func (a *API) SendVideo(ctx context.Context, session string, request VideoRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, statusPath(session)+"/video", request, &result, nil)

	return result, err
}

// Delete removes a previously published status.
func (a *API) Delete(ctx context.Context, session string, request DeleteRequest) error {
	return a.client.Post(ctx, statusPath(session)+"/delete", request, nil, nil)
}

// NewMessageID generates a status message ID that can be reused across recipient batches.
func (a *API) NewMessageID(ctx context.Context, session string) (*NewMessageIDResponse, error) {
	var result *NewMessageIDResponse

	err := a.client.Get(ctx, statusPath(session)+"/new-message-id", &result, nil)

	return result, err
}

func statusPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/status"
}
