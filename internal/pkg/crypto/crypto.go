package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword creates a bcrypt hash of the password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword compares a password against a bcrypt hash.
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// HashAPIKey creates a SHA-256 hash of an API key.
func HashAPIKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}

// GenerateAPIKey generates a new API key with the given prefix.
func GenerateAPIKey(prefix string) string {
	b := make([]byte, 32)
	rand.Read(b)
	randomPart := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s", prefix, randomPart)
}

// Encrypt encrypts plaintext using AES-256-GCM.
func Encrypt(plaintext string, key string) (string, error) {
	keyBytes := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(keyBytes[:])
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts ciphertext using AES-256-GCM.
func Decrypt(ciphertext string, key string) (string, error) {
	keyBytes := sha256.Sum256([]byte(key))
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(keyBytes[:])
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// ExtractKeyPrefix extracts the first 15 chars of the key for display.
func ExtractKeyPrefix(key string) string {
	// For keys like "sk-proj-a8f3b2c1d4e5f6...", show "sk-proj-a8f3...k2m9"
	parts := strings.SplitN(key, "-", 3)
	if len(parts) >= 3 {
		prefix := fmt.Sprintf("%s-%s-%s", parts[0], parts[1], parts[2][:4])
		suffix := key[len(key)-4:]
		return fmt.Sprintf("%s...%s", prefix, suffix)
	}
	if len(key) > 12 {
		return key[:8] + "..." + key[len(key)-4:]
	}
	return key
}
