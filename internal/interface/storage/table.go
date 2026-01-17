package storage

type TableRepository interface {
	Save(data []byte) error
	SetCell(cell, value string) error
	Path() (string, error)
}
