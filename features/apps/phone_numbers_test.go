package apps_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	waha "github.com/dan-3200/waha-go-sdk"
	"github.com/dan-3200/waha-go-sdk/features/apps"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestPhoneNumberCaches(t *testing.T) {
	for _, test := range []struct {
		app   string
		cache func(*waha.Client) *apps.PhoneNumberCacheAPI
	}{
		{apps.NamePhoneNumbers, func(c *waha.Client) *apps.PhoneNumberCacheAPI { return c.Apps.PhoneNumbers }},
		{apps.NameBrazilianPhoneNumbers, func(c *waha.Client) *apps.PhoneNumberCacheAPI {
			return c.Apps.BrazilianPhoneNumbers
		}},
		{apps.NameArgentinePhoneNumbers, func(c *waha.Client) *apps.PhoneNumberCacheAPI {
			return c.Apps.ArgentinePhoneNumbers
		}},
		{apps.NameMexicanPhoneNumbers, func(c *waha.Client) *apps.PhoneNumberCacheAPI {
			return c.Apps.MexicanPhoneNumbers
		}},
	} {
		t.Run(test.app, func(t *testing.T) {
			checkPhoneNumberCache(t, test.app, test.cache)
		})
	}
}

func checkPhoneNumberCache(t *testing.T, app string, cache func(*waha.Client) *apps.PhoneNumberCacheAPI) {
	t.Helper()

	const session = "team/prod"

	ctx := context.Background()
	path := fmt.Sprintf("/api/apps/%s/team%%2Fprod/cache/", app)
	limit, offset := 10, 0
	opts := apps.CacheListOptions{Limit: &limit, Offset: &offset}

	for _, test := range []struct {
		route    string
		response string
		call     func(*apps.PhoneNumberCacheAPI, context.Context, string, apps.CacheListOptions) (json.RawMessage, error)
	}{
		{"memory", `[{"key":"123","engineField":true}]`, (*apps.PhoneNumberCacheAPI).Memory},
		{"db", `[{"id":"phone-id","engineField":true}]`, (*apps.PhoneNumberCacheAPI).Database},
	} {
		t.Run(test.route, func(t *testing.T) {
			client := httpmock.NewClient(t, httpmock.Exchange{
				Method: http.MethodGet, Path: path + test.route + "?limit=10&offset=0",
				Status: http.StatusOK, Response: test.response,
			})
			data, err := test.call(cache(client), ctx, session, opts)
			if err != nil || string(data) != test.response {
				t.Fatalf("cache entries = %s, %v", data, err)
			}
		})
	}

	t.Run("stats", func(t *testing.T) {
		const response = `{"memory":null,"db":{"count":2}}`

		client := httpmock.NewClient(t, httpmock.Exchange{
			Method: http.MethodGet, Path: path + "stats", Status: http.StatusOK, Response: response,
		})
		data, err := cache(client).Stats(ctx, session)
		if err != nil || string(data) != response {
			t.Fatalf("Stats = %s, %v", data, err)
		}
	})

	t.Run("purge", func(t *testing.T) {
		client := httpmock.NewClient(t, httpmock.Exchange{
			Method: http.MethodDelete, Path: path + "purge", Status: http.StatusOK,
		})
		if err := cache(client).Purge(ctx, session); err != nil {
			t.Fatal(err)
		}
	})
}
