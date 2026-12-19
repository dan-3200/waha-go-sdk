package apps

import "github.com/dan-3200/waha-go-sdk/features/sessions"

// App is the app configuration shared by the Apps and Sessions endpoints.
// A nil Enabled lets WAHA use its default of true.
type App = sessions.App

// CacheListOptions controls pagination for the in-memory or persistent cache.
type CacheListOptions struct {
	Limit  *int
	Offset *int
}

// App names accepted by WAHA for configuration and storage operations.
const (
	NameArgentinePhoneNumbers = "argentine-phone-numbers"
	NameBrazilianPhoneNumbers = "brazilian-phone-numbers"
	NameChatwoot              = "chatwoot"
	NameCalls                 = "calls"
	NameMCP                   = "mcp"
	NameMexicanPhoneNumbers   = "mexican-phone-numbers"
	NamePhoneNumbers          = "phone-numbers"
)
