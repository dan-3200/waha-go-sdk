package waha_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/dan-3200/waha-go-sdk"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

const openAPIPathArgument = "session/or/id"

type openAPIOperation struct {
	Parameters []struct {
		Name     string `json:"name"`
		In       string `json:"in"`
		Required bool   `json:"required"`
	} `json:"parameters"`
	RequestBody struct {
		Required bool `json:"required"`
	} `json:"requestBody"`
	Deprecated bool `json:"deprecated"`
}

type routeCapture func(*http.Request) (*http.Response, error)

func (capture routeCapture) RoundTrip(request *http.Request) (*http.Response, error) {
	return capture(request)
}

func TestOpenAPIRoutes(t *testing.T) {
	routes := readOpenAPIRoutes(t)
	seen := make(map[string]bool)
	var request *http.Request

	client, err := waha.NewClient(waha.ClientOptions{
		BaseURL: "http://waha.example",
		APIKey:  "contract-test-key",
		HTTPClient: &http.Client{Transport: routeCapture(func(r *http.Request) (*http.Response, error) {
			request = r

			return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Visit the facade and nested app clients so every exported operation crosses the same HTTP boundary.
	visitAPIMethods(reflect.ValueOf(client), "", func(name string, method reflect.Value) {
		t.Run(name, func(t *testing.T) {
			request = nil
			httpmock.CheckStatus(t, callAPIMethod(method), http.StatusTooManyRequests)
			if request == nil {
				t.Fatal("method sent no HTTP request")
			}

			key := request.Method + " " + request.URL.EscapedPath()
			operation, found := routes[key]
			if !found {
				t.Fatalf("route outside the current OpenAPI: %s", key)
			}

			seen[key] = true
			checkOpenAPIRequest(t, request, operation)
		})
	})

	for key := range routes {
		if !seen[key] {
			t.Errorf("OpenAPI route not reached: %s", key)
		}
	}
}

func readOpenAPIRoutes(t *testing.T) map[string]openAPIOperation {
	t.Helper()
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}

	data, err := os.ReadFile(".docs/doc-waha.json")
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}

	parameter := regexp.MustCompile(`\{[^}]+\}`)
	routes := make(map[string]openAPIOperation)
	for template, methods := range spec.Paths {
		for method, data := range methods {
			switch method {
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				var operation openAPIOperation

				if err := json.Unmarshal(data, &operation); err != nil {
					t.Fatalf("%s %s: %v", method, template, err)
				}

				if !operation.Deprecated {
					path := parameter.ReplaceAllString(template, url.PathEscape(openAPIPathArgument))
					key := strings.ToUpper(method) + " " + path
					if _, found := routes[key]; found {
						t.Fatalf("ambiguous OpenAPI route: %s", key)
					}

					routes[key] = operation
				}
			}
		}
	}

	if len(routes) == 0 {
		t.Fatal("OpenAPI has no current routes")
	}

	return routes
}

func visitAPIMethods(api reflect.Value, prefix string, visit func(string, reflect.Value)) {
	for i := 0; i < api.NumMethod(); i++ {
		visit(prefix+api.Type().Method(i).Name, api.Method(i))
	}

	value := api.Elem()
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		if field.IsExported() && field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct {
			visitAPIMethods(value.Field(i), prefix+field.Name+".", visit)
		}
	}
}

func callAPIMethod(method reflect.Value) error {
	signature := method.Type()
	args := make([]reflect.Value, signature.NumIn())
	for i := range args {
		parameter := signature.In(i)
		switch {
		case parameter == reflect.TypeFor[context.Context]():
			args[i] = reflect.ValueOf(context.Background())
		case parameter == reflect.TypeFor[json.RawMessage]():
			args[i] = reflect.ValueOf(json.RawMessage(`{"jsonrpc":"2.0","method":"ping","id":1}`))
		case parameter.Kind() == reflect.String:
			args[i] = reflect.ValueOf(openAPIPathArgument).Convert(parameter)
		default:
			args[i] = reflect.Zero(parameter)
		}
	}

	results := method.Call(args)
	err, _ := results[len(results)-1].Interface().(error)

	return err
}

func checkOpenAPIRequest(t *testing.T, request *http.Request, operation openAPIOperation) {
	t.Helper()
	if request.Header.Get("X-Api-Key") != "contract-test-key" {
		t.Error("missing API key header")
	}

	query := request.URL.Query()
	for _, param := range operation.Parameters {
		if param.In == "query" {
			if param.Required && !query.Has(param.Name) {
				t.Errorf("missing query parameter: %s", param.Name)
			}

			query.Del(param.Name)
		}
	}

	if len(query) != 0 {
		t.Errorf("undocumented query parameters: %v", query)
	}

	if operation.RequestBody.Required &&
		(request.Body == nil || request.Header.Get("Content-Type") != "application/json") {
		t.Error("missing required JSON body")
	}
}
