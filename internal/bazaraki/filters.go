package bazaraki

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// isFilterParam reports whether a search URL query key is a filter the
// user may change. Other keys (rubric, city, ordering, ...) stay as
// configured.
func isFilterParam(key string) bool {
	switch key {
	case "price_min", "price_max", "polygon":
		return true
	}
	return strings.HasPrefix(key, "attrs__")
}

// Filters returns the user-changeable filter params of a search URL.
func Filters(searchURL *url.URL) url.Values {
	filters := url.Values{}
	for k, v := range searchURL.Query() {
		if isFilterParam(k) {
			filters[k] = v
		}
	}
	return filters
}

// WithFilters returns a copy of searchURL whose filter params are
// replaced by filters. Filters missing from filters are removed.
func WithFilters(searchURL *url.URL, filters url.Values) (*url.URL, error) {
	q := searchURL.Query()
	for k := range q {
		if isFilterParam(k) {
			delete(q, k)
		}
	}

	for k, vs := range filters {
		if !isFilterParam(k) {
			return nil, fmt.Errorf("unknown filter %q", k)
		}
		for _, v := range vs {
			if v == "" {
				continue
			}
			if k == "polygon" {
				if err := validatePolygon(v); err != nil {
					return nil, err
				}
			}
			q.Add(k, v)
		}
	}

	u := *searchURL
	u.RawQuery = q.Encode()
	return &u, nil
}

// validatePolygon checks that p is a Google encoded polyline with at
// least 3 points, the format Bazaraki uses for the map area.
func validatePolygon(p string) error {
	points := 0
	for i := 0; i < len(p); points++ {
		for range 2 { // lat, lng
			for {
				if i >= len(p) {
					return errors.New("polygon: truncated")
				}
				b := int(p[i]) - 63
				i++
				if b < 0 || b > 63 {
					return errors.New("polygon: invalid character")
				}
				if b < 0x20 {
					break
				}
			}
		}
	}
	if points < 3 {
		return fmt.Errorf("polygon: %d points, need at least 3", points)
	}
	return nil
}
