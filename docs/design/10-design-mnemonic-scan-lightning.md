# Design: Mnemonic scan and OCR

Use case: from a mnemonic (or from images via OCR), derive EVM, Solana, or Tron public key and address. papercli provides OCR for image → text and wallet derive for mnemonic → keys. Taproot/Lightning are out of scope for the current CLI.

## Flow (OCR → mnemonic → keys)

```mermaid
flowchart TD
  Img[Image file or URL] --> OCR[papercli ocr]
  OCR --> Text[Plaintext mnemonic]
  Text --> Derive[papercli wallet derive]
  Derive --> Keys[address + private key]
```

## papercli commands

### ocr

- **Purpose**: Extract text from images (local path or URL). Used to recover mnemonics from photos.
- **Command**: `papercli ocr <image-path-or-url> [--out <file>]`
- **Output**: Writes to `<workDir>/ocr/<basename>.txt` by default, or `--out` if specified.
- **Requires**: `config.json` with `workDir`.

### wallet derive

- **Purpose**: Derive address and private key from mnemonic.
- **Command**: `papercli wallet derive --file mnemonic.txt --index 0 [--chain erc|solana|tron]`
- **Path (ERC)**: m/44'/60'/0'/0/{index}
- **Path (Solana)**: m/44'/501'/{index}'/0'
- **Path (Tron)**: m/44'/195'/0'/0/{index}

## Workflow

1. `papercli ocr ./photo-of-mnemonic.jpg -o recovered.txt`
2. `papercli wallet derive --file recovered.txt --index 0`

## Implementation

- **ocr**: `internal/cli/ocr.go`, `internal/ocrutil.go` — uses go-ocr for image text extraction.
- **wallet derive**: `internal/cli/wallet.go`, `standards/clitool`, `internal/hd`.

## Out of scope

- Taproot / Bitcoin derivation.
- Core Lightning RPC integration.
- Excel/InterBook output.

## Dependencies

- `github.com/getcharzp/go-ocr` for OCR.
- `standards/clitool` for ERC derivation.
- `internal/hd/solana.go` for Solana derivation.
- `internal/hd/tron.go` for Tron derivation.
