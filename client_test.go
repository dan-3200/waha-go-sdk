package waha_test

import (
	"testing"

	"github.com/dan-3200/waha-go-sdk"
)

func TestNewClientWiresFeatures(t *testing.T) {
	client, err := waha.NewClient(waha.ClientOptions{BaseURL: "http://127.0.0.1:3000", APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}

	if client.Auth == nil || client.Channels == nil || client.Chats == nil || client.Contacts == nil ||
		client.Groups == nil || client.Labels == nil || client.Messages == nil || client.Presence == nil ||
		client.Server == nil || client.Sessions == nil {
		t.Fatal("client is missing a feature")
	}

	if client.APIKeys == nil || client.Apps == nil || client.Status == nil {
		t.Fatal("client is missing the API Keys, Apps, or Status API")
	}
}
