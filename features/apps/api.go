package apps

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

const basePath = "/api/apps"

// API manages WAHA app configurations and storage.
type API struct {
	// PhoneNumbers manages the cache of the general phone-numbers app.
	PhoneNumbers *PhoneNumberCacheAPI
	// BrazilianPhoneNumbers manages the cache of the Brazilian phone-numbers app.
	BrazilianPhoneNumbers *PhoneNumberCacheAPI
	// ArgentinePhoneNumbers manages the cache of the Argentine phone-numbers app.
	ArgentinePhoneNumbers *PhoneNumberCacheAPI
	// MexicanPhoneNumbers manages the cache of the Mexican phone-numbers app.
	MexicanPhoneNumbers *PhoneNumberCacheAPI

	client *httpclient.Client
}

// New creates the Apps API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{
		client:                client,
		PhoneNumbers:          &PhoneNumberCacheAPI{client: client, path: appPath(NamePhoneNumbers)},
		BrazilianPhoneNumbers: &PhoneNumberCacheAPI{client: client, path: appPath(NameBrazilianPhoneNumbers)},
		ArgentinePhoneNumbers: &PhoneNumberCacheAPI{client: client, path: appPath(NameArgentinePhoneNumbers)},
		MexicanPhoneNumbers:   &PhoneNumberCacheAPI{client: client, path: appPath(NameMexicanPhoneNumbers)},
	}
}

// List returns the apps configured for the session as raw JSON.
func (a *API) List(ctx context.Context, session string) (json.RawMessage, error) {
	var result json.RawMessage

	opts := &httpclient.RequestOptions{Query: url.Values{"session": {session}}}
	err := a.client.Get(ctx, basePath, &result, opts)

	return result, err
}

// Create registers an app configuration and returns WAHA's response as raw JSON.
func (a *API) Create(ctx context.Context, request App) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, basePath, request, &result, nil)

	return result, err
}

// Get retrieves the configured app by ID and returns WAHA's response as raw JSON.
func (a *API) Get(ctx context.Context, id string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Get(ctx, appPath(id), &result, nil)

	return result, err
}

// Update saves a configuration for the app identified by id and returns WAHA's response as raw JSON.
func (a *API) Update(ctx context.Context, id string, request App) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Put(ctx, appPath(id), request, &result, nil)

	return result, err
}

// Delete removes the app configuration identified by id.
func (a *API) Delete(ctx context.Context, id string) error {
	return a.client.Delete(ctx, appPath(id), nil, nil, nil)
}

// Purge clears the app's stored data by ID and keeps the app configured.
func (a *API) Purge(ctx context.Context, id string) error {
	return a.client.Post(ctx, appPath(id)+"/purge", nil, nil, nil)
}

// PurgeByName clears storage for the unique enabled app with the given name and session.
// Use a name such as NamePhoneNumbers for the app parameter.
func (a *API) PurgeByName(ctx context.Context, app, session string) error {
	path := appPath(app) + "/" + apipath.Segment(session) + "/purge"

	return a.client.Post(ctx, path, nil, nil, nil)
}

func appPath(id string) string {
	return basePath + "/" + apipath.Segment(id)
}
