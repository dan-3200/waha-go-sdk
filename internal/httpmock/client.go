package httpmock

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/dan-3200/waha-go-sdk"
)

type Exchange struct {
	Method   string
	Path     string
	Accept   string
	Body     string
	Status   int
	Response string
}

func NewClient(t *testing.T, expected Exchange) *waha.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != expected.Method || r.URL.RequestURI() != expected.Path {
			t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.RequestURI(), expected.Method, expected.Path)
		}

		if r.Header.Get("X-Api-Key") != "test-key" || r.Header.Get("Accept") != expected.Accept {
			t.Error("unexpected request headers")
		}

		if expected.Body != "" {
			checkJSON(t, r, expected.Body)
		}

		w.WriteHeader(expected.Status)
		if _, err := io.WriteString(w, expected.Response); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	client, err := waha.NewClient(waha.ClientOptions{BaseURL: server.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func checkJSON(t *testing.T, r *http.Request, expected string) {
	t.Helper()
	if r.Header.Get("Content-Type") != "application/json" {
		t.Error("missing JSON content type")
	}

	var got, want any

	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		t.Error(err)
		return
	}

	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Error(err)
		return
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func CheckStatus(t *testing.T, err error, status int) {
	t.Helper()
	var httpErr *waha.HTTPError

	if !errors.As(err, &httpErr) || httpErr.StatusCode != status {
		t.Fatalf("error = %v, want HTTP %d", err, status)
	}
}
