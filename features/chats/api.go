package chats

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA chats and their message history.
type API struct {
	client *httpclient.Client
}

// New creates the chat API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// List returns the server's chat list as JSON. The OpenAPI contract leaves its shape unspecified.
func (a *API) List(ctx context.Context, session string, opts ListOptions) (json.RawMessage, error) {
	query := make(url.Values)
	setSort(query, opts.SortBy, opts.SortOrder)
	setOptional(query, "merge", opts.Merge, strconv.FormatBool)
	setOptional(query, "limit", opts.Limit, strconv.Itoa)
	setOptional(query, "offset", opts.Offset, strconv.Itoa)

	var result json.RawMessage

	err := a.client.Get(ctx, chatPath(session), &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// ListMessages lists messages in a chat with pagination, filtering, and media options.
// The SDK requests 10 messages by default. Set opts.Limit to override it.
func (a *API) ListMessages(
	ctx context.Context,
	session, chatID string,
	opts ListMessagesOptions,
) ([]messages.Message, error) {
	query := opts.query()
	setSort(query, opts.SortBy, opts.SortOrder)
	query.Set("limit", "10")
	setOptional(query, "limit", opts.Limit, strconv.Itoa)
	setOptional(query, "offset", opts.Offset, strconv.Itoa)
	setOptional(query, "filter.timestamp.lte", opts.TimestampLTE, formatTimestamp)
	setOptional(query, "filter.timestamp.gte", opts.TimestampGTE, formatTimestamp)
	setOptional(query, "filter.fromMe", opts.FromMe, strconv.FormatBool)
	if opts.Ack != "" {
		query.Set("filter.ack", opts.Ack)
	}

	var result []messages.Message

	path := chatMessagesPath(session, chatID)
	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// GetMessage retrieves a message by its ID within a chat.
func (a *API) GetMessage(
	ctx context.Context,
	session, chatID, messageID string,
	opts MessageOptions,
) (*messages.Message, error) {
	path := chatMessagePath(session, chatID, messageID)
	var result *messages.Message

	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: opts.query()})

	return result, err
}

// Overview lists chat summaries with optional pagination and chat ID filters.
// Use OverviewWithBody for a filter that would produce a long query string.
func (a *API) Overview(ctx context.Context, session string, opts OverviewOptions) ([]ChatSummary, error) {
	query := make(url.Values)
	setOptional(query, "merge", opts.Merge, strconv.FormatBool)
	setOptional(query, "limit", opts.Limit, strconv.Itoa)
	setOptional(query, "offset", opts.Offset, strconv.Itoa)
	for _, id := range opts.IDs {
		query.Add("ids", id)
	}

	var result []ChatSummary

	err := a.client.Get(ctx, chatPath(session)+"/overview", &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// OverviewWithBody requests a chat overview using POST, which supports long lists of chat IDs.
func (a *API) OverviewWithBody(ctx context.Context, session string, request OverviewRequest) ([]ChatSummary, error) {
	var result []ChatSummary

	err := a.client.Post(ctx, chatPath(session)+"/overview", request, &result, nil)

	return result, err
}

// Picture returns the chat picture URL.
// Set opts.Refresh to true to request a fresh picture from WAHA.
func (a *API) Picture(ctx context.Context, session, chatID string, opts PictureOptions) (*PictureResponse, error) {
	query := make(url.Values)
	setOptional(query, "refresh", opts.Refresh, strconv.FormatBool)

	var result *PictureResponse

	path := chatIDPath(session, chatID) + "/picture"
	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// Delete deletes the chat.
func (a *API) Delete(ctx context.Context, session, chatID string) error {
	return a.client.Delete(ctx, chatIDPath(session, chatID), nil, nil, nil)
}

// ClearMessages deletes all messages in the chat.
func (a *API) ClearMessages(ctx context.Context, session, chatID string) error {
	return a.client.Delete(ctx, chatMessagesPath(session, chatID), nil, nil, nil)
}

// ReadMessages marks recent chat messages as read and returns their IDs.
// Set opts.Messages or opts.Days to limit which messages WAHA marks as read.
func (a *API) ReadMessages(
	ctx context.Context,
	session, chatID string,
	opts ReadMessagesOptions,
) (*ReadMessagesResponse, error) {
	query := make(url.Values)
	setOptional(query, "messages", opts.Messages, strconv.Itoa)
	setOptional(query, "days", opts.Days, strconv.Itoa)

	var result *ReadMessagesResponse

	path := chatMessagesPath(session, chatID) + "/read"
	err := a.client.Post(ctx, path, nil, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// EditMessage updates a message identified by its serialized WAHA message ID.
func (a *API) EditMessage(ctx context.Context, session, chatID, messageID string, request EditMessageRequest) error {
	return a.client.Put(ctx, chatMessagePath(session, chatID, messageID), request, nil, nil)
}

// DeleteMessage deletes one message using its serialized WAHA message ID.
func (a *API) DeleteMessage(ctx context.Context, session, chatID, messageID string) error {
	return a.client.Delete(ctx, chatMessagePath(session, chatID, messageID), nil, nil, nil)
}

// PinMessage pins a message for request.Duration seconds.
func (a *API) PinMessage(ctx context.Context, session, chatID, messageID string, request PinMessageRequest) error {
	return a.client.Post(ctx, chatMessagePath(session, chatID, messageID)+"/pin", request, nil, nil)
}

// UnpinMessage removes the pin from a message in the chat.
func (a *API) UnpinMessage(ctx context.Context, session, chatID, messageID string) error {
	return a.client.Post(ctx, chatMessagePath(session, chatID, messageID)+"/unpin", nil, nil, nil)
}

// Archive archives the chat and returns WAHA's response as raw JSON.
func (a *API) Archive(ctx context.Context, session, chatID string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, chatIDPath(session, chatID)+"/archive", nil, &result, nil)

	return result, err
}

// Unarchive restores the chat from the archive and returns WAHA's response as raw JSON.
func (a *API) Unarchive(ctx context.Context, session, chatID string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, chatIDPath(session, chatID)+"/unarchive", nil, &result, nil)

	return result, err
}

// MarkUnread marks the chat as unread and returns WAHA's response as raw JSON.
func (a *API) MarkUnread(ctx context.Context, session, chatID string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, chatIDPath(session, chatID)+"/unread", nil, &result, nil)

	return result, err
}

func chatIDPath(session, chatID string) string {
	return chatPath(session) + "/" + apipath.Segment(chatID)
}

func chatMessagesPath(session, chatID string) string {
	return chatIDPath(session, chatID) + "/messages"
}

func chatMessagePath(session, chatID, messageID string) string {
	return chatMessagesPath(session, chatID) + "/" + apipath.Segment(messageID)
}

func chatPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/chats"
}

func (opts MessageOptions) query() url.Values {
	query := make(url.Values)
	setOptional(query, "downloadMedia", opts.DownloadMedia, strconv.FormatBool)
	setOptional(query, "merge", opts.Merge, strconv.FormatBool)
	for _, mimeType := range opts.DownloadMediaMIMETypes {
		query.Add("downloadMediaMimetypes", mimeType)
	}

	return query
}

func setSort(query url.Values, field, order string) {
	if field != "" {
		query.Set("sortBy", field)
	}

	if order != "" {
		query.Set("sortOrder", order)
	}
}

func setOptional[T any](query url.Values, key string, value *T, format func(T) string) {
	if value != nil {
		query.Set(key, format(*value))
	}
}

func formatTimestamp(value int64) string {
	return strconv.FormatInt(value, 10)
}
