package messages

import (
	"context"
	"encoding/json"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA message delivery and chat interaction endpoints.
type API struct {
	client *httpclient.Client
}

// New creates the message API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// SendText sends a text message and returns the resulting message.
func (a *API) SendText(ctx context.Context, request TextRequest) (*Message, error) {
	var result *Message

	err := a.client.Post(ctx, "/api/sendText", request, &result, nil)

	return result, err
}

// SendImage sends an image and returns the engine-specific response as raw JSON.
func (a *API) SendImage(ctx context.Context, request MediaRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendImage", request, &result, nil)

	return result, err
}

// SendFile sends a file attachment and returns the engine-specific response as raw JSON.
func (a *API) SendFile(ctx context.Context, request MediaRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendFile", request, &result, nil)

	return result, err
}

// SendVoice sends a voice message and returns the engine-specific response as raw JSON.
func (a *API) SendVoice(ctx context.Context, request VoiceRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendVoice", request, &result, nil)

	return result, err
}

// SendVideo sends a video or video note, according to request.AsNote.
func (a *API) SendVideo(ctx context.Context, request VideoRequest) error {
	return a.client.Post(ctx, "/api/sendVideo", request, nil, nil)
}

// Forward forwards an existing message to the destination chat and returns the new message.
func (a *API) Forward(ctx context.Context, request ForwardRequest) (*Message, error) {
	var result *Message

	err := a.client.Post(ctx, "/api/forwardMessage", request, &result, nil)

	return result, err
}

// SendSeen sends a read or played receipt and returns WAHA's response as raw JSON.
// Include message IDs when sending a played receipt.
func (a *API) SendSeen(ctx context.Context, request SeenRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendSeen", request, &result, nil)

	return result, err
}

// StartTyping starts the typing indicator in the specified chat.
func (a *API) StartTyping(ctx context.Context, request ChatRequest) error {
	return a.client.Post(ctx, "/api/startTyping", request, nil, nil)
}

// StopTyping stops the typing indicator in the specified chat.
func (a *API) StopTyping(ctx context.Context, request ChatRequest) error {
	return a.client.Post(ctx, "/api/stopTyping", request, nil, nil)
}

// React sets a reaction. An empty Reaction removes it.
func (a *API) React(ctx context.Context, request ReactionRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Put(ctx, "/api/reaction", request, &result, nil)

	return result, err
}

// Star stars or unstars a message according to request.Star.
func (a *API) Star(ctx context.Context, request StarRequest) error {
	return a.client.Put(ctx, "/api/star", request, nil, nil)
}

// SendLocation sends a location with numeric coordinates and returns WAHA's response as raw JSON.
func (a *API) SendLocation(ctx context.Context, request LocationRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendLocation", request, &result, nil)

	return result, err
}

// SendSticker sends a WebP image. WAHA expects the file to already be in WebP format.
func (a *API) SendSticker(ctx context.Context, request StickerRequest) error {
	return a.client.Post(ctx, "/api/sendSticker", request, nil, nil)
}

// SendLinkCustomPreview sends text with an explicit link preview and returns raw JSON.
func (a *API) SendLinkCustomPreview(ctx context.Context, request LinkCustomPreviewRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/send/link-custom-preview", request, &result, nil)

	return result, err
}

// SendList sends an interactive list with sections and rows and returns raw JSON.
func (a *API) SendList(ctx context.Context, request ListRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendList", request, &result, nil)

	return result, err
}

// SendPoll preserves the response JSON, including the poll message ID when returned by WAHA.
func (a *API) SendPoll(ctx context.Context, request PollRequest) (json.RawMessage, error) {
	var result json.RawMessage

	err := a.client.Post(ctx, "/api/sendPoll", request, &result, nil)

	return result, err
}

// SendPollVote casts a vote on an existing poll using the selected option texts.
func (a *API) SendPollVote(ctx context.Context, request PollVoteRequest) error {
	return a.client.Post(ctx, "/api/sendPollVote", request, nil, nil)
}

// SendContactVCard sends one or more contacts as vCards.
func (a *API) SendContactVCard(ctx context.Context, request ContactVCardRequest) error {
	return a.client.Post(ctx, "/api/sendContactVcard", request, nil, nil)
}

// SendButtonReply replies to an interactive message with the selected button ID and display text.
func (a *API) SendButtonReply(ctx context.Context, request ButtonReplyRequest) error {
	return a.client.Post(ctx, "/api/send/buttons/reply", request, nil, nil)
}

// NewMessageID generates an ID for a subsequent send operation that accepts a pre-generated ID.
func (a *API) NewMessageID(ctx context.Context, session string) (*NewMessageIDResponse, error) {
	var result *NewMessageIDResponse

	path := "/api/" + apipath.Segment(session) + "/new-message-id"
	err := a.client.Get(ctx, path, &result, nil)

	return result, err
}
