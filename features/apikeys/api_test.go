package apikeys_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/apikeys"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestCreate(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/keys", Status: http.StatusCreated,
		Body: `{"isAdmin":false,"session":"default","isActive":true,"actions":{"read":true,"send":false}}`,
		Response: `{"id":"key-id","key":"example-key","isAdmin":false,"session":"default",` +
			`"isActive":true,"actions":{"read":true,"send":false}}`,
	})
	session, read, send := "default", true, false
	result, err := client.APIKeys.Create(context.Background(), apikeys.KeyRequest{
		Session: &session, IsActive: true, Actions: &apikeys.SessionActions{Read: &read, Send: &send},
	})
	if err != nil {
		t.Fatal(err)
	}

	if result == nil || result.ID != "key-id" || result.Key != "example-key" || !result.IsActive ||
		result.IsAdmin || result.Session == nil || *result.Session != session ||
		result.Actions == nil || result.Actions.Read == nil || !*result.Actions.Read ||
		result.Actions.Send == nil || *result.Actions.Send || result.Actions.Delete != nil {
		t.Fatal("Create returned unexpected key details")
	}
}

func TestList(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/keys", Status: http.StatusOK,
		Response: `[{"id":"key-id","key":"example-key","isAdmin":true,"isActive":true,"session":null,"actions":null}]`,
	})
	result, err := client.APIKeys.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 || result[0].ID != "key-id" || !result[0].IsAdmin ||
		result[0].Session != nil || result[0].Actions != nil {
		t.Fatal("List returned unexpected key details")
	}
}

func TestScopedKeys(t *testing.T) {
	for _, test := range []struct {
		name string
		path string
		call func(*apikeys.API, context.Context, string) (*apikeys.Key, error)
	}{
		{name: "media", path: "/api/keys/media", call: (*apikeys.API).GetOrCreateMedia},
		{name: "control", path: "/api/keys/control", call: (*apikeys.API).GetOrCreateControl},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPost, Path: test.path, Status: http.StatusCreated, Body: `{"session":"team/prod"}`,
				Response: `{"id":"scoped-id","key":"example-scoped-key","isAdmin":false,` +
					`"isActive":true,"session":"team/prod","actions":null}`,
			})
			result, err := test.call(client.APIKeys, context.Background(), "team/prod")
			if err != nil {
				t.Fatal(err)
			}

			if result == nil || result.ID != "scoped-id" || result.Session == nil || *result.Session != "team/prod" {
				t.Fatal("scoped operation returned unexpected key details")
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/keys/key%2Fid", Status: http.StatusOK,
		Body:     `{"isAdmin":true,"session":null,"isActive":false,"actions":null}`,
		Response: `{"id":"key/id","key":"example-key","isAdmin":true,"isActive":false,"session":null,"actions":null}`,
	})
	result, err := client.APIKeys.Update(context.Background(), "key/id", apikeys.KeyRequest{IsAdmin: true})
	if err != nil {
		t.Fatal(err)
	}

	if result == nil || result.ID != "key/id" || !result.IsAdmin || result.IsActive {
		t.Fatal("Update returned unexpected key details")
	}
}

func TestDelete(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/keys/key%3Fid", Status: http.StatusOK,
	})
	if err := client.APIKeys.Delete(context.Background(), "key?id"); err != nil {
		t.Fatal(err)
	}
}
