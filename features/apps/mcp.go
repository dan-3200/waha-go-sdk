package apps

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// MCPOptions supplies optional transport headers negotiated with the MCP server.
type MCPOptions struct {
	SessionID       string
	ProtocolVersion string
}

// MCP posts a JSON-RPC message to WAHA's MCP endpoint using the client's API key.
// The response may contain JSON, an event stream, or no body. The caller must close
// the response body and can read any negotiated session ID from the response headers.
func (a *API) MCP(ctx context.Context, message json.RawMessage, opts MCPOptions) (*http.Response, error) {
	headers := make(http.Header)
	if opts.SessionID != "" {
		headers.Set("Mcp-Session-Id", opts.SessionID)
	}

	if opts.ProtocolVersion != "" {
		headers.Set("Mcp-Protocol-Version", opts.ProtocolVersion)
	}

	return a.client.PostResponse(ctx, "/mcp", message, &httpclient.RequestOptions{
		Accept:  "application/json, text/event-stream",
		Headers: headers,
	})
}
