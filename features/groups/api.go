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

func New(client *httpclient.Client) *API {
	return &API{client: client}
}

func (a *API) Create(ctx context.Context, session string, request CreateRequest) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupsPath(session), request)
}

func (a *API) List(ctx context.Context, session string, opts ListOptions) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupsPath(session), opts.query())
}

func (a *API) JoinInfo(ctx context.Context, session string, code string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupsPath(session)+"/join-info", url.Values{"code": {code}})
}

func (a *API) Join(ctx context.Context, session string, request JoinRequest) (*JoinResponse, error) {
	return sendResponse[*JoinResponse](ctx, a.client.Post, groupsPath(session)+"/join", request)
}

func (a *API) Count(ctx context.Context, session string) (*CountResponse, error) {
	return getResponse[*CountResponse](ctx, a.client, groupsPath(session)+"/count", nil)
}

func (a *API) Refresh(ctx context.Context, session string) error {
	return a.client.Post(ctx, groupsPath(session)+"/refresh", nil, nil, nil)
}

func (a *API) Get(ctx context.Context, session, groupID string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupPath(session, groupID), nil)
}

func (a *API) Delete(ctx context.Context, session, groupID string) error {
	return a.client.Delete(ctx, groupPath(session, groupID), nil, nil, nil)
}

func (a *API) Leave(ctx context.Context, session, groupID string) error {
	return a.client.Post(ctx, groupPath(session, groupID)+"/leave", nil, nil, nil)
}

func (a *API) Picture(ctx context.Context, session, groupID string, opts PictureOptions) (*PictureResponse, error) {
	return getResponse[*PictureResponse](ctx, a.client, groupPath(session, groupID)+"/picture", opts.query())
}

func (a *API) SetPicture(ctx context.Context, session, groupID string, request PictureRequest) (*Result, error) {
	return sendResponse[*Result](ctx, a.client.Put, groupPath(session, groupID)+"/picture", request)
}

func (a *API) DeletePicture(ctx context.Context, session, groupID string) (*Result, error) {
	return sendResponse[*Result](ctx, a.client.Delete, groupPath(session, groupID)+"/picture", nil)
}

func (a *API) SetDescription(ctx context.Context, session, groupID string, request DescriptionRequest) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/description", request, nil, nil)
}

func (a *API) SetSubject(ctx context.Context, session, groupID string, request SubjectRequest) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/subject", request, nil, nil)
}

func (a *API) SetInfoAdminOnly(ctx context.Context, session, groupID string, request AdminOnlySettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/info-admin-only", request, nil, nil)
}

func (a *API) GetInfoAdminOnly(ctx context.Context, session, groupID string) (*AdminOnlySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/info-admin-only"

	return getResponse[*AdminOnlySettings](ctx, a.client, path, nil)
}

func (a *API) SetMessagesAdminOnly(ctx context.Context, session, groupID string, request AdminOnlySettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/messages-admin-only", request, nil, nil)
}

func (a *API) GetMessagesAdminOnly(ctx context.Context, session, groupID string) (*AdminOnlySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/messages-admin-only"

	return getResponse[*AdminOnlySettings](ctx, a.client, path, nil)
}

func (a *API) SetMemberAddMode(ctx context.Context, session, groupID string, request MemberAddSettings) error {
	return a.client.Put(ctx, groupPath(session, groupID)+"/settings/security/member-add-mode", request, nil, nil)
}

func (a *API) GetMemberAddMode(ctx context.Context, session, groupID string) (*MemberAddSettings, error) {
	path := groupPath(session, groupID) + "/settings/security/member-add-mode"

	return getResponse[*MemberAddSettings](ctx, a.client, path, nil)
}

func (a *API) SetMemberShareHistoryMode(
	ctx context.Context,
	session, groupID string,
	request MemberShareHistorySettings,
) (bool, error) {
	path := groupPath(session, groupID) + "/settings/security/member-share-history-mode"

	return sendResponse[bool](ctx, a.client.Put, path, request)
}

