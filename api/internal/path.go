package internal

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrInvalidPathParam is returned when a value can not be used as a segment of
// a request path, because it is empty, "." or "..".
var ErrInvalidPathParam = errors.New("invalid path parameter")

// Path builds a request path from a format with one %s verb per segment.
// Segments are escaped, so that they can not reach another endpoint or add
// query params. Commas are kept, as the API uses them to separate lists.
func Path(format string, segments ...string) (string, error) {
	escaped := make([]any, len(segments))
	for i, segment := range segments {
		switch segment {
		case "", ".", "..":
			return "", fmt.Errorf("%w: %q", ErrInvalidPathParam, segment)
		}
		escaped[i] = strings.ReplaceAll(url.PathEscape(segment), "%2C", ",")
	}
	return fmt.Sprintf(format, escaped...), nil
}
