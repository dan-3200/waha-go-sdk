package groups

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/dan-3200/waha-go-sdk/features/messages"
)

type ListOptions struct {
	SortBy    string
	SortOrder string
	Limit     *int
	Offset    *int
	Exclude   []string
}

type PictureOptions struct {
	Refresh *bool
}

type Participant struct {
	ID string `json:"id"`
}

type ParticipantsRequest struct {
	Participants []Participant `json:"participants"`
}

type CreateRequest struct {
	Name         string        `json:"name"`
	Participants []Participant `json:"participants"`
}

type JoinRequest struct {
	Code string `json:"code"`
}

type JoinResponse struct {
	ID string `json:"id"`
}

type CountResponse struct {
	Count int `json:"count"`
}

type PictureResponse struct {
	URL string `json:"url"`
}

type PictureRequest struct {
	File messages.File `json:"file"`
}

type Result struct {
	Success bool `json:"success"`
}

type DescriptionRequest struct {
	Description string `json:"description"`
}

type SubjectRequest struct {
	Subject string `json:"subject"`
}

type AdminOnlySettings struct {
	AdminsOnly bool `json:"adminsOnly"`
}

type MemberAddSettings struct {
	MembersCanAddNewMember bool `json:"membersCanAddNewMember"`
}

type MemberShareHistorySettings struct {
	MembersCanShareHistory bool `json:"membersCanShareHistory"`
}

type MembershipApprovalSettings struct {
	NewMembersApprovalRequired bool `json:"newMembersApprovalRequired"`
}

type JoinRequestInfo struct {
	RequesterID   string  `json:"requesterId"`
	RequesterPN   *string `json:"requesterPn"`
	AddedByID     *string `json:"addedById"`
	ParentGroupID *string `json:"parentGroupId"`
	RequestMethod *string `json:"requestMethod"`
	Timestamp     int64   `json:"timestamp"`
}

type JoinRequestResult struct {
	RequesterID *string `json:"requesterId"`
	Success     bool    `json:"success"`
	Error       *int    `json:"error"`
}

type ParticipantRole string

const (
	RoleLeft        ParticipantRole = "left"
	RoleParticipant ParticipantRole = "participant"
	RoleAdmin       ParticipantRole = "admin"
	RoleSuperAdmin  ParticipantRole = "superadmin"
)

type GroupParticipant struct {
	ID   string          `json:"id"`
	PN   *string         `json:"pn"`
	Role ParticipantRole `json:"role"`
}

type ParticipantTag struct {
	ID        string  `json:"id"`
	Tag       *string `json:"tag"`
	Timestamp *int64  `json:"timestamp"`
}

type MemberTagRequest struct {
	// A nil or empty tag removes the current tag.
	Tag *string `json:"tag"`
}

func (opts ListOptions) query() url.Values {
	query := make(url.Values)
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

	for _, field := range opts.Exclude {
		query.Add("exclude", field)
	}

	return query
}

func (opts PictureOptions) query() url.Values {
	query := make(url.Values)
	if opts.Refresh != nil {
		query.Set("refresh", strconv.FormatBool(*opts.Refresh))
	}

	return query
}

// Accept invite codes as JSON strings and as plain text.
func decodeInviteCode(body string, err error) (string, error) {
	if err != nil {
		return "", err
	}

	code := strings.TrimSpace(body)
	if strings.HasPrefix(code, "\"") {
		err = json.Unmarshal([]byte(code), &code)
	}

	return code, err
}