func (a *API) GetMemberShareHistoryMode(
	ctx context.Context,
	session, groupID string,
) (*MemberShareHistorySettings, error) {
	path := groupPath(session, groupID) + "/settings/security/member-share-history-mode"

	return getResponse[*MemberShareHistorySettings](ctx, a.client, path, nil)
}

func (a *API) SetMembershipApproval(
	ctx context.Context,
	session, groupID string,
	request MembershipApprovalSettings,
) (bool, error) {
	path := groupPath(session, groupID) + "/settings/security/membership-approval"

	return sendResponse[bool](ctx, a.client.Put, path, request)
}

func (a *API) GetMembershipApproval(ctx context.Context, session, groupID string) (*MembershipApprovalSettings, error) {
	path := groupPath(session, groupID) + "/settings/security/membership-approval"

	return getResponse[*MembershipApprovalSettings](ctx, a.client, path, nil)
}

func (a *API) JoinRequests(ctx context.Context, session, groupID string) ([]JoinRequestInfo, error) {
	return getResponse[[]JoinRequestInfo](ctx, a.client, groupPath(session, groupID)+"/participants/join-requests", nil)
}

func (a *API) ApproveJoinRequests(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) ([]JoinRequestResult, error) {
	path := groupPath(session, groupID) + "/participants/join-requests/approve"

	return sendResponse[[]JoinRequestResult](ctx, a.client.Post, path, request)
}

func (a *API) RejectJoinRequests(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) ([]JoinRequestResult, error) {
	path := groupPath(session, groupID) + "/participants/join-requests/reject"

	return sendResponse[[]JoinRequestResult](ctx, a.client.Post, path, request)
}

func (a *API) InviteCode(ctx context.Context, session, groupID string) (string, error) {
	var body string

	err := a.client.Get(ctx, groupPath(session, groupID)+"/invite-code", &body, nil)

	return decodeInviteCode(body, err)
}

func (a *API) RevokeInviteCode(ctx context.Context, session, groupID string) (string, error) {
	var body string

	err := a.client.Post(ctx, groupPath(session, groupID)+"/invite-code/revoke", nil, &body, nil)

	return decodeInviteCode(body, err)
}

func (a *API) Participants(ctx context.Context, session, groupID string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupPath(session, groupID)+"/participants", nil)
}

func (a *API) ParticipantsV2(ctx context.Context, session, groupID string) ([]GroupParticipant, error) {
	return getResponse[[]GroupParticipant](ctx, a.client, groupPath(session, groupID)+"/participants/v2", nil)
}

func (a *API) ParticipantTags(ctx context.Context, session, groupID string) ([]ParticipantTag, error) {
	return getResponse[[]ParticipantTag](ctx, a.client, groupPath(session, groupID)+"/participants/v2/tags", nil)
}

func (a *API) MyParticipantTag(ctx context.Context, session, groupID string) (*ParticipantTag, error) {
	return getResponse[*ParticipantTag](ctx, a.client, groupPath(session, groupID)+"/participants/v2/tags/my", nil)
}

func (a *API) SetMyParticipantTag(
	ctx context.Context,
	session, groupID string,
	request MemberTagRequest,
) (bool, error) {
	return sendResponse[bool](ctx, a.client.Put, groupPath(session, groupID)+"/participants/v2/tags/my", request)
}

func (a *API) ParticipantTag(
	ctx context.Context,
	session, groupID string,
	participantID string,
) (*ParticipantTag, error) {
	path := groupPath(session, groupID) + "/participants/v2/tags/" + apipath.Segment(participantID)

	return getResponse[*ParticipantTag](ctx, a.client, path, nil)
}

func (a *API) AddParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/participants/add", request)
}

func (a *API) RemoveParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	path := groupPath(session, groupID) + "/participants/remove"

	return sendResponse[json.RawMessage](ctx, a.client.Post, path, request)
}

func (a *API) PromoteParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/admin/promote", request)
}

func (a *API) DemoteParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/admin/demote", request)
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
