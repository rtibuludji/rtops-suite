package output

import (
	"encoding/csv"
	"os"
	"sync"
)

type SafeCSVWriter struct {
	mu     sync.Mutex
	writer *csv.Writer
	file   *os.File
}

func NewSafeCSVWriter(path string) (*SafeCSVWriter, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &SafeCSVWriter{
		writer: csv.NewWriter(f),
		file:   f,
	}, nil
}

func (w *SafeCSVWriter) WriteRow(record []string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.writer.Write(record); err != nil {
		return err
	}
	w.writer.Flush()
	return w.writer.Error()
}

func (w *SafeCSVWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writer.Flush()
	return w.file.Close()
}
