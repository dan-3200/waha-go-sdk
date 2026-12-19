package media_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/media"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestConvertBinary(t *testing.T) {
	for _, test := range []struct {
		name     string
		mimeType string
		response string
		call     func(*media.API, context.Context, string, media.ConvertRequest) ([]byte, error)
	}{
		{"voice", "audio/ogg; codecs=opus", "OggS\x00", (*media.API).ConvertVoice},
		{"video", "video/mp4", "\x00\x00\x00\x18ftypmp42", (*media.API).ConvertVideo},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPost, Path: "/api/team%2Fprod/media/convert/" + test.name, Accept: test.mimeType,
				Body: `{"url":"https://example.com/input"}`, Status: http.StatusOK, Response: test.response,
			})
			data, err := test.call(client.Media, context.Background(), "team/prod", media.ConvertRequest{
				URL: "https://example.com/input",
			})
			if err != nil || string(data) != test.response {
				t.Fatalf("conversion = %q, %v", data, err)
			}
		})
	}
}

func TestConvertBase64(t *testing.T) {
	for _, test := range []struct {
		name     string
		mimeType string
		call     func(*media.API, context.Context, string, media.ConvertRequest) (*media.Base64File, error)
	}{
		{"voice", "audio/ogg; codecs=opus", (*media.API).ConvertVoiceBase64},
		{"video", "video/mp4", (*media.API).ConvertVideoBase64},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodPost, Path: "/api/default/media/convert/" + test.name, Accept: "application/json",
				Body: `{"data":"aW5wdXQ="}`, Status: http.StatusOK,
				Response: `{"mimetype":"` + test.mimeType + `","data":"Y29udmVydGVk"}`,
			})
			file, err := test.call(
				client.Media,
				context.Background(),
				"default",
				media.ConvertRequest{Data: "aW5wdXQ="},
			)
			if err != nil || file == nil || file.MIMEType != test.mimeType || file.Data != "Y29udmVydGVk" {
				t.Fatalf("conversion = %+v, %v", file, err)
			}
		})
	}
}
