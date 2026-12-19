package profile

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to the WhatsApp profile of a WAHA session account.
type API struct {
	client *httpclient.Client
}

// New creates the profile API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Get returns the session account's WhatsApp profile.
func (a *API) Get(ctx context.Context, session string) (*Profile, error) {
	var result *Profile

	err := a.client.Get(ctx, profilePath(session), &result, nil)

	return result, err
}

// SetName changes the profile's display name.
func (a *API) SetName(ctx context.Context, session string, request NameRequest) (*Result, error) {
	var result *Result

	err := a.client.Put(ctx, profilePath(session)+"/name", request, &result, nil)

	return result, err
}

// SetStatus changes the profile's About text.
func (a *API) SetStatus(ctx context.Context, session string, request StatusRequest) (*Result, error) {
	var result *Result

	err := a.client.Put(ctx, profilePath(session)+"/status", request, &result, nil)

	return result, err
}

// SetPicture replaces the profile picture with the supplied image.
func (a *API) SetPicture(ctx context.Context, session string, request PictureRequest) (*Result, error) {
	var result *Result

	err := a.client.Put(ctx, profilePath(session)+"/picture", request, &result, nil)

	return result, err
}

// DeletePicture removes the current profile picture.
func (a *API) DeletePicture(ctx context.Context, session string) (*Result, error) {
	var result *Result

	err := a.client.Delete(ctx, profilePath(session)+"/picture", nil, &result, nil)

	return result, err
}

func profilePath(session string) string {
	return "/api/" + apipath.Segment(session) + "/profile"
}
