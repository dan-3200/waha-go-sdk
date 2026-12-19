package profile

import "github.com/dan-3200/waha-go-sdk/features/messages"

// Profile contains the session account's ID, display name, and optional picture URL.
type Profile struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Picture *string `json:"picture"`
}

// NameRequest specifies the new profile display name.
type NameRequest struct {
	Name string `json:"name"`
}

// StatusRequest specifies the profile's About text.
type StatusRequest struct {
	Status string `json:"status"`
}

// PictureRequest provides a profile picture by URL or Base64 data.
type PictureRequest struct {
	File messages.File `json:"file"`
}

// Result reports whether WAHA applied the profile change.
type Result struct {
	Success bool `json:"success"`
}
