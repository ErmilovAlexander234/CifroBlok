package usecase

import "CifroBlok/internal/interface/storage"

type TableUseCase struct {
	repo storage.TableRepository
}

func NewTableUseCase(repo storage.TableRepository) *TableUseCase {
	return &TableUseCase{repo: repo}
}

func (uc *TableUseCase) Save(data []byte) error {
	return uc.repo.Save(data)
}

func (uc *TableUseCase) SetCell(cell, value string) error {
	return uc.repo.SetCell(cell, value)
}

func (uc *TableUseCase) Path() (string, error) {
	return uc.repo.Path()
}
