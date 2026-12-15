# Design: Key file scan (scrape)

Use case: scan a key file where each line is either a mnemonic (12/18/24 words) or a raw private key (hex). For each line, derive address and private key. Output to `pk.txt`, `mnemonic.txt`, `wallet.txt` in a timestamped folder.

## Flow

```mermaid
flowchart TD
  F[Input path: file or dir] --> R[scrape: recursive scan]
  R --> getLines[Read lines / OCR images]
  getLines --> For[For each match]
  For --> Op[mnemonic or raw pk]
  Op --> derive[Derive address + pk]
  derive --> Out[Write pk.txt, mnemonic.txt, wallet.txt]
```

## papercli command: scrape

- **Command**: `papercli scrape <path>`
- **Behavior**:
  - Recursively scans files for mnemonics and private keys (regex/pattern).
  - Optionally runs OCR on images when configured (`--ocr=true` by default when config exists).
  - Writes results to a timestamped folder: `pk.txt`, `mnemonic.txt`, `wallet.txt`.
- **Input**: File or directory path; config `workDir` for relative paths.

## Implementation

- **Location**: `internal/cli/scrape.go`, `internal/scrape.go`
- **OCR**: `internal/cli/ocr.go`, `internal/ocrutil.go` (when scanning images).

## Dependencies

- `internal/scrape.go` for pattern matching and output.
- `internal/ocrutil.go` for image OCR (optional).
- `standards/clitool` for mnemonic → address derivation.
