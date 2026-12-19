package waha

import (
	"net/http"

	"github.com/dan-3200/waha-go-sdk/features/apikeys"
	"github.com/dan-3200/waha-go-sdk/features/apps"
	"github.com/dan-3200/waha-go-sdk/features/auth"
	"github.com/dan-3200/waha-go-sdk/features/calls"
	"github.com/dan-3200/waha-go-sdk/features/channels"
	"github.com/dan-3200/waha-go-sdk/features/chats"
	"github.com/dan-3200/waha-go-sdk/features/contacts"
	"github.com/dan-3200/waha-go-sdk/features/events"
	"github.com/dan-3200/waha-go-sdk/features/groups"
	"github.com/dan-3200/waha-go-sdk/features/labels"
	"github.com/dan-3200/waha-go-sdk/features/media"
	"github.com/dan-3200/waha-go-sdk/features/messages"
	"github.com/dan-3200/waha-go-sdk/features/presence"
	"github.com/dan-3200/waha-go-sdk/features/profile"
	"github.com/dan-3200/waha-go-sdk/features/proxy"
	"github.com/dan-3200/waha-go-sdk/features/server"
	"github.com/dan-3200/waha-go-sdk/features/sessions"
	"github.com/dan-3200/waha-go-sdk/features/status"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// HTTPError reports a non-2xx response from WAHA.
type HTTPError = httpclient.HTTPError

// ClientOptions configures the WAHA SDK.
type ClientOptions struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// Client provides access to the WAHA APIs through a shared HTTP adapter.
type Client struct {
	Sessions *sessions.API
	APIKeys  *apikeys.API
	Apps     *apps.API
	Auth     *auth.API
	Calls    *calls.API
	Channels *channels.API
	Messages *messages.API
	Chats    *chats.API
	Contacts *contacts.API
	Events   *events.API
	Groups   *groups.API
	Labels   *labels.API
	Media    *media.API
	Presence *presence.API
	Profile  *profile.API
	Proxy    *proxy.API
	Server   *server.API
	Status   *status.API
}

// NewClient creates the SDK client and wires its APIs.
func NewClient(opts ClientOptions) (*Client, error) {
	transport, err := httpclient.NewClient(httpclient.ClientOptions(opts))
	if err != nil {
		return nil, err
	}

	return &Client{
		Sessions: sessions.New(transport),
		APIKeys:  apikeys.New(transport),
		Apps:     apps.New(transport),
		Auth:     auth.New(transport),
		Calls:    calls.New(transport),
		Channels: channels.New(transport),
		Messages: messages.New(transport),
		Chats:    chats.New(transport),
		Contacts: contacts.New(transport),
		Events:   events.New(transport),
		Groups:   groups.New(transport),
		Labels:   labels.New(transport),
		Media:    media.New(transport),
		Presence: presence.New(transport),
		Profile:  profile.New(transport),
		Proxy:    proxy.New(transport),
		Server:   server.New(transport),
		Status:   status.New(transport),
	}, nil
}
