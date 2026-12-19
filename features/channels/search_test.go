package channels_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/channels"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSearchByView(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/channels/search/by-view", Status: http.StatusOK,
		Body: `{"view":"RECOMMENDED","countries":["US"],"categories":[],"limit":50,"startCursor":""}`,
		Response: `{"page":{"startCursor":null,"endCursor":"next","hasNextPage":true,"hasPreviousPage":false},` +
			`"channels":[{"id":"123@newsletter","name":"News","invite":"code","verified":true,"subscribersCount":42}]}`,
	})
	result, err := client.Channels.SearchByView(context.Background(), "default", channels.SearchByViewRequest{})
	if err != nil || result == nil || result.Page.StartCursor != nil || result.Page.EndCursor == nil ||
		*result.Page.EndCursor != "next" || !result.Page.HasNextPage ||
		len(result.Channels) != 1 || result.Channels[0].ID != "123@newsletter" {
		t.Fatalf("SearchByView = %+v, %v", result, err)
	}
}

func TestSearchByText(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/default/channels/search/by-text", Status: http.StatusOK,
		Body:     `{"text":"News","categories":["news"],"limit":5,"startCursor":"next"}`,
		Response: `{"page":{"startCursor":null,"endCursor":null,"hasNextPage":false},"channels":[]}`,
	})
	limit := 5
	result, err := client.Channels.SearchByText(context.Background(), "default", channels.SearchByTextRequest{
		SearchOptions: channels.SearchOptions{Categories: []string{"news"}, Limit: &limit, StartCursor: "next"},
		Text:          "News",
	})
	if err != nil || result == nil || result.Channels == nil || len(result.Channels) != 0 {
		t.Fatalf("SearchByText = %+v, %v", result, err)
	}
}

func TestSearchViews(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/channels/search/views",
		Status: http.StatusOK, Response: `[{"value":"RECOMMENDED","name":"Recommended"}]`,
	})
	result, err := client.Channels.SearchViews(context.Background(), "default")
	if err != nil || len(result) != 1 || result[0].Value != "RECOMMENDED" {
		t.Fatalf("SearchViews = %+v, %v", result, err)
	}
}

func TestSearchCountries(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/channels/search/countries",
		Status: http.StatusOK, Response: `[{"code":"BR","name":"Brazil"}]`,
	})
	result, err := client.Channels.SearchCountries(context.Background(), "default")
	if err != nil || len(result) != 1 || result[0].Code != "BR" {
		t.Fatalf("SearchCountries = %+v, %v", result, err)
	}
}

func TestSearchCategories(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/channels/search/categories",
		Status: http.StatusOK, Response: `[{"value":"news","name":"News"}]`,
	})
	result, err := client.Channels.SearchCategories(context.Background(), "default")
	if err != nil || len(result) != 1 || result[0].Value != "news" {
		t.Fatalf("SearchCategories = %+v, %v", result, err)
	}
}
