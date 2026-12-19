package server

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA server diagnostics.
type API struct {
	client *httpclient.Client
}

// New creates the server API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Ping checks whether the WAHA HTTP server is responding.
func (a *API) Ping(ctx context.Context) (*Pong, error) {
	var result *Pong

	err := a.client.Get(ctx, "/ping", &result, nil)

	return result, err
}

// Health returns WAHA's health report.
func (a *API) Health(ctx context.Context) (*Health, error) {
	var result *Health

	err := a.client.Get(ctx, "/health", &result, nil)

	return result, err
}

// Version returns version and environment information reported by WAHA.
func (a *API) Version(ctx context.Context) (*Environment, error) {
	var result *Environment

	err := a.client.Get(ctx, "/api/server/version", &result, nil)

	return result, err
}

// Environment returns the server environment as raw JSON.
// Set opts.All to true to request all environment variables, which may contain secrets.
func (a *API) Environment(ctx context.Context, opts EnvironmentOptions) (json.RawMessage, error) {
	query := make(url.Values)
	if opts.All != nil {
		query.Set("all", strconv.FormatBool(*opts.All))
	}

	var result json.RawMessage

	err := a.client.Get(ctx, "/api/server/environment", &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// Status returns the server's start time, uptime, and worker information.
func (a *API) Status(ctx context.Context) (*StatusResponse, error) {
	var result *StatusResponse

	err := a.client.Get(ctx, "/api/server/status", &result, nil)

	return result, err
}

// Stop requests server shutdown. Set request.Force to true to terminate immediately.
// Whether WAHA restarts depends on how it is supervised.
func (a *API) Stop(ctx context.Context, request StopRequest) (*StopResponse, error) {
	var result *StopResponse

	err := a.client.Post(ctx, "/api/server/stop", request, &result, nil)

	return result, err
}

// CPUProfile collects a Node.js CPU profile and returns its file bytes.
// When opts.Seconds is nil, WAHA defaults to 30 seconds. Configure an HTTP client
// timeout longer than the capture duration.
func (a *API) CPUProfile(ctx context.Context, opts CPUProfileOptions) ([]byte, error) {
	query := make(url.Values)
	if opts.Seconds != nil {
		query.Set("seconds", strconv.Itoa(*opts.Seconds))
	}

	var result []byte

	err := a.client.Get(ctx, "/api/server/debug/cpu", &result, &httpclient.RequestOptions{Query: query})

	return result, err
}

// HeapSnapshot returns the Node.js heap snapshot as file bytes.
// The snapshot may contain sensitive server data.
func (a *API) HeapSnapshot(ctx context.Context) ([]byte, error) {
	var result []byte

	err := a.client.Get(ctx, "/api/server/debug/heapsnapshot", &result, nil)

	return result, err
}

// BrowserTrace collects a Chrome DevTools trace for the session and returns its file bytes.
// The default is 30 seconds and all categories. Configure an HTTP client timeout
// longer than the capture duration.
func (a *API) BrowserTrace(ctx context.Context, session string, opts BrowserTraceOptions) ([]byte, error) {
	seconds := 30
	if opts.Seconds != nil {
		seconds = *opts.Seconds
	}

	categories := opts.Categories
	if len(categories) == 0 {
		categories = []string{"*"}
	}

	query := url.Values{"seconds": {strconv.Itoa(seconds)}, "categories": categories}
	path := "/api/server/debug/browser/trace/" + apipath.Segment(session)

	var result []byte

	err := a.client.Get(ctx, path, &result, &httpclient.RequestOptions{Query: query})

	return result, err
}
