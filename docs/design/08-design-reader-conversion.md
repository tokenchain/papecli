# Design: Phrase → private key conversion

Use case: batch convert mnemonics (phrases) to private keys by scanning files for mnemonics/keys and deriving addresses. Implemented via `papercli scrape` (fuzz-scan) and `papercli wallet derive` (single mnemonic → key).

## Flow

```mermaid
flowchart TB
  Input[Input: dir or files] --> Scan[scrape: scan for mnemonics/keys]
  Scan --> Extract[Extract mnemonics, raw keys]
  Extract --> Derive[wallet derive per mnemonic]
  Derive --> Out[pk.txt, mnemonic.txt, wallet.txt]
```

## papercli commands

### scrape

- **Purpose**: Fuzz-scan text files (and optionally images via OCR) for mnemonics and private keys.
- **Output**: Timestamped folder with `pk.txt`, `mnemonic.txt`, `wallet.txt`.
- **Flow**: `papercli scrape <path>` — recursively scans; use `--ocr=false` to skip image OCR.

### wallet derive

- **Purpose**: Convert a single mnemonic to address + private key.
- **Flow**: `papercli wallet derive --file mnemonic.txt --index 0 [--chain erc|solana|tron]`

### wallet derive list

- **Purpose**: Batch convert mnemonic to many addresses/keys.
- **Flow**: `papercli wallet derive list --file mnemonic.txt --count N > pklist.txt`

## Implementation

- **scrape**: `internal/cli/scrape.go`, `internal/scrape.go` — regex/pattern scan, optional OCR.
- **wallet derive**: `internal/cli/wallet.go`, `standards/clitool`.

## Dependencies

- `internal/scrape.go` for file scanning.
- `internal/cli/ocr.go` for optional image OCR.
- `standards/clitool` for mnemonic → key derivation.
