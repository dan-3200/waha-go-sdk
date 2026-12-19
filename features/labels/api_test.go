package labels_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/labels"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

const labelJSON = `{"id":"1","name":"Lead","color":0,"colorHex":"#ff9485","type":16,"isActive":false}`

func TestList(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/labels", Status: http.StatusOK,
		Response: "[" + labelJSON + "]",
	})
	result, err := client.Labels.List(context.Background(), "team/prod")
	if err != nil || len(result) != 1 || result[0].ID != "1" || result[0].Type == nil || *result[0].Type != 16 ||
		result[0].IsActive == nil || *result[0].IsActive {
		t.Fatalf("List = %+v, %v", result, err)
	}
}

func TestCreate(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/labels", Status: http.StatusCreated,
		Body: `{"name":"Lead","color":0}`, Response: labelJSON,
	})
	color := 0
	result, err := client.Labels.Create(
		context.Background(),
		"default",
		labels.LabelRequest{Name: "Lead", Color: &color},
	)
	if err != nil || result == nil || result.ID != "1" || result.ColorHex != "#ff9485" {
		t.Fatalf("Create = %+v, %v", result, err)
	}
}

func TestUpdate(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/labels/a%2Fb", Status: http.StatusOK,
		Body:     `{"name":"Qualified","colorHex":"#00ff00"}`,
		Response: `{"id":"a/b","name":"Qualified","color":2,"colorHex":"#00ff00"}`,
	})
	result, err := client.Labels.Update(context.Background(), "default", "a/b", labels.LabelRequest{
		Name: "Qualified", ColorHex: "#00ff00",
	})
	if err != nil || result == nil || result.Name != "Qualified" || result.Color != 2 || result.IsActive != nil {
		t.Fatalf("Update = %+v, %v", result, err)
	}
}

func TestDelete(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/default/labels/1", Status: http.StatusOK,
		Response: `{"deleted":true}`,
	})
	result, err := client.Labels.Delete(context.Background(), "default", "1")
	if err != nil || string(result) != `{"deleted":true}` {
		t.Fatalf("Delete = %s, %v", result, err)
	}
}

func TestChatLabels(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/labels/chats/123@lid", Status: http.StatusOK,
		Response: "[" + labelJSON + "]",
	})
	result, err := client.Labels.ChatLabels(context.Background(), "default", "123@lid")
	if err != nil || len(result) != 1 || result[0].ID != "1" {
		t.Fatalf("ChatLabels = %+v, %v", result, err)
	}
}

func TestSetChatLabels(t *testing.T) {
	for _, test := range []struct {
		name    string
		request labels.SetLabelsRequest
		body    string
	}{
		{
			name:    "assign",
			request: labels.SetLabelsRequest{Labels: []labels.LabelID{{ID: "1"}, {ID: "2"}}},
			body:    `{"labels":[{"id":"1"},{"id":"2"}]}`,
		},
		{name: "clear", body: `{"labels":[]}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPut, Path: "/api/default/labels/chats/a%2Fb", Status: http.StatusOK,
				Body: test.body,
			})
			if err := client.Labels.SetChatLabels(context.Background(), "default", "a/b", test.request); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChatsByLabel(t *testing.T) {
	const response = `[{"id":"123@lid","engineField":{"archived":true}}]`

	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/labels/1/chats", Status: http.StatusOK, Response: response,
	})
	result, err := client.Labels.ChatsByLabel(context.Background(), "default", "1")
	if err != nil || string(result) != response {
		t.Fatalf("ChatsByLabel = %s, %v", result, err)
	}
}
