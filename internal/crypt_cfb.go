package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// EncryptTextCFBBase64 encrypts plain text using AES-CFB and returns base64(iv||ciphertext).
// key must be 16, 24, or 32 bytes (AES-128/192/256).
func EncryptTextCFBBase64(plain string, key string) (string, error) {
	k := []byte(key)
	if len(k) != 16 && len(k) != 24 && len(k) != 32 {
		return "", fmt.Errorf("encryption key must be 16, 24, or 32 bytes (got %d)", len(k))
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	plainBytes := []byte(plain)
	out := make([]byte, aes.BlockSize+len(plainBytes))
	copy(out[:aes.BlockSize], iv)
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(out[aes.BlockSize:], plainBytes)
	return base64.StdEncoding.EncodeToString(out), nil
}

// DecryptTextCFBBase64 decrypts a base64(iv||ciphertext) blob produced by EncryptTextCFBBase64.
func DecryptTextCFBBase64(encBase64 string, key string) (string, error) {
	k := []byte(key)
	if len(k) != 16 && len(k) != 24 && len(k) != 32 {
		return "", fmt.Errorf("decryption key must be 16, 24, or 32 bytes (got %d)", len(k))
	}
	raw, err := base64.StdEncoding.DecodeString(encBase64)
	if err != nil {
		return "", fmt.Errorf("decrypt: invalid base64: %w", err)
	}
	if len(raw) < aes.BlockSize {
		return "", fmt.Errorf("decrypt: ciphertext too short")
	}
	iv := raw[:aes.BlockSize]
	ciphertext := raw[aes.BlockSize:]

	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	stream := cipher.NewCFBDecrypter(block, iv)
	out := make([]byte, len(ciphertext))
	stream.XORKeyStream(out, ciphertext)
	return string(out), nil
}
