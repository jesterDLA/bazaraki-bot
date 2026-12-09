// Package telegram talks to the Telegram Bot API for one chat.
package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	maxAttempts = 3
	// Telegram rejects media groups with more than 10 items.
	maxAlbumSize = 10
	// Long-poll duration; must stay below the HTTP client timeout.
	pollTimeout = 25 * time.Second
)

type Client struct {
	http   *http.Client
	token  string
	chatID string
}

func NewClient(token, chatID string) *Client {
	return &Client{
		http:   &http.Client{Timeout: 30 * time.Second},
		token:  token,
		chatID: chatID,
	}
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// Send posts text to the chat.
func (c *Client) Send(ctx context.Context, text string) error {
	return c.SendWithMarkup(ctx, text, nil)
}

// SendWithMarkup posts text with a keyboard (ReplyKeyboard or
// InlineKeyboard); nil markup sends plain text.
func (c *Client) SendWithMarkup(ctx context.Context, text string, markup any) error {
	form := url.Values{"chat_id": {c.chatID}, "text": {text}}
	if markup != nil {
		m, err := json.Marshal(markup)
		if err != nil {
			return fmt.Errorf("telegram: encode markup: %w", err)
		}
		form.Set("reply_markup", string(m))
	}
	return c.call(ctx, "sendMessage", form, nil)
}

// EditText replaces the text of a message the bot sent and removes its
// inline keyboard.
func (c *Client) EditText(ctx context.Context, messageID int, text string) error {
	return c.call(ctx, "editMessageText", url.Values{
		"chat_id":    {c.chatID},
		"message_id": {strconv.Itoa(messageID)},
		"text":       {text},
	}, nil)
}

// AnswerCallback acknowledges an inline button press.
func (c *Client) AnswerCallback(ctx context.Context, callbackID string) error {
	return c.call(ctx, "answerCallbackQuery", url.Values{"callback_query_id": {callbackID}}, nil)
}

// SendPhotos posts up to the first 10 photos as one album, with caption
// under it. Telegram downloads the photos from the given URLs itself.
func (c *Client) SendPhotos(ctx context.Context, photoURLs []string, caption string) error {
	switch len(photoURLs) {
	case 0:
		return errors.New("telegram: no photos")
	case 1: // sendMediaGroup needs at least 2 items
		return c.call(ctx, "sendPhoto", url.Values{
			"chat_id": {c.chatID},
			"photo":   {photoURLs[0]},
			"caption": {caption},
		}, nil)
	}

	photoURLs = photoURLs[:min(len(photoURLs), maxAlbumSize)]

	type inputMedia struct {
		Type    string `json:"type"`
		Media   string `json:"media"`
		Caption string `json:"caption,omitempty"`
	}
	media := make([]inputMedia, len(photoURLs))
	for i, u := range photoURLs {
		media[i] = inputMedia{Type: "photo", Media: u}
	}
	media[0].Caption = caption

	mediaJSON, err := json.Marshal(media)
	if err != nil {
		return fmt.Errorf("telegram: encode media: %w", err)
	}
	return c.call(ctx, "sendMediaGroup", url.Values{
		"chat_id": {c.chatID},
		"media":   {string(mediaJSON)},
	}, nil)
}

// PollUpdates long-polls for updates and delivers those from the
// configured chat to out, until ctx is cancelled. Updates from anyone
// else are dropped: only the owner may control the bot.
func (c *Client) PollUpdates(ctx context.Context, out chan<- Update) {
	offset := 0
	for ctx.Err() == nil {
		var updates []Update
		err := c.call(ctx, "getUpdates", url.Values{
			"offset":          {strconv.Itoa(offset)},
			"timeout":         {strconv.Itoa(int(pollTimeout.Seconds()))},
			"allowed_updates": {`["message","callback_query"]`},
		}, &updates)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("telegram: getUpdates failed", "err", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
			continue
		}

		for _, u := range updates {
			offset = u.UpdateID + 1
			if chat := strconv.FormatInt(u.chatID(), 10); chat != c.chatID {
				slog.Warn("telegram: ignoring update from another chat", "chat", chat)
				continue
			}
			select {
			case out <- u:
			case <-ctx.Done():
				return
			}
		}
	}
}

// call invokes an API method, decoding the result into result if it is
// not nil, and waits and retries when Telegram rate-limits the bot.
func (c *Client) call(ctx context.Context, method string, form url.Values, result any) error {
	for attempt := 1; ; attempt++ {
		retryAfter, err := c.post(ctx, method, form, result)
		if err == nil {
			return nil
		}
		if retryAfter == 0 || attempt == maxAttempts {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryAfter):
		}
	}
}

// post returns a non-zero retry duration when Telegram asked to back off.
func (c *Client) post(ctx context.Context, method string, form url.Values, result any) (time.Duration, error) {
	endpoint := "https://api.telegram.org/bot" + c.token + "/" + method

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, fmt.Errorf("telegram %s: build request failed", method)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		// *url.Error contains the URL, and the URL contains the token.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return 0, fmt.Errorf("telegram %s: %w", method, err)
	}
	defer resp.Body.Close()

	var body apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, fmt.Errorf("telegram %s: status %d, decode: %w", method, resp.StatusCode, err)
	}
	if body.OK {
		if result != nil {
			if err := json.Unmarshal(body.Result, result); err != nil {
				return 0, fmt.Errorf("telegram %s: decode result: %w", method, err)
			}
		}
		return 0, nil
	}

	err = fmt.Errorf("telegram %s: status %d: %s", method, resp.StatusCode, body.Description)
	if resp.StatusCode == http.StatusTooManyRequests {
		return time.Duration(max(body.Parameters.RetryAfter, 1)) * time.Second, err
	}
	return 0, err
}
