package bazaraki

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestParseListing(t *testing.T) {
	raw, err := os.ReadFile("testdata/listing.json")
	if err != nil {
		t.Fatal(err)
	}
	var listing string
	if err := json.Unmarshal(raw, &listing); err != nil {
		t.Fatal(err)
	}

	ads, err := Parse(listing)
	if err != nil {
		t.Fatal(err)
	}
	if len(ads) != 60 {
		t.Fatalf("got %d ads, want 60", len(ads))
	}

	want := Ad{
		ID:       "6211952",
		Title:    "1-bedroom apartment to rent",
		Location: "Limassol, Limassol - Agia Napa",
		Price:    "€1.100",
		Link:     "https://www.bazaraki.com/adv/6211952_1-bedroom-apartment-to-rent/",
		Images: []string{
			"https://cdn1.bazaraki.com/media/cache1/2c/8f/2c8f4a2fd8d889db4f1c68eb1d4a22f5.webp",
			"https://cdn1.bazaraki.com/media/cache1/09/d6/09d66eebad015d05339f2877ff55937a.webp",
			"https://cdn1.bazaraki.com/media/cache1/17/f2/17f23167067b22c18ba4b5cd5b50aafd.webp",
			"https://cdn1.bazaraki.com/media/cache1/1c/6e/1c6eb570d00dd5ddb659b7351db2ec16.webp",
			"https://cdn1.bazaraki.com/media/cache1/e5/2d/e52d8ea3bc4c903ac1bc81c768e9605a.webp",
			"https://cdn1.bazaraki.com/media/cache1/5c/a7/5ca722c9bcd546ad4509b8900e8d4981.webp",
		},
	}
	if !reflect.DeepEqual(ads[0], want) {
		t.Errorf("first ad:\n got %#v\nwant %#v", ads[0], want)
	}

	for _, ad := range ads {
		if ad.ID == "" || ad.Title == "" || ad.Price == "" || ad.Link == "" || len(ad.Images) == 0 {
			t.Errorf("incomplete ad: %#v", ad)
		}
	}
}

func TestParseSkipsAdsWithoutID(t *testing.T) {
	ads, err := Parse(`
		<div class="advert js-item-listing"><a href="/adv/1_x/">no id</a></div>
		<div class="advert js-item-listing" data-id="2">
			<a class="advert__content-title" href="/adv/2_y/?p=1">Y</a>
		</div>`)
	if err != nil {
		t.Fatal(err)
	}
	if len(ads) != 1 || ads[0].ID != "2" || ads[0].Link != "https://www.bazaraki.com/adv/2_y/" {
		t.Fatalf("got %#v", ads)
	}
}
