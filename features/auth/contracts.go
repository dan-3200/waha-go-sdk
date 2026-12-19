package auth

import "encoding/json"

// QRCode contains the raw value returned for format=raw.
type QRCode struct {
	Value string `json:"value"`
}

type PairingMethod string

const (
	PairingMethodSMS   PairingMethod = "sms"
	PairingMethodVoice PairingMethod = "voice"
)

type RequestCodeRequest struct {
	PhoneNumber string `json:"phoneNumber"`
	// Leave Method empty for WhatsApp Web pairing.
	Method PairingMethod `json:"method,omitempty"`
}

type PairingCode struct {
	Code string `json:"code"`
}

type PasskeyAllowedCredential struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Transports []string `json:"transports,omitempty"`
}

type PasskeyChallenge struct {
	Challenge        string                     `json:"challenge"`
	Timeout          int64                      `json:"timeout"`
	RPID             string                     `json:"rpId"`
	AllowCredentials []PasskeyAllowedCredential `json:"allowCredentials"`
	UserVerification string                     `json:"userVerification"`
	Extensions       json.RawMessage            `json:"extensions,omitempty"`
}

type PasskeyAssertionRequest struct {
	ID       string                       `json:"id"`
	RawID    string                       `json:"rawId"`
	Type     string                       `json:"type"`
	Response PasskeyAssertionResponseData `json:"response"`
}

type PasskeyAssertionResponseData struct {
	ClientDataJSON    string  `json:"clientDataJSON"`
	AuthenticatorData string  `json:"authenticatorData"`
	Signature         string  `json:"signature"`
	UserHandle        *string `json:"userHandle,omitempty"`
}

type PasskeyConfirmation struct {
	Code string `json:"code"`
}

// Base64File holds an image's MIME type and Base64-encoded data.
type Base64File struct {
	MIMEType string `json:"mimetype"`
	Data     string `json:"data"`
}
