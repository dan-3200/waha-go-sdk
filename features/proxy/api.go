package proxy

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

const basePath = "/api/proxy"

// API runs WAHA diagnostics for a proxy supplied in the request.
type API struct {
	client *httpclient.Client
}

// New creates the proxy API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// Info returns the supplied proxy's URL with credentials removed from the URL.
func (a *API) Info(ctx context.Context, request InfoRequest) (*Info, error) {
	var result *Info

	err := a.client.Post(ctx, basePath+"/info", request, &result, nil)

	return result, err
}

// ProbeConnect checks whether WAHA can connect to the supplied proxy server.
func (a *API) ProbeConnect(ctx context.Context, request ConnectRequest) (*ConnectResult, error) {
	var result *ConnectResult

	err := a.client.Post(ctx, basePath+"/probe/connect", request, &result, nil)

	return result, err
}

// ProbeHTTP checks whether a target responds to an HTTP request through the supplied proxy.
func (a *API) ProbeHTTP(ctx context.Context, request HTTPRequest) (*HTTPResult, error) {
	var result *HTTPResult

	err := a.client.Post(ctx, basePath+"/probe/http", request, &result, nil)

	return result, err
}

// ProbeExitIP reports the public IP observed by the configured endpoint through the supplied proxy.
func (a *API) ProbeExitIP(ctx context.Context, request ExitIPRequest) (*ExitIPResult, error) {
	var result *ExitIPResult

	err := a.client.Post(ctx, basePath+"/probe/exit-ip", request, &result, nil)

	return result, err
}

// ProbeWebSocket checks whether the supplied proxy keeps a WebSocket connection open.
// Configure an HTTP client timeout that covers both connection setup and the probe duration.
func (a *API) ProbeWebSocket(ctx context.Context, request WebSocketRequest) (*WebSocketResult, error) {
	var result *WebSocketResult

	err := a.client.Post(ctx, basePath+"/probe/websocket", request, &result, nil)

	return result, err
}
