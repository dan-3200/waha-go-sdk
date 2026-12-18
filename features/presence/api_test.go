package presence_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/presence"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSetAndSubscribe(t *testing.T) {
	ctx := context.Background()
	online := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/presence", Status: http.StatusCreated,
		Body: `{"presence":"online"}`,
	})
	if err := online.Presence.Set(ctx, "default", presence.SetRequest{Presence: presence.StatusOnline}); err != nil {
		t.Fatal(err)
	}

	typing := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/presence", Status: http.StatusCreated,
		Body: `{"chatId":"chat@lid","presence":"typing"}`,
	})
	if err := typing.Presence.Set(ctx, "default", presence.SetRequest{
		ChatID: "chat@lid", Presence: presence.StatusTyping,
	}); err != nil {
		t.Fatal(err)
	}

	subscribe := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/a%2Fb/presence/chat%3Fx/subscribe", Status: http.StatusCreated,
	})
	if err := subscribe.Presence.Subscribe(ctx, "a/b", "chat?x"); err != nil {
		t.Fatal(err)
	}
}

func TestListAndGet(t *testing.T) {
	ctx := context.Background()
	response := `{"id":"chat@lid","presences":[{"participant":"user@lid","lastKnownPresence":"paused"}]}`
	list := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/presence", Response: "[" + response + "]", Status: http.StatusOK,
	})
	items, err := list.Presence.List(ctx, "default")
	if err != nil || len(items) != 1 || items[0].ID != "chat@lid" {
		t.Fatalf("List = %+v, %v", items, err)
	}

	get := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/presence/chat@lid", Response: response, Status: http.StatusOK,
	})
	chat, err := get.Presence.Get(ctx, "default", "chat@lid")
	if err != nil || chat == nil || len(chat.Presences) != 1 {
		t.Fatalf("Get = %+v, %v", chat, err)
	}

	if participant := chat.Presences[0]; participant.LastKnownPresence != presence.StatusPaused ||
		participant.LastSeen != nil {
		t.Fatalf("unexpected participant: %+v", participant)
	}
}
