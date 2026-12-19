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

// New creates the contact API with the shared WAHA HTTP client.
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

// CheckExists checks whether the phone number is registered with WhatsApp.
func (a *API) CheckExists(ctx context.Context, session, phone string) (*NumberExistResult, error) {
	query := url.Values{"session": {session}, "phone": {phone}}
	var result *NumberExistResult

	err := a.client.Get(ctx, basePath+"/check-exists", &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// About returns the contact's About information as raw JSON.
func (a *API) About(ctx context.Context, session, contactID string) (json.RawMessage, error) {
	return a.getJSON(ctx, basePath+"/about", contactQuery(session, contactID))
}

// ProfilePicture returns the contact's profile picture information as raw JSON.
func (a *API) ProfilePicture(
	ctx context.Context, session, contactID string, opts ProfilePictureOptions,
) (json.RawMessage, error) {
	query := contactQuery(session, contactID)
	if opts.Refresh != nil {
		query.Set("refresh", strconv.FormatBool(*opts.Refresh))
	}

	return a.getJSON(ctx, basePath+"/profile-picture", query)
}

// Block blocks the contact specified in request.
func (a *API) Block(ctx context.Context, request ContactRequest) error {
	return a.client.Post(ctx, basePath+"/block", request, nil, nil)
}

// Unblock unblocks the contact specified in request.
func (a *API) Unblock(ctx context.Context, request ContactRequest) error {
	return a.client.Post(ctx, basePath+"/unblock", request, nil, nil)
}

// GetByID reads a contact from the session-scoped endpoint.
func (a *API) GetByID(ctx context.Context, session, id string) (json.RawMessage, error) {
	return a.getJSON(ctx, sessionContactPath(session, id), nil)
}

// Update updates the contact associated with the chat ID.
func (a *API) Update(ctx context.Context, session, chatID string, request UpdateRequest) (*Result, error) {
	var result *Result

	err := a.client.Put(ctx, sessionContactPath(session, chatID), request, &result, nil)

	return result, err
}

// ListLIDs lists the session's known mappings between linked IDs and phone-number chat IDs.
// Nil pagination options let WAHA apply its defaults of 100 results and offset 0.
func (a *API) ListLIDs(ctx context.Context, session string, opts ListLIDsOptions) ([]LIDMapping, error) {
	query := make(url.Values)
	if opts.Limit != nil {
		query.Set("limit", strconv.Itoa(*opts.Limit))
	}

	if opts.Offset != nil {
		query.Set("offset", strconv.Itoa(*opts.Offset))
	}

	var result []LIDMapping

	err := a.client.Get(ctx, lidsPath(session), &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// CountLIDs returns the number of linked IDs known to the session.
func (a *API) CountLIDs(ctx context.Context, session string) (*LIDCountResponse, error) {
	var result *LIDCountResponse

	err := a.client.Get(ctx, lidsPath(session)+"/count", &result, nil)

	return result, err
}

// GetPhoneByLID looks up the phone-number chat ID for a linked ID such as "123@lid".
func (a *API) GetPhoneByLID(ctx context.Context, session, lid string) (*LIDMapping, error) {
	var result *LIDMapping

	err := a.client.Get(ctx, lidsPath(session)+"/"+apipath.Segment(lid), &result, nil)

	return result, err
}

// GetLIDByPhone looks up the linked ID for a phone-number chat ID such as "123@c.us".
func (a *API) GetLIDByPhone(ctx context.Context, session, phoneNumber string) (*LIDMapping, error) {
	var result *LIDMapping

	err := a.client.Get(ctx, lidsPath(session)+"/pn/"+apipath.Segment(phoneNumber), &result, nil)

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

func lidsPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/lids"
}
