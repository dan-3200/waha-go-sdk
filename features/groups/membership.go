package groups

import (
	"context"
	"encoding/json"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
)

// JoinRequests lists pending requests to join the group.
func (a *API) JoinRequests(ctx context.Context, session, groupID string) ([]JoinRequestInfo, error) {
	return getResponse[[]JoinRequestInfo](ctx, a.client, groupPath(session, groupID)+"/participants/join-requests", nil)
}

// ApproveJoinRequests approves the specified requests to join the group.
func (a *API) ApproveJoinRequests(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) ([]JoinRequestResult, error) {
	path := groupPath(session, groupID) + "/participants/join-requests/approve"

	return sendResponse[[]JoinRequestResult](ctx, a.client.Post, path, request)
}

// RejectJoinRequests rejects the specified requests to join the group.
func (a *API) RejectJoinRequests(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) ([]JoinRequestResult, error) {
	path := groupPath(session, groupID) + "/participants/join-requests/reject"

	return sendResponse[[]JoinRequestResult](ctx, a.client.Post, path, request)
}

// InviteCode returns the group's current invite code.
func (a *API) InviteCode(ctx context.Context, session, groupID string) (string, error) {
	var body string

	err := a.client.Get(ctx, groupPath(session, groupID)+"/invite-code", &body, nil)

	return decodeInviteCode(body, err)
}

// RevokeInviteCode revokes the current invite code and returns the replacement code.
func (a *API) RevokeInviteCode(ctx context.Context, session, groupID string) (string, error) {
	var body string

	err := a.client.Post(ctx, groupPath(session, groupID)+"/invite-code/revoke", nil, &body, nil)

	return decodeInviteCode(body, err)
}

// Participants returns the group's participants as raw JSON.
func (a *API) Participants(ctx context.Context, session, groupID string) (json.RawMessage, error) {
	return getResponse[json.RawMessage](ctx, a.client, groupPath(session, groupID)+"/participants", nil)
}

// ParticipantsV2 returns the group's participants using the typed v2 endpoint.
func (a *API) ParticipantsV2(ctx context.Context, session, groupID string) ([]GroupParticipant, error) {
	return getResponse[[]GroupParticipant](ctx, a.client, groupPath(session, groupID)+"/participants/v2", nil)
}

// ParticipantTags lists tags assigned to participants in the group.
func (a *API) ParticipantTags(ctx context.Context, session, groupID string) ([]ParticipantTag, error) {
	return getResponse[[]ParticipantTag](ctx, a.client, groupPath(session, groupID)+"/participants/v2/tags", nil)
}

// MyParticipantTag returns the session account's own tag in the group.
func (a *API) MyParticipantTag(ctx context.Context, session, groupID string) (*ParticipantTag, error) {
	return getResponse[*ParticipantTag](ctx, a.client, groupPath(session, groupID)+"/participants/v2/tags/my", nil)
}

// SetMyParticipantTag updates the session account's tag in the group and reports WAHA's result.
func (a *API) SetMyParticipantTag(
	ctx context.Context,
	session, groupID string,
	request MemberTagRequest,
) (bool, error) {
	return sendResponse[bool](ctx, a.client.Put, groupPath(session, groupID)+"/participants/v2/tags/my", request)
}

// ParticipantTag returns the tag for the specified participant.
func (a *API) ParticipantTag(
	ctx context.Context,
	session, groupID string,
	participantID string,
) (*ParticipantTag, error) {
	path := groupPath(session, groupID) + "/participants/v2/tags/" + apipath.Segment(participantID)

	return getResponse[*ParticipantTag](ctx, a.client, path, nil)
}

// AddParticipants adds participants and returns the engine-specific result as raw JSON.
func (a *API) AddParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/participants/add", request)
}

// RemoveParticipants removes participants and returns the engine-specific result as raw JSON.
func (a *API) RemoveParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	path := groupPath(session, groupID) + "/participants/remove"

	return sendResponse[json.RawMessage](ctx, a.client.Post, path, request)
}

// PromoteParticipants makes participants group admins and returns the result as raw JSON.
func (a *API) PromoteParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/admin/promote", request)
}

// DemoteParticipants removes group admin privileges and returns the result as raw JSON.
func (a *API) DemoteParticipants(
	ctx context.Context,
	session, groupID string,
	request ParticipantsRequest,
) (json.RawMessage, error) {
	return sendResponse[json.RawMessage](ctx, a.client.Post, groupPath(session, groupID)+"/admin/demote", request)
}
