package hd

import (
	"fmt"
	"strings"

	"github.com/mr-tron/base58"
	"github.com/portto/solana-go-sdk/pkg/hdwallet"
	"github.com/portto/solana-go-sdk/types"
	"github.com/tyler-smith/go-bip39"
)

// DeriveSolanaFromMnemonic derives a Solana keypair from a BIP-39 mnemonic at the given index.
// Uses path m/44'/501'/{index}'/0' (Phantom-compatible).
// Returns the base58-encoded private key and the base58-encoded Solana address.
func DeriveSolanaFromMnemonic(mnemonic string, index uint32) (privateKeyBase58, address string, err error) {
	mnemonic = strings.TrimSpace(mnemonic)
	if !bip39.IsMnemonicValid(mnemonic) {
		return "", "", fmt.Errorf("invalid mnemonic")
	}
	seed := bip39.NewSeed(mnemonic, "")
	path := fmt.Sprintf("m/44'/501'/%d'/0'", index)
	derivedKey, err := hdwallet.Derived(path, seed)
	if err != nil {
		return "", "", fmt.Errorf("derive path %s: %w", path, err)
	}
	account, err := types.AccountFromSeed(derivedKey.PrivateKey)
	if err != nil {
		return "", "", fmt.Errorf("account from seed: %w", err)
	}
	address = account.PublicKey.ToBase58()
	privateKeyBase58 = base58.Encode(account.PrivateKey)
	return privateKeyBase58, address, nil
}
