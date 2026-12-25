//go:build integration

// Package integration tests every endpoint against the live CoinGecko API with a Demo API key.
//
// The key is read from the COINGECKO_DEMO_API_KEY environment variable or, if it is not set, from
// the .env file at the root of the repository. Run the tests with `make test-integration`.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JulianToledano/goingecko/v3/api"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

const (
	apiKeyEnv = "COINGECKO_DEMO_API_KEY"
	envFile   = "../.env"

	// The Demo plan allows 100 requests per minute, failed ones included.
	requestsPerMinute = 90
)

var (
	strictFields = flag.Bool("strict-fields", false, "fail when a response has fields missing from our types, instead of logging them")

	client *api.Client
	// transport sends the requests, a recordingTransport wraps it.
	transport = http.DefaultTransport
)

func TestMain(m *testing.M) {
	flag.Parse()

	key, err := loadAPIKey()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client = api.NewDemoApiRateLimitedClient(key, &http.Client{
		Timeout:   30 * time.Second,
		Transport: recordingTransport{},
	}, requestsPerMinute)

	os.Exit(m.Run())
}

// loadAPIKey reads the key from the environment, then from the .env file. The file holds a
// COINGECKO_DEMO_API_KEY=<key> line, or just the key.
func loadAPIKey() (string, error) {
	if key := strings.TrimSpace(os.Getenv(apiKeyEnv)); key != "" {
		return key, nil
	}

	content, err := os.ReadFile(envFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		if !found {
			return line, nil
		}
		if value = strings.Trim(strings.TrimSpace(value), `"'`); strings.TrimSpace(name) == apiKeyEnv && value != "" {
			return value, nil
		}
	}
	return "", fmt.Errorf("integration tests need a CoinGecko Demo API key: set %s or copy .env.example to .env", apiKeyEnv)
}

// recording holds the last request of a test and the body of its response.
type recording struct {
	url  *url.URL
	body []byte
}

type recordingKey struct{}

// recordingTransport stores each request and response in the recording carried by its context.
type recordingTransport struct{}

func (recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))

	if rec, ok := req.Context().Value(recordingKey{}).(*recording); ok {
		rec.url, rec.body = req.URL, body
	}
	return resp, nil
}

// record returns a context that records the request made with it.
func record(t *testing.T) (context.Context, *recording) {
	t.Helper()
	rec := &recording{}
	ctx, cancel := context.WithTimeout(context.WithValue(context.Background(), recordingKey{}, rec), 3*time.Minute)
	t.Cleanup(cancel)
	return ctx, rec
}

// check verifies that the call requested wantURL (relative to the API base URL), that it
// succeeded with data, and that our types have every field of the response.
func check[T any](t *testing.T, rec *recording, got T, err error, wantURL string) {
	t.Helper()
	checkRequest(t, rec, wantURL)
	if err != nil {
		t.Fatalf("error = %v, response: %.300s", err, rec.body)
	}

	decoder := json.NewDecoder(bytes.NewReader(rec.body))
	decoder.UseNumber()
	var raw any
	if err := decoder.Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if isEmpty(raw) {
		t.Fatalf("response has no data, its fields cannot be checked: %.300s", rec.body)
	}

	missing := map[string]string{}
	findMissingFields(raw, reflect.TypeOf(got), "", missing)
	paths := make([]string, 0, len(missing))
	for path := range missing {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		report := t.Logf
		if *strictFields {
			report = t.Errorf
		}
		report("field missing in %T: %s (e.g. %s)", got, path, missing[path])
	}
}

// checkPaid is check for endpoints or options that need a paid plan. With a Demo key it verifies
// the request and that the API rejects it because of the plan, then skips the test.
func checkPaid[T any](t *testing.T, rec *recording, got T, err error, wantURL string) {
	t.Helper()
	if isPaidPlanError(err) {
		checkRequest(t, rec, wantURL)
		if !t.Failed() {
			t.Skip("request verified, the response needs a paid plan")
		}
		return
	}
	check(t, rec, got, err, wantURL)
}

