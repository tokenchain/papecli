package internal

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/mr-tron/base58"
)

// ParseSolanaPrivateKey parses a Solana private key from base58 or hex (64-byte full key or 32-byte seed).
// Returns ed25519.PrivateKey and the Solana address (base58 public key).
func ParseSolanaPrivateKey(raw string) (ed25519.PrivateKey, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, "", fmt.Errorf("empty Solana private key")
	}
	var priv ed25519.PrivateKey
	raw = strings.TrimPrefix(raw, "0x")
	decoded, err := hex.DecodeString(raw)
	if err == nil {
		if len(decoded) == 32 {
			priv = ed25519.NewKeyFromSeed(decoded)
		} else if len(decoded) == 64 {
			priv = ed25519.PrivateKey(decoded)
		} else {
			return nil, "", fmt.Errorf("Solana private key hex must be 32 or 64 bytes, got %d", len(decoded))
		}
	} else {
		decoded, err = base58.Decode(raw)
		if err != nil {
			return nil, "", fmt.Errorf("Solana private key: invalid base58 or hex: %w", err)
		}
		if len(decoded) != ed25519.PrivateKeySize {
			return nil, "", fmt.Errorf("Solana private key base58 must be 64 bytes, got %d", len(decoded))
		}
		priv = ed25519.PrivateKey(decoded)
	}
	pub := priv.Public().(ed25519.PublicKey)
	addr := base58.Encode(pub)
	return priv, addr, nil
}

// SolanaPrivateKeyToBase58 returns the base58-encoded Solana secret key (64 bytes).
func SolanaPrivateKeyToBase58(priv ed25519.PrivateKey) string {
	return base58.Encode(priv)
}
