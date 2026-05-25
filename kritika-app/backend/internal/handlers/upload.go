package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const maxUploadSize = 5 << 20 

var allowedMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func saveUploadedFile(r *http.Request, formField, subDir string) (string, error) {
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		return "", fmt.Errorf("file too large (max 5MB)")
	}

	file, header, err := r.FormFile(formField)
	if err != nil {
		return "", fmt.Errorf("no file provided")
	}
	defer file.Close()

	if header.Size > maxUploadSize {
		return "", fmt.Errorf("file too large (max 5MB)")
	}

	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := http.DetectContentType(buf[:n])

	ext, ok := allowedMIME[contentType]
	if !ok {
		return "", fmt.Errorf("unsupported file type: %s (use JPEG, PNG or WebP)", contentType)
	}
	file.Seek(0, io.SeekStart)

	dirPath := filepath.Join(".", "uploads", subDir)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory")
	}

	filename := uuid.New().String() + ext
	dst, err := os.Create(filepath.Join(dirPath, filename))
	if err != nil {
		return "", fmt.Errorf("failed to save file")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to write file")
	}

	return "/uploads/" + subDir + "/" + filename, nil
}

func removeOldFile(urlPath *string) {
	if urlPath != nil && strings.HasPrefix(*urlPath, "/uploads/") {
		os.Remove("." + *urlPath)
	}
}
