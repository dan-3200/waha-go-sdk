package sessions

import "encoding/json"

type Status string

const (
	StatusStopped                     Status = "STOPPED"
	StatusStarting                    Status = "STARTING"
	StatusScanQRCode                  Status = "SCAN_QR_CODE"
	StatusPasskeyRequired             Status = "PASSKEY_REQUIRED"
	StatusPasskeyConfirmationRequired Status = "PASSKEY_CONFIRMATION_REQUIRED"
	StatusWorking                     Status = "WORKING"
	StatusFailed                      Status = "FAILED"
)

type Expansion string

const ExpandApps Expansion = "apps"

type ListOptions struct {
	All    *bool
	Expand []Expansion
}

type GetOptions struct {
	Expand []Expansion
}

type Session struct {
	Name   string  `json:"name"`
	Status Status  `json:"status"`
	Config *Config `json:"config,omitempty"`
}

type Info struct {
	Session
	Apps           []App           `json:"apps,omitempty"`
	Me             *MeInfo         `json:"me,omitempty"`
	AssignedWorker string          `json:"assignedWorker,omitempty"`
	Presence       json.RawMessage `json:"presence"`
	Timestamps     Timestamps      `json:"timestamps"`
}

type Timestamps struct {
	Activity *int64 `json:"activity"`
}

type CreateRequest struct {
	Name   string  `json:"name,omitempty"`
	Apps   *[]App  `json:"apps,omitempty"`
	Start  *bool   `json:"start,omitempty"`
	Config *Config `json:"config,omitempty"`
}

type UpdateRequest struct {
	Apps   *[]App  `json:"apps,omitempty"`
	Config *Config `json:"config,omitempty"`
}

type LogoutRequest struct {
	Apps *LogoutAppsOptions `json:"apps,omitempty"`
}

type LogoutAppsOptions struct {
	Purge bool `json:"purge"`
}

type App struct {
	Enabled *bool          `json:"enabled,omitempty"`
	ID      string         `json:"id"`
	Session string         `json:"session"`
	App     string         `json:"app"`
	Config  map[string]any `json:"config"`
}

type Config struct {
	Metadata map[string]any   `json:"metadata,omitempty"`
	Proxy    *ProxyConfig     `json:"proxy,omitempty"`
	Debug    *bool            `json:"debug,omitempty"`
	Ignore   *IgnoreConfig    `json:"ignore,omitempty"`
	Client   *ClientConfig    `json:"client,omitempty"`
	Noweb    *NowebConfig     `json:"noweb,omitempty"`
	GOWS     *GOWSConfig      `json:"gows,omitempty"`
	WebJS    *WebJSConfig     `json:"webjs,omitempty"`
	Webhooks *[]WebhookConfig `json:"webhooks,omitempty"`
}

type ProxyConfig struct {
	Scheme   string  `json:"scheme,omitempty"`
	Server   string  `json:"server"`
	Username *string `json:"username,omitempty"`
	Password *string `json:"password,omitempty"`
}

type IgnoreConfig struct {
	Status    *bool `json:"status,omitempty"`
	Groups    *bool `json:"groups,omitempty"`
	Channels  *bool `json:"channels,omitempty"`
	Broadcast *bool `json:"broadcast,omitempty"`
}

type ClientConfig struct {
	DeviceName  string `json:"deviceName,omitempty"`
	BrowserName string `json:"browserName,omitempty"`
}

type NowebConfig struct {
	MarkOnline bool              `json:"markOnline"`
	Store      *NowebStoreConfig `json:"store,omitempty"`
}

type NowebStoreConfig struct {
	Enabled  bool `json:"enabled"`
	FullSync bool `json:"fullSync"`
}

type GOWSConfig struct {
	Storage *GOWSStorageConfig `json:"storage,omitempty"`
}

