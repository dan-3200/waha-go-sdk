package messages

import (
	"encoding/json"
	"fmt"
)

// File describes media supplied by URL or Base64 data. Set Filename when
// sending video or Base64 voice data.
type File struct {
	MIMEType string `json:"mimetype"`
	Filename string `json:"filename,omitempty"`
	URL      string `json:"url,omitempty"`
	Data     string `json:"data,omitempty"`
}

type TextRequest struct {
	Session                string   `json:"session"`
	ChatID                 string   `json:"chatId"`
	Text                   string   `json:"text"`
	ID                     string   `json:"id,omitempty"`
	Mentions               []string `json:"mentions,omitempty"`
	ReplyTo                string   `json:"reply_to,omitempty"`
	LinkPreview            *bool    `json:"linkPreview,omitempty"`
	LinkPreviewHighQuality *bool    `json:"linkPreviewHighQuality,omitempty"`
}

type MediaRequest struct {
	Session  string   `json:"session"`
	ChatID   string   `json:"chatId"`
	File     File     `json:"file"`
	Mentions []string `json:"mentions,omitempty"`
	ReplyTo  string   `json:"reply_to,omitempty"`
	Caption  string   `json:"caption,omitempty"`
}

type VoiceRequest struct {
	Session string `json:"session"`
	ChatID  string `json:"chatId"`
	File    File   `json:"file"`
	ReplyTo string `json:"reply_to,omitempty"`
	Convert bool   `json:"convert"`
}

type VideoRequest struct {
	MediaRequest
	AsNote  *bool `json:"asNote,omitempty"`
	Convert bool  `json:"convert"`
}

// Message is the WAMessage response shared by sending and reading messages.
type Message struct {
	ID            string          `json:"id"`
	Timestamp     int64           `json:"timestamp"`
	From          string          `json:"from"`
	FromMe        bool            `json:"fromMe"`
	Source        string          `json:"source"`
	To            string          `json:"to"`
	Participant   string          `json:"participant"`
	Body          string          `json:"body"`
	HasMedia      bool            `json:"hasMedia"`
	Media         *Media          `json:"media"`
	MediaURL      string          `json:"mediaUrl"`
	Ack           int             `json:"ack"`
	AckName       string          `json:"ackName"`
	Author        string          `json:"author"`
	Location      *Location       `json:"location"`
	VCards        []string        `json:"vCards"`
	IsGroupStatus bool            `json:"isGroupStatus"`
	Data          json.RawMessage `json:"_data"`
	ReplyTo       *ReplyToMessage `json:"replyTo"`
}

// UnmarshalJSON normalizes WEBJS message IDs to the same string used by other engines.
func (m *Message) UnmarshalJSON(data []byte) error {
	type message Message

	decoded := message(*m)
	wire := struct {
		*message
		ID json.RawMessage `json:"id"`
	}{message: &decoded}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}

	if len(wire.ID) != 0 {
		id, err := decodeMessageID(wire.ID)
		if err != nil {
			return fmt.Errorf("decode message id: %w", err)
		}

		decoded.ID = id
	}

	*m = Message(decoded)

	return nil
}

func decodeMessageID(raw json.RawMessage) (string, error) {
	if raw[0] == '{' {
		var id struct {
			Legacy     string `json:"_serialized"`
			Serialized string `json:"serialized"`
		}

		if err := json.Unmarshal(raw, &id); err != nil {
			return "", err
		}

		if id.Serialized != "" {
			return id.Serialized, nil
		}

		return id.Legacy, nil
	}

	var id string

	err := json.Unmarshal(raw, &id)

	return id, err
}

type Media struct {
	URL      string          `json:"url"`
	MIMEType string          `json:"mimetype"`
	Filename string          `json:"filename"`
	S3       *S3Media        `json:"s3"`
	Error    json.RawMessage `json:"error"`
}

type S3Media struct {
	Bucket string `json:"Bucket"`
	Key    string `json:"Key"`
}

type Location struct {
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
	Live        bool   `json:"live"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
}

type ReplyToMessage struct {
	ID          string          `json:"id"`
	Participant string          `json:"participant"`
	Body        string          `json:"body"`
	HasMedia    bool            `json:"hasMedia"`
	Media       *Media          `json:"media"`
	Data        json.RawMessage `json:"_data"`
}

type ChatRequest struct {
	Session string `json:"session"`
	ChatID  string `json:"chatId"`
}

type ForwardRequest struct {
	ChatRequest
	MessageID string `json:"messageId"`
	ID        string `json:"id,omitempty"`
}

type ReceiptType string

const (
	ReceiptRead   ReceiptType = "read"
	ReceiptPlayed ReceiptType = "played"
)

type SeenRequest struct {
	ChatRequest
	MessageIDs  []string    `json:"messageIds,omitempty"`
	Participant string      `json:"participant,omitempty"`
	Type        ReceiptType `json:"type,omitempty"`
}

type ReactionRequest struct {
	Session   string `json:"session"`
	MessageID string `json:"messageId"`
	Reaction  string `json:"reaction"`
}

type StarRequest struct {
	ChatRequest
	MessageID string `json:"messageId"`
	Star      bool   `json:"star"`
}

type LocationRequest struct {
	ChatRequest
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Title     string  `json:"title"`
	ID        string  `json:"id,omitempty"`
	ReplyTo   string  `json:"reply_to,omitempty"`
}
