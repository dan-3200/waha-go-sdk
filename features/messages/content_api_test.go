package messages_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKSendPoll(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/sendPoll", Status: http.StatusCreated,
		Body: `{"session":"default","chatId":"chat","id":"new","reply_to":"old",` +
			`"poll":{"name":"Lunch?","options":["Yes","No"],"multipleAnswers":false}}`,
		Response: `{"id":"poll-id"}`,
	})
	poll, err := client.Messages.SendPoll(context.Background(), messages.PollRequest{
		ChatRequest: messages.ChatRequest{Session: "default", ChatID: "chat"},
		Poll:        messages.Poll{Name: "Lunch?", Options: []string{"Yes", "No"}},
		ID:          "new",
		ReplyTo:     "old",
	})
	if err != nil || string(poll) != `{"id":"poll-id"}` {
		t.Fatalf("SendPoll = %s, %v", poll, err)
	}
}

func TestSDKSendPollVote(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/sendPollVote", Status: http.StatusCreated,
		Body: `{"session":"default","chatId":"chat","pollMessageId":"poll-id","pollServerId":42,"votes":["Yes"]}`,
	})
	serverID := int64(42)
	err := client.Messages.SendPollVote(context.Background(), messages.PollVoteRequest{
		ChatRequest:   messages.ChatRequest{Session: "default", ChatID: "chat"},
		PollMessageID: "poll-id",
		PollServerID:  &serverID,
		Votes:         []string{"Yes"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKSendContactVCard(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/sendContactVcard", Status: http.StatusCreated,
		Body: `{"session":"default","chatId":"chat","contacts":[` +
			`{"vcard":"BEGIN:VCARD\nEND:VCARD"},{"fullName":"Jane","phoneNumber":"+123","whatsappId":"123"}]}`,
	})
	err := client.Messages.SendContactVCard(context.Background(), messages.ContactVCardRequest{
		ChatRequest: messages.ChatRequest{Session: "default", ChatID: "chat"},
		Contacts: []messages.VCardContact{
			{VCard: "BEGIN:VCARD\nEND:VCARD"},
			{FullName: "Jane", PhoneNumber: "+123", WhatsAppID: "123"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKSendButtonReply(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost,
		Path:   "/api/send/buttons/reply",
		Status: http.StatusCreated,
		Body:   `{"session":"default","chatId":"chat","replyTo":"msg","selectedButtonID":"yes","selectedDisplayText":"Yes"}`,
	})
	err := client.Messages.SendButtonReply(context.Background(), messages.ButtonReplyRequest{
		ChatRequest:         messages.ChatRequest{Session: "default", ChatID: "chat"},
		ReplyTo:             "msg",
		SelectedButtonID:    "yes",
		SelectedDisplayText: "Yes",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKNewMessageID(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/new-message-id",
		Status: http.StatusOK, Response: `{"id":"generated"}`,
	})
	result, err := client.Messages.NewMessageID(context.Background(), "team/prod")
	if err != nil || result == nil || result.ID != "generated" {
		t.Fatalf("NewMessageID = %+v, %v", result, err)
	}
}

func TestSDKSendSticker(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost,
		Path:   "/api/sendSticker",
		Status: http.StatusCreated,
		Body:   `{"session":"default","chatId":"chat","file":{"mimetype":"image/webp","data":"d2VicA=="},"reply_to":"msg"}`,
	})
	err := client.Messages.SendSticker(context.Background(), messages.StickerRequest{
		ChatRequest: messages.ChatRequest{Session: "default", ChatID: "chat"},
		File:        messages.File{MIMEType: "image/webp", Data: "d2VicA=="},
		ReplyTo:     "msg",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKSendLinkCustomPreview(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/send/link-custom-preview", Status: http.StatusCreated,
		Body: `{"session":"default","chatId":"chat","text":"https://example.com","linkPreviewHighQuality":false,` +
			`"preview":{"url":"https://example.com","title":"Example","description":"Description",` +
			`"image":{"url":"https://example.com/image.webp"}}}`,
		Response: `{"engineData":"preview"}`,
	})
	highQuality := false
	result, err := client.Messages.SendLinkCustomPreview(context.Background(), messages.LinkCustomPreviewRequest{
		ChatRequest:            messages.ChatRequest{Session: "default", ChatID: "chat"},
		Text:                   "https://example.com",
		LinkPreviewHighQuality: &highQuality,
		Preview: messages.LinkPreviewData{
			URL: "https://example.com", Title: "Example", Description: "Description",
			Image: &messages.LinkPreviewImage{URL: "https://example.com/image.webp"},
		},
	})
	if err != nil || string(result) != `{"engineData":"preview"}` {
		t.Fatalf("SendLinkCustomPreview = %s, %v", result, err)
	}
}

func TestSDKSendList(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/sendList", Status: http.StatusCreated,
		Body: `{"session":"default","chatId":"chat","message":{"title":"Menu","button":"Open",` +
			`"sections":[{"title":"Main","rows":[{"title":"First","rowId":"first"}]}]}}`,
		Response: `{"engineData":"list"}`,
	})
	result, err := client.Messages.SendList(context.Background(), messages.ListRequest{
		ChatRequest: messages.ChatRequest{Session: "default", ChatID: "chat"},
		Message: messages.ListMessage{
			Title: "Menu", Button: "Open",
			Sections: []messages.ListSection{
				{Title: "Main", Rows: []messages.ListRow{{Title: "First", RowID: "first"}}},
			},
		},
	})
	if err != nil || string(result) != `{"engineData":"list"}` {
		t.Fatalf("SendList = %s, %v", result, err)
	}
}
