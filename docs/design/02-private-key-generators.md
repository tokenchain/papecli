# Private Key Generators

This document describes the private key generation flow used by **papercli**:

- **Mnemonic generation/validation** (BIP-39)
- **Deterministic Ethereum derivation** (BIP-32/BIP-44 → ECDSA key → `0x` address)
- **Role-based derivation** (role + rotation → deterministic path)
- **Raw key imports** (ERC raw ECDSA key; Solana ed25519 key)
- **Optional encrypted wallet file storage** (mnemonic / ERC / Solana)

`papercli` relies on the upstream library `github.com/morpheum-labs/standards/clitool` for mnemonic and Ethereum derivation primitives, and wraps them with CLI flags, file IO, and encrypted wallet file support.

## 0. Output defaults and safety (private key visibility)

Many `papercli` subcommands **print private keys by default**. Treat stdout/stderr as sensitive, and prefer `--file` inputs to avoid shell history.

### Defaults by command

| Command | Default output | Disable private key output |
|--------|-----------------|----------------------------|
| `papercli wallet derive` | `address=0x...` and `private_key=0x...` | `--show-private-key=false` |
| `papercli wallet derive list` | One per line: `0xADDRESS 0xPRIVATEKEY` | `--show-private-key=false` (address-only lines) |
| `papercli wallet role` | `address=0x... role=... rotation=...` and `private_key=0x...` | `--show-private-key=false` |
| `papercli wallet erc export` | `address=0x...` and `private_key=0x...` | `--show-private-key=false` |
| `papercli wallet solana export` | `address=<base58>` and `private_key=<base58>` | `--show-private-key=false` |

### Recommended practices

- **Prefer `--file` for mnemonics**: `--mnemonic` can leak into shell history/process listings.
- **Turn off private key printing** unless you explicitly need it: `--show-private-key=false`.
- If you need to persist secrets, prefer `wallet ... import --encrypt-to <path>` (encrypted file) over writing raw keys to disk.

## 1. Mnemonic Generation (BIP-39)

**CLI location**: `internal/cli/mnemonic.go`  
**Library implementation**: `github.com/morpheum-labs/standards/clitool` (mnemonic primitives)

### Entropy and word count

- Entropy is generated with `crypto/rand` and passed to `bip39.NewMnemonic(entropy)`.
- Supported word counts and entropy bits:

| Words | Entropy bits |
|-------|--------------|
| 12    | 128          |
| 15    | 160          |
| 18    | 192          |
| 21    | 224          |
| 24    | 256          |

### CLI flags

- `papercli mnemonic generate --words <n>`: one of 12/15/18/21/24 (default 12)
- `papercli mnemonic generate --random-length`: choose a random valid length
- `papercli mnemonic generate --out <path>`: write one mnemonic plus newline to a file (mnemonic-only content)
- `papercli mnemonic generate --passphrase <s>`: derive a BIP-39 seed internally (seed is not printed)

**Important:** `papercli wallet derive` / `wallet role` currently derive with **empty BIP-39 passphrase** (standard `bip39.NewSeed(mnemonic, "")` behavior in the upstream library). If you generated a mnemonic intending to use a non-empty BIP-39 passphrase, the derived keys/addresses in `papercli` will **not** match that passphrase-based seed.

### Flow (conceptual)

```mermaid
flowchart LR
  A[rand.Read entropy] --> B[bip39.NewMnemonic]
  B --> C[word count check]
  C --> D[return mnemonic]
```

## 2. Loading Mnemonic (source)

**CLI usage**: `internal/cli/mnemonic.go`, `internal/cli/wallet.go`  
**Library implementation**: `github.com/morpheum-labs/standards/clitool` (`LoadMnemonic`)

- `LoadMnemonic(mnemonicFile, mnemonicStr string) (string, error)`
  - If `mnemonicStr` non-empty: return trimmed string.
  - Else: read file at `mnemonicFile`, return trimmed content.
- Used by `papercli` commands that accept `--mnemonic` or `--file`.

For mnemonic lists (one phrase per line), see `docs/design/13-design-supporting-params.md` (§0 “Mnemonic list file format”).

