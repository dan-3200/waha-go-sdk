package chats_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/chats"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKReadMessages(t *testing.T) {
	ctx := context.Background()
	zero := 0
	disabled := false
	list := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK, Response: `[{"id":"msg"}]`,
		Path: "/api/default/chats/a%2Fb/messages?downloadMedia=false&downloadMediaMimetypes=image%2F&" +
			"downloadMediaMimetypes=audio%2F&filter.fromMe=false&limit=0&offset=0",
	})
	result, err := list.Chats.ListMessages(ctx, "default", "a/b", chats.ListMessagesOptions{
		MessageOptions: chats.MessageOptions{
			DownloadMedia:          &disabled,
			DownloadMediaMIMETypes: []string{"image/", "audio/"},
		},
		Limit:  &zero,
		Offset: &zero,
		FromMe: &disabled,
	})
	if err != nil || len(result) != 1 || result[0].ID != "msg" {
		t.Fatalf("ListMessages = %+v, %v", result, err)
	}

	get := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK, Response: `{"id":"msg"}`,
		Path: "/api/default/chats/a%2Fb/messages/id%3Fx%23y",
	})
	msg, err := get.Chats.GetMessage(ctx, "default", "a/b", "id?x#y", chats.MessageOptions{})
	if err != nil || msg == nil || msg.ID != "msg" {
		t.Fatalf("GetMessage = %+v, %v", msg, err)
	}
}
