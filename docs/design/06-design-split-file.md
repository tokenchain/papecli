# Design: Split key file

Use case: split a large key file (e.g. one mnemonic or key per line) into multiple smaller files with a fixed maximum lines per file.

## Flow

```mermaid
flowchart TB
  A[Key file input] --> B[SplitFileByLines]
  B --> C[Write chunks to output dir]
  C --> D[Files: format with COUNT_INDEX]
  E[Optional: encrypt each split] --> D
```

## Implementation

**Location**: `internal/split.go`, `internal/cli/split.go`

### SplitFileByLines

- **Purpose**: Split a text file into multiple files of up to `LinesPerFile` lines each.
- **Options**:
  - `LinesPerFile` — max lines per output file.
  - `OutDir` — output directory.
  - `FileFormat` — must include `{COUNT_INDEX}` (e.g. `"daix_5k_{COUNT_INDEX}.txt"`).
  - `Encrypt` — when true, overwrite each split with AES-CFB base64 encrypted content.
  - `EncryptionKey` — required when Encrypt (16/24/32 bytes).
  - `Validate12Words` — when Encrypt, decrypt and ensure each non-empty line has 12 words.
- **Split logic**:
  - Every `LinesPerFile` lines start a new file; last file may have fewer lines.
  - Output paths: `filepath.Join(OutDir, FileFormat)` with `{COUNT_INDEX}` replaced by 1, 2, 3, …

### Encryption (internal/crypt_cfb.go)

- AES-CFB with base64(iv||ciphertext). Key length must be 16, 24, or 32 bytes.
- `EncryptTextCFBBase64(plain, key)` / `DecryptTextCFBBase64(enc, key)`.

## CLI usage

```bash
papercli split <input-file> --lines 5000 --format "daix_5k_{COUNT_INDEX}.txt" [--out-dir <dir>]
```

- With encryption: `--encrypt --key-env PAPERCLI_SPLIT_KEY` (or `--key <16/24/32-byte-key>`).
- Optional `--validate-12w` after encryption for mnemonic lists.

## Example

```bash
papercli split bank_cap_daix_op_60k.txt --lines 5000 --format "daix_5k_{COUNT_INDEX}.txt"
```

- Reads from `bank_cap_daix_op_60k.txt` (relative to cwd or config workDir).
- Writes `daix_5k_1.txt`, `daix_5k_2.txt`, … with up to 5000 lines each.

## Dependencies

- `internal/crypt_cfb.go` for optional encryption.
- `internal/config.go` for optional workDir resolution.
