package infrastructure

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

var allowedExtensions = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

var allowedSniffedMIMEs = map[string]bool{
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/zip":          true, // .docx is a ZIP archive
	"application/octet-stream": true, // legacy .doc CFBF binary
	"image/png":                true,
	"image/jpeg":               true,
}

// LocalFileStorage stores uploaded files safely on local disk.
type LocalFileStorage struct {
	baseDir string
}

// NewLocalFileStorage creates a LocalFileStorage rooted at baseDir.
func NewLocalFileStorage(baseDir string) (*LocalFileStorage, error) {
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("resolve upload dir: %w", err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalFileStorage{baseDir: abs}, nil
}

// Save validates file extension, MIME type, and size, then writes to a UUID filename.
func (s *LocalFileStorage) Save(_ context.Context, originalName string, _ string, r io.Reader, maxBytes int64) (string, int64, error) {
	ext := strings.ToLower(filepath.Ext(filepath.Base(originalName)))
	if !allowedExtensions[ext] {
		return "", 0, fmt.Errorf("%w: allowed extensions are .pdf, .doc, .docx", domain.ErrUnsupportedMediaType)
	}

	limited := io.LimitReader(r, maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", 0, fmt.Errorf("read upload stream: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return "", 0, domain.ErrFileTooLarge
	}

	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	detected := http.DetectContentType(data[:sniffLen])
	if !allowedSniffedMIMEs[detected] {
		return "", 0, fmt.Errorf("%w: detected %s", domain.ErrUnsupportedMediaType, detected)
	}

	storedName := uuid.NewString() + ext
	destPath := filepath.Join(s.baseDir, storedName)

	if err := os.WriteFile(destPath, data, 0o640); err != nil {
		return "", 0, fmt.Errorf("write uploaded file: %w", err)
	}

	return storedName, int64(len(data)), nil
}

// Open opens a stored file safely without allowing path traversal.
func (s *LocalFileStorage) Open(_ context.Context, storedName string) (io.ReadCloser, error) {
	clean := filepath.Base(storedName)
	if clean == "." || clean == ".." || clean == "" {
		return nil, domain.ErrNotFound
	}
	f, err := os.Open(filepath.Join(s.baseDir, clean))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return f, nil
}

// Delete removes a stored file safely.
func (s *LocalFileStorage) Delete(_ context.Context, storedName string) error {
	clean := filepath.Base(storedName)
	if clean == "." || clean == ".." || clean == "" {
		return nil
	}
	err := os.Remove(filepath.Join(s.baseDir, clean))
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete stored file: %w", err)
	}
	return nil
}

var _ = bytes.NewReader