type GOWSStorageConfig struct {
	Messages       *bool `json:"messages,omitempty"`
	Groups         *bool `json:"groups,omitempty"`
	Chats          *bool `json:"chats,omitempty"`
	Labels         *bool `json:"labels,omitempty"`
	Contacts       *bool `json:"contacts,omitempty"`
	MessageSecrets *bool `json:"messageSecrets,omitempty"`
}

type WebJSConfig struct {
	TagsEventsOn *bool `json:"tagsEventsOn,omitempty"`
}

type WebhookConfig struct {
	URL           string          `json:"url"`
	Events        []string        `json:"events"`
	HMAC          *WebhookHMAC    `json:"hmac,omitempty"`
	Retries       *WebhookRetries `json:"retries,omitempty"`
	CustomHeaders []WebhookHeader `json:"customHeaders,omitempty"`
}

type WebhookHMAC struct {
	Key string `json:"key,omitempty"`
}

type WebhookRetries struct {
	DelaySeconds *float64 `json:"delaySeconds,omitempty"`
	Attempts     *int     `json:"attempts,omitempty"`
	Policy       string   `json:"policy,omitempty"`
}

type WebhookHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type MeInfo struct {
	ID               string            `json:"id"`
	LID              string            `json:"lid,omitempty"`
	JID              string            `json:"jid,omitempty"`
	PushName         string            `json:"pushName"`
	ReachoutTimelock *ReachoutTimelock `json:"reachoutTimelock,omitempty"`
	MessageCapping   *MessageCapping   `json:"messageCapping,omitempty"`
}

type ReachoutTimelock struct {
	EnforcementType     string `json:"enforcementType"`
	IsActive            bool   `json:"isActive"`
	TimeEnforcementEnds *int64 `json:"timeEnforcementEnds"`
}

type MessageCapping struct {
	CappingStatus string  `json:"cappingStatus"`
	TotalQuota    int     `json:"totalQuota"`
	UsedQuota     int     `json:"usedQuota"`
	CycleStart    *int64  `json:"cycleStart"`
	CycleEnd      *int64  `json:"cycleEnd"`
	MVStatus      *string `json:"mvStatus"`
	OTEStatus     *string `json:"oteStatus"`
}

type ProxyInfo struct {
	Source   string  `json:"source"`
	URL      string  `json:"url"`
	Username *string `json:"username"`
}

type ProxyConnectRequest struct {
	Timeout *int `json:"timeout,omitempty"`
}

type ProxyHTTPRequest struct {
	Timeout *int   `json:"timeout,omitempty"`
	URL     string `json:"url,omitempty"`
	Method  string `json:"method,omitempty"`
}

type ProxyExitIPRequest struct {
	Timeout *int   `json:"timeout,omitempty"`
	URL     string `json:"url,omitempty"`
}

type ProxyWebSocketRequest struct {
	Timeout      *int   `json:"timeout,omitempty"`
	URL          string `json:"url,omitempty"`
	Duration     *int   `json:"duration,omitempty"`
	PingInterval *int   `json:"pingInterval,omitempty"`
}

type ProxyProbeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ProxyProbeResult struct {
	OK    bool             `json:"ok"`
	Error *ProxyProbeError `json:"error"`
}

type ProxyConnectResult struct {
	ProxyProbeResult
	Latency *float64 `json:"latency"`
	Address *string  `json:"address"`
	Port    *int     `json:"port"`
}

type ProxyHTTPResult struct {
	ProxyProbeResult
	URL     string   `json:"url"`
	Method  string   `json:"method"`
	Status  *int     `json:"status"`
	Latency *float64 `json:"latency"`
	Body    *string  `json:"body"`
}

type ProxyExitIPResult struct {
	ProxyProbeResult
	IP  *string `json:"ip"`
	URL string  `json:"url"`
}

type ProxyWebSocketResult struct {
	ProxyProbeResult
	URL      string   `json:"url"`
	Duration *float64 `json:"duration"`
	Sent     *int     `json:"sent"`
	Received *int     `json:"received"`
}
