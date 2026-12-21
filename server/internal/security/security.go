package security

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	if len(password) < 10 { return "", fmt.Errorf("PASSWORD_TOO_SHORT") }
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func VerifyPassword(password, hash string) bool { return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil }

func NewToken() (string, error) { bytes := make([]byte, 32); if _, err := rand.Read(bytes); err != nil { return "", err }; return base64.RawURLEncoding.EncodeToString(bytes), nil }
func HashToken(token string) string { sum := sha256.Sum256([]byte(token)); return hex.EncodeToString(sum[:]) }
func ConstantTimeEqual(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func CookieValue(header, name string) string { for _, part := range strings.Split(header, ";") { pair := strings.SplitN(strings.TrimSpace(part), "=", 2); if len(pair) == 2 && pair[0] == name { value, _ := base64.RawURLEncoding.DecodeString(pair[1]); if value != nil { return string(value) }; return pair[1] } }; return "" }
