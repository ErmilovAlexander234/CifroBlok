package main

import (
	"CifroBlok/config"
	"CifroBlok/internal/infrastructure/excel"
	"CifroBlok/internal/interface/telegram"
	"CifroBlok/internal/usecase"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	bot, err := tgbotapi.NewBotAPI(config.BotToken)
	if err != nil {
		log.Fatal(err)
	}

	excelRepo := excel.New()
	tableUC := usecase.NewTableUseCase(excelRepo)
	botUC := usecase.NewBotUseCase()
	handler := telegram.NewHandler(botUC, tableUC)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	for update := range bot.GetUpdatesChan(u) {
		handler.Handle(bot, update)
	}
}
