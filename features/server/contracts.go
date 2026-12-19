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

// EnvironmentOptions controls whether WAHA includes all environment variables.
type EnvironmentOptions struct {
	All *bool
}

// StatusResponse reports the server's start timestamp and uptime in milliseconds.
type StatusResponse struct {
	StartTimestamp int64   `json:"startTimestamp"`
	Uptime         float64 `json:"uptime"`
	Worker         Worker  `json:"worker"`
}

// StopRequest requests a graceful shutdown by default.
type StopRequest struct {
	Force bool `json:"force,omitempty"`
}

// StopResponse reports whether the server is stopping.
type StopResponse struct {
	Stopping bool `json:"stopping"`
}

// CPUProfileOptions sets the capture duration in seconds.
type CPUProfileOptions struct {
	Seconds *int
}

// BrowserTraceOptions sets the capture duration in seconds and the trace categories.
type BrowserTraceOptions struct {
	Seconds    *int
	Categories []string
}
