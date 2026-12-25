package internal

import (
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

type Client struct {
	geckohttp.HttpClient

	URL string
}

func NewClient(httpClient geckohttp.HttpClient, url string) *Client {
	return &Client{
		HttpClient: httpClient,
		URL:        url,
	}
}
