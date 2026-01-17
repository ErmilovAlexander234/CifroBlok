package telegram

import (
	"CifroBlok/internal/usecase"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleCallback(
	bot *tgbotapi.BotAPI,
	update tgbotapi.Update,
	botUC *usecase.BotUseCase,
	tableUC *usecase.TableUseCase,
) {
	cb := update.CallbackQuery
	chatID := cb.Message.Chat.ID
	bot.Request(tgbotapi.NewCallback(cb.ID, ""))

	switch cb.Data {

	case "start":
		botUC.Activate(chatID)
		msg := tgbotapi.NewMessage(chatID, "Бот запущен")
		msg.ReplyMarkup = MainKeyboard()
		bot.Send(msg)

	case "stop":
		botUC.Deactivate(chatID)
		msg := tgbotapi.NewMessage(chatID, "Бот отключён")
		msg.ReplyMarkup = StartKeyboard()
		bot.Send(msg)

	case "get":
		path, _ := tableUC.Path()
		bot.Send(tgbotapi.NewDocument(chatID, tgbotapi.FilePath(path)))
	}
}
