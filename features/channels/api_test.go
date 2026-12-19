package channels_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/channels"
	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

const channelJSON = `{"id":"123@newsletter","name":"News","invite":"invite-code",` +
	`"description":"Daily updates","preview":null,"role":"OWNER","verified":true,"subscribersCount":42}`

func TestList(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/channels?role=OWNER",
		Status: http.StatusOK, Response: "[" + channelJSON + "]",
	})
	result, err := client.Channels.List(context.Background(), "team/prod", channels.ListOptions{
		Role: channels.RoleOwner,
	})
	if err != nil || len(result) != 1 || result[0].ID != "123@newsletter" || result[0].Role != channels.RoleOwner {
		t.Fatalf("List = %+v, %v", result, err)
	}
}

func TestCreate(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/channels", Status: http.StatusCreated,
		Body: `{"name":"News","description":"Daily updates",` +
			`"picture":{"mimetype":"image/jpeg","url":"https://example.com/channel.jpg"}}`,
		Response: channelJSON,
	})
	result, err := client.Channels.Create(context.Background(), "default", channels.CreateRequest{
		Name:        "News",
		Description: "Daily updates",
		Picture:     &messages.File{MIMEType: "image/jpeg", URL: "https://example.com/channel.jpg"},
	})
	if err != nil || result == nil || result.Name != "News" || result.SubscribersCount != 42 {
		t.Fatalf("Create = %+v, %v", result, err)
	}

	if result.Description == nil || *result.Description != "Daily updates" {
		t.Fatalf("Create lost channel description: %+v", result)
	}
}

func TestGet(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/channels/invite%2Fcode",
		Status: http.StatusOK, Response: channelJSON,
	})
	result, err := client.Channels.Get(context.Background(), "default", "invite/code")
	if err != nil || result == nil || result.ID != "123@newsletter" || result.Preview != nil {
		t.Fatalf("Get = %+v, %v", result, err)
	}
}

func TestPreviewMessages(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK,
		Path: "/api/default/channels/invite/messages/preview?downloadMedia=true&" +
			"downloadMediaMimetypes=image%2F&downloadMediaMimetypes=video%2F&limit=5",
		Response: `[{"message":{"id":{"_serialized":"msg"}},"reactions":{"👍":4},"viewCount":9}]`,
	})
	limit := 5
	result, err := client.Channels.PreviewMessages(context.Background(), "default", "invite", channels.PreviewOptions{
		Limit: &limit, DownloadMedia: true, DownloadMediaMIMETypes: []string{"image/", "video/"},
	})
	if err != nil || len(result) != 1 || result[0].Message.ID != "msg" ||
		result[0].Reactions["👍"] != 4 || result[0].ViewCount != 9 {
		t.Fatalf("PreviewMessages = %+v, %v", result, err)
	}
}

func TestPreviewMessagesDefaults(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method:   http.MethodGet,
		Path:     "/api/default/channels/123@newsletter/messages/preview?downloadMedia=false&limit=10",
		Status:   http.StatusOK,
		Response: "[]",
	})
	if _, err := client.Channels.PreviewMessages(
		context.Background(), "default", "123@newsletter", channels.PreviewOptions{},
	); err != nil {
		t.Fatal(err)
	}
}

func TestChannelActions(t *testing.T) {
	for _, test := range []struct {
		name   string
		suffix string
		method string
		status int
		call   func(*channels.API, context.Context, string, string) error
	}{
		{"Delete", "", http.MethodDelete, http.StatusOK, (*channels.API).Delete},
		{"Follow", "/follow", http.MethodPost, http.StatusCreated, (*channels.API).Follow},
		{"Unfollow", "/unfollow", http.MethodPost, http.StatusCreated, (*channels.API).Unfollow},
		{"Mute", "/mute", http.MethodPost, http.StatusCreated, (*channels.API).Mute},
		{"Unmute", "/unmute", http.MethodPost, http.StatusCreated, (*channels.API).Unmute},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: test.method, Path: "/api/default/channels/123@newsletter" + test.suffix, Status: test.status,
			})
			if err := test.call(client.Channels, context.Background(), "default", "123@newsletter"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
