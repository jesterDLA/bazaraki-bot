package bazaraki

import (
	"os"
	"testing"
)

func TestParseCoordinates(t *testing.T) {
	page, err := os.ReadFile("testdata/advert.html")
	if err != nil {
		t.Fatal(err)
	}

	got, err := parseCoordinates(page)
	if err != nil {
		t.Fatal(err)
	}
	want := Coordinates{Lat: 34.6857608064241, Lng: 33.04518921243269}
	if got == nil || *got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseCoordinatesNoPin(t *testing.T) {
	page := `<script>self.__next_f.push([1,"{\"location\":{\"name\":\"Limassol\",\"coordinates\":null}}"])</script>`
	got, err := parseCoordinates([]byte(page))
	if err != nil || got != nil {
		t.Fatalf("got %+v, %v; want nil, nil", got, err)
	}
}

func TestParseCoordinatesNoLocation(t *testing.T) {
	if _, err := parseCoordinates([]byte(`<script>self.__next_f.push([1,"x"])</script>`)); err == nil {
		t.Fatal("want error when the page has no location data")
	}
}
