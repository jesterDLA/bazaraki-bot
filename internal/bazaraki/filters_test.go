package bazaraki

import (
	"net/url"
	"reflect"
	"testing"
)

// 20-point area in central Limassol.
const testPolygon = "g{rrEojthE}d@~TyOkb@muAeIcIi`@rE}[?kZjCu_@h@qFoQq]_Rs^uHmLbv@gY~Qnr@lNxh@jRre@vS~c@t[ja@fWbWbIfQ"

func TestWithFilters(t *testing.T) {
	base, _ := url.Parse("https://www.bazaraki.com/ajax-items-list/?rubric=3529&c=1044&ordering=" +
		"&attrs__number-of-bedrooms=1&price_max=900&polygon=" + url.QueryEscape(testPolygon))

	got, err := WithFilters(base, url.Values{
		"attrs__number-of-bedrooms": {"1", "2"},
		"price_min":                 {""}, // empty = not set
		"price_max":                 {"1500"},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := url.Values{
		"rubric":                    {"3529"},
		"c":                         {"1044"},
		"ordering":                  {""},
		"attrs__number-of-bedrooms": {"1", "2"},
		"price_max":                 {"1500"},
	}
	if !reflect.DeepEqual(got.Query(), want) {
		t.Errorf("query:\n got %v\nwant %v", got.Query(), want)
	}
	if base.Query().Get("price_max") != "900" {
		t.Error("base URL was modified")
	}

	wantFilters := url.Values{"attrs__number-of-bedrooms": {"1", "2"}, "price_max": {"1500"}}
	if f := Filters(got); !reflect.DeepEqual(f, wantFilters) {
		t.Errorf("Filters: got %v, want %v", f, wantFilters)
	}
}

func TestWithFiltersRejects(t *testing.T) {
	base, _ := url.Parse("https://www.bazaraki.com/ajax-items-list/?rubric=3529")
	for name, f := range map[string]url.Values{
		"non-filter key":    {"rubric": {"1"}},
		"bad polygon":       {"polygon": {"not a polyline!"}},
		"too few points":    {"polygon": {"_p~iF~ps|U_ulLnnqC"}},
		"truncated polygon": {"polygon": {testPolygon[:len(testPolygon)-1] + "_"}},
	} {
		if _, err := WithFilters(base, f); err == nil {
			t.Errorf("%s: want error", name)
		}
	}

	if _, err := WithFilters(base, url.Values{"polygon": {testPolygon}}); err != nil {
		t.Errorf("valid polygon rejected: %v", err)
	}
}