## 3. Standard Ethereum Derivation (BIP-32 / BIP-44)

**CLI commands**: `papercli wallet derive`, `papercli wallet derive list`  
**CLI location**: `internal/cli/wallet.go`  
**Library implementation**: `github.com/morpheum-labs/standards/clitool` (`DeriveWalletFromMnemonic`)

### Derivation path

- Path format: **`m/44'/60'/{loc1}'/0/{loc2}`** with `loc1=0` for standard user addresses.
- Default path used by `DeriveWalletFromMnemonic`: **`m/44'/60'/0'/0/{addressIndex}`** (e.g. `addressIndex=0` → `m/44'/60'/0'/0/0`).

### Steps

1. Validate mnemonic: `bip39.IsMnemonicValid(mnemonic)`.
2. Seed: `bip39.NewSeed(mnemonic, "")`.
3. Master key: `bip32.NewMasterKey(seed)`.
4. Parse path and apply hardened/non-hardened: `parseDerivationPath(ethereumBasePath(0, addressIndex))`.
5. Derive child keys along the path (each step `key.NewChildKey(n)`).
6. Convert final key to ECDSA: `crypto.ToECDSA(key.Key)`.
7. Address: `crypto.PubkeyToAddress(privKey.PublicKey).Hex()`.

### CLI behavior

- `papercli wallet derive --index <n> --chain erc|solana|tron` prints:
  - `address=0x...` (ERC), `address=<base58>` (Solana), or `address=T...` (Tron Base58Check)
  - `private_key=0x...` (ERC, Tron) or `private_key=<base58>` (Solana) unless `--show-private-key=false`
- `papercli wallet derive list --start <n> --count <N> --chain erc|solana|tron` prints:
  - address-only lines (when `--show-private-key=false`), or
  - `ADDRESS PRIVATEKEY` per line (ERC: `0xADDRESS 0xPRIVATEKEY`; Solana: `base58_address base58_privatekey`; Tron: `T... 0x...`)

**Note:** `papercli wallet derive list` currently sets a **default test mnemonic** if you do not pass `--mnemonic` or `--file`. For real key generation, always provide your mnemonic explicitly (prefer `--file`).

### Chain support (derive / derive list)

| Chain   | Flag        | Path                     | Output format                    |
|---------|-------------|--------------------------|----------------------------------|
| EVM     | `--chain erc` (default) | m/44'/60'/0'/0/{index}   | 0x address, 0x private key       |
| Solana  | `--chain solana`       | m/44'/501'/{index}'/0'   | Base58 address, Base58 private key |
| Tron    | `--chain tron`         | m/44'/195'/0'/0/{index}  | Base58Check address (T...), 0x private key |

### Path parsing rules

- Optional leading `m/` is stripped.
- Each segment: number, optional `'` for hardened.
- Hardened: `num | types.FirstHardenedChild` (0x80000000).

## 4. Role-Based Derivation (consensus / staking / treasure / sys)

**CLI command**: `papercli wallet role`  
**CLI location**: `internal/cli/wallet.go`  
**Library implementation**: `github.com/morpheum-labs/standards/clitool` (`HDWalletGeneration`, role constants)

Used when keys are tied to a **role** and **rotation** (e.g. validator, staking, treasury, system).

### Role constants

| Constant           | Value  |
|--------------------|--------|
| ROLE_CONSENSUS     | 159600 |
| ROLE_STAKING       | 1017   |
| ROLE_TREASURE      | 3991   |
| ROLE_SYS           | 3933   |

### Derivation path

- Same path shape: **`m/44'/60'/{role}'/0/{rotation}`**.
- `HDWalletGeneration(mnemonic, role, rotation)` uses `ethereumBasePath(role, rotation)` and the same BIP-32 derivation as above, then returns a `Wallet` struct.

### CLI behavior

- `papercli wallet role --role <consensus|staking|treasure|sys> --rotation <n>` prints:
  - `address=0x... role=<name> rotation=<n>`
  - `private_key=0x...` (unless `--show-private-key=false`)

### Flow (role-based)

