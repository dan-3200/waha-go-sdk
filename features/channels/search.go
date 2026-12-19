package channels

import "context"

// SearchByView searches the channel directory by view, country, and category.
// Use SearchViews, SearchCountries, and SearchCategories to discover filter values.
func (a *API) SearchByView(ctx context.Context, session string, request SearchByViewRequest) (*SearchResult, error) {
	request.SearchOptions = request.withDefaults()
	if request.View == "" {
		request.View = "RECOMMENDED"
	}

	if request.Countries == nil {
		request.Countries = []string{"US"}
	}

	var result *SearchResult

	err := a.client.Post(ctx, channelsPath(session)+"/search/by-view", request, &result, nil)

	return result, err
}

// SearchByText searches the channel directory by text and optional category filter.
func (a *API) SearchByText(ctx context.Context, session string, request SearchByTextRequest) (*SearchResult, error) {
	request.SearchOptions = request.withDefaults()

	var result *SearchResult

	err := a.client.Post(ctx, channelsPath(session)+"/search/by-text", request, &result, nil)

	return result, err
}

// SearchViews lists the available directory views for channel search.
func (a *API) SearchViews(ctx context.Context, session string) ([]View, error) {
	var result []View

	err := a.client.Get(ctx, channelsPath(session)+"/search/views", &result, nil)

	return result, err
}

// SearchCountries lists the available country filters for channel search.
func (a *API) SearchCountries(ctx context.Context, session string) ([]Country, error) {
	var result []Country

	err := a.client.Get(ctx, channelsPath(session)+"/search/countries", &result, nil)

	return result, err
}

// SearchCategories lists the available category filters for channel search.
func (a *API) SearchCategories(ctx context.Context, session string) ([]Category, error) {
	var result []Category

	err := a.client.Get(ctx, channelsPath(session)+"/search/categories", &result, nil)

	return result, err
}

func (opts SearchOptions) withDefaults() SearchOptions {
	if opts.Limit == nil {
		limit := 50
		opts.Limit = &limit
	}

	if opts.Categories == nil {
		opts.Categories = []string{}
	}

	return opts
}
