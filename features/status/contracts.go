package status

import "github.com/dan-3200/waha-go-sdk/features/messages"

// PublishOptions supplies the optional message ID, recipients, and reshare setting.
// A nil Contacts slice omits the field. An empty non-nil slice sends an empty list.
type PublishOptions struct {
	ID            string   `json:"id,omitempty"`
	Contacts      []string `json:"contacts,omitzero"`
	CanBeReshared *bool    `json:"canBeReshared,omitempty"`
}

// TextRequest contains the content, background color, font, and preview options for a text status.
type TextRequest struct {
	PublishOptions
	Text                   string `json:"text"`
	BackgroundColor        string `json:"backgroundColor"`
	Font                   int    `json:"font"`
	LinkPreview            *bool  `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool  `json:"linkPreviewHighQuality,omitempty"`
}

// ImageRequest contains an image by URL or Base64 data and an optional caption.
type ImageRequest struct {
	PublishOptions
	File    messages.File `json:"file"`
	Caption string        `json:"caption,omitempty"`
}

// VoiceRequest contains an audio file and its background color.
// Set Convert to ask WAHA to convert the input. Supply a filename for Base64 audio.
type VoiceRequest struct {
	PublishOptions
	File            messages.File `json:"file"`
	Convert         bool          `json:"convert"`
	BackgroundColor string        `json:"backgroundColor"`
}

// VideoRequest contains a video file and an optional caption.
// Set Convert to ask WAHA to convert the input. Supply a filename for URL or Base64 video.
type VideoRequest struct {
	PublishOptions
	File    messages.File `json:"file"`
	Convert bool          `json:"convert"`
	Caption string        `json:"caption,omitempty"`
}

// DeleteRequest specifies the published status ID and optionally its recipients.
type DeleteRequest struct {
	ID       string   `json:"id,omitempty"`
	Contacts []string `json:"contacts,omitzero"`
}

// NewMessageIDResponse carries a pre-generated status message ID.
type NewMessageIDResponse = messages.NewMessageIDResponse
