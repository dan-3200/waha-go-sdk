package events

// SendRequest supplies the destination chat and event to send.
type SendRequest struct {
	ChatID  string `json:"chatId"`
	ReplyTo string `json:"reply_to,omitempty"`
	Event   Event  `json:"event"`
}

// Event describes a WhatsApp event. StartTime and EndTime are Unix timestamps in seconds.
type Event struct {
	Name               string    `json:"name"`
	Description        string    `json:"description,omitempty"`
	StartTime          int64     `json:"startTime"`
	EndTime            *int64    `json:"endTime,omitempty"`
	Location           *Location `json:"location,omitempty"`
	ExtraGuestsAllowed *bool     `json:"extraGuestsAllowed,omitempty"`
}

// Location is the display name of an event's venue.
type Location struct {
	Name string `json:"name"`
}
