package storage

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
)

type Local struct {
	Root     string
	MaxBytes int64
}

func NewLocal(root string, maxBytes int64) *Local {
	if root == "" {
		root = "storage/private"
	}
	if maxBytes <= 0 {
		maxBytes = 50 << 20
	}
	return &Local{Root: root, MaxBytes: maxBytes}
}
func (s *Local) Save(file multipart.File, filename string) (string, int64, string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := map[string]bool{".pdf": true, ".pptx": true, ".docx": true, ".txt": true}
	if !allowed[ext] {
		return "", 0, "", fmt.Errorf("UNSUPPORTED_DOCUMENT_TYPE")
	}
	if err := os.MkdirAll(s.Root, 0700); err != nil {
		return "", 0, "", err
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", 0, "", err
	}
	key := filepath.Join(hex.EncodeToString(random) + ext)
	path := filepath.Join(s.Root, key)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", 0, "", err
	}
	defer out.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(file, s.MaxBytes+1))
	if err != nil {
		_ = os.Remove(path)
		return "", 0, "", err
	}
	if n > s.MaxBytes {
		_ = os.Remove(path)
		return "", 0, "", fmt.Errorf("DOCUMENT_TOO_LARGE")
	}
	return key, n, hex.EncodeToString(h.Sum(nil)), nil
}
func (s *Local) Open(key string) (*os.File, error) {
	clean := filepath.Base(key)
	if clean != key {
		return nil, fmt.Errorf("INVALID_STORAGE_KEY")
	}
	return os.Open(filepath.Join(s.Root, clean))
}
func (s *Local) Remove(key string) error {
	clean := filepath.Base(key)
	if clean != key {
		return fmt.Errorf("INVALID_STORAGE_KEY")
	}
	return os.Remove(filepath.Join(s.Root, clean))
}
func (s *Local) SaveMedia(file multipart.File, filename string) (string, int64, string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := map[string]bool{".mp3": true, ".wav": true, ".m4a": true, ".mp4": true}
	if !allowed[ext] {
		return "", 0, "", fmt.Errorf("UNSUPPORTED_RECORDING_TYPE")
	}
	if err := os.MkdirAll(s.Root, 0700); err != nil {
		return "", 0, "", err
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", 0, "", err
	}
	key := hex.EncodeToString(random) + ext
	path := filepath.Join(s.Root, key)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", 0, "", err
	}
	defer out.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(file, 500<<20+1))
	if err != nil {
		_ = os.Remove(path)
		return "", 0, "", err
	}
	if n > 500<<20 {
		_ = os.Remove(path)
		return "", 0, "", fmt.Errorf("RECORDING_TOO_LARGE")
	}
	return key, n, hex.EncodeToString(h.Sum(nil)), nil
}
