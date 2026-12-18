package messages

import "encoding/json"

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
