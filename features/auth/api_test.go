package auth_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/auth"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKQR(t *testing.T) {
	ctx := context.Background()
	image := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/a%2Fb/auth/qr?format=image", Accept: "image/png",
		Status: http.StatusOK, Response: "\x89PNG",
	})
	data, err := image.Auth.QRImage(ctx, "a/b")
	if err != nil || string(data) != "\x89PNG" {
		t.Fatalf("QRImage = %q, %v", data, err)
	}

	raw := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/auth/qr?format=raw", Accept: "application/json",
		Status: http.StatusOK, Response: `{"value":"qr-payload"}`,
	})
	qr, err := raw.Auth.QRRaw(ctx, "default")
	if err != nil || qr == nil || qr.Value != "qr-payload" {
		t.Fatalf("QRRaw = %+v, %v", qr, err)
	}
}

func TestSDKQRBase64(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/auth/qr?format=image", Accept: "application/json",
		Status: http.StatusOK, Response: `{"mimetype":"image/png","data":"iVBORw=="}`,
	})
	file, err := client.Auth.QRBase64(context.Background(), "default")
	if err != nil || file == nil || file.MIMEType != "image/png" || file.Data != "iVBORw==" {
		t.Fatalf("QRBase64 = %+v, %v", file, err)
	}
}

func TestRequestCode(t *testing.T) {
	ctx := context.Background()
	web := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/phone%2Fsession/auth/request-code", Status: http.StatusCreated,
		Body: `{"phoneNumber":"12132132130"}`, Response: `{"code":"ABCD-ABCD"}`,
	})
	code, err := web.Auth.RequestCode(ctx, "phone/session", auth.RequestCodeRequest{PhoneNumber: "12132132130"})
	if err != nil || code == nil || code.Code != "ABCD-ABCD" {
		t.Fatalf("RequestCode = %+v, %v", code, err)
	}

	sms := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/auth/request-code", Status: http.StatusCreated,
		Body: `{"phoneNumber":"12132132130","method":"sms"}`, Response: `{"code":"123456"}`,
	})
	code, err = sms.Auth.RequestCode(ctx, "default", auth.RequestCodeRequest{
		PhoneNumber: "12132132130", Method: auth.PairingMethodSMS,
	})
	if err != nil || code == nil || code.Code != "123456" {
		t.Fatalf("RequestCode via SMS = %+v, %v", code, err)
	}
}

func TestPasskeyChallengeAndAssertion(t *testing.T) {
	ctx := context.Background()
	get := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/auth/passkey/challenge", Status: http.StatusOK,
		Response: `{"challenge":"abc-_","timeout":60000,"rpId":"web.whatsapp.com","userVerification":"required",` +
			`"allowCredentials":[{"id":"key","type":"public-key","transports":["internal"]}],` +
			`"extensions":{"appid":"https://web.whatsapp.com"}}`,
	})
	challenge, err := get.Auth.PasskeyChallenge(ctx, "default")
	if err != nil || challenge == nil || challenge.RPID != "web.whatsapp.com" || challenge.Challenge != "abc-_" ||
		len(challenge.AllowCredentials) != 1 || string(challenge.Extensions) != `{"appid":"https://web.whatsapp.com"}` {
		t.Fatalf("PasskeyChallenge = %+v, %v", challenge, err)
	}

	post := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/auth/passkey", Status: http.StatusCreated,
		Body: `{"id":"key","rawId":"raw-_","type":"public-key",` +
			`"response":{"clientDataJSON":"client","authenticatorData":"auth","signature":"sig"}}`,
	})
	if err := post.Auth.SubmitPasskey(ctx, "default", auth.PasskeyAssertionRequest{
		ID: "key", RawID: "raw-_", Type: "public-key",
		Response: auth.PasskeyAssertionResponseData{
			ClientDataJSON: "client", AuthenticatorData: "auth", Signature: "sig",
		},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPasskeyConfirmation(t *testing.T) {
	ctx := context.Background()
	get := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/auth/passkey/confirmation", Status: http.StatusOK,
		Response: `{"code":"0123"}`,
	})
	confirmation, err := get.Auth.PasskeyConfirmation(ctx, "default")
	if err != nil || confirmation == nil || confirmation.Code != "0123" {
		t.Fatalf("PasskeyConfirmation = %+v, %v", confirmation, err)
	}

	confirm := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/auth/passkey/confirm", Status: http.StatusCreated,
	})
	if err := confirm.Auth.ConfirmPasskey(ctx, "default"); err != nil {
		t.Fatal(err)
	}
}

func TestSDKScreenshot(t *testing.T) {
	ctx := context.Background()
	image := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/screenshot?session=a%2Fb", Accept: "image/jpeg",
		Status: http.StatusOK, Response: "\xff\xd8\xff",
	})
	data, err := image.Auth.Screenshot(ctx, "a/b")
	if err != nil || string(data) != "\xff\xd8\xff" {
		t.Fatalf("Screenshot = %q, %v", data, err)
	}

	base64 := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/screenshot?session=default", Accept: "application/json",
		Status: http.StatusOK, Response: `{"mimetype":"image/jpeg","data":"/9j/"}`,
	})
	file, err := base64.Auth.ScreenshotBase64(ctx, "default")
	if err != nil || file == nil || file.MIMEType != "image/jpeg" || file.Data != "/9j/" {
		t.Fatalf("ScreenshotBase64 = %+v, %v", file, err)
	}
}
