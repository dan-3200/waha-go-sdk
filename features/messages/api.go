package messages

import (
	"context"
	"encoding/json"

	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

type API struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *API {
	return &API{client: client}
}

func (a *API) SendText(ctx context.Context, request TextRequest) (*Message, error) {
	var result *Message

	err := a.client.Post(ctx, "/api/sendText", request, &result, nil)

	return result, err
}

func (a *API) SendImage(ctx context.Context, request MediaRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendImage", request, &result, nil)

	return result, err
}

func (a *API) SendFile(ctx context.Context, request MediaRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendFile", request, &result, nil)

	return result, err
}

func (a *API) SendVoice(ctx context.Context, request VoiceRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendVoice", request, &result, nil)

	return result, err
}

func (a *API) SendVideo(ctx context.Context, request VideoRequest) error {
	return a.client.Post(ctx, "/api/sendVideo", request, nil, nil)
}
