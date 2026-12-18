package sessions

import (
	"context"
	"net/url"
	"strconv"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

const basePath = "/api/sessions"

// API provides access to WAHA session endpoints.
type API struct {
	client *httpclient.Client
}

// New uses the shared WAHA HTTP client for session calls.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

func (a *API) List(ctx context.Context, opts ListOptions) ([]Info, error) {
	var result []Info

	err := a.client.Get(ctx, basePath, &result, opts.requestOptions())

	return result, err
}

func (a *API) Get(ctx context.Context, name string, opts GetOptions) (*Info, error) {
	var result *Info

	err := a.client.Get(ctx, sessionPath(name), &result, opts.requestOptions())

	return result, err
}

func (a *API) Create(ctx context.Context, request CreateRequest) (*Session, error) {
	var result *Session

	err := a.client.Post(ctx, basePath, request, &result, nil)

	return result, err
}

func (a *API) Update(ctx context.Context, name string, request UpdateRequest) (*Session, error) {
	var result *Session

	err := a.client.Put(ctx, sessionPath(name), request, &result, nil)

	return result, err
}

func (a *API) Delete(ctx context.Context, name string) error {
	return a.client.Delete(ctx, sessionPath(name), nil, nil, nil)
}

func (a *API) Me(ctx context.Context, name string) (*MeInfo, error) {
	var result *MeInfo

	err := a.client.Get(ctx, sessionPath(name)+"/me", &result, nil)

	return result, err
}

func (a *API) Capping(ctx context.Context, name string) (*MessageCapping, error) {
	var result *MessageCapping

	err := a.client.Get(ctx, sessionPath(name)+"/capping", &result, nil)

	return result, err
}

func (a *API) Timelock(ctx context.Context, name string) (*ReachoutTimelock, error) {
	var result *ReachoutTimelock

	err := a.client.Get(ctx, sessionPath(name)+"/timelock", &result, nil)

	return result, err
}

func (a *API) Start(ctx context.Context, name string) (*Session, error) {
	var result *Session

	err := a.client.Post(ctx, sessionPath(name)+"/start", nil, &result, nil)

	return result, err
}

func (a *API) Stop(ctx context.Context, name string) (*Session, error) {
	var result *Session

	err := a.client.Post(ctx, sessionPath(name)+"/stop", nil, &result, nil)

	return result, err
}

func (a *API) Restart(ctx context.Context, name string) (*Session, error) {
	var result *Session

	err := a.client.Post(ctx, sessionPath(name)+"/restart", nil, &result, nil)

	return result, err
}

func (a *API) Logout(ctx context.Context, name string, request *LogoutRequest) (*Session, error) {
	var body any

	if request != nil {
		body = request
	}

	var result *Session

	err := a.client.Post(ctx, sessionPath(name)+"/logout", body, &result, nil)

	return result, err
}

func (a *API) ProxyInfo(ctx context.Context, name string) (*ProxyInfo, error) {
	var result *ProxyInfo

	err := a.client.Post(ctx, sessionPath(name)+"/proxy/info", nil, &result, nil)

	return result, err
}

func (a *API) ProbeConnect(ctx context.Context, name string, request ProxyConnectRequest) (*ProxyConnectResult, error) {
	var result *ProxyConnectResult

	err := a.client.Post(ctx, sessionPath(name)+"/proxy/probe/connect", request, &result, nil)

	return result, err
}

func (a *API) ProbeHTTP(ctx context.Context, name string, request ProxyHTTPRequest) (*ProxyHTTPResult, error) {
	var result *ProxyHTTPResult

	err := a.client.Post(ctx, sessionPath(name)+"/proxy/probe/http", request, &result, nil)

	return result, err
}

func (a *API) ProbeExitIP(ctx context.Context, name string, request ProxyExitIPRequest) (*ProxyExitIPResult, error) {
	var result *ProxyExitIPResult

	err := a.client.Post(ctx, sessionPath(name)+"/proxy/probe/exit-ip", request, &result, nil)

	return result, err
}

func (a *API) ProbeWebSocket(
	ctx context.Context,
	name string,
	request ProxyWebSocketRequest,
) (*ProxyWebSocketResult, error) {
	var result *ProxyWebSocketResult

	err := a.client.Post(ctx, sessionPath(name)+"/proxy/probe/websocket", request, &result, nil)

	return result, err
}

func sessionPath(name string) string {
	return basePath + "/" + apipath.Segment(name)
}

func (opts ListOptions) requestOptions() *httpclient.RequestOptions {
	request := GetOptions{Expand: opts.Expand}.requestOptions()
	if opts.All != nil {
		request.Query.Set("all", strconv.FormatBool(*opts.All))
	}

	return request
}

func (opts GetOptions) requestOptions() *httpclient.RequestOptions {
	query := make(url.Values)
	for _, expand := range opts.Expand {
		query.Add("expand", string(expand))
	}

	return &httpclient.RequestOptions{Query: query}
}
