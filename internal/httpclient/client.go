package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClientOptions configures the WAHA HTTP client.
type ClientOptions struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// RequestOptions sets query parameters and request headers.
type RequestOptions struct {
	Query       url.Values
	ContentType string
	Accept      string
	Headers     http.Header
}

// Client sends HTTP requests to a WAHA server.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// HTTPError reports a non-2xx response from WAHA.
type HTTPError struct {
	Method     string
	Path       string
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("waha: %s %s returned HTTP %d", e.Method, e.Path, e.StatusCode)
}

// NewClient creates a client. Redirects are returned as HTTP errors so the API
// key is only sent to the configured server.
func NewClient(opts ClientOptions) (*Client, error) {
	base, err := url.Parse(opts.BaseURL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") ||
		base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, errors.New("waha: expected an HTTP or HTTPS base URL without credentials, query, or fragment")
	}
	if strings.TrimSpace(opts.APIKey) == "" {
		return nil, errors.New("waha: API key is required")
	}

	httpClient := http.Client{Timeout: 30 * time.Second}
	if opts.HTTPClient != nil {
		httpClient = *opts.HTTPClient
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &Client{strings.TrimRight(base.String(), "/"), opts.APIKey, &httpClient}, nil
}

func (c *Client) Get(ctx context.Context, path string, out any, opts *RequestOptions) error {
	return c.request(ctx, http.MethodGet, path, nil, out, opts)
}

func (c *Client) Post(ctx context.Context, path string, body, out any, opts *RequestOptions) error {
	return c.request(ctx, http.MethodPost, path, body, out, opts)
}

// PostResponse returns an open response body on success. The caller must close it.
func (c *Client) PostResponse(
	ctx context.Context,
	path string,
	body any,
	opts *RequestOptions,
) (*http.Response, error) {
	return c.do(ctx, http.MethodPost, path, body, opts)
}

func (c *Client) Put(ctx context.Context, path string, body, out any, opts *RequestOptions) error {
	return c.request(ctx, http.MethodPut, path, body, out, opts)
}

func (c *Client) Delete(ctx context.Context, path string, body, out any, opts *RequestOptions) error {
	return c.request(ctx, http.MethodDelete, path, body, out, opts)
}

// Pass nil as out to discard the response, *string for text, *[]byte for raw
// bytes, or a pointer to a Go value to decode JSON.
func (c *Client) request(ctx context.Context, method, path string, body, out any, opts *RequestOptions) error {
	resp, err := c.do(ctx, method, path, body, opts)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return decodeBody(resp.Body, out)
}

func (c *Client) do(ctx context.Context, method, path string, body any, opts *RequestOptions) (*http.Response, error) {
	target, err := url.ParseRequestURI(path)
	if err != nil || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return nil, errors.New("waha: request path must start with a single slash")
	}
	query, err := url.ParseQuery(target.RawQuery)
	if err != nil {
		return nil, fmt.Errorf("waha: invalid request query: %w", err)
	}
	if opts != nil {
		for name, values := range opts.Query {
			query[name] = values
		}
	}
	target.RawQuery = query.Encode()

	reader, contentType, err := encodeBody(body, opts)
	if err != nil {
		return nil, fmt.Errorf("waha: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+target.String(), reader)
	if err != nil {
		return nil, fmt.Errorf("waha: build request: %w", err)
	}
	req.Header = requestHeaders(opts, c.apiKey, contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("waha: send %s %s: %w", method, target.EscapedPath(), err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = resp.Body.Close()

		return nil, &HTTPError{Method: method, Path: target.EscapedPath(), StatusCode: resp.StatusCode}
	}

	return resp, nil
}

func requestHeaders(opts *RequestOptions, apiKey, contentType string) http.Header {
	headers := make(http.Header)
	if opts != nil {
		if opts.Headers != nil {
			headers = opts.Headers.Clone()
		}

		if opts.Accept != "" {
			headers.Set("Accept", opts.Accept)
		}
	}

	headers.Set("X-Api-Key", apiKey)
	if contentType != "" {
		headers.Set("Content-Type", contentType)
	}

	return headers
}

func encodeBody(body any, opts *RequestOptions) (io.Reader, string, error) {
	switch value := body.(type) {
	case nil:
		return nil, "", nil
	case io.Reader:
		if opts != nil {
			return value, opts.ContentType, nil
		}

		return value, "", nil
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return nil, "", err
		}

		return bytes.NewReader(data), "application/json", nil
	}
}

func decodeBody(body io.Reader, out any) error {
	if out == nil {
		_, err := io.Copy(io.Discard, body)

		return err
	}

	data, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("waha: read response: %w", err)
	}
	if len(data) == 0 {
		return nil
	}
	switch value := out.(type) {
	case *string:
		if value != nil {
			*value = string(data)
			return nil
		}
	case *[]byte:
		if value != nil {
			*value = data
			return nil
		}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("waha: decode response: %w", err)
	}

	return nil
}