```mermaid
flowchart LR
  M[mnemonic] --> S[bip39.NewSeed]
  S --> MK[NewMasterKey]
  MK --> P[parseDerivationPath]
  P --> C[NewChildKey per segment]
  C --> E[crypto.ToECDSA]
  E --> W[Wallet]
```

## 5. Raw key imports (no derivation)

### ERC (Ethereum) raw private key

**CLI location**: `internal/cli/wallet.go`

- `papercli wallet erc import` accepts either:
  - `--private-key 0x...` (must decode to exactly 32 bytes), or
  - `--mnemonic/--file` + `--index` (derives via the standard path).
- `papercli wallet erc export` accepts either:
  - `--from-file <encrypted.wallet>` (decrypts, then prints address + optional private key), or
  - `--private-key 0x...` (computes address from the provided key).
  - By default it prints the private key; disable with `--show-private-key=false`.

### Solana raw private key

**CLI location**: `internal/cli/wallet.go`  
**Implementation**: `internal/solana.go`

- `papercli wallet solana import --private-key <base58|0x-hex>` accepts:
  - **hex** 32-byte seed (expanded to a 64-byte ed25519 private key), or
  - **hex** 64-byte ed25519 private key, or
  - **base58** 64-byte ed25519 private key.
- `papercli wallet solana export` can output the key as `--format base58` (default) or `--format hex`.
  - By default it prints the private key; disable with `--show-private-key=false`.

## 6. Encrypted wallet file format (optional storage)

**Implementation**: `internal/keystore.go`

When `--encrypt-to <path>` / `--from-file <path>` are used, `papercli` stores secrets in an encrypted blob:

- **Envelope**: `version(4) + salt(16) + nonce(12) + ciphertext(...)`
- **KDF**: Argon2id
- **Cipher**: AES-256-GCM
- **Payload JSON schema**: `internal.WalletData`
  - `mnemonic`
  - `erc_private_key_hex`, `erc_address`
  - `solana_private_key_base58`, `solana_address`

## 7. Solana HD derivation (m/44'/501'/{index}'/0')

**CLI commands**: `papercli wallet derive --chain solana`, `papercli wallet derive list --chain solana`; `papercli wallet derive --chain tron`, `papercli wallet derive list --chain tron`  
**Implementation**: `internal/hd/solana.go`, `github.com/portto/solana-go-sdk/pkg/hdwallet`

- Path format: **`m/44'/501'/{account_index}'/0'`** (Phantom-compatible).
- Uses SLIP-0010–style ed25519 derivation via solana-go-sdk hdwallet.
- Output: Base58-encoded Solana address and private key (64-byte ed25519 key).

## 8. Summary table

| Component | Location | Purpose |
|----------|----------|---------|
| `papercli mnemonic ...` | `internal/cli/mnemonic.go` | Generate/validate/info/count BIP-39 mnemonics |
| `papercli wallet derive ...` | `internal/cli/wallet.go` | ERC (m/44'/60'/0'/0/index) or Solana (m/44'/501'/{index}'/0') |
| `papercli wallet role ...` | `internal/cli/wallet.go` | Role/rotation derivation (m/44'/60'/{role}'/0/{rotation}) |
| `papercli wallet erc ...` | `internal/cli/wallet.go` | Import/export ERC key (mnemonic-derived or raw) |
| `papercli wallet solana ...` | `internal/cli/wallet.go`, `internal/solana.go` | Import/export Solana raw keys (base58/hex) |
| Solana HD derivation | `internal/hd/solana.go` | Mnemonic → path m/44'/501'/{i}'/0' → ed25519 keypair |
| Encrypted wallet file | `internal/keystore.go` | AES-GCM + Argon2id encrypted `WalletData` blob |
| Mnemonic + derivation primitives | `github.com/morpheum-labs/standards/clitool` | BIP-39 utilities; BIP-32/BIP-44 derivation; role constants |

All private key material is produced from either:

1. **Mnemonic → seed → BIP-32 path → ECDSA** (ERC), or  
2. **Mnemonic → seed → hdwallet path → ed25519** (Solana), or  
3. **Raw private key** (ERC: 32-byte hex; Solana: ed25519 key material), with address computed directly.
