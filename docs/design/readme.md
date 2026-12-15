# papercli Design Docs — Index

Design documentation for papercli: wallet/key derivation, file operations, and test use cases.

---

## Build & install

From the repo root:

- **Build:** `make build` — produces `bin/papercli`
- **Install:** `make install` — copies to `$(go env GOPATH)/bin/papercli`

Use `GOWORK=off` if this repo is outside your `go.work`; the Makefile sets it for the build.

---

## 1. Overview & architecture

| Doc | Purpose |
|-----|---------|
| [01-overview.md](01-overview.md) | System overview: mnemonic, derivation, lookup, EIP712Signer |
| [04-integration.md](04-integration.md) | Integration: EIP712Signer, dexcli wallet, TUI |

---

## 2. Wallet & key design

| Doc | Purpose |
|-----|---------|
| [02-private-key-generators.md](02-private-key-generators.md) | Mnemonic (BIP-39), derivation (ERC/Solana), role-based paths, raw imports, encrypted wallet |
| [03-wallet-lifecycle.md](03-wallet-lifecycle.md) | Import/export, storage, mnemonic cache, lookup strategies |

---

## 3. File operations

| Doc | Purpose |
|-----|---------|
| [06-design-split-file.md](06-design-split-file.md) | Split large key file into fixed-size chunks |
| [13-design-supporting-params.md](13-design-supporting-params.md) | Params: count, lines, prefix, format, mnemonic words (12/24) |
| [14-design-join-file.md](14-design-join-file.md) | Join split fragments; optional decrypt + mnemonic checks |
| [15-design-steganography-integration.md](15-design-steganography-integration.md) | Steganography: encode/decode secrets into images (LSB) |

---

## 4. Use case reference (papercli commands)

| Doc | papercli command(s) | Use case |
|-----|---------------------|----------|
| [05-test-use-cases-index.md](05-test-use-cases-index.md) | — | Index of use cases and corresponding commands |
| [07-design-excel-erc20.md](07-design-excel-erc20.md) | `wallet derive list` | HD generation, vanity search (ERC20/Solana) |
| [08-design-reader-conversion.md](08-design-reader-conversion.md) | `scrape`, `wallet derive` | Phrase → private key conversion |
| [09-design-secretworker-radar.md](09-design-secretworker-radar.md) | `scrape` | Scan key file, derive address |
| [10-design-mnemonic-scan-lightning.md](10-design-mnemonic-scan-lightning.md) | `ocr`, `wallet derive` | Mnemonic scan, OCR → keys |
| [11-design-hdwallet-direct.md](11-design-hdwallet-direct.md) | `wallet derive`, `wallet derive list` | Direct HD derivation (ERC/Solana) |

---

## 5. Implementation map (Go)

| Location | Components |
|----------|------------|
| **internal/split.go** | SplitFileByLines (split by line count, optional AES-CFB encrypt) |
| **internal/join.go** | JoinSplitDir, JoinFiles (join fragments, optional decrypt, validate-12w) |
| **internal/stego.go** | EncodeImage, DecodeImage, MaxCapacity (LSB steganography) |
| **internal/stego_crypt.go** | EncryptWithPassword, DecryptWithPassword (Argon2id + AES-CFB) |
| **internal/cli/** | Cobra commands: mnemonic, wallet, split, join, stego, ocr, scrape, track |
| **internal/keystore.go** | Encrypted wallet file (Argon2id + AES-GCM) |
| **internal/hd/solana.go** | Solana HD derivation (m/44'/501'/{index}'/0') |
| **internal/hd/tron.go** | Tron HD derivation (m/44'/195'/0'/0/{index}) |
| **standards/clitool** | BIP-39, BIP-32/44 derivation (external dependency) |

---

## Reading order

1. **New to papercli:** [01-overview.md](01-overview.md) → [02-private-key-generators.md](02-private-key-generators.md)
2. **CLI commands:** See `docs/allskills/skill.md` for command reference
3. **File ops:** [13-design-supporting-params.md](13-design-supporting-params.md) → [06-design-split-file.md](06-design-split-file.md) → [14-design-join-file.md](14-design-join-file.md)
4. **Use cases:** [05-test-use-cases-index.md](05-test-use-cases-index.md)
