package auth

import (
	"context"
	"net/url"

	"github.com/dan-3200/waha-go-sdk/internal/apipath"
	"github.com/dan-3200/waha-go-sdk/internal/httpclient"
)

// API provides access to WAHA session pairing operations.
type API struct {
	client *httpclient.Client
}

// New creates the pairing API with the shared WAHA HTTP client.
func New(client *httpclient.Client) *API {
	return &API{client: client}
}

// QRImage fetches the session's pairing QR code as PNG bytes.
func (a *API) QRImage(ctx context.Context, session string) ([]byte, error) {
	var result []byte

	opts := &httpclient.RequestOptions{Query: url.Values{"format": {"image"}}, Accept: "image/png"}
	err := a.client.Get(ctx, authPath(session)+"/qr", &result, opts)

	return result, err
}

// QRBase64 fetches the session's pairing QR code as a Base64-encoded PNG in JSON.
func (a *API) QRBase64(ctx context.Context, session string) (*Base64File, error) {
	var result *Base64File

	opts := &httpclient.RequestOptions{Query: url.Values{"format": {"image"}}, Accept: "application/json"}
	err := a.client.Get(ctx, authPath(session)+"/qr", &result, opts)

	return result, err
}

// QRRaw fetches the raw payload encoded by the session's pairing QR code.
func (a *API) QRRaw(ctx context.Context, session string) (*QRCode, error) {
	var result *QRCode

	opts := &httpclient.RequestOptions{Query: url.Values{"format": {"raw"}}, Accept: "application/json"}
	err := a.client.Get(ctx, authPath(session)+"/qr", &result, opts)

	return result, err
}

// RequestCode asks WAHA for a phone-number pairing code.
func (a *API) RequestCode(ctx context.Context, session string, request RequestCodeRequest) (*PairingCode, error) {
	var result *PairingCode

	err := a.client.Post(ctx, authPath(session)+"/request-code", request, &result, nil)

	return result, err
}

// PasskeyChallenge fetches the WebAuthn challenge while the session is PASSKEY_REQUIRED.
func (a *API) PasskeyChallenge(ctx context.Context, session string) (*PasskeyChallenge, error) {
	var result *PasskeyChallenge

	err := a.client.Get(ctx, authPath(session)+"/passkey/challenge", &result, nil)

	return result, err
}

// SubmitPasskey sends the signed assertion returned by the authenticator.
func (a *API) SubmitPasskey(ctx context.Context, session string, assertion PasskeyAssertionRequest) error {
	return a.client.Post(ctx, authPath(session)+"/passkey", assertion, nil, nil)
}

// PasskeyConfirmation fetches the code to compare with the one shown on the phone.
func (a *API) PasskeyConfirmation(ctx context.Context, session string) (*PasskeyConfirmation, error) {
	var result *PasskeyConfirmation

	err := a.client.Get(ctx, authPath(session)+"/passkey/confirmation", &result, nil)

	return result, err
}

// ConfirmPasskey acknowledges confirmation after the user verifies the code.
func (a *API) ConfirmPasskey(ctx context.Context, session string) error {
	return a.client.Post(ctx, authPath(session)+"/passkey/confirm", nil, nil, nil)
}

// Screenshot returns the current WhatsApp session screenshot as JPEG bytes on WEBJS and WPP.
func (a *API) Screenshot(ctx context.Context, session string) ([]byte, error) {
	var result []byte

	opts := &httpclient.RequestOptions{Query: url.Values{"session": {session}}, Accept: "image/jpeg"}
	err := a.client.Get(ctx, "/api/screenshot", &result, opts)

	return result, err
}

// ScreenshotBase64 returns the current WhatsApp session screenshot as JSON with Base64 image data.
// WAHA supports this endpoint on WEBJS and WPP.
func (a *API) ScreenshotBase64(ctx context.Context, session string) (*Base64File, error) {
	var result *Base64File

	opts := &httpclient.RequestOptions{Query: url.Values{"session": {session}}, Accept: "application/json"}
	err := a.client.Get(ctx, "/api/screenshot", &result, opts)

	return result, err
}

func authPath(session string) string {
	return "/api/" + apipath.Segment(session) + "/auth"
}
