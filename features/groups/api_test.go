package groups_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/groups"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKListGroups(t *testing.T) {
	zero := 0
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method:   http.MethodGet,
		Path:     "/api/session%2Fname/groups?exclude=participants&offset=0&sortBy=subject&sortOrder=asc",
		Status:   http.StatusOK,
		Response: `{"group@g.us":{"id":"group@g.us"}}`,
	})
	result, err := client.Groups.List(context.Background(), "session/name", groups.ListOptions{
		SortBy: "subject", SortOrder: "asc", Offset: &zero, Exclude: []string{"participants"},
	})
	if err != nil || string(result) != `{"group@g.us":{"id":"group@g.us"}}` {
		t.Fatalf("List = %s, %v", result, err)
	}
}

func TestSDKGroupInviteCodes(t *testing.T) {
	ctx := context.Background()
	get := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/groups/group%3Fx/invite-code",
		Status: http.StatusOK, Response: `"ABC123"`,
	})
	code, err := get.Groups.InviteCode(ctx, "default", "group?x")
	if err != nil || code != "ABC123" {
		t.Fatalf("InviteCode = %q, %v", code, err)
	}

	revoke := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/groups/group%3Fx/invite-code/revoke",
		Status: http.StatusOK, Response: "DEF456",
	})
	code, err = revoke.Groups.RevokeInviteCode(ctx, "default", "group?x")
	if err != nil || code != "DEF456" {
		t.Fatalf("RevokeInviteCode = %q, %v", code, err)
	}
}

func TestSDKGroupParticipants(t *testing.T) {
	ctx := context.Background()
	tag := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/groups/group@g.us/participants/v2/tags/member%2Fid",
		Status: http.StatusOK, Response: `{"id":"member/id","tag":null,"timestamp":null}`,
	})
	result, err := tag.Groups.ParticipantTag(ctx, "default", "group@g.us", "member/id")
	if err != nil || result == nil || result.ID != "member/id" || result.Tag != nil || result.Timestamp != nil {
		t.Fatalf("ParticipantTag = %+v, %v", result, err)
	}

	clear := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/groups/group@g.us/participants/v2/tags/my",
		Body: `{"tag":null}`, Status: http.StatusOK, Response: "true",
	})
	ok, err := clear.Groups.SetMyParticipantTag(ctx, "default", "group@g.us", groups.MemberTagRequest{})
	if err != nil || !ok {
		t.Fatalf("SetMyParticipantTag = %t, %v", ok, err)
	}

	approve := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/groups/group@g.us/participants/join-requests/approve",
		Body: `{"participants":[{"id":"123@lid"}]}`, Status: http.StatusOK,
		Response: `[{"requesterId":"123@lid","success":false,"error":404}]`,
	})
	results, err := approve.Groups.ApproveJoinRequests(ctx, "default", "group@g.us", groups.ParticipantsRequest{
		Participants: []groups.Participant{{ID: "123@lid"}},
	})
	if err != nil || len(results) != 1 || results[0].Success || results[0].Error == nil || *results[0].Error != 404 {
		t.Fatalf("ApproveJoinRequests = %+v, %v", results, err)
	}
}

func TestSDKGroupSettings(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/groups/group@g.us/settings/security/member-share-history-mode",
		Body: `{"membersCanShareHistory":false}`, Status: http.StatusOK, Response: "false",
	})
	ok, err := client.Groups.SetMemberShareHistoryMode(
		context.Background(), "default", "group@g.us", groups.MemberShareHistorySettings{},
	)
	if err != nil || ok {
		t.Fatalf("SetMemberShareHistoryMode = %t, %v", ok, err)
	}
}
