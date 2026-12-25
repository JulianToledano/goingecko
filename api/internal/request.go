package internal

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"

	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

// ErrNullResponse is returned when the API answers with a JSON null instead of an object.
var ErrNullResponse = errors.New("api returned a null response")

// Get requests an endpoint and decodes its JSON response into a T. It never returns a nil
// pointer without an error, a null response returns ErrNullResponse.
//
// The URL is baseURL followed by the path, built with Path from pathFormat and segments, and the
// query params, if any.
func Get[T any](ctx context.Context, c geckohttp.HttpClient, baseURL string, params url.Values, pathFormat string, segments ...string) (*T, error) {
	data, err := GetValue[*T](ctx, c, baseURL, params, pathFormat, segments...)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, ErrNullResponse
	}
	return data, nil
}

// GetValue is Get for endpoints whose response is returned by value, such as slices and maps.
// A null response returns the zero value of T, which is safe to read.
func GetValue[T any](ctx context.Context, c geckohttp.HttpClient, baseURL string, params url.Values, pathFormat string, segments ...string) (T, error) {
	var data, zero T

	path, err := Path(pathFormat, segments...)
	if err != nil {
		return zero, err
	}

	rURL := baseURL + path
	if len(params) > 0 {
		rURL += "?" + params.Encode()
	}

	resp, err := c.MakeReq(ctx, rURL)
	if err != nil {
		return zero, err
	}

	if err := json.Unmarshal(resp, &data); err != nil {
		return zero, err
	}
	return data, nil
}
