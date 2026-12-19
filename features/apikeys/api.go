package apikeys

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

const basePath = "/api/keys"

// API provides access to WAHA API key management.
type API struct {
	client *httpclient.Client
}

// New creates the API key management API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Create creates an API key with the specified scope and active state.
func (a *API) Create(ctx context.Context, request KeyRequest) (*Key, error) {
	var result *Key

	err := a.client.Post(ctx, basePath, request, &result, nil)

	return result, err
}

// List returns the API keys managed by WAHA, including their secret values.
func (a *API) List(ctx context.Context) ([]Key, error) {
	var result []Key

	err := a.client.Get(ctx, basePath, &result, nil)

	return result, err
}

// GetOrCreateMedia returns a key scoped to media downloads for the given session.
func (a *API) GetOrCreateMedia(ctx context.Context, session string) (*Key, error) {
	var result *Key

	err := a.client.Post(ctx, basePath+"/media", scopedKeyRequest{Session: session}, &result, nil)

	return result, err
}

// GetOrCreateControl returns a key scoped to session lifecycle and pairing operations.
func (a *API) GetOrCreateControl(ctx context.Context, session string) (*Key, error) {
	var result *Key

	err := a.client.Post(ctx, basePath+"/control", scopedKeyRequest{Session: session}, &result, nil)

	return result, err
}

// Update updates the API key identified by id and returns its updated details.
func (a *API) Update(ctx context.Context, id string, request KeyRequest) (*Key, error) {
	var result *Key

	err := a.client.Put(ctx, basePath+"/"+apipath.Segment(id), request, &result, nil)

	return result, err
}

// Delete revokes the API key identified by its management ID.
func (a *API) Delete(ctx context.Context, id string) error {
	return a.client.Delete(ctx, basePath+"/"+apipath.Segment(id), nil, nil, nil)
}
