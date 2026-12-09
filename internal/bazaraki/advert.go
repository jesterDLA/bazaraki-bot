package bazaraki

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Coordinates struct {
	Lat float64
	Lng float64
	// Approximate is set when the seller picked an area, not an exact pin.
	Approximate bool
}

// The ad page is a Next.js app: its data is embedded as JSON-encoded
// strings in <script>self.__next_f.push([1,"..."])</script> tags.
const (
	pushPrefix  = "self.__next_f.push("
	locationKey = `"location":{"name":`
)

func parseCoordinates(page []byte) (*Coordinates, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page))
	if err != nil {
		return nil, err
	}

	var payload strings.Builder
	doc.Find("script").Each(func(_ int, s *goquery.Selection) {
		js := strings.TrimSpace(s.Text())
		if !strings.HasPrefix(js, pushPrefix) || !strings.HasSuffix(js, ")") {
			return
		}
		var chunk []any
		if json.Unmarshal([]byte(js[len(pushPrefix):len(js)-1]), &chunk) != nil || len(chunk) < 2 {
			return
		}
		if str, ok := chunk[1].(string); ok {
			payload.WriteString(str)
		}
	})

	data := payload.String()
	i := strings.Index(data, locationKey)
	if i < 0 {
		return nil, errors.New("no location data on ad page")
	}

	// Decode only the location object; the rest of the stream is not JSON.
	var loc struct {
		Coordinates *struct {
			Lat           *float64 `json:"lat"`
			Lng           *float64 `json:"lng"`
			IsApproximate bool     `json:"is_approximate"`
		} `json:"coordinates"`
	}
	if err := json.NewDecoder(strings.NewReader(data[i+len(`"location":`):])).Decode(&loc); err != nil {
		return nil, fmt.Errorf("decode location: %w", err)
	}

	c := loc.Coordinates
	if c == nil || c.Lat == nil || c.Lng == nil {
		return nil, nil
	}
	return &Coordinates{Lat: *c.Lat, Lng: *c.Lng, Approximate: c.IsApproximate}, nil
}
