package server

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA server diagnostics.
type API struct {
	client *httpclient.Client
}

// New creates the server API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Ping checks whether the WAHA HTTP server is responding.
func (a *API) Ping(ctx context.Context) (*Pong, error) {
	var result *Pong

	err := a.client.Get(ctx, "/ping", &result, nil)

	return result, err
}

// Health returns WAHA's health report.
func (a *API) Health(ctx context.Context) (*Health, error) {
	var result *Health

	err := a.client.Get(ctx, "/health", &result, nil)

	return result, err
}

// Version returns version and environment information reported by WAHA.
func (a *API) Version(ctx context.Context) (*Environment, error) {
	var result *Environment

	err := a.client.Get(ctx, "/api/server/version", &result, nil)

	return result, err
}
