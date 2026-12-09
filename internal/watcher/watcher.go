// Package watcher polls the search, forwards new ads to Telegram and
// handles the owner's commands.
package watcher

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"time"

	"bazaraki-bot/internal/bazaraki"
	"bazaraki-bot/internal/store"
	"bazaraki-bot/internal/telegram"
)

type Options struct {
	Ads      *bazaraki.Client
	Telegram *telegram.Client
	Seen     *store.Seen
	Settings *store.Settings
	// SearchURL is the search to poll at start.
	SearchURL *url.URL
	// WebAppURL is the filters Mini App; nil hides the Filters button.
	WebAppURL *url.URL
	PollMin   time.Duration
	PollMax   time.Duration
}

// Watcher runs everything on one goroutine, so its state needs no locks.
type Watcher struct {
	ads       *bazaraki.Client
	tg        *telegram.Client
	seen      *store.Seen
	settings  *store.Settings
	search    *url.URL
	webAppURL *url.URL
	pollMin   time.Duration
	pollMax   time.Duration

	// quiet makes the next successful check mark ads as seen without
	// sending them; set after the filters change.
	quiet bool
}

func New(o Options) *Watcher {
	return &Watcher{
		ads:       o.Ads,
		tg:        o.Telegram,
		seen:      o.Seen,
		settings:  o.Settings,
		search:    o.SearchURL,
		webAppURL: o.WebAppURL,
		pollMin:   o.PollMin,
		pollMax:   o.PollMax,
	}
}

// Run polls the search and handles commands until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context) error {
	updates := make(chan telegram.Update)
	go w.tg.PollUpdates(ctx, updates)

	poll := time.NewTimer(0)
	defer poll.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down", "cause", context.Cause(ctx))
			return nil

		case u := <-updates:
			w.handle(ctx, u)

		case <-poll.C:
			if _, err := w.check(ctx); err != nil && ctx.Err() == nil {
				slog.Error("check failed", "err", err)
			}
			wait := w.pollMin + rand.N(w.pollMax-w.pollMin)
			slog.Info("sleeping", "for", wait.Round(time.Second))
			poll.Reset(wait)
		}
	}
}

// check fetches the search and sends ads not seen before. On the first
// run, or right after a filter change, it only marks them as seen.
// It returns how many ads it sent or marked.
func (w *Watcher) check(ctx context.Context) (int, error) {
	ads, err := w.ads.Fetch(ctx, w.search)
	if err != nil {
		return 0, fmt.Errorf("fetch: %w", err)
	}

	if w.quiet || w.seen.Fresh() {
		for _, ad := range ads {
			w.seen.Add(ad.ID)
		}
		if err := w.seen.Save(); err != nil {
			return 0, err
		}
		w.quiet = false
		slog.Info("marked current ads as seen without sending", "count", len(ads))
		return len(ads), nil
	}

	if len(ads) == 0 {
		slog.Warn("no ads parsed: search is empty or page layout changed")
		return 0, nil
	}

	sent := 0
	for _, ad := range ads {
		if w.seen.Has(ad.ID) {
			continue
		}
		if err := w.sendAd(ctx, ad); err != nil {
			if ctx.Err() != nil {
				break
			}
			slog.Error("send failed", "ad", ad.ID, "err", err)
			continue
		}
		w.seen.Add(ad.ID)
		sent++
	}

	slog.Info("check done", "parsed", len(ads), "sent", sent)
	if sent == 0 {
		return 0, nil
	}
	return sent, w.seen.Save()
}

// sendAd sends the ad with its photos, falling back to text only so a
// photo problem never loses an ad.
func (w *Watcher) sendAd(ctx context.Context, ad bazaraki.Ad) error {
	coords, err := w.ads.Coordinates(ctx, ad.Link)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.Warn("coordinates lookup failed, sending without map link", "ad", ad.ID, "err", err)
	}

	text := format(ad, coords)
	if len(ad.Images) == 0 {
		return w.tg.Send(ctx, text)
	}

	err = w.tg.SendPhotos(ctx, ad.Images, text)
	if err == nil || ctx.Err() != nil {
		return err
	}
	slog.Warn("photo send failed, sending text only", "ad", ad.ID, "err", err)
	return w.tg.Send(ctx, text)
}

func format(ad bazaraki.Ad, coords *bazaraki.Coordinates) string {
	text := fmt.Sprintf("%s (%s)\n%s\n%s", ad.Title, ad.Location, ad.Price, ad.Link)
	if coords == nil {
		return text
	}

	text += fmt.Sprintf("\n📍 https://maps.google.com/?q=%.6f,%.6f", coords.Lat, coords.Lng)
	if coords.Approximate {
		text += " (approximate)"
	}
	return text
}
