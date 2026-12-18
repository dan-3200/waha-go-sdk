package presence

type Status string

const (
	StatusOffline   Status = "offline"
	StatusOnline    Status = "online"
	StatusTyping    Status = "typing"
	StatusRecording Status = "recording"
	StatusPaused    Status = "paused"
)

type SetRequest struct {
	// ChatID is required for typing, recording, and paused. Omit it for online and offline.
	ChatID   string `json:"chatId,omitempty"`
	Presence Status `json:"presence"`
}

type ParticipantPresence struct {
	Participant       string `json:"participant"`
	LastSeen          *int64 `json:"lastSeen"`
	LastKnownPresence Status `json:"lastKnownPresence"`
}

type ChatPresence struct {
	ID        string                `json:"id"`
	Presences []ParticipantPresence `json:"presences"`
}
