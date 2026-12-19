package channels

import (
	"context"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA channels.
type API struct {
	client *httpclient.Client
}

// New creates the channel API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// List returns channels known to the session, optionally filtered by role.
func (a *API) List(ctx context.Context, session string, opts ListOptions) ([]Channel, error) {
	query := make(url.Values)
	if opts.Role != "" {
		query.Set("role", string(opts.Role))
	}

	var result []Channel

	err := a.client.Get(ctx, channelsPath(session), &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// Create creates a channel for the session account.
func (a *API) Create(ctx context.Context, session string, request CreateRequest) (*Channel, error) {
	var result *Channel

	err := a.client.Post(ctx, channelsPath(session), request, &result, nil)

	return result, err
}

// Get returns channel information by channel ID or invite code.
func (a *API) Get(ctx context.Context, session, id string) (*Channel, error) {
	var result *Channel

	err := a.client.Get(ctx, channelPath(session, id), &result, nil)

	return result, err
}

// Delete deletes a channel by channel ID or invite code.
func (a *API) Delete(ctx context.Context, session, id string) error {
	return a.client.Delete(ctx, channelPath(session, id), nil, nil, nil)
}

// PreviewMessages returns recent messages for a channel ID or invite code.
// A nil opts.Limit requests 10 messages. When media downloads are enabled,
// opts.DownloadMediaMIMETypes filters attachments by MIME type prefix.
func (a *API) PreviewMessages(
	ctx context.Context,
	session, id string,
	opts PreviewOptions,
) ([]ChannelMessage, error) {
	query := url.Values{"downloadMedia": {strconv.FormatBool(opts.DownloadMedia)}, "limit": {"10"}}
	if opts.Limit != nil {
		query.Set("limit", strconv.Itoa(*opts.Limit))
	}

	for _, mimeType := range opts.DownloadMediaMIMETypes {
		query.Add("downloadMediaMimetypes", mimeType)
	}

	var result []ChannelMessage

	path := channelPath(session, id) + "/messages/preview"
	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// Follow subscribes the session account to the channel.
func (a *API) Follow(ctx context.Context, session, id string) error {
	return a.client.Post(ctx, channelPath(session, id)+"/follow", nil, nil, nil)
}

// Unfollow removes the session account's subscription to the channel.
func (a *API) Unfollow(ctx context.Context, session, id string) error {
	return a.client.Post(ctx, channelPath(session, id)+"/unfollow", nil, nil, nil)
}

// Mute turns off notifications for the channel.
func (a *API) Mute(ctx context.Context, session, id string) error {
	return a.client.Post(ctx, channelPath(session, id)+"/mute", nil, nil, nil)
}

// Unmute turns on notifications for the channel.
func (a *API) Unmute(ctx context.Context, session, id string) error {
	return a.client.Post(ctx, channelPath(session, id)+"/unmute", nil, nil, nil)
}

func channelsPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/channels"
}

func channelPath(session, id string) string {
	return channelsPath(session) + "/" + apipath.Segment(id)
}
