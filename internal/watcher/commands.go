package watcher

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"

	"bazaraki-bot/internal/bazaraki"
	"bazaraki-bot/internal/telegram"
)

const (
	btnFilters  = "⚙️ Filters"
	btnResend   = "🗑 Resend all ads"
	cbResendYes = "resend:yes"
	cbResendNo  = "resend:no"
)

func (w *Watcher) handle(ctx context.Context, u telegram.Update) {
	var err error
	switch {
	case u.CallbackQuery != nil:
		err = w.onCallback(ctx, u.CallbackQuery)
	case u.Message == nil:
		return
	case u.Message.WebAppData != nil:
		err = w.onFilters(ctx, u.Message.WebAppData.Data)
	case u.Message.Text == btnResend:
		err = w.askResend(ctx)
	default: // /start or anything else: show the buttons
		err = w.reply(ctx, "Use the buttons below to change the search filters or resend all current ads.")
	}
	if err != nil && ctx.Err() == nil {
		slog.Error("command failed", "err", err)
	}
}

// onFilters applies filters sent by the Mini App as a URL query string.
func (w *Watcher) onFilters(ctx context.Context, data string) error {
	filters, err := url.ParseQuery(data)
	if err != nil {
		return w.reply(ctx, "❌ Could not read the filters: "+err.Error())
	}
	search, err := bazaraki.WithFilters(w.search, filters)
	if err != nil {
		return w.reply(ctx, "❌ "+err.Error())
	}

	w.settings.SearchURL = search.String()
	if err := w.settings.Save(); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	w.search = search
	w.quiet = true
	slog.Info("filters changed", "search", search.String())

	n, err := w.check(ctx)
	if err != nil {
		slog.Error("check after filter change failed", "err", err)
		return w.reply(ctx, "✅ Filters saved, but checking the new search failed. "+
			"Current ads will be marked as seen on the next check.")
	}
	return w.reply(ctx, fmt.Sprintf("✅ Filters saved. Marked %d current ads as seen; "+
		"only new ads will be sent.", n))
}

func (w *Watcher) askResend(ctx context.Context) error {
	return w.tg.SendWithMarkup(ctx,
		fmt.Sprintf("Forget all %d seen ads and send every current ad again?", w.seen.Len()),
		telegram.InlineKeyboard{InlineKeyboard: [][]telegram.InlineButton{{
			{Text: "Yes, resend all", CallbackData: cbResendYes},
			{Text: "Cancel", CallbackData: cbResendNo},
		}}})
}

func (w *Watcher) onCallback(ctx context.Context, cb *telegram.CallbackQuery) error {
	if err := w.tg.AnswerCallback(ctx, cb.ID); err != nil {
		slog.Warn("answer callback failed", "err", err)
	}
	if cb.Message == nil {
		return nil
	}

	switch cb.Data {
	case cbResendNo:
		return w.tg.EditText(ctx, cb.Message.MessageID, "Cancelled.")

	case cbResendYes:
		if err := w.tg.EditText(ctx, cb.Message.MessageID, "Resending all current ads…"); err != nil {
			slog.Warn("edit message failed", "err", err)
		}
		w.seen.Clear()
		w.quiet = false
		if err := w.seen.Save(); err != nil {
			return fmt.Errorf("save seen: %w", err)
		}

		n, err := w.check(ctx)
		if err != nil {
			slog.Error("resend check failed", "err", err)
			return w.reply(ctx, "❌ Resend failed; the next check will send all current ads.")
		}
		return w.reply(ctx, fmt.Sprintf("✅ Resent %d ads.", n))
	}
	return nil
}

// reply sends text with the bot's keyboard. The Filters button carries
// the current filters, so it is refreshed with every reply.
func (w *Watcher) reply(ctx context.Context, text string) error {
	rows := [][]telegram.KeyboardButton{{{Text: btnResend}}}
	if w.webAppURL != nil {
		app := *w.webAppURL
		app.RawQuery = bazaraki.Filters(w.search).Encode()
		rows = append([][]telegram.KeyboardButton{{{Text: btnFilters, WebApp: &telegram.WebApp{URL: app.String()}}}}, rows...)
	}
	return w.tg.SendWithMarkup(ctx, text, telegram.ReplyKeyboard{Keyboard: rows, Resize: true, Persistent: true})
}
