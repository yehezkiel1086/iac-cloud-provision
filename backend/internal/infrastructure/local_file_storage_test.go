package infrastructure

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yehezkiel1086/jobboard/backend/internal/domain"
)

func TestLocalFileStorage_SaveAndOpen(t *testing.T) {
	dir := t.TempDir()
	storage, err := NewLocalFileStorage(dir)
	require.NoError(t, err)

	// Valid PDF
	pdfData := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	stored, size, err := storage.Save(context.Background(), "../../resume.pdf", "application/pdf", bytes.NewReader(pdfData), 1024)
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(stored, ".pdf"))
	assert.Equal(t, int64(len(pdfData)), size)
	assert.NotContains(t, stored, "..")

	rc, err := storage.Open(context.Background(), stored)
	require.NoError(t, err)
	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	assert.Equal(t, pdfData, got)

	// Disallowed extension
	_, _, err = storage.Save(context.Background(), "malware.exe", "application/octet-stream", bytes.NewReader([]byte("MZ")), 1024)
	require.ErrorIs(t, err, domain.ErrUnsupportedMediaType)

	// Spoofed PDF containing HTML
	_, _, err = storage.Save(context.Background(), "fake.pdf", "application/pdf", bytes.NewReader([]byte("<html><body>hello</body></html>")), 1024)
	require.ErrorIs(t, err, domain.ErrUnsupportedMediaType)

	// Oversized file
	_, _, err = storage.Save(context.Background(), "big.pdf", "application/pdf", bytes.NewReader(pdfData), 5)
	require.ErrorIs(t, err, domain.ErrFileTooLarge)
}
