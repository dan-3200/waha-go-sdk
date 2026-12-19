package chats

import "encoding/json"

type ListOptions struct {
	SortBy    string
	SortOrder string
	Merge     *bool
	Limit     *int
	Offset    *int
}

type MessageOptions struct {
	DownloadMedia          *bool
	DownloadMediaMIMETypes []string
	Merge                  *bool
}

type ListMessagesOptions struct {
	MessageOptions
	SortBy       string
	SortOrder    string
	Limit        *int
	Offset       *int
	TimestampLTE *int64
	TimestampGTE *int64
	FromMe       *bool
	Ack          string
}

type OverviewOptions struct {
	Merge  *bool
	Limit  *int
	Offset *int
	IDs    []string
}

type ChatSummary struct {
	ID          string          `json:"id"`
	Name        *string         `json:"name"`
	Picture     *string         `json:"picture"`
	LastMessage json.RawMessage `json:"lastMessage"`
	Chat        json.RawMessage `json:"_chat"`
}

type ReadMessagesOptions struct {
	Messages *int
	Days     *int
}

type ReadMessagesResponse struct {
	IDs []string `json:"ids"`
}

type EditMessageRequest struct {
	Text                   string   `json:"text"`
	Mentions               []string `json:"mentions,omitempty"`
	LinkPreview            *bool    `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool    `json:"linkPreviewHighQuality,omitempty"`
}

type PinMessageRequest struct {
	Duration int `json:"duration"` // Seconds: 86400, 604800, or 2592000.
}
