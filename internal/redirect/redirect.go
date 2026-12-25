// Package redirect keeps credentials from being sent to other hosts when a request is redirected.
package redirect

import (
	"errors"
	"net/http"
	"net/url"
)

// maxRedirects is the limit of http.Client when it has no CheckRedirect.
const maxRedirects = 10

// Client returns a copy of client, or of http.DefaultClient if it is nil, that removes
// secretHeaders when a redirect leaves the original host or downgrades from https. Go does it for
// headers such as Authorization, but it does not know custom ones. Referer is removed too, as the
// previous URL may have a secret in its query.
//
// The CheckRedirect of client still runs, before the headers are removed.
func Client(client *http.Client, secretHeaders ...string) *http.Client {
	if client == nil {
		client = http.DefaultClient
	}
	checkRedirect := client.CheckRedirect

	clone := *client
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if checkRedirect != nil {
			if err := checkRedirect(req, via); err != nil {
				return err
			}
		} else if len(via) >= maxRedirects {
			return errors.New("stopped after 10 redirects")
		}

		if leavesOrigin(via[0].URL, req.URL) {
			for _, header := range secretHeaders {
				req.Header.Del(header)
			}
			req.Header.Del("Referer")
		}
		return nil
	}
	return &clone
}

func leavesOrigin(origin, target *url.URL) bool {
	return target.Host != origin.Host || (origin.Scheme == "https" && target.Scheme != "https")
}
