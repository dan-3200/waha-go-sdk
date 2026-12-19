package proxy

import "github.com/dan-3200/waha-go-sdk/features/sessions"

// Config describes a proxy server and its optional credentials.
type Config = sessions.ProxyConfig

// InfoRequest supplies the proxy whose connection details WAHA should report.
type InfoRequest struct {
	Proxy Config `json:"proxy"`
}

// ConnectRequest supplies a proxy and an optional timeout in milliseconds.
type ConnectRequest struct {
	Proxy Config `json:"proxy"`
	sessions.ProxyConnectRequest
}

// HTTPRequest supplies a proxy and optional HTTP probe settings.
// WAHA uses HEAD by default and treats any HTTP response as reachable.
type HTTPRequest struct {
	Proxy Config `json:"proxy"`
	sessions.ProxyHTTPRequest
}

// ExitIPRequest supplies a proxy and an optional endpoint to report its public IP.
type ExitIPRequest struct {
	Proxy Config `json:"proxy"`
	sessions.ProxyExitIPRequest
}

// WebSocketRequest supplies a proxy and optional WebSocket probe settings.
// The timeout, duration, and ping interval are in milliseconds. A zero ping interval keeps the connection idle.
type WebSocketRequest struct {
	Proxy Config `json:"proxy"`
	sessions.ProxyWebSocketRequest
}

// Info describes the source and URL of a proxy.
type Info = sessions.ProxyInfo

// ConnectResult reports connection success, latency, address, or a probe error.
type ConnectResult = sessions.ProxyConnectResult

// HTTPResult reports the target's HTTP response or a probe error.
type HTTPResult = sessions.ProxyHTTPResult

// ExitIPResult reports the proxy's public IP or a probe error.
type ExitIPResult = sessions.ProxyExitIPResult

// WebSocketResult reports connection duration, message counts, or a probe error.
type WebSocketResult = sessions.ProxyWebSocketResult
