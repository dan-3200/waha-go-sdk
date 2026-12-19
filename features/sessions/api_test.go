package sessions_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/sessions"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestListIncludesStoppedSessions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/sessions" || r.Header.Get("X-Api-Key") != "test-key" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if query := r.URL.Query(); query.Get("all") != "true" || query.Get("expand") != "apps" {
			t.Errorf("unexpected query: %v", query)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode([]sessions.Info{{
			Session: sessions.Session{Name: "default", Status: sessions.StatusStopped},
		}}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	client, err := httpclient.NewClient(httpclient.ClientOptions{BaseURL: server.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}

	all := true
	result, err := sessions.New(client).List(context.Background(), sessions.ListOptions{
		All: &all, Expand: []sessions.Expansion{sessions.ExpandApps},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].Name != "default" || result[0].Status != sessions.StatusStopped {
		t.Fatalf("unexpected sessions: %+v", result)
	}
}

func TestSDKListUnauthorized(t *testing.T) {
	unauthorized := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/sessions", Status: http.StatusUnauthorized,
	})
	_, err := unauthorized.Sessions.List(context.Background(), sessions.ListOptions{})
	httpmock.CheckStatus(t, err, http.StatusUnauthorized)
}

func TestSDKGetSessionWithApps(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/sessions/team%2Fprod?expand=apps", Status: http.StatusOK,
		Response: `{"name":"team/prod","status":"WORKING",` +
			`"apps":[{"id":"app","session":"team/prod","app":"calls","config":{}}]}`,
	})
	session, err := client.Sessions.Get(context.Background(), "team/prod", sessions.GetOptions{
		Expand: []sessions.Expansion{sessions.ExpandApps},
	})
	if err != nil || session == nil || session.Name != "team/prod" || len(session.Apps) != 1 ||
		session.Apps[0].App != "calls" {
		t.Fatalf("Get = %+v, %v", session, err)
	}
}

func TestSDKUpdateSessionClearsWebhooks(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/sessions/default", Status: http.StatusOK,
		Body: `{"config":{"webhooks":[]}}`, Response: `{"name":"default","status":"WORKING"}`,
	})
	webhooks := []sessions.WebhookConfig{}
	session, err := client.Sessions.Update(context.Background(), "default", sessions.UpdateRequest{
		Config: &sessions.Config{Webhooks: &webhooks},
	})
	if err != nil || session == nil || session.Name != "default" {
		t.Fatalf("Update = %+v, %v", session, err)
	}
}
