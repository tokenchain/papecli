# WalletKeeper Integration

How WalletKeeper (clitool + terminal mnemonic/signing/wallet) integrates with **EIP712Signer** (no SignatureService), **dexcli wallet**, and **TUI**.

## 1. Signing (EIP712Signer, no SignatureService)

**Location**: `terminal/pkg/common/signature/eip712_signer.go`

### Flow

1. **Creation**: `NewEIP712SignerFromMnemonic(mnemonic, addressIndex, chainID, logger)` — no `NewSignatureService`; keys are derived via clitool and signing uses EIP712Signer.
2. **Key derivation**: Both use **`clitool.DeriveWalletFromMnemonic(mnemonic, addressIndex)`** to obtain ECDSA private key and address (default index 0).
3. **Signing**: EIP-712 domain and message types come from `standards/types`; signing uses **standards msgfactory** (MessageFactory + SignatureGenerator). WalletKeeper only supplies the key; it does not implement EIP-712 hashing or signature encoding.

### Interfaces

- **EIP712Signer**: holds `privKey`, `address`, `MessageFactory`, `SignatureGenerator`; created from mnemonic via clitool. No separate SignatureService; derive key via clitool and use EIP712Signer for signing.

### Diagram

```mermaid
flowchart TB
  M[mnemonic] --> D[clitool.DeriveWalletFromMnemonic]
  D --> PK[ECDSA privKey]
  D --> Addr[address]
  PK --> EIP[EIP712Signer]
  EIP --> MF[MessageFactory]
  MF --> Gen[SignatureGenerator]
  Gen --> Sig[EIP-712 signature]
```

## 2. dexcli wallet commands

**Location**: `terminal/cmd/dexcli/cmd/wallet.go`

### Command tree

- **wallet**  
  - **mnemonic** — import (string/file, optional encrypt), export (from encrypted file).  
    Uses: `clitool.LoadMnemonic`, `clitool.ValidateMnemonic`, internal `WriteWalletFile` / `ReadWalletFile`.
  - **erc** — import from mnemonic or raw `--private-key`; export from file or `--private-key`.  
    Uses: `clitool.LoadMnemonic`, `clitool.ValidateMnemonic`, **`clitool.DeriveWalletFromMnemonic(m, index)`** for mnemonic path; `crypto.ToECDSA` / `FromECDSA` for raw key.
  - **solana** — import/export from raw private key (base58/hex); mnemonic derivation not implemented.  
    Uses internal Solana parsing/encoding only.

### Data flow (ERC from mnemonic)

1. Load mnemonic: `clitool.LoadMnemonic(mnemonicFile, mnemonicStr)`.
2. Validate: `clitool.ValidateMnemonic(m)`.
3. Derive: `clitool.DeriveWalletFromMnemonic(m, index)` → private key + address.
4. Optionally encrypt and write: `WriteWalletFile(encryptTo, password, WalletData{ERCPrivateKeyHex, ERCAddress})`.

## 3. TUI and user/signing integration

- **User list / address**: TUI and auth flows often resolve “current user” by address; signing then needs the mnemonic for that address.
- **Mnemonic resolution**: `FindMnemonicForAddress(walletAddress, config)` is used so that when the app has an address (e.g. selected user or session), it can obtain the matching mnemonic (from Users, cache, or file) and then derive key via clitool and use EIP712Signer for signing.
- **FocusKeyManager**: Manages TUI focus and key bindings (Tab, Enter, panel handlers). It does **not** hold or derive wallet keys; “key” there means keyboard key, not private key.

## 4. Standards vs terminal

| Concern              | standards (clitool)     | terminal                          |
|----------------------|------------------------|-----------------------------------|
| Mnemonic generate    | Yes (BIP-39)           | Wrapper: GenerateBIP39Mnemonic    |
| Mnemonic validate    | Yes                    | Wrapper: ValidateMnemonic         |
| Derive key/address   | DeriveWalletFromMnemonic, HDWalletGeneration | Uses clitool only    |
| Load mnemonic        | LoadMnemonic(file, str)| Uses clitool                      |
| Cache/lookup         | No                     | MnemonicCache, FindMnemonicForAddress |
| Encrypted wallet file| No                     | dexcli internal                   |
| EIP-712 signing      | msgfactory (types, generator) | EIP712Signer (use clitool for key) |

## 5. Test and verifier usage

- **standards/test**: Uses `clitool.DeriveWalletFromMnemonic` and/or test helpers that load mnemonics from `test/keys` and derive keys (e.g. `LoadTestKeyFromMnemonic` in test_helper.go).
- **terminal tests**: Use mnemonic loading and EIP712Signer with clitool-derived keys; focus key manager tests are about UI focus, not wallet keys.

## 6. Summary

- **Private key generation** is centralized in **standards/clitool** (mnemonic + BIP-32/44 or role-based path).
- **Terminal** provides cache, lookup, encrypted file I/O, CLI, and EIP712Signer (no SignatureService) that **call into clitool** and do not reimplement derivation.
- **WalletKeeper** as a concept is this split: clitool as the single source for key generation and derivation; terminal as the place for storage, lookup, and integration (CLI, TUI, signing).
