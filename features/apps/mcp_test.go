package apps_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dan-3200/waha-go-sdk"
	"github.com/dan-3200/waha-go-sdk/features/apps"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestMCP(t *testing.T) {
	const body = `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	const event = "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{}}\n\n"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RequestURI() != "/mcp" {
			t.Errorf("unexpected MCP request: %s %s", r.Method, r.URL.RequestURI())
		}

		wantHeaders := map[string]string{
			"Accept":               "application/json, text/event-stream",
			"Content-Type":         "application/json",
			"X-Api-Key":            "test-key",
			"Mcp-Session-Id":       "mcp-session",
			"Mcp-Protocol-Version": "2025-03-26",
		}
		for name, want := range wantHeaders {
			if r.Header.Get(name) != want {
				t.Errorf("unexpected %s header", name)
			}
		}

		request, err := io.ReadAll(r.Body)
		if err != nil || string(request) != body {
			t.Errorf("MCP request body = %s, %v", request, err)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Mcp-Session-Id", "mcp-session")
		if _, err := io.WriteString(w, event); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	client, err := waha.NewClient(waha.ClientOptions{BaseURL: server.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}

	result, err := client.Apps.MCP(context.Background(), json.RawMessage(body), apps.MCPOptions{
		SessionID: "mcp-session", ProtocolVersion: "2025-03-26",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = result.Body.Close()
	}()

	if result.Header.Get("Content-Type") != "text/event-stream" ||
		result.Header.Get("Mcp-Session-Id") != "mcp-session" {
		t.Fatalf("unexpected MCP response headers: %v", result.Header)
	}

	data, err := io.ReadAll(result.Body)
	if err != nil || string(data) != event {
		t.Fatalf("MCP response body = %q, %v", data, err)
	}
}

func TestMCPUnauthorized(t *testing.T) {
	const body = `{"jsonrpc":"2.0","id":1,"method":"ping"}`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/mcp", Accept: "application/json, text/event-stream",
		Body: body, Status: http.StatusUnauthorized,
	})
	resp, err := client.Apps.MCP(context.Background(), json.RawMessage(body), apps.MCPOptions{})
	if resp != nil {
		_ = resp.Body.Close()
		t.Fatal("MCP returned a response on HTTP error")
	}

	httpmock.CheckStatus(t, err, http.StatusUnauthorized)
}
