package status_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/features/status"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSendText(t *testing.T) {
	const response = `{"id":"status-id","engineData":true}`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/team%2Fprod/status/text", Status: http.StatusCreated,
		Body: `{"id":"status-id","contacts":["123@lid"],"canBeReshared":false,"text":"Update",` +
			`"backgroundColor":"#38b42f","font":0,"linkPreview":false,"linkPreviewHighQuality":false}`,
		Response: response,
	})
	no := false
	result, err := client.Status.SendText(context.Background(), "team/prod", status.TextRequest{
		PublishOptions: status.PublishOptions{
			ID: "status-id", Contacts: []string{"123@lid"}, CanBeReshared: &no,
		},
		Text: "Update", BackgroundColor: "#38b42f", LinkPreview: &no, LinkPreviewHighQuality: &no,
	})
	if err != nil || string(result) != response {
		t.Fatalf("SendText = %s, %v", result, err)
	}
}

func TestSendImage(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/status/image", Status: http.StatusCreated,
		Body: `{"file":{"mimetype":"image/jpeg","url":"https://example.com/status.jpg"},"caption":"Photo"}`,
	})
	result, err := client.Status.SendImage(context.Background(), "default", status.ImageRequest{
		File:    messages.File{MIMEType: "image/jpeg", URL: "https://example.com/status.jpg"},
		Caption: "Photo",
	})
	if err != nil || result != nil {
		t.Fatalf("SendImage = %s, %v", result, err)
	}
}

func TestSendVoice(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/status/voice", Status: http.StatusCreated,
		Body: `{"contacts":[],"file":{"mimetype":"audio/ogg; codecs=opus","filename":"status.ogg","data":"YWJj"},` +
			`"convert":false,"backgroundColor":"#38b42f"}`,
	})
	_, err := client.Status.SendVoice(context.Background(), "default", status.VoiceRequest{
		PublishOptions:  status.PublishOptions{Contacts: []string{}},
		File:            messages.File{MIMEType: "audio/ogg; codecs=opus", Filename: "status.ogg", Data: "YWJj"},
		BackgroundColor: "#38b42f",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSendVideo(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/status/video", Status: http.StatusCreated,
		Body: `{"file":{"mimetype":"video/mp4","filename":"status.mp4","url":"https://example.com/status.mp4"},` +
			`"convert":true,"caption":"Video"}`,
	})
	_, err := client.Status.SendVideo(context.Background(), "default", status.VideoRequest{
		File:    messages.File{MIMEType: "video/mp4", Filename: "status.mp4", URL: "https://example.com/status.mp4"},
		Convert: true,
		Caption: "Video",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDelete(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/status/delete", Status: http.StatusCreated,
		Body: `{"id":"sent-status","contacts":["123@lid"]}`,
	})
	err := client.Status.Delete(context.Background(), "default", status.DeleteRequest{
		ID: "sent-status", Contacts: []string{"123@lid"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewMessageID(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/status/new-message-id",
		Status: http.StatusOK, Response: `{"id":"generated"}`,
	})
	result, err := client.Status.NewMessageID(context.Background(), "team/prod")
	if err != nil || result == nil || result.ID != "generated" {
		t.Fatalf("NewMessageID = %+v, %v", result, err)
	}
}
