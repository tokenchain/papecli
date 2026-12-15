package hd

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/morpheum-labs/go-bip32"
	"github.com/mr-tron/base58"
	"github.com/tyler-smith/go-bip39"
)

// Tron BIP-44 coin type (SLIP-0044).
const tronCoinType = 195

// DeriveTronFromMnemonic derives a Tron keypair from a BIP-39 mnemonic at the given index.
// Uses path m/44'/195'/0'/0/{index} (BIP-44 Tron).
// Returns the hex private key and the Base58Check Tron address (starts with T).
func DeriveTronFromMnemonic(mnemonic string, index uint32) (privateKeyHex, address string, err error) {
	mnemonic = strings.TrimSpace(mnemonic)
	if !bip39.IsMnemonicValid(mnemonic) {
		return "", "", fmt.Errorf("invalid mnemonic")
	}
	seed := bip39.NewSeed(mnemonic, "")
	masterKey, err := bip32.NewMasterKey(seed)
	if err != nil {
		return "", "", fmt.Errorf("create master key: %w", err)
	}
	path := fmt.Sprintf("m/44'/%d'/0'/0/%d", tronCoinType, index)
	derivationPath, err := parseTronDerivationPath(path)
	if err != nil {
		return "", "", fmt.Errorf("parse path %s: %w", path, err)
	}
	key := masterKey
	for _, n := range derivationPath {
		key, err = key.NewChildKey(n)
		if err != nil {
			return "", "", fmt.Errorf("derive path %s: %w", path, err)
		}
	}
	privKey, err := crypto.ToECDSA(key.Key)
	if err != nil {
		return "", "", fmt.Errorf("to ECDSA: %w", err)
	}
	address = pubkeyToTronAddress(&privKey.PublicKey)
	privateKeyHex = "0x" + fmt.Sprintf("%064x", key.Key)
	return privateKeyHex, address, nil
}

// TronAddressFromPrivateKeyHex derives a Tron address (base58check) from a 32-byte secp256k1 private key.
// Input can be 64 hex chars or 0x-prefixed 64 hex chars.
//
// Algorithm:
// - Compute Ethereum-style address bytes: keccak256(uncompressed_pubkey[1:])[12:]
// - Prefix with 0x41 (Tron mainnet)
// - Base58Check encode: base58(payload || checksum) where checksum is first 4 bytes of double-SHA256(payload)
func TronAddressFromPrivateKeyHex(privHex string) (string, error) {
	privHex = strings.TrimSpace(privHex)
	privHex = strings.TrimPrefix(privHex, "0x")
	if privHex == "" {
		return "", fmt.Errorf("empty private key")
	}
	b, err := hex.DecodeString(privHex)
	if err != nil || len(b) != 32 {
		return "", fmt.Errorf("invalid private key hex (expected 32 bytes)")
	}
	priv, err := crypto.ToECDSA(b)
	if err != nil {
		return "", err
	}
	return pubkeyToTronAddress(&priv.PublicKey), nil
}

// pubkeyToTronAddress converts an ECDSA public key to a Tron Base58Check address.
// Same algorithm as TronAddressFromPrivateKeyHex: Keccak256(pubkey[1:])[12:] + 0x41, Base58Check.
func pubkeyToTronAddress(pubKey *ecdsa.PublicKey) string {
	pubBytes := crypto.FromECDSAPub(pubKey)
	hash := crypto.Keccak256(pubBytes[1:])
	ethAddr := hash[12:]
	payload := append([]byte{0x41}, ethAddr...)
	return base58CheckEncode(payload)
}

func base58CheckEncode(payload []byte) string {
	sum1 := sha256.Sum256(payload)
	sum2 := sha256.Sum256(sum1[:])
	check := sum2[:4]
	out := make([]byte, 0, len(payload)+4)
	out = append(out, payload...)
	out = append(out, check...)
	return base58.Encode(out)
}

func parseTronDerivationPath(path string) ([]uint32, error) {
	const firstHardenedChild = 0x80000000
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}
	if len(path) >= 2 && path[:2] == "m/" {
		path = path[2:]
	}
	parts := strings.Split(path, "/")
	var result []uint32
	for _, p := range parts {
		var hardened bool
		if strings.HasSuffix(p, "'") {
			hardened = true
			p = strings.TrimSuffix(p, "'")
		}
		num, err := strconv.ParseUint(p, 10, 32)
		if err != nil {
			return nil, err
		}
		if hardened {
			num |= uint64(firstHardenedChild)
		}
		result = append(result, uint32(num))
	}
	return result, nil
}
