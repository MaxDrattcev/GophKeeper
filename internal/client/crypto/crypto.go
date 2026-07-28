// Package crypto provides client-side encryption helpers (AES-GCM, scrypt).
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/scrypt"
)

const (
	nonceSize = 12
	keySize   = 32
)

// DeriveKey builds an AES-256 key from password and salt.
func DeriveKey(password, salt string) ([]byte, error) {
	if password == "" {
		return nil, errors.New("password is empty")
	}
	return scrypt.Key([]byte(password), []byte(salt), 32768, 8, 1, keySize)
}

// Encrypt encrypts plaintext with AES-GCM.
func Encrypt(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt decrypts AES-GCM ciphertext.
func Decrypt(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce := ciphertext[:nonceSize]
	data := ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}
	return plaintext, nil
}

// EncryptString encrypts text and returns base64.
func EncryptString(key []byte, value string) ([]byte, error) {
	return Encrypt(key, []byte(value))
}

// DecryptString decrypts base64-ready bytes to string.
func DecryptString(key, ciphertext []byte) (string, error) {
	plaintext, err := Decrypt(key, ciphertext)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// EncryptJSON encrypts JSON bytes.
func EncryptJSON(key, json []byte) ([]byte, error) {
	return Encrypt(key, json)
}

// DecryptJSON decrypts to JSON bytes.
func DecryptJSON(key, ciphertext []byte) ([]byte, error) {
	return Decrypt(key, ciphertext)
}

// HashPassword returns stable hash for local session checks.
func HashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return base64.StdEncoding.EncodeToString(sum[:])
}
