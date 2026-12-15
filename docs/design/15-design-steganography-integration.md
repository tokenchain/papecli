# Design: Steganography Integration Plan

This document outlines the optimal plan to integrate LSB steganography from `/Users/hesdx/Documents/piplines/steganography` into **papercli**.

## Purpose

Enable **encoding secrets (mnemonics, keys) into images** for stealth backup. A photo that looks like a normal image can contain a hidden mnemonic—useful for "paper wallet" workflows where a backup should be inconspicuous.

## Workflow

### Encode flow

```mermaid
flowchart TD
    subgraph Inputs
        A[Carrier Image<br/>PNG/JPEG]
        B[Message File<br/>or stdin]
    end

    subgraph Phase1[Phase 1: Core]
        C[papercli stego encode<br/>-i carrier -m message -o output]
    end

    subgraph Phase2[Phase 2: Optional]
        D{--encrypt?}
        E{--password or --key?}
        F1[Argon2id derive key]
        F2[AES-CFB encrypt]
        F[Embed message]
    end

    subgraph Output
        G[Stego Image<br/>encoded.png]
    end

    A --> C
    B --> C
    C --> D
    D -->|yes| E
    E -->|password| F1
    F1 --> F2
    E -->|key| F2
    F2 --> F
    D -->|no| F
    F --> G
```

### Decode flow

```mermaid
flowchart TD
    subgraph Input
        A[Stego Image<br/>encoded.png]
    end

    subgraph Process
        B[papercli stego decode<br/>-i stego -o output]
        C{--decrypt?}
        D[Extract bytes]
        E{--password or --key?}
        F1[Argon2id derive key]
        F2[AES-CFB decrypt]
    end

    subgraph Output
        F[Plaintext Message<br/>stdout or file]
    end

    A --> B
    B --> D
    D --> C
    C -->|yes| E
    E -->|password| F1
    F1 --> F2
    E -->|key| F2
    F2 --> F
    C -->|no| F
```

### Implementation phases

```mermaid
flowchart TB
    subgraph Phase1[Phase 1: Core]
        direction TB
        P1A[Add auyer/steganography dep]
        P1B[internal/stego.go<br/>EncodeImage, DecodeImage, MaxCapacity]
        P1C[papercli stego encode/decode]
        P1A --> P1B --> P1C
    end

    subgraph Phase2[Phase 2: Optional]
        direction TB
        P2A[--encrypt with --password or --key]
        P2B[Argon2id KDF for password]
        P2C[Encrypt-before-embed]
        P2D[--mnemonic-file shortcut]
        P2A --> P2B --> P2C --> P2D
    end

    subgraph Phase3[Phase 3: Polish]
        direction TB
        P3A[--validate-12w on decode]
        P3B[Capacity check before encode]
        P3C[Docs + skill reference]
        P3A --> P3B --> P3C
    end

    P1C --> P2A
    P2D --> P3A
    P1C -.->|optional| P3A
```

---

## Source Analysis

| Component | Location | Notes |
|-----------|----------|-------|
| **Core library** | `github.com/auyer/steganography` | Upstream LSB steganography; used by piplines/steganography |
| **Local piplines** | `piplines/steganography/` | Contains `steganography.go` (vendored copy), `imagecryp` CLI tool |
| **imagecryp CLI** | `imagecryp/cmd.go` | Encode: `-e -i input.png -mi message.txt -o encoded.png`; Decode: `-d -i encoded.png -mo decoded.txt` |

**API surface** (from auyer/steganography):

- `Encode(w, img, message)` — embed bytes into image
- `Decode(msgLen, img)` — extract bytes
- `GetMessageSizeFromImage(img)` — read message length header
- `MaxEncodeSize(img)` — capacity (bytes) before encode

**Capacity**: `((W×H×3)/8) - 4` bytes. A 12-word mnemonic (~100–150 bytes) fits in ~100×100 pixels; a 24-word mnemonic (~250 bytes) fits in ~150×150. Any modest photo (e.g. 200×200) has plenty of room.

---

## Integration Strategy

### Option A: Use upstream library (recommended)

Add `github.com/auyer/steganography` as a direct dependency. No need to vendor or copy the piplines repo—the upstream library is the canonical source.

### Option B: Use local piplines path

If you want to use your local fork:

```go
// go.mod
replace github.com/auyer/steganography => /Users/hesdx/Documents/piplines/steganography
```

The piplines/steganography module uses `github.com/auyer/steganography` as a dependency; its `steganography.go` is a local copy. The imagecryp imports the upstream directly. For papercli, **Option A is simpler** unless you have piplines-specific modifications.

---

## Implementation Plan

### Phase 1: Core integration (minimal)

1. **Add dependency**
   ```bash
   go get github.com/auyer/steganography
   ```

