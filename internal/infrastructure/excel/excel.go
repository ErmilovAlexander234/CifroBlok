package excel

import (
	"CifroBlok/config"
	"os"

	"github.com/xuri/excelize/v2"
)

type Storage struct{}

func New() *Storage {
	return &Storage{}
}

func (s *Storage) Save(data []byte) error {
	return os.WriteFile(config.TableFile, data, 0644)
}

func (s *Storage) SetCell(cell, value string) error {
	f, err := excelize.OpenFile(config.TableFile)
	if err != nil {
		return err
	}
	sheet := f.GetSheetName(0)
	f.SetCellValue(sheet, cell, value)
	return f.Save()
}

func (s *Storage) Path() (string, error) {
	return config.TableFile, nil
}
