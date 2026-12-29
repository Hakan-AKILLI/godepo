package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"godepo/internal/model"
)

// OrderLogger records one timestamped line for every processed order (FR-18).
type OrderLogger interface {
	Log(res model.OrderResult) error
	Close() error
}

// FileLogger appends timestamped order logs to a file in a thread-safe manner.
type FileLogger struct {
	mu   sync.Mutex
	file *os.File
	path string
}

// NewFileLogger opens (or creates) the log file, creating parent directories if needed.
func NewFileLogger(path string) (*FileLogger, error) {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("log dizini oluşturulamadı (%s): %w", dir, err)
		}
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("log dosyası açılamadı (%s): %w", path, err)
	}

	return &FileLogger{
		file: f,
		path: path,
	}, nil
}

// Path returns the filesystem path of the log file.
func (l *FileLogger) Path() string {
	return l.path
}

// Log appends a single timestamped line describing the order result (FR-18).
func (l *FileLogger) Log(res model.OrderResult) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	ts := res.Timestamp.Format(time.RFC3339)
	line := fmt.Sprintf("[%s] order=%s customer=%q method=%s status=%s subtotal=%.2f fee=%.2f total=%.2f duration_ms=%d",
		ts, res.OrderID, res.Customer, res.PaymentMethod, res.Status,
		res.Subtotal, res.Fee, res.Total, res.DurationMs)
	if res.ErrorReason != "" {
		line += fmt.Sprintf(" error=%q", res.ErrorReason)
	}
	line += "\n"

	if _, err := l.file.WriteString(line); err != nil {
		return fmt.Errorf("log satırı yazılamadı (%s): %w", l.path, err)
	}
	return nil
}

// Close flushes and closes the underlying log file handle.
func (l *FileLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	if err != nil {
		return fmt.Errorf("log dosyası kapatılamadı (%s): %w", l.path, err)
	}
	return nil
}
