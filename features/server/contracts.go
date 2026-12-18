package server

import "encoding/json"

type Pong struct {
	Message string `json:"message"`
}

type Health struct {
	Status  string                     `json:"status"`
	Info    map[string]json.RawMessage `json:"info"`
	Error   map[string]json.RawMessage `json:"error"`
	Details map[string]json.RawMessage `json:"details"`
}

type Environment struct {
	Version  string `json:"version"`
	Engine   string `json:"engine"`
	Tier     string `json:"tier"`
	Browser  string `json:"browser"`
	Platform string `json:"platform"`
	Worker   Worker `json:"worker"`
}

type Worker struct {
	ID *string `json:"id"`
}
