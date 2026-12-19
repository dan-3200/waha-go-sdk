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

func TestSDKChatOverview(t *testing.T) {
	merge := false
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/chats/overview?ids=a%40lid&ids=b%40lid&merge=false",
		Status:   http.StatusOK,
		Response: `[{"id":"a@lid","name":null,"picture":null,"lastMessage":{"engineField":true},"_chat":{}}]`,
	})
	result, err := client.Chats.Overview(context.Background(), "default", chats.OverviewOptions{
		Merge: &merge, IDs: []string{"a@lid", "b@lid"},
	})
	if err != nil || len(result) != 1 || result[0].ID != "a@lid" || result[0].Name != nil ||
		string(result[0].LastMessage) != `{"engineField":true}` {
		t.Fatalf("Overview = %+v, %v", result, err)
	}
}

func TestSDKReadChatMessages(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/chats/a%2Fb/messages/read?days=0&messages=30",
		Status: http.StatusCreated, Response: `{"ids":["msg"]}`,
	})
	days, count := 0, 30
	result, err := client.Chats.ReadMessages(context.Background(), "default", "a/b", chats.ReadMessagesOptions{
		Days: &days, Messages: &count,
	})
	if err != nil || result == nil || len(result.IDs) != 1 || result.IDs[0] != "msg" {
		t.Fatalf("ReadMessages = %+v, %v", result, err)
	}
}

func TestSDKEditMessage(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/chats/a%2Fb/messages/id%3Fx%23y",
		Status: http.StatusOK, Body: `{"text":"edited","linkPreview":false}`,
	})
	preview := false
	err := client.Chats.EditMessage(context.Background(), "default", "a/b", "id?x#y", chats.EditMessageRequest{
		Text: "edited", LinkPreview: &preview,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKChatOverviewWithBody(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/team%2Fprod/chats/overview", Status: http.StatusCreated,
		Body:     `{"pagination":{"merge":false,"offset":0},"filter":{"ids":["a@lid","b@lid"]}}`,
		Response: `[{"id":"a@lid","name":null,"picture":null,"lastMessage":null,"_chat":{}}]`,
	})
	merge, offset := false, 0
	result, err := client.Chats.OverviewWithBody(context.Background(), "team/prod", chats.OverviewRequest{
		Pagination: chats.OverviewPagination{Merge: &merge, Offset: &offset},
		Filter:     &chats.OverviewFilter{IDs: []string{"a@lid", "b@lid"}},
	})
	if err != nil || len(result) != 1 || result[0].ID != "a@lid" {
		t.Fatalf("OverviewWithBody = %+v, %v", result, err)
	}
}

func TestSDKChatPicture(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/chats/a%2Fb/picture?refresh=false",
		Status: http.StatusOK, Response: `{"url":"https://example.com/picture.jpg"}`,
	})
	refresh := false
	result, err := client.Chats.Picture(context.Background(), "default", "a/b", chats.PictureOptions{Refresh: &refresh})
	if err != nil || result == nil || result.URL != "https://example.com/picture.jpg" {
		t.Fatalf("Picture = %+v, %v", result, err)
	}
}

func TestSDKDeleteChat(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/default/chats/a%2Fb", Status: http.StatusOK,
	})
	if err := client.Chats.Delete(context.Background(), "default", "a/b"); err != nil {
		t.Fatal(err)
	}
}

func TestSDKClearChatMessages(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/default/chats/a%2Fb/messages", Status: http.StatusNotFound,
	})
	err := client.Chats.ClearMessages(context.Background(), "default", "a/b")
	httpmock.CheckStatus(t, err, http.StatusNotFound)
}
