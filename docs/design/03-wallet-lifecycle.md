# Wallet Lifecycle

This document covers wallet **import/export**, **storage**, **mnemonic lookup**, and **caching** as used by WalletKeeper consumers (terminal mnemonic utils, dexcli wallet, EIP712Signer).

## 1. Mnemonic and key sources

- **Mnemonic**: from string, from file (`LoadMnemonic` in clitool), or from encrypted wallet file (dexcli internal).
- **Private key**: derived from mnemonic via `DeriveWalletFromMnemonic`, or imported as raw hex (ERC/Solana in dexcli).

## 2. Encrypted wallet file (dexcli)

**Location**: `terminal/cmd/dexcli/internal` (wallet file read/write).

- **Write**: `WriteWalletFile(path, password, data)` — encrypts `WalletData` (mnemonic, ERC key/address, Solana key/address) with password.
- **Read**: `ReadWalletFile(path, password)` — decrypts and returns `WalletData`.
- Used by `dexcli wallet mnemonic import/export` and `wallet erc/solana import/export` when `--encrypt-to` / `--from-file` are used.

## 3. Mnemonic cache (terminal)

**Location**: `terminal/pkg/common/utils/mnemonic_utils.go`

### MnemonicCache

- **Purpose**: Thread-safe cache from **address → mnemonic** to avoid repeated file scan or derivation.
- **Structure**: `map[string]string` (address → mnemonic) + `sync.RWMutex`.
- **Methods**: `Get(address)`, `Set(address, mnemonic)`, `Clear()`, `Size()`.

### Lookup strategies (FindMnemonicForAddress)

Lookup order:

1. **User list** — `FindMnemonicInUsers(walletAddress, config.Users)`; if a `User` has matching `Address` and non-empty `Mnemonic`, return it.
2. **Cache** — `config.Cache.Get(walletAddress)`.
3. **File scan** — load mnemonics from `config.MnemonicsFile`, then for each (up to `config.SearchLimit`) call `DeriveWalletFromMnemonic(mnemonic, 0)` and compare address; on match, optionally cache and return mnemonic.
4. **Fallback** — `LoadFallbackMnemonic(config.ExampleMnemonicFile, logFunc)` (example file or hardcoded test mnemonic; not for production).

### Config

- `FindMnemonicForAddressConfig`: `Users`, `Cache`, `MnemonicsFile`, `ExampleMnemonicFile`, `EthSignerPath` (legacy), `SearchLimit`, `LogFunc`.

## 4. Loading and validating mnemonics from file

- **LoadMnemonicsFromFile(filename)** — one mnemonic per line; each line validated with `clitool.ValidateMnemonic`; returns slice of mnemonics or error.
- **LoadMnemonicsFromFileWithLogging** — same plus optional log callback.
- **ValidateMnemonic** — delegates to `clitool.ValidateMnemonic`.
- **CleanMnemonic** — trim and normalize spaces.

## 5. BIP-39 mnemonic generation (terminal wrapper)

- **GenerateBIP39Mnemonic(length ...int) (string, error)** — defaults to 12 words; validates length with `clitool.IsValidMnemonicLength`, calls `clitool.GenerateMnemonicFromLength`, then `clitool.ValidateMnemonic` on result.

## 6. Private key representation

- **PrivateKeyToHex(privKey *ecdsa.PrivateKey) string** — ECDSA private key to `0x`-prefixed hex; padded to 32 bytes. Used when exporting or passing key material in a string form.

## 7. Lifecycle flow (conceptual)

```mermaid
stateDiagram-v2
  [*] --> Import: mnemonic / hex / file
  Import --> Validate: LoadMnemonic / decode
  Validate --> Derive: valid mnemonic
  Validate --> Use: raw key
  Derive --> Use: ECDSA + address
  Use --> Cache: optional cache by address
  Use --> Sign: EIP712Signer (clitool key)
  Use --> Export: dexcli export
  Export --> [*]
  Cache --> Lookup: FindMnemonicForAddress
  Lookup --> Derive: mnemonic found
```

## 8. Security and operational notes

- Encrypted wallet files are password-protected; password is not persisted in docs or logs.
- Mnemonic lookup by address requires deriving from many mnemonics when using file scan; use `SearchLimit` and avoid logging mnemonics.
- Fallback mnemonic is for development only; production must not rely on it.
- Cache stores mnemonics in memory; consider process isolation and access control where applicable.
