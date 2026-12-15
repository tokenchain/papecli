package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
)

const (
	WalletFileVersion uint32 = 1
	Argon2Time        uint32 = 3
	Argon2Memory      uint32 = 64 * 1024
	Argon2Threads     uint8  = 1
	SaltSize               = 16
	GCMNonceSize           = 12
)

// WalletData holds decrypted wallet contents. Format matches dexcli for compatibility.
type WalletData struct {
	Mnemonic               string `json:"mnemonic,omitempty"`
	ERCPrivateKeyHex       string `json:"erc_private_key_hex,omitempty"`
	ERCAddress             string `json:"erc_address,omitempty"`
	SolanaPrivateKeyBase58 string `json:"solana_private_key_base58,omitempty"`
	SolanaAddress          string `json:"solana_address,omitempty"`
}

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey(
		[]byte(password),
		salt,
		Argon2Time,
		Argon2Memory,
		Argon2Threads,
		32,
	)
}

// EncryptWallet encrypts wallet data with the given password. Blob: version(4) + salt(16) + nonce(12) + ciphertext.
func EncryptWallet(password string, data *WalletData) ([]byte, error) {
	if password == "" {
		return nil, fmt.Errorf("password required for encryption")
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal wallet: %w", err)
	}
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	nonce := make([]byte, GCMNonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	key := deriveKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ciphertext := aead.Seal(nil, nonce, plain, nil)
	out := make([]byte, 4+SaltSize+GCMNonceSize+len(ciphertext))
	binary.BigEndian.PutUint32(out[0:4], WalletFileVersion)
	copy(out[4:4+SaltSize], salt)
	copy(out[4+SaltSize:4+SaltSize+GCMNonceSize], nonce)
	copy(out[4+SaltSize+GCMNonceSize:], ciphertext)
	return out, nil
}

// DecryptWallet decrypts a blob produced by EncryptWallet.
func DecryptWallet(password string, blob []byte) (*WalletData, error) {
	if len(blob) < 4+SaltSize+GCMNonceSize {
		return nil, fmt.Errorf("encrypted blob too short")
	}
	version := binary.BigEndian.Uint32(blob[0:4])
	if version != WalletFileVersion {
		return nil, fmt.Errorf("unsupported wallet file version: %d", version)
	}
	salt := blob[4 : 4+SaltSize]
	nonce := blob[4+SaltSize : 4+SaltSize+GCMNonceSize]
	ciphertext := blob[4+SaltSize+GCMNonceSize:]
	key := deriveKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt failed: %w", err)
	}
	var data WalletData
	if err := json.Unmarshal(plain, &data); err != nil {
		return nil, fmt.Errorf("unmarshal wallet: %w", err)
	}
	return &data, nil
}

// ReadWalletFile reads an encrypted wallet file and decrypts it.
func ReadWalletFile(path, password string) (*WalletData, error) {
	blob, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read wallet file: %w", err)
	}
	return DecryptWallet(password, blob)
}

// WriteWalletFile encrypts data with password and writes to path.
func WriteWalletFile(path, password string, data *WalletData) error {
	blob, err := EncryptWallet(password, data)
	if err != nil {
		return err
	}
	return os.WriteFile(path, blob, 0600)
}
