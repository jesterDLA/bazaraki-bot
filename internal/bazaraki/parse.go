package bazaraki

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const baseURL = "https://www.bazaraki.com"

type Ad struct {
	ID       string
	Title    string
	Location string
	Price    string
	Link     string
	Images   []string
}

// Parse extracts ads from the listing HTML returned by the ajax endpoint.
func Parse(listing string) ([]Ad, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(listing))
	if err != nil {
		return nil, err
	}

	base, _ := url.Parse(baseURL)

	var ads []Ad
	doc.Find("div.advert.js-item-listing").Each(func(_ int, s *goquery.Selection) {
		id, ok := s.Attr("data-id")
		if !ok || id == "" {
			return
		}

		ad := Ad{
			ID:       id,
			Title:    text(s, ".advert__content-title"),
			Price:    text(s, ".advert__content-price"),
			Location: text(s, ".advert__content-place"),
		}

		if href, ok := s.Find("a[href*='/adv/']").First().Attr("href"); ok {
			if u, err := base.Parse(href); err == nil {
				u.RawQuery = ""
				ad.Link = u.String()
			}
		}

		s.Find(".swiper-slide[data-background]").Each(func(_ int, img *goquery.Selection) {
			src, _ := img.Attr("data-background")
			if u, err := base.Parse(src); err == nil && src != "" {
				ad.Images = append(ad.Images, u.String())
			}
		})

		ads = append(ads, ad)
	})

	return ads, nil
}

func text(s *goquery.Selection, selector string) string {
	return strings.Join(strings.Fields(s.Find(selector).First().Text()), " ")
}
