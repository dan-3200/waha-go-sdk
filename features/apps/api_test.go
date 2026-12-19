package apps_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/apps"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestList(t *testing.T) {
	const response = `[{"id":"phone","session":"team/prod","app":"phone-numbers","config":{}}]`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/apps?session=team%2Fprod",
		Status: http.StatusOK, Response: response,
	})
	result, err := client.Apps.List(context.Background(), "team/prod")
	if err != nil || string(result) != response {
		t.Fatalf("List = %s, %v", result, err)
	}
}

func TestCreate(t *testing.T) {
	const body = `{"enabled":false,"id":"example","session":"default","app":"chatwoot",` +
		`"config":{"options":{"tags":["support"]}}}`
	const response = `{"id":"example","result":{"custom":true}}`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/apps", Status: http.StatusCreated, Body: body, Response: response,
	})
	enabled := false
	result, err := client.Apps.Create(context.Background(), apps.App{
		Enabled: &enabled, ID: "example", Session: "default", App: apps.NameChatwoot,
		Config: map[string]any{"options": map[string]any{"tags": []string{"support"}}},
	})
	if err != nil || string(result) != response {
		t.Fatalf("Create = %s, %v", result, err)
	}
}

func TestGet(t *testing.T) {
	const response = `{"id":"a/b","app":"calls","config":{"mode":"example"},"extra":true}`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/apps/a%2Fb", Status: http.StatusOK, Response: response,
	})
	result, err := client.Apps.Get(context.Background(), "a/b")
	if err != nil || string(result) != response {
		t.Fatalf("Get = %s, %v", result, err)
	}
}

func TestUpdate(t *testing.T) {
	const body = `{"id":"a?b","session":"default","app":"calls","config":{}}`
	const response = `{"id":"a?b","updated":true}`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/apps/a%3Fb", Status: http.StatusOK, Body: body, Response: response,
	})
	result, err := client.Apps.Update(context.Background(), "a?b", apps.App{
		ID: "a?b", Session: "default", App: apps.NameCalls, Config: map[string]any{},
	})
	if err != nil || string(result) != response {
		t.Fatalf("Update = %s, %v", result, err)
	}
}

func TestDelete(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/apps/a%2Fb", Status: http.StatusOK,
	})
	if err := client.Apps.Delete(context.Background(), "a/b"); err != nil {
		t.Fatal(err)
	}
}

func TestPurge(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/apps/a%2Fb/purge", Status: http.StatusCreated,
	})
	if err := client.Apps.Purge(context.Background(), "a/b"); err != nil {
		t.Fatal(err)
	}
}

func TestPurgeByName(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/apps/phone-numbers/team%2Fprod/purge", Status: http.StatusCreated,
	})
	if err := client.Apps.PurgeByName(context.Background(), apps.NamePhoneNumbers, "team/prod"); err != nil {
		t.Fatal(err)
	}
}