2. **New internal package**: `internal/stego.go` (or `internal/stego/`)
   - `EncodeImage(carrierPath, messagePath, outputPath string) error`
   - `DecodeImage(stegoPath string) ([]byte, error)`
   - `MaxCapacity(imgPath string) (uint32, error)` — helper for capacity check
   - Wrap PNG decode/encode, `image.Decode` (supports PNG, JPEG, GIF, etc.)

3. **New CLI subcommand**: `papercli stego`
   - `papercli stego encode -i <carrier.png> -m <message|file> -o <output.png>`
   - `papercli stego decode -i <stego.png> [-o <output.txt>]` (stdout if no `-o`)

### Phase 2: Optional encryption (recommended)

4. **Encrypt-before-embed**

   The steganography library notes: *"Consider encrypting data before embedding."* Papercli already has `internal/crypt_cfb.go` (AES-CFB base64) and `internal/keystore.go` (Argon2id + AES-GCM for wallet).

   - **Password support** (recommended): `--password` / `--password-env` — derive AES-256 key via Argon2id (reuse params from keystore: time=3, memory=64MiB). Salt is random per encode and prepended to the embedded payload (`salt(16) || base64(iv||ciphertext)`). Reuse `resolvePassword()` from wallet for prompt/env handling.
   - **Raw key** (advanced): `--key` — use crypt_cfb directly (key must be 16/24/32 bytes). No salt in payload.
   - Mutual exclusivity: when encrypting, use either `--password`/`--password-env` or `--key`, not both.
   - Flow: encrypt message → embed ciphertext; extract → decrypt → plaintext

5. **Mnemonic workflow shortcut**

   - `papercli stego encode -i photo.png --mnemonic-file mnemonic.txt -o backup.png [--encrypt --password-env STEGO_PASS]`
   - `papercli stego decode -i backup.png -o recovered.txt [--decrypt --password-env STEGO_PASS]` (or `--validate` to check BIP-39)

### Phase 3: Polish

6. **Validation**
   - Optional `--validate-12w` on decode (same as join) for mnemonic files
   - Capacity check before encode: fail if message too large

7. **Design doc**
   - Add to `docs/design/readme.md` index
   - Update `docs/allskills/skill.md` with command reference

---

## File Layout

```
papercli/
├── internal/
│   ├── stego.go          # EncodeImage, DecodeImage, MaxCapacity
│   ├── stego_crypt.go     # (Phase 2) EncryptWithPassword, DecryptWithPassword (Argon2id + AES-CFB)
│   └── ...
├── internal/cli/
│   ├── stego.go          # stegoCmd(), encode/decode subcommands, resolvePassword
│   └── root.go           # add stegoCmd()
```

---

## CLI Design (Phase 1)

```
papercli stego encode -i <carrier> -m <message|file> -o <output>
  -i, --input     Path to carrier image (PNG/JPEG supported)
  -m, --message   Path to message file (or stdin)
  -o, --output    Path to output stego image (default: encoded.png)

papercli stego decode -i <stego> [-o <output>]
  -i, --input     Path to stego image
  -o, --output    Path to output file (default: stdout)
```

### Phase 2: Encryption flags

```
papercli stego encode ... [--encrypt] [--password <str> | --password-env VAR | --key <hex|raw>]
  --encrypt       Encrypt message before embedding
  --password      Password for encryption (prompts if omitted when --encrypt)
  --password-env  Env var name for password (e.g. STEGO_PASS)
  --key           Raw AES key (16/24/32 bytes); mutually exclusive with --password

papercli stego decode ... [--decrypt] [--password <str> | --password-env VAR | --key <hex|raw>]
  --decrypt       Decrypt extracted bytes before output
  --password      Password for decryption
  --password-env  Env var name for password
  --key           Raw AES key; mutually exclusive with --password
```

---

## Security Considerations

- **LSB steganography is detectable** via statistical analysis; not suitable for high-security without encryption.
- **Encrypt before embed** when possible.
- **Password vs key**: Prefer `--password` / `--password-env` for user-friendly encryption; Argon2id derivation resists brute force. Use `--key` only when you need deterministic raw-key workflows.
- **Never log** message content, keys, or passwords.
- **File permissions** on output: prefer safe defaults (e.g. 0600 for decoded files containing mnemonics).

---

## Dependencies

- `github.com/auyer/steganography` (already in piplines/steganography)
- `golang.org/x/image` (papercli already has it via `go-ocr`)
- `golang.org/x/crypto/argon2` (papercli already has it via `internal/keystore.go`)

---

## Rollback

- Remove `stego` command from root
- Remove `internal/stego.go` and `internal/cli/stego.go`
- `go mod tidy` to drop unused dependency

---

## Summary

| Phase | Scope | Effort |
|-------|-------|--------|
| 1 | Core: `internal/stego.go` + `papercli stego encode/decode` | Small |
| 2 | Optional encryption (`--password`/`--key`), Argon2id KDF, mnemonic shortcuts | Medium |
| 3 | Validation, docs, polish | Small |

**Recommended order**: Phase 1 first (minimal viable), then Phase 2 for encryption, then Phase 3.
