package media

import "github.com/dan-3200/waha-go-sdk/features/auth"

// ConvertRequest supplies the source file as either a URL or Base64 data.
type ConvertRequest struct {
	URL  string `json:"url,omitempty"`
	Data string `json:"data,omitempty"`
}

// Base64File contains the converted file's MIME type and Base64 data.
type Base64File = auth.Base64File
