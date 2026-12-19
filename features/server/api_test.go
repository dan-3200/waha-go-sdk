package server_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/server"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKErrors(t *testing.T) {
	ctx := context.Background()
	unhealthy := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/health", Status: http.StatusServiceUnavailable,
	})
	_, err := unhealthy.Server.Health(ctx)
	httpmock.CheckStatus(t, err, http.StatusServiceUnavailable)

	cancelledCtx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = unhealthy.Server.Ping(cancelledCtx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Ping error = %v, want context.Canceled", err)
	}
}

func TestSDKServerEnvironment(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/environment?all=false",
		Status: http.StatusOK, Response: `{"WAHA_ENGINE":"WEBJS"}`,
	})
	all := false
	result, err := client.Server.Environment(context.Background(), server.EnvironmentOptions{All: &all})
	if err != nil || string(result) != `{"WAHA_ENGINE":"WEBJS"}` {
		t.Fatalf("Environment = %s, %v", result, err)
	}
}

func TestSDKServerStatus(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/status", Status: http.StatusOK,
		Response: `{"startTimestamp":1712345678901,"uptime":1520.5,"worker":{"id":"waha"}}`,
	})
	result, err := client.Server.Status(context.Background())
	if err != nil || result == nil || result.StartTimestamp != 1712345678901 || result.Uptime != 1520.5 ||
		result.Worker.ID == nil || *result.Worker.ID != "waha" {
		t.Fatalf("Status = %+v, %v", result, err)
	}
}

func TestSDKServerStop(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/server/stop", Status: http.StatusCreated,
		Body: `{"force":true}`, Response: `{"stopping":true}`,
	})
	result, err := client.Server.Stop(context.Background(), server.StopRequest{Force: true})
	if err != nil || result == nil || !result.Stopping {
		t.Fatalf("Stop = %+v, %v", result, err)
	}
}

func TestSDKServerCPUProfile(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/debug/cpu?seconds=5",
		Status: http.StatusOK, Response: `{"nodes":[]}`,
	})
	seconds := 5
	data, err := client.Server.CPUProfile(context.Background(), server.CPUProfileOptions{Seconds: &seconds})
	if err != nil || string(data) != `{"nodes":[]}` {
		t.Fatalf("CPUProfile = %q, %v", data, err)
	}
}

func TestSDKServerHeapSnapshot(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/debug/heapsnapshot",
		Status: http.StatusOK, Response: `{"snapshot":{"meta":{}}}`,
	})
	data, err := client.Server.HeapSnapshot(context.Background())
	if err != nil || string(data) != `{"snapshot":{"meta":{}}}` {
		t.Fatalf("HeapSnapshot = %q, %v", data, err)
	}
}

func TestSDKServerBrowserTrace(t *testing.T) {
	ctx := context.Background()
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/debug/browser/trace/a%2Fb?categories=net&categories=v8&seconds=3",
		Status: http.StatusOK, Response: `{"traceEvents":[]}`,
	})
	seconds := 3
	data, err := client.Server.BrowserTrace(ctx, "a/b", server.BrowserTraceOptions{
		Seconds: &seconds, Categories: []string{"net", "v8"},
	})
	if err != nil || string(data) != `{"traceEvents":[]}` {
		t.Fatalf("BrowserTrace = %q, %v", data, err)
	}

	defaults := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/debug/browser/trace/default?categories=%2A&seconds=30",
		Status: http.StatusOK, Response: `{"traceEvents":[]}`,
	})
	_, err = defaults.Server.BrowserTrace(ctx, "default", server.BrowserTraceOptions{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKServerVersion(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/server/version", Status: http.StatusOK,
		Response: `{"version":"2026.11.1","engine":"WEBJS","tier":"CORE","browser":"/usr/bin/chromium",` +
			`"platform":"linux/x64","worker":{"id":null}}`,
	})
	result, err := client.Server.Version(context.Background())
	if err != nil || result == nil || result.Version != "2026.11.1" || result.Engine != "WEBJS" ||
		result.Tier != "CORE" || result.Worker.ID != nil {
		t.Fatalf("Version = %+v, %v", result, err)
	}
}
