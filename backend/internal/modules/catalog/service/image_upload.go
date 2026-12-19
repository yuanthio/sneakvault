package service

import (
	"bytes"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const maxProductImageBytes = 5 << 20 // 5 MiB

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// ValidatedImage is a sniffed product image ready for object storage.
type ValidatedImage struct {
	ContentType string
	Extension   string
	Bytes       []byte
}

// ValidateProductImage sniffs MIME type from magic bytes and enforces size limits.
func ValidateProductImage(filename string, reader io.Reader, declaredSize int64) (*ValidatedImage, error) {
	if declaredSize > maxProductImageBytes {
		return nil, apperrors.Validation("image exceeds 5MB limit")
	}

	limited := io.LimitReader(reader, maxProductImageBytes+1)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return nil, apperrors.Internal("failed to read uploaded image", err)
	}
	if len(payload) == 0 {
		return nil, apperrors.Validation("image file is required")
	}
	if len(payload) > maxProductImageBytes {
		return nil, apperrors.Validation("image exceeds 5MB limit")
	}

	sniffed := http.DetectContentType(payload[:min(len(payload), 512)])
	ext, ok := allowedImageTypes[sniffed]
	if !ok {
		return nil, apperrors.Validation("image must be JPEG, PNG, or WebP")
	}

	fileExt := strings.ToLower(filepath.Ext(filename))
	if fileExt == ".jpeg" {
		fileExt = ".jpg"
	}
	if fileExt != "" && fileExt != ext {
		return nil, apperrors.Validation("image extension does not match file content")
	}

	return &ValidatedImage{
		ContentType: sniffed,
		Extension:   ext,
		Bytes:       bytes.Clone(payload),
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