// isPaidPlanError reports whether the API rejected a request because the plan of the key does not
// include it. Invalid keys are also rejected with a 401, only the message tells them apart.
func isPaidPlanError(err error) bool {
	var apiErr *geckohttp.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.StatusCode {
	case http.StatusUnauthorized:
		for _, message := range []string{"limited to PRO API subscribers", "plan or above subscribers only", "Enterprise plan customers only"} {
			if bytes.Contains(apiErr.Body, []byte(message)) {
				return true
			}
		}
	case http.StatusBadRequest:
		// The OHLC interval is a paid option, Demo keys get this error for any value.
		return bytes.Contains(apiErr.Body, []byte("invalid interval parameter"))
	}
	return false
}

func checkRequest(t *testing.T, rec *recording, wantURL string) {
	t.Helper()
	if rec.url == nil {
		t.Fatal("no response was received")
	}
	want, err := url.Parse(api.BaseURL + "/" + wantURL)
	if err != nil {
		t.Fatal(err)
	}
	if rec.url.Path != want.Path {
		t.Errorf("request path = %s, want %s", rec.url.Path, want.Path)
	}
	if got := rec.url.Query(); !reflect.DeepEqual(got, want.Query()) {
		t.Errorf("request query = %v, want %v", got, want.Query())
	}
}

// isEmpty reports whether a response, or its data in onchain responses, has no elements.
func isEmpty(raw any) bool {
	switch v := raw.(type) {
	case nil:
		return true
	case []any:
		return len(v) == 0
	case map[string]any:
		if data, ok := v["data"]; ok {
			return isEmpty(data)
		}
		return len(v) == 0
	}
	return false
}

var unmarshalerType = reflect.TypeFor[json.Unmarshaler]()

// findMissingFields adds to missing the path and an example value of every JSON field that
// encoding/json would drop when decoding raw into typ.
func findMissingFields(raw any, typ reflect.Type, path string, missing map[string]string) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	// Types with their own decoding decide what to do with unknown fields. Those with a Has method
	// use it only to find nulls, so they are checked like the rest.
	_, tracksNulls := typ.MethodByName("Has")
	if reflect.PointerTo(typ).Implements(unmarshalerType) && !tracksNulls {
		return
	}

	switch value := raw.(type) {
	case []any:
		if typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
			for _, element := range value {
				findMissingFields(element, typ.Elem(), path+"[]", missing)
			}
		}
	case map[string]any:
		switch typ.Kind() {
		case reflect.Map:
			for _, element := range value {
				findMissingFields(element, typ.Elem(), path+".*", missing)
			}
		case reflect.Struct:
			fields := jsonFields(typ)
			for key, element := range value {
				fieldPath := strings.TrimPrefix(path+"."+key, ".")
				if fieldType, ok := fields[strings.ToLower(key)]; ok {
					findMissingFields(element, fieldType, fieldPath, missing)
				} else if example, seen := missing[fieldPath]; !seen || example == "null" {
					missing[fieldPath] = exampleValue(element)
				}
			}
		}
	}
}

// jsonFields returns the types of the JSON fields of a struct. Names are in lower case because
// encoding/json matches them case-insensitively.
func jsonFields(typ reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for _, field := range reflect.VisibleFields(typ) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" || !field.IsExported() || (field.Anonymous && name == "") {
			continue
		}
		if name == "" {
			name = field.Name
		}
		fields[strings.ToLower(name)] = field.Type
	}
	return fields
}

func exampleValue(value any) string {
	example, err := json.Marshal(value)
	if err != nil {
		return err.Error()
	}
	if len(example) > 120 {
		return string(example[:120]) + "..."
	}
	return string(example)
}

// daysAgo returns the time n days ago. Demo keys can only query the past 365 days.
func daysAgo(n int) time.Time { return time.Now().UTC().AddDate(0, 0, -n) }

func unix(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }
