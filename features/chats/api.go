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

type API struct {
	client *httpclient.Client
}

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

	path := chatPath(session) + "/" + apipath.Segment(chatID) + "/messages"
	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

func (a *API) GetMessage(
	ctx context.Context,
	session, chatID, messageID string,
	opts MessageOptions,
) (*messages.Message, error) {
	path := chatPath(session) + "/" + apipath.Segment(chatID) + "/messages/" + apipath.Segment(messageID)
	var result *messages.Message

	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: opts.query()})

	return result, err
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
