package server

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

type API struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *API {
	return &API{client: client}
}

func (a *API) Ping(ctx context.Context) (*Pong, error) {
	var result *Pong

	err := a.client.Get(ctx, "/ping", &result, nil)

	return result, err
}

func (a *API) Health(ctx context.Context) (*Health, error) {
	var result *Health

	err := a.client.Get(ctx, "/health", &result, nil)

	return result, err
}

func (a *API) Version(ctx context.Context) (*Environment, error) {
	var result *Environment

	err := a.client.Get(ctx, "/api/server/version", &result, nil)

	return result, err
}
