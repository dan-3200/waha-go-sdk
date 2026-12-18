package contacts

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

const basePath = "/api/contacts"

// API provides access to WAHA contact endpoints.
type API struct {
	client *httpclient.Client
}

func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// List returns the contact list as JSON, whose shape is unspecified in OpenAPI.
func (a *API) List(ctx context.Context, session string, opts ListOptions) (json.RawMessage, error) {
	query := url.Values{"session": {session}}
	if opts.SortBy != "" {
		query.Set("sortBy", opts.SortBy)
	}

	if opts.SortOrder != "" {
		query.Set("sortOrder", opts.SortOrder)
	}

	if opts.Limit != nil {
		query.Set("limit", strconv.Itoa(*opts.Limit))
	}

	if opts.Offset != nil {
		query.Set("offset", strconv.Itoa(*opts.Offset))
	}

	return a.getJSON(ctx, basePath+"/all", query)
}

// Get reads a contact via the query-parameter endpoint.
func (a *API) Get(ctx context.Context, session, contactID string) (json.RawMessage, error) {
	return a.getJSON(ctx, basePath, contactQuery(session, contactID))
}

func (a *API) CheckExists(ctx context.Context, session, phone string) (*NumberExistResult, error) {
	query := url.Values{"session": {session}, "phone": {phone}}
	var result *NumberExistResult

	err := a.client.Get(ctx, basePath+"/check-exists", &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

func (a *API) About(ctx context.Context, session, contactID string) (json.RawMessage, error) {
	return a.getJSON(ctx, basePath+"/about", contactQuery(session, contactID))
}

func (a *API) ProfilePicture(
	ctx context.Context, session, contactID string, opts ProfilePictureOptions,
) (json.RawMessage, error) {
	query := contactQuery(session, contactID)
	if opts.Refresh != nil {
		query.Set("refresh", strconv.FormatBool(*opts.Refresh))
	}

	return a.getJSON(ctx, basePath+"/profile-picture", query)
}

func (a *API) Block(ctx context.Context, request ContactRequest) error {
	return a.client.Post(ctx, basePath+"/block", request, nil, nil)
}

func (a *API) Unblock(ctx context.Context, request ContactRequest) error {
	return a.client.Post(ctx, basePath+"/unblock", request, nil, nil)
}

// GetByID reads a contact from the session-scoped endpoint.
func (a *API) GetByID(ctx context.Context, session, id string) (json.RawMessage, error) {
	return a.getJSON(ctx, sessionContactPath(session, id), nil)
}

func (a *API) Update(ctx context.Context, session, chatID string, request UpdateRequest) (*Result, error) {
	var result *Result

	err := a.client.Put(ctx, sessionContactPath(session, chatID), request, &result, nil)

	return result, err
}

func (a *API) getJSON(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

func contactQuery(session, contactID string) url.Values {
	return url.Values{"session": {session}, "contactId": {contactID}}
}

func sessionContactPath(session, id string) string {
	return "/api/" + apipath.Segment(session) + "/contacts/" + apipath.Segment(id)
}
