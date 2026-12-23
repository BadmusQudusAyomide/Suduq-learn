package storage

import (
	"bytes"
	"crypto/sha1"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Local struct {
	Root     string
	MaxBytes int64
	cloudName string
	apiKey string
	apiSecret string
}

func NewLocal(root string, maxBytes int64) *Local {
	if root == "" {
		root = "storage/private"
	}
	if maxBytes <= 0 {
		maxBytes = 50 << 20
	}
	return &Local{Root: root, MaxBytes: maxBytes, cloudName: os.Getenv("CLOUDINARY_CLOUD_NAME"), apiKey: os.Getenv("CLOUDINARY_API_KEY"), apiSecret: os.Getenv("CLOUDINARY_API_SECRET")}
}
func (s *Local) Save(file multipart.File, filename string) (string, int64, string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	allowed := map[string]bool{".pdf": true, ".pptx": true, ".docx": true, ".txt": true}
	if !allowed[ext] {
		return "", 0, "", fmt.Errorf("UNSUPPORTED_DOCUMENT_TYPE")
	}
	if s.cloudName != "" && s.apiKey != "" && s.apiSecret != "" { return s.uploadCloudinary(file, filename, "raw") }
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
	if s.cloudName != "" && s.apiKey != "" && s.apiSecret != "" { return s.uploadCloudinary(file, filename, "video") }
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

func (s *Local) uploadCloudinary(file multipart.File, filename, resourceType string) (string, int64, string, error) {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	folder := "suduq-learn"
	publicID := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename)) + "-" + timestamp + "-" + randomHex()
	if resourceType == "raw" { publicID += filepath.Ext(filename) }
	// Cloudinary signs the raw parameter values. URL encoding belongs to the
	// multipart form transport, not to the canonical signature string.
	params := "folder=" + folder + "&public_id=" + publicID + "&timestamp=" + timestamp
	h := sha1.Sum([]byte(params + s.apiSecret))
	form := &bytes.Buffer{}
	writer := multipart.NewWriter(form)
	part, err := writer.CreateFormFile("file", filepath.Base(filename)); if err != nil { return "", 0, "", err }
	n, err := io.Copy(io.MultiWriter(part), io.LimitReader(file, s.MaxBytes+1)); if err != nil { return "", 0, "", err }; if n > s.MaxBytes { return "", 0, "", fmt.Errorf("DOCUMENT_TOO_LARGE") }
	_ = writer.WriteField("api_key", s.apiKey); _ = writer.WriteField("timestamp", timestamp); _ = writer.WriteField("folder", folder); _ = writer.WriteField("public_id", publicID); _ = writer.WriteField("signature", hex.EncodeToString(h[:]))
	if err := writer.Close(); err != nil { return "", 0, "", err }
	endpoint := "https://api.cloudinary.com/v1_1/" + url.PathEscape(s.cloudName) + "/" + resourceType + "/upload"
	req, err := http.NewRequest(http.MethodPost, endpoint, form); if err != nil { return "", 0, "", err }; req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := http.DefaultClient.Do(req); if err != nil { return "", 0, "", err }; defer resp.Body.Close()
	var payload struct { SecureURL string `json:"secure_url"`; Bytes int64 `json:"bytes"`; Error *struct { Message string `json:"message"` } `json:"error"` }
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil { return "", 0, "", err }; if resp.StatusCode >= 300 || payload.SecureURL == "" { if payload.Error != nil { return "", 0, "", fmt.Errorf("CLOUDINARY_UPLOAD_FAILED: %s", payload.Error.Message) }; return "", 0, "", fmt.Errorf("CLOUDINARY_UPLOAD_FAILED") }
	if payload.Bytes > 0 { n = payload.Bytes }; checksum := sha256.Sum256([]byte(payload.SecureURL)); return payload.SecureURL, n, hex.EncodeToString(checksum[:]), nil
}

func randomHex() string { random := make([]byte, 8); if _, err := rand.Read(random); err != nil { return strconv.FormatInt(time.Now().UnixNano(), 10) }; return hex.EncodeToString(random) }
