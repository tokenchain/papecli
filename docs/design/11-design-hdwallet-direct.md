# Design: Direct HD derivation (ERC / Solana / Tron)

Use cases: (1) derive Ethereum address from a mnemonic using BIP-44 path; (2) derive Solana keypair from the same mnemonic using SLIP-0010–style path; (3) derive Tron address from the same mnemonic using BIP-44 path. papercli uses `standards/clitool` for ERC, `solana-go-sdk` hdwallet for Solana, and `internal/hd` for Tron.

## ERC (Ethereum) derivation

### Flow

```mermaid
flowchart TD
  M[Mnemonic] --> S[bip39.NewSeed]
  S --> MK[NewMasterKey]
  MK --> Path[parseDerivationPath m/44'/60'/0'/0/index]
  Path --> ECDSA[crypto.ToECDSA]
  ECDSA --> Addr[0x address]
```

### Implementation

- **Command**: `papercli wallet derive --file mnemonic.txt --index N --chain erc`
- **Path**: m/44'/60'/0'/0/{index}
- **Library**: `github.com/morpheum-labs/standards/clitool` — `DeriveWalletFromMnemonic`

## Solana derivation

### Flow

```mermaid
flowchart TD
  M[Mnemonic] --> S[bip39.NewSeed]
  S --> HD["hdwallet.Derived path, seed"]
  HD --> KP[AccountFromSeed]
  KP --> Addr[Base58 address]
```

### Implementation

- **Command**: `papercli wallet derive --file mnemonic.txt --index N --chain solana`
- **Path**: m/44'/501'/{account_index}'/0' (Phantom-compatible)
- **Library**: `internal/hd/solana.go`, `github.com/portto/solana-go-sdk/pkg/hdwallet`

## Tron derivation

### Flow

```mermaid
flowchart TD
  M[Mnemonic] --> S[bip39.NewSeed]
  S --> MK[NewMasterKey]
  MK --> Path["m/44'/195'/0'/0/{index}"]
  Path --> ECDSA[crypto.ToECDSA]
  ECDSA --> Addr[Base58Check address T...]
```

### Implementation

- **Command**: `papercli wallet derive --file mnemonic.txt --index N --chain tron`
- **Path**: m/44'/195'/0'/0/{index} (BIP-44 Tron, SLIP-0044 coin type 195)
- **Library**: `internal/hd/tron.go` — BIP-32 derivation + Tron Base58Check address encoding

## Summary

| Chain | Command | Path | Output |
|-------|---------|------|--------|
| ERC | `wallet derive --chain erc` | m/44'/60'/0'/0/{index} | 0x address, 0x private key |
| Solana | `wallet derive --chain solana` | m/44'/501'/{index}'/0' | Base58 address, Base58 private key |
| Tron | `wallet derive --chain tron` | m/44'/195'/0'/0/{index} | Base58Check address (T...), 0x private key |

## Batch derivation

- **Command**: `papercli wallet derive list --file mnemonic.txt --count N --chain erc|solana|tron`
- Same paths as single derive; outputs one line per index to stdout.

## Dependencies

- `github.com/morpheum-labs/standards/clitool` (BIP-39, BIP-32/44)
- `internal/hd/solana.go`, `github.com/portto/solana-go-sdk`
- `internal/hd/tron.go`, `github.com/morpheum-labs/go-bip32`, `github.com/mr-tron/base58`
