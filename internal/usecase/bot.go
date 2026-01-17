package usecase

import (
	"CifroBlok/internal/entity"
	"sync"
)

type BotUseCase struct {
	mu    sync.RWMutex
	users map[int64]*entity.User
}

func NewBotUseCase() *BotUseCase {
	return &BotUseCase{
		users: make(map[int64]*entity.User),
	}
}

func (uc *BotUseCase) Activate(chatID int64) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.users[chatID] = &entity.User{
		ChatID: chatID,
		Active: true,
	}
}

func (uc *BotUseCase) Deactivate(chatID int64) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	delete(uc.users, chatID)
}

func (uc *BotUseCase) IsActive(chatID int64) bool {
	uc.mu.RLock()
	defer uc.mu.RUnlock()
	u, ok := uc.users[chatID]
	return ok && u.Active
}
