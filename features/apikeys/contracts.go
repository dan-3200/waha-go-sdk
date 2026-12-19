package apikeys

// KeyRequest specifies the scope and active state of the key to create or update.
// Set IsActive to true to enable the key. Nil Session and Actions are sent as JSON null.
type KeyRequest struct {
	IsAdmin  bool            `json:"isAdmin"`
	Session  *string         `json:"session"`
	IsActive bool            `json:"isActive"`
	Actions  *SessionActions `json:"actions"`
}

// SessionActions controls the permissions for a session-scoped key.
// A nil field omits the permission from the request.
type SessionActions struct {
	// Read allows reading session data.
	Read *bool `json:"read,omitempty"`
	// Send allows sending messages and managing session entities.
	Send *bool `json:"send,omitempty"`
	// Control allows session lifecycle and pairing operations.
	Control *bool `json:"control,omitempty"`
	// Setting allows changes to session settings.
	Setting *bool `json:"setting,omitempty"`
	// App allows managing apps in the session.
	App *bool `json:"app,omitempty"`
	// Delete allows deleting the session.
	Delete *bool `json:"delete,omitempty"`
}

// Key describes an API key returned by WAHA. Key contains the secret value;
// use ID for management operations and keep the secret out of logs.
type Key struct {
	ID       string          `json:"id"`
	Key      string          `json:"key"`
	IsActive bool            `json:"isActive"`
	IsAdmin  bool            `json:"isAdmin"`
	Session  *string         `json:"session"`
	Actions  *SessionActions `json:"actions"`
}

type scopedKeyRequest struct {
	Session string `json:"session"`
}
