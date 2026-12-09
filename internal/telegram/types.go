package telegram

// Update is the part of a Telegram update the bot handles.
type Update struct {
	UpdateID      int            `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

func (u Update) chatID() int64 {
	switch {
	case u.Message != nil:
		return u.Message.Chat.ID
	case u.CallbackQuery != nil && u.CallbackQuery.Message != nil:
		return u.CallbackQuery.Message.Chat.ID
	}
	return 0
}

type Message struct {
	MessageID int    `json:"message_id"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
	// WebAppData is set when a Mini App opened from a keyboard button
	// called Telegram.WebApp.sendData.
	WebAppData *WebAppData `json:"web_app_data"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type WebAppData struct {
	Data string `json:"data"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	Data    string   `json:"data"`
	Message *Message `json:"message"`
}

// ReplyKeyboard replaces the user's keyboard with buttons.
type ReplyKeyboard struct {
	Keyboard   [][]KeyboardButton `json:"keyboard"`
	Resize     bool               `json:"resize_keyboard"`
	Persistent bool               `json:"is_persistent"`
}

type KeyboardButton struct {
	Text   string  `json:"text"`
	WebApp *WebApp `json:"web_app,omitempty"`
}

type WebApp struct {
	URL string `json:"url"`
}

// InlineKeyboard shows buttons under a message.
type InlineKeyboard struct {
	InlineKeyboard [][]InlineButton `json:"inline_keyboard"`
}

type InlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}
