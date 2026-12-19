package profile_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/features/profile"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestGet(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/profile", Status: http.StatusOK,
		Response: `{"id":"123@lid","name":"Ada","picture":null}`,
	})
	result, err := client.Profile.Get(context.Background(), "team/prod")
	if err != nil || result == nil || result.ID != "123@lid" || result.Name != "Ada" || result.Picture != nil {
		t.Fatalf("Get = %+v, %v", result, err)
	}
}

func TestSetName(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/profile/name", Status: http.StatusOK,
		Body: `{"name":"Ada"}`, Response: `{"success":true}`,
	})
	result, err := client.Profile.SetName(context.Background(), "default", profile.NameRequest{Name: "Ada"})
	if err != nil || result == nil || !result.Success {
		t.Fatalf("SetName = %+v, %v", result, err)
	}
}

func TestSetStatus(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Path: "/api/default/profile/status", Status: http.StatusOK,
		Body: `{"status":""}`, Response: `{"success":true}`,
	})
	result, err := client.Profile.SetStatus(context.Background(), "default", profile.StatusRequest{Status: ""})
	if err != nil || result == nil || !result.Success {
		t.Fatalf("SetStatus = %+v, %v", result, err)
	}
}

func TestSetPicture(t *testing.T) {
	for _, test := range []struct {
		name string
		file messages.File
		body string
	}{
		{
			name: "URL",
			file: messages.File{MIMEType: "image/jpeg", URL: "https://example.com/profile.jpg"},
			body: `{"file":{"mimetype":"image/jpeg","url":"https://example.com/profile.jpg"}}`,
		},
		{
			name: "Base64",
			file: messages.File{MIMEType: "image/jpeg", Filename: "profile.jpg", Data: "/9j/"},
			body: `{"file":{"mimetype":"image/jpeg","filename":"profile.jpg","data":"/9j/"}}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPut, Path: "/api/default/profile/picture", Status: http.StatusOK,
				Body: test.body, Response: `{"success":true}`,
			})
			result, err := client.Profile.SetPicture(context.Background(), "default", profile.PictureRequest{
				File: test.file,
			})
			if err != nil || result == nil || !result.Success {
				t.Fatalf("SetPicture = %+v, %v", result, err)
			}
		})
	}
}

func TestDeletePicture(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodDelete, Path: "/api/default/profile/picture", Status: http.StatusOK,
		Response: `{"success":false}`,
	})
	result, err := client.Profile.DeletePicture(context.Background(), "default")
	if err != nil || result == nil || result.Success {
		t.Fatalf("DeletePicture = %+v, %v", result, err)
	}
}
