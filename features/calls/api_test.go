package calls_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/calls"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestReject(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/team%2Fprod/calls/reject", Status: http.StatusCreated,
		Body: `{"from":"123@lid","id":"call-id"}`,
	})
	err := client.Calls.Reject(context.Background(), "team/prod", calls.RejectRequest{From: "123@lid", ID: "call-id"})
	if err != nil {
		t.Fatal(err)
	}
}
