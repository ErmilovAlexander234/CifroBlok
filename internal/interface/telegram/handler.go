package telegram

import (
	"CifroBlok/internal/usecase"
	"io"
	"net/http"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	botUC   *usecase.BotUseCase
	tableUC *usecase.TableUseCase
}

func NewHandler(botUC *usecase.BotUseCase, tableUC *usecase.TableUseCase) *Handler {
	return &Handler{botUC: botUC, tableUC: tableUC}
}

func (h *Handler) Handle(bot *tgbotapi.BotAPI, update tgbotapi.Update) {

	if update.CallbackQuery != nil {
		handleCallback(bot, update, h.botUC, h.tableUC)
		return
	}

	if update.Message == nil {
		return
	}

	chatID := update.Message.Chat.ID

	if update.Message.IsCommand() && update.Message.Command() == "start" {
		msg := tgbotapi.NewMessage(chatID, "Нажмите кнопку для запуска")
		msg.ReplyMarkup = StartKeyboard()
		bot.Send(msg)
		return
	}

	if !h.botUC.IsActive(chatID) {
		bot.Send(tgbotapi.NewMessage(chatID, "Бот не запущен"))
		return
	}

	if update.Message.Document != nil {
		file, _ := bot.GetFile(tgbotapi.FileConfig{FileID: update.Message.Document.FileID})
		resp, _ := http.Get(file.Link(bot.Token))
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		h.tableUC.Save(data)
		bot.Send(tgbotapi.NewMessage(chatID, "Файл сохранён"))
		return
	}

	if strings.HasPrefix(update.Message.Text, "/set") {
		parts := strings.Split(update.Message.Text, " ")
		if len(parts) == 3 {
			h.tableUC.SetCell(parts[1], parts[2])
			bot.Send(tgbotapi.NewMessage(chatID, "Ячейка изменена"))
		}
	}
}
