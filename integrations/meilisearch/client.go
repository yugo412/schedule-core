package meilisearch

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	baseURL string
	apiKey  string
	http    *resty.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,

		http: resty.New().SetTimeout(5 * time.Second),
	}
}

func (c *Client) Search(ctx context.Context, index string, params SearchParams) (*SearchResponse, error) {
	var response SearchResponse

	result, err := c.http.R().
		SetContext(ctx).
		SetHeader("Authorization", "Bearer "+c.apiKey).
		SetHeader("Content-Type", "application/json").
		SetBody(params).
		SetResult(&response).
		Post(c.baseURL + "/indexes/" + url.PathEscape(index) + "/search")

	if err != nil {
		return nil, err
	}

	if result.IsError() {
		return nil, fmt.Errorf(
			"meilisearch returned status %d: %s",
			result.StatusCode(),
			result.String(),
		)
	}

	return &response, nil
}
