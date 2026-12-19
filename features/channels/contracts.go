package channels

import "github.com/dan-3200/waha-go-sdk/features/messages"

// Role is the session account's relationship to a channel.
type Role string

const (
	RoleOwner      Role = "OWNER"
	RoleAdmin      Role = "ADMIN"
	RoleSubscriber Role = "SUBSCRIBER"
	RoleGuest      Role = "GUEST"
)

// ListOptions filters known channels. Role may be OWNER, ADMIN, or SUBSCRIBER.
type ListOptions struct {
	Role Role
}

// PublicInfo contains the channel information returned by search.
type PublicInfo struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Description      *string `json:"description,omitempty"`
	Invite           string  `json:"invite"`
	Preview          *string `json:"preview,omitempty"`
	Picture          *string `json:"picture,omitempty"`
	Verified         bool    `json:"verified"`
	SubscribersCount int64   `json:"subscribersCount"`
}

// Channel adds the session account's role to a channel's public information.
type Channel struct {
	PublicInfo
	Role Role `json:"role"`
}

// CreateRequest supplies the channel name, optional description, and optional picture by URL or Base64 data.
type CreateRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Picture     *messages.File `json:"picture,omitempty"`
}

// PreviewOptions controls the number of messages and whether to download their media.
type PreviewOptions struct {
	Limit                  *int
	DownloadMedia          bool
	DownloadMediaMIMETypes []string
}

// ChannelMessage contains a previewed message with its reaction counts and views.
type ChannelMessage struct {
	Message   messages.Message `json:"message"`
	Reactions map[string]int64 `json:"reactions"`
	ViewCount int64            `json:"viewCount"`
}

// SearchOptions controls the page size, initial cursor, and category filter.
// A nil Limit uses 50, and an empty StartCursor requests the first page.
type SearchOptions struct {
	Categories  []string `json:"categories"`
	Limit       *int     `json:"limit"`
	StartCursor string   `json:"startCursor"`
}

// SearchByViewRequest searches the channel directory by view and country.
// An empty View uses RECOMMENDED, and nil Countries uses US.
type SearchByViewRequest struct {
	SearchOptions
	View      string   `json:"view"`
	Countries []string `json:"countries"`
}

// SearchByTextRequest searches the channel directory by text.
type SearchByTextRequest struct {
	SearchOptions
	Text string `json:"text"`
}

// SearchResult contains public channel information and cursors for paging.
type SearchResult struct {
	Page     Pagination   `json:"page"`
	Channels []PublicInfo `json:"channels"`
}

// Pagination describes the cursors and available pages of a search result.
type Pagination struct {
	StartCursor     *string `json:"startCursor"`
	EndCursor       *string `json:"endCursor"`
	HasNextPage     bool    `json:"hasNextPage"`
	HasPreviousPage bool    `json:"hasPreviousPage"`
}

// View is a channel directory view and its display name.
type View struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// Country is a country code and its display name.
type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Category is a channel directory category and its display name.
type Category struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}
