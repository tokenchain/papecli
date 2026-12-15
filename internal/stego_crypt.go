package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	StegoArgon2Time   uint32 = 3
	StegoArgon2Memory uint32 = 64 * 1024
	StegoArgon2Threads uint8  = 1
	StegoSaltSize            = 16
)

func stegoDeriveKey(password string, salt []byte) []byte {
	return argon2.IDKey(
		[]byte(password),
		salt,
		StegoArgon2Time,
		StegoArgon2Memory,
		StegoArgon2Threads,
		32,
	)
}

// EncryptWithPassword encrypts plain bytes with a password. Output format: salt(16) || iv(16) || ciphertext.
// Suitable for embedding in stego images.
func EncryptWithPassword(password string, plain []byte) ([]byte, error) {
	if password == "" {
		return nil, fmt.Errorf("password required for encryption")
	}
	salt := make([]byte, StegoSaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	key := stegoDeriveKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	stream := cipher.NewCFBEncrypter(block, iv)
	ciphertext := make([]byte, len(plain))
	stream.XORKeyStream(ciphertext, plain)
	out := make([]byte, StegoSaltSize+aes.BlockSize+len(ciphertext))
	copy(out[0:StegoSaltSize], salt)
	copy(out[StegoSaltSize:StegoSaltSize+aes.BlockSize], iv)
	copy(out[StegoSaltSize+aes.BlockSize:], ciphertext)
	return out, nil
}

// DecryptWithPassword decrypts a blob produced by EncryptWithPassword.
func DecryptWithPassword(password string, blob []byte) ([]byte, error) {
	minLen := StegoSaltSize + aes.BlockSize
	if len(blob) < minLen {
		return nil, fmt.Errorf("encrypted blob too short")
	}
	salt := blob[:StegoSaltSize]
	iv := blob[StegoSaltSize : StegoSaltSize+aes.BlockSize]
	ciphertext := blob[StegoSaltSize+aes.BlockSize:]
	key := stegoDeriveKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	stream := cipher.NewCFBDecrypter(block, iv)
	plain := make([]byte, len(ciphertext))
	stream.XORKeyStream(plain, ciphertext)
	return plain, nil
}

// EncryptWithKey encrypts plain bytes with a raw AES key (16/24/32 bytes).
// Output format: iv(16) || ciphertext. No salt.
func EncryptWithKey(key string, plain []byte) ([]byte, error) {
	k := []byte(key)
	if len(k) != 16 && len(k) != 24 && len(k) != 32 {
		return nil, fmt.Errorf("key must be 16, 24, or 32 bytes (got %d)", len(k))
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	stream := cipher.NewCFBEncrypter(block, iv)
	ciphertext := make([]byte, len(plain))
	stream.XORKeyStream(ciphertext, plain)
	return append(iv, ciphertext...), nil
}

// DecryptWithKey decrypts a blob produced by EncryptWithKey (iv||ciphertext).
func DecryptWithKey(key string, blob []byte) ([]byte, error) {
	k := []byte(key)
	if len(k) != 16 && len(k) != 24 && len(k) != 32 {
		return nil, fmt.Errorf("key must be 16, 24, or 32 bytes (got %d)", len(k))
	}
	if len(blob) < aes.BlockSize {
		return nil, fmt.Errorf("encrypted blob too short")
	}
	iv := blob[:aes.BlockSize]
	ciphertext := blob[aes.BlockSize:]
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	stream := cipher.NewCFBDecrypter(block, iv)
	plain := make([]byte, len(ciphertext))
	stream.XORKeyStream(plain, ciphertext)
	return plain, nil
}
