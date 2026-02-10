package util

type RowScanner interface {
	Scan(dest ...any) error
}
