package domain

import "context"

// TelegramBot определяет контракт для взаимодействия с Telegram API.
// Все модули работают только с этим интерфейсом, не зная о конкретной библиотеке.
type TelegramBot interface {
	// SendMessage отправляет текстовое сообщение
	SendMessage(ctx context.Context, msg *SendMessageRequest) (*Message, error)

	// AnswerCallbackQuery отвечает на нажатие inline-кнопки
	AnswerCallbackQuery(ctx context.Context, req *AnswerCallbackRequest) error
}

// --- DTO (Data Transfer Objects) ---

type SendMessageRequest struct {
	ChatID      int64
	Text        string
	ParseMode   string // "", "HTML", "Markdown", "MarkdownV2"
	ReplyMarkup ReplyMarkup
}

type AnswerCallbackRequest struct {
	CallbackID string
	Text       string
	ShowAlert  bool
}

// Message — упрощенное представление сообщения от Telegram
type Message struct {
	MessageID   int
	ChatID      int64
	Text        string
	From        *User // <-- Используем уже существующую domain.User из user.go
	IsCommand   bool
	Command     string
	CommandArgs string
	WebAppData  string
}

// CallbackQuery — нажатие на inline-кнопку
type CallbackQuery struct {
	ID      string
	From    *User // <-- Используем уже существующую domain.User
	Data    string
	Message *Message
}

// --- Структуры для клавиатур ---

// ReplyMarkup — базовый интерфейс для всех типов клавиатур
type ReplyMarkup interface {
	isReplyMarkup()
}

// InlineKeyboardMarkup — inline-клавиатура (кнопки под сообщением)
type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton
}

func (InlineKeyboardMarkup) isReplyMarkup() {}

// InlineKeyboardButton — кнопка inline-клавиатуры
type InlineKeyboardButton struct {
	Text     string
	URL      string      // обычная ссылка
	Callback string      // callback data
	WebApp   *WebAppInfo // Web App кнопка
}

// WebAppInfo — информация о Web App
type WebAppInfo struct {
	URL string
}

// ReplyKeyboardMarkup — обычная клавиатура (кнопки вместо ввода текста)
type ReplyKeyboardMarkup struct {
	Keyboard        [][]KeyboardButton
	ResizeKeyboard  bool
	OneTimeKeyboard bool
}

func (ReplyKeyboardMarkup) isReplyMarkup() {}

// KeyboardButton — кнопка обычной клавиатуры
type KeyboardButton struct {
	Text string
}

// --- Вспомогательные конструкторы (для удобства) ---

func NewInlineKeyboardMarkup(rows ...[]InlineKeyboardButton) InlineKeyboardMarkup {
	return InlineKeyboardMarkup{InlineKeyboard: rows}
}

func NewInlineKeyboardButtonCallback(text, callback string) InlineKeyboardButton {
	return InlineKeyboardButton{Text: text, Callback: callback}
}

func NewInlineKeyboardButtonURL(text, url string) InlineKeyboardButton {
	return InlineKeyboardButton{Text: text, URL: url}
}

func NewInlineKeyboardButtonWebApp(text string, webAppURL string) InlineKeyboardButton {
	return InlineKeyboardButton{
		Text:   text,
		WebApp: &WebAppInfo{URL: webAppURL},
	}
}

func NewReplyKeyboardMarkup(resize, oneTime bool, rows ...[]KeyboardButton) ReplyKeyboardMarkup {
	return ReplyKeyboardMarkup{
		Keyboard:        rows,
		ResizeKeyboard:  resize,
		OneTimeKeyboard: oneTime,
	}
}

func NewKeyboardButton(text string) KeyboardButton {
	return KeyboardButton{Text: text}
}
