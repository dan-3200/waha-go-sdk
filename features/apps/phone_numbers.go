package apps

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// PhoneNumberCacheAPI manages the resolved-number cache of a phone-numbers app.
type PhoneNumberCacheAPI struct {
	client *httpclient.Client
	path   string
}

// Memory lists in-memory cache entries in key order as raw JSON. The session must be running.
func (a *PhoneNumberCacheAPI) Memory(
	ctx context.Context,
	session string,
	opts CacheListOptions,
) (json.RawMessage, error) {
	return a.get(ctx, session, "memory", opts.query())
}

// Database lists persistent cache entries in ID order as raw JSON, even when the session is stopped.
func (a *PhoneNumberCacheAPI) Database(
	ctx context.Context,
	session string,
	opts CacheListOptions,
) (json.RawMessage, error) {
	return a.get(ctx, session, "db", opts.query())
}

// Stats returns statistics for both cache tiers as raw JSON.
// WAHA reports a null memory tier for stopped sessions and a null db tier when persistence is disabled.
func (a *PhoneNumberCacheAPI) Stats(ctx context.Context, session string) (json.RawMessage, error) {
	return a.get(ctx, session, "stats", nil)
}

// Purge clears all persistent cache entries and the in-memory cache if the session is running.
func (a *PhoneNumberCacheAPI) Purge(ctx context.Context, session string) error {
	return a.client.Delete(ctx, a.cachePath(session)+"/purge", nil, nil, nil)
}

func (a *PhoneNumberCacheAPI) get(
	ctx context.Context, session, resource string, query url.Values,
) (json.RawMessage, error) {
	var result json.RawMessage

	path := a.cachePath(session) + "/" + resource
	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

func (a *PhoneNumberCacheAPI) cachePath(session string) string {
	return a.path + "/" + apipath.Segment(session) + "/cache"
}

func (opts CacheListOptions) query() url.Values {
	query := make(url.Values)
	if opts.Limit != nil {
		query.Set("limit", strconv.Itoa(*opts.Limit))
	}

	if opts.Offset != nil {
		query.Set("offset", strconv.Itoa(*opts.Offset))
	}

	return query
}
