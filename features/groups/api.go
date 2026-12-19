package groups

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA group endpoints.
type API struct {
	client *httpclient.Client
}

// New creates the group API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Create creates a group and returns the engine-specific response as raw JSON.
func (a *API) Create(ctx context.Context, session string, request CreateRequest) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupsPath(session), request)
}

// List lists the session's groups and returns the engine-specific response as raw JSON.
func (a *API) List(ctx context.Context, session string, opts ListOptions) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupsPath(session), opts.query())
}

// JoinInfo looks up a group by invite code and returns its details as raw JSON.
func (a *API) JoinInfo(ctx context.Context, session string, code string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupsPath(session)+"/join-info", url.Values{"code": {code}})
}

// Join joins a group using the invite code in request.
func (a *API) Join(ctx context.Context, session string, request JoinRequest) (*JoinResponse, error) {
	return sendResponse[*JoinResponse](ctx, a.client.Post, groupsPath(session)+"/join", request)
}

// Count returns the number of groups in the session.
func (a *API) Count(ctx context.Context, session string) (*CountResponse, error) {
	return getResponse[*CountResponse](ctx, a.client, groupsPath(session)+"/count", nil)
}

// Refresh asks WAHA to refresh the session's groups.
func (a *API) Refresh(ctx context.Context, session string) error {
	return a.client.Post(ctx, groupsPath(session)+"/refresh", nil, nil, nil)
}

// Get returns the group's details as raw JSON.
func (a *API) Get(ctx context.Context, session, groupID string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupPath(session, groupID), nil)
}

// Delete deletes the group by its ID.
func (a *API) Delete(ctx context.Context, session, groupID string) error {
	return a.client.Delete(ctx, groupPath(session, groupID), nil, nil, nil)
}

// Leave leaves the group as the account associated with the session.
func (a *API) Leave(ctx context.Context, session, groupID string) error {
	return a.client.Post(ctx, groupPath(session, groupID)+"/leave", nil, nil, nil)
}

// Picture returns the group picture URL.
func (a *API) Picture(ctx context.Context, session, groupID string, opts PictureOptions) (*PictureResponse, error) {
	return getResponse[*PictureResponse](ctx, a.client, groupPath(session, groupID)+"/picture", opts.query())
}

// SetPicture updates the group picture.
func (a *API) SetPicture(ctx context.Context, session, groupID string, request PictureRequest) (*Result, error) {
	return sendResponse[*Result](ctx, a.client.Put, groupPath(session, groupID)+"/picture", request)
}

// DeletePicture removes the group picture.
func (a *API) DeletePicture(ctx context.Context, session, groupID string) (*Result, error) {
	return sendResponse[*Result](ctx, a.client.Delete, groupPath(session, groupID)+"/picture", nil)
}

// SetDescription updates the group description.
func (a *API) SetDescription(ctx context.Context, session, groupID string, request DescriptionRequest) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/description", request, nil, nil)
}

// SetSubject updates the group subject.
func (a *API) SetSubject(ctx context.Context, session, groupID string, request SubjectRequest) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/subject", request, nil, nil)
}

// SetInfoAdminOnly sets whether only admins can edit group info.
func (a *API) SetInfoAdminOnly(ctx context.Context, session, groupID string, request AdminOnlySettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/info-admin-only", request, nil, nil)
}

// GetInfoAdminOnly reports whether only admins can edit group info.
func (a *API) GetInfoAdminOnly(ctx context.Context, session, groupID string) (*AdminOnlySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/info-admin-only"

	return getResponse[*AdminOnlySettings](ctx, a.client, path, nil)
}

// SetMessagesAdminOnly sets whether only admins can send messages to the group.
func (a *API) SetMessagesAdminOnly(ctx context.Context, session, groupID string, request AdminOnlySettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/messages-admin-only", request, nil, nil)
}

// GetMessagesAdminOnly reports whether only admins can send messages to the group.
func (a *API) GetMessagesAdminOnly(ctx context.Context, session, groupID string) (*AdminOnlySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/messages-admin-only"

	return getResponse[*AdminOnlySettings](ctx, a.client, path, nil)
}

// SetMemberAddMode updates who can add members to the group.
func (a *API) SetMemberAddMode(ctx context.Context, session, groupID string, request MemberAddSettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/member-add-mode", request, nil, nil)
}

// GetMemberAddMode returns the group's policy for adding members.
func (a *API) GetMemberAddMode(ctx context.Context, session, groupID string) (*MemberAddSettings, error) {
	path := groupPath(session, groupID) + "/settings/security/member-add-mode"

	return getResponse[*MemberAddSettings](ctx, a.client, path, nil)
}

// SetMemberShareHistoryMode updates the group's setting for sharing message history with new members.
func (a *API) SetMemberShareHistoryMode(
	ctx context.Context,
	session, groupID string,
	request MemberShareHistorySettings,
) (bool, error) {
	path := groupPath(session, groupID) + "/settings/security/member-share-history-mode"

	return sendResponse[bool](ctx, a.client.Put, path, request)
}

// GetMemberShareHistoryMode returns the group's setting for sharing message history with new members.
func (a *API) GetMemberShareHistoryMode(
	ctx context.Context,
	session, groupID string,
) (*MemberShareHistorySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/member-share-history-mode"

	return getResponse[*MemberShareHistorySettings](ctx, a.client, path, nil)
}

// SetMembershipApproval sets whether joining the group requires approval.
func (a *API) SetMembershipApproval(
	ctx context.Context,
	session, groupID string,
	request MembershipApprovalSettings,
) (bool, error) {
	path := groupPath(session, groupID) + "/settings/security/membership-approval"

	return sendResponse[bool](ctx, a.client.Put, path, request)
}

// GetMembershipApproval reports whether joining the group requires approval.
func (a *API) GetMembershipApproval(ctx context.Context, session, groupID string) (*MembershipApprovalSettings, error) {
	path := groupPath(session, groupID) + "/settings/security/membership-approval"

	return getResponse[*MembershipApprovalSettings](ctx, a.client, path, nil)
}

func groupsPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/groups"
}

func groupPath(session, groupID string) string {
	return groupsPath(session) + "/" + apipath.Segment(groupID)
}

func getResponse[T any](ctx context.Context, client *httpclient.Client, path string, query url.Values) (T, error) {
	var result T

	err := client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

func sendResponse[T any](
	ctx context.Context,
	send func(context.Context, string, any, any, *httpclient.RequestOptions) error,
	path string,
	body any,
) (T, error) {
	var result T

	err := send(ctx, path, body, &result, nil)

	return result, err
}
