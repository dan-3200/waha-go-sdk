package media

import (
	"context"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API converts media to WhatsApp-compatible formats through WAHA.
type API struct {
	client *httpclient.Client
}

// New creates the media API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// ConvertVoice converts audio to WhatsApp-compatible Ogg Opus and returns the file bytes.
func (a *API) ConvertVoice(ctx context.Context, session string, request ConvertRequest) ([]byte, error) {
	var result []byte

	opts := &httpclient.RequestOptions{Accept: "audio/ogg; codecs=opus"}
	err := a.client.Post(ctx, convertPath(session)+"/voice", request, &result, opts)

	return result, err
}

// ConvertVoiceBase64 converts audio to WhatsApp-compatible Ogg Opus and returns MIME type and Base64 data.
func (a *API) ConvertVoiceBase64(ctx context.Context, session string, request ConvertRequest) (*Base64File, error) {
	var result *Base64File

	opts := &httpclient.RequestOptions{Accept: "application/json"}
	err := a.client.Post(ctx, convertPath(session)+"/voice", request, &result, opts)

	return result, err
}

// ConvertVideo converts video to WhatsApp-compatible MP4 and returns the file bytes.
func (a *API) ConvertVideo(ctx context.Context, session string, request ConvertRequest) ([]byte, error) {
	var result []byte

	opts := &httpclient.RequestOptions{Accept: "video/mp4"}
	err := a.client.Post(ctx, convertPath(session)+"/video", request, &result, opts)

	return result, err
}

// ConvertVideoBase64 converts video to WhatsApp-compatible MP4 and returns MIME type and Base64 data.
func (a *API) ConvertVideoBase64(ctx context.Context, session string, request ConvertRequest) (*Base64File, error) {
	var result *Base64File

	opts := &httpclient.RequestOptions{Accept: "application/json"}
	err := a.client.Post(ctx, convertPath(session)+"/video", request, &result, opts)

	return result, err
}

func convertPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/media/convert"
}
