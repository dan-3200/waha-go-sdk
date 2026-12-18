package server_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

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
