package proxy_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/proxy"
	"github.com/dan-3200/waha-go-sdk/features/sessions"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

const server = "proxy.example.com:3128"

func TestInfo(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method:   http.MethodPost,
		Path:     "/api/proxy/info",
		Status:   http.StatusCreated,
		Body:     `{"proxy":{"scheme":"http","server":"proxy.example.com:3128","username":"user","password":"example"}}`,
		Response: `{"source":"request","url":"http://proxy.example.com:3128","username":"user"}`,
	})
	username, password := "user", "example"
	result, err := client.Proxy.Info(context.Background(), proxy.InfoRequest{
		Proxy: proxy.Config{Scheme: "http", Server: server, Username: &username, Password: &password},
	})
	if err != nil || result == nil || result.Source != "request" || result.URL != "http://"+server ||
		result.Username == nil || *result.Username != username {
		t.Fatalf("Info = %+v, %v", result, err)
	}
}

func TestProbeConnect(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/proxy/probe/connect", Status: http.StatusOK,
		Body: `{"proxy":{"server":"proxy.example.com:3128"},"timeout":1500}`,
		Response: `{"ok":false,"error":{"code":"PROXY_TIMEOUT","message":"timeout"},` +
			`"latency":null,"address":null,"port":null}`,
	})
	timeout := 1500
	result, err := client.Proxy.ProbeConnect(context.Background(), proxy.ConnectRequest{
		Proxy: proxy.Config{Server: server}, ProxyConnectRequest: sessions.ProxyConnectRequest{Timeout: &timeout},
	})
	if err != nil || result == nil || result.OK || result.Error == nil || result.Error.Code != "PROXY_TIMEOUT" ||
		result.Latency != nil || result.Address != nil || result.Port != nil {
		t.Fatalf("ProbeConnect = %+v, %v", result, err)
	}
}

func TestProbeHTTP(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/proxy/probe/http", Status: http.StatusCreated,
		Body: `{"proxy":{"server":"proxy.example.com:3128"},"url":"https://example.com/health","method":"GET"}`,
		Response: `{"ok":true,"error":null,"url":"https://example.com/health","method":"GET",` +
			`"status":503,"latency":12.5,"body":"unavailable"}`,
	})
	result, err := client.Proxy.ProbeHTTP(context.Background(), proxy.HTTPRequest{
		Proxy: proxy.Config{Server: server},
		ProxyHTTPRequest: sessions.ProxyHTTPRequest{
			URL: "https://example.com/health", Method: http.MethodGet,
		},
	})
	if err != nil || result == nil || !result.OK {
		t.Fatalf("ProbeHTTP = %+v, %v", result, err)
	}

	if result.Status == nil || *result.Status != http.StatusServiceUnavailable ||
		result.Latency == nil || *result.Latency != 12.5 || result.Body == nil || *result.Body != "unavailable" {
		t.Fatalf("unexpected HTTP probe response: %+v", result)
	}
}

func TestProbeExitIP(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/proxy/probe/exit-ip", Status: http.StatusCreated,
		Body:     `{"proxy":{"server":"proxy.example.com:3128"}}`,
		Response: `{"ok":true,"error":null,"ip":"203.0.113.10","url":"https://ifconfig.me/ip"}`,
	})
	result, err := client.Proxy.ProbeExitIP(
		context.Background(),
		proxy.ExitIPRequest{Proxy: proxy.Config{Server: server}},
	)
	if err != nil || result == nil || !result.OK || result.IP == nil || *result.IP != "203.0.113.10" {
		t.Fatalf("ProbeExitIP = %+v, %v", result, err)
	}
}

func TestProbeWebSocket(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method:   http.MethodPost,
		Path:     "/api/proxy/probe/websocket",
		Status:   http.StatusOK,
		Body:     `{"proxy":{"server":"proxy.example.com:3128"},"url":"wss://example.com/ws","duration":1000,"pingInterval":0}`,
		Response: `{"ok":true,"error":null,"url":"wss://example.com/ws","duration":1000,"sent":0,"received":0}`,
	})
	duration, interval := 1000, 0
	result, err := client.Proxy.ProbeWebSocket(context.Background(), proxy.WebSocketRequest{
		Proxy: proxy.Config{Server: server},
		ProxyWebSocketRequest: sessions.ProxyWebSocketRequest{
			URL: "wss://example.com/ws", Duration: &duration, PingInterval: &interval,
		},
	})
	if err != nil || result == nil || !result.OK || result.Duration == nil || *result.Duration != 1000 ||
		result.Sent == nil || *result.Sent != 0 || result.Received == nil || *result.Received != 0 {
		t.Fatalf("ProbeWebSocket = %+v, %v", result, err)
	}
}
