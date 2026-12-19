package messages_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKSend(t *testing.T) {
	ctx := context.Background()
	disabled := false
	text := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/sendText", Status: http.StatusCreated, Response: `{"id":"msg"}`,
		Body: `{"session":"default","chatId":"chat","text":"hi","linkPreview":false}`,
	})
	msg, err := text.Messages.SendText(ctx, messages.TextRequest{
		Session: "default", ChatID: "chat", Text: "hi", LinkPreview: &disabled,
	})
	if err != nil || msg == nil || msg.ID != "msg" {
		t.Fatalf("SendText = %+v, %v", msg, err)
	}

	voice := httpmock.NewClient(t, httpmock.Exchange{
		Method:   http.MethodPost,
		Path:     "/api/sendVoice",
		Status:   http.StatusCreated,
		Response: `{"engine":"test"}`,
		Body:     `{"session":"default","chatId":"chat","file":{"mimetype":"audio/ogg","filename":"v.ogg","data":"YQ=="},"convert":false}`,
	})
	result, err := voice.Messages.SendVoice(ctx, messages.VoiceRequest{
		Session: "default", ChatID: "chat", File: messages.File{MIMEType: "audio/ogg", Filename: "v.ogg", Data: "YQ=="},
	})
	if err != nil || string(result) != `{"engine":"test"}` {
		t.Fatalf("SendVoice = %s, %v", result, err)
	}

	video := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost,
		Path:   "/api/sendVideo",
		Status: http.StatusCreated,
		Body:   `{"session":"default","chatId":"chat","file":{"mimetype":"video/mp4","filename":"v.mp4","url":"https://example.com/v.mp4"},"convert":true}`,
	})
	media := messages.MediaRequest{
		Session: "default", ChatID: "chat",
		File: messages.File{MIMEType: "video/mp4", Filename: "v.mp4", URL: "https://example.com/v.mp4"},
	}
	if err := video.Messages.SendVideo(ctx, messages.VideoRequest{MediaRequest: media, Convert: true}); err != nil {
		t.Fatal(err)
	}
}

func TestSendTextNormalizesWEBJSID(t *testing.T) {
	for _, test := range []struct {
		name string
		id   string
	}{
		{name: "legacy field", id: `{"id":"ABC","_serialized":"true_chat_ABC"}`},
		{name: "current field", id: `{"id":"ABC","serialized":"true_chat_ABC"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPost, Path: "/api/sendText", Status: http.StatusCreated,
				Body:     `{"session":"default","chatId":"chat","text":"Oi"}`,
				Response: `{"id":` + test.id + `,"body":"Oi","ack":2}`,
			})
			result, err := client.Messages.SendText(context.Background(), messages.TextRequest{
				Session: "default", ChatID: "chat", Text: "Oi",
			})
			if err != nil || result == nil || result.ID != "true_chat_ABC" || result.Body != "Oi" || result.Ack != 2 {
				t.Fatalf("SendText = %+v, %v", result, err)
			}
		})
	}
}

func TestSDKForward(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/forwardMessage", Status: http.StatusCreated,
		Body:     `{"session":"default","chatId":"chat","messageId":"original","id":"generated"}`,
		Response: `{"id":{"_serialized":"forwarded"}}`,
	})
	result, err := client.Messages.Forward(context.Background(), messages.ForwardRequest{
		ChatRequest: messages.ChatRequest{Session: "default", ChatID: "chat"},
		MessageID:   "original",
		ID:          "generated",
	})
	if err != nil || result == nil || result.ID != "forwarded" {
		t.Fatalf("Forward = %+v, %v", result, err)
	}
}

func TestSDKRemoveReaction(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/reaction", Status: http.StatusOK,
		Body: `{"session":"default","messageId":"msg","reaction":""}`, Response: `{"ok":true}`,
	})
	result, err := client.Messages.React(context.Background(), messages.ReactionRequest{
		Session: "default", MessageID: "msg", Reaction: "",
	})
	if err != nil || string(result) != `{"ok":true}` {
		t.Fatalf("React = %s, %v", result, err)
	}
}
