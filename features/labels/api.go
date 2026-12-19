package labels

import (
	"context"
	"encoding/json"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA labels and their chat assignments.
type API struct {
	client *httpclient.Client
}

// New creates the label API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// List returns all labels for the session.
func (a *API) List(ctx context.Context, session string) ([]Label, error) {
	var result []Label

	err := a.client.Get(ctx, labelsPath(session), &result, nil)

	return result, err
}

// Create creates a label for the session and returns the saved label.
func (a *API) Create(ctx context.Context, session string, request LabelRequest) (*Label, error) {
	var result *Label

	err := a.client.Post(ctx, labelsPath(session), request, &result, nil)

	return result, err
}

// Update changes an existing label's name and color and returns the saved label.
func (a *API) Update(ctx context.Context, session, labelID string, request LabelRequest) (*Label, error) {
	var result *Label

	err := a.client.Put(ctx, labelPath(session, labelID), request, &result, nil)

	return result, err
}

// Delete removes a label from the session and returns WAHA's response as raw JSON.
func (a *API) Delete(ctx context.Context, session, labelID string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Delete(ctx, labelPath(session, labelID), nil, &result, nil)

	return result, err
}

// ChatLabels returns the labels assigned to the chat.
func (a *API) ChatLabels(ctx context.Context, session, chatID string) ([]Label, error) {
	var result []Label

	err := a.client.Get(ctx, chatLabelsPath(session, chatID), &result, nil)

	return result, err
}

// SetChatLabels replaces the chat's label assignments. An empty label list clears them.
func (a *API) SetChatLabels(ctx context.Context, session, chatID string, request SetLabelsRequest) error {
	if request.Labels == nil {
		request.Labels = []LabelID{}
	}

	return a.client.Put(ctx, chatLabelsPath(session, chatID), request, nil, nil)
}

// ChatsByLabel lists the chats assigned to a label as raw JSON.
func (a *API) ChatsByLabel(ctx context.Context, session, labelID string) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Get(ctx, labelPath(session, labelID)+"/chats", &result, nil)

	return result, err
}

func labelsPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/labels"
}

func labelPath(session, labelID string) string {
	return labelsPath(session) + "/" + apipath.Segment(labelID)
}

func chatLabelsPath(session, chatID string) string {
	return labelsPath(session) + "/chats/" + apipath.Segment(chatID)
}
