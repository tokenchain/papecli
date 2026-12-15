---
name: papercli-scrape
description: Detailed usage for papercli `scrape` and `ocr` commands (OCR setup, scanning behavior, outputs).
---

# papercli — scrape & ocr

This document contains the detailed “operator guide” for:

- `papercli ocr` — OCR image → text
- `papercli scrape` — fuzz-scan text (and optionally images via OCR) for mnemonics/private keys → result folder

For the full command list, build/install, and other command docs, see `docs/agentskill/skill.md`.

---

## OCR (`ocr`) — image → `.txt`

Run OCR on a **local image** or an **http(s) URL** (PNG/JPG). This command **requires a `config.json`** to provide the default work dir and OCR model/runtime paths; if missing, it prints an example config and exits.

### Config discovery

- If `PAPERCLI_CONFIG` is set, use that as the config path.
- Else try `./config.json`
- Else try `~/.papercli/config.json`

### Minimal config schema

- `workDir` (string): default directory for generated files
- `ocr.onnxLibPath` (string): path to onnxruntime shared library (`.dylib`/`.so`/`.dll`)
- `ocr.detModel` (string): detection model (`det.onnx`)
- `ocr.recModel` (string): recognition model (`rec.onnx`)
- `ocr.dictPath` (string): dictionary (`dict.txt`)

### Output behavior

- Default output file path:
  - `<workDir>/ocr/<input-basename>.txt`
- The output `.txt` contains **only extracted text lines** (one per line).
- `--out/--file` and `--append` **must** be `.txt` file paths.
- If no text is found:
  - It writes an empty file.
  - It does not append anything (when `--append` is set).

### Usage

- Default (writes to `<workDir>/ocr/<input-basename>.txt`):
  - `papercli ocr ./my-image.png`
  - `papercli ocr "https://example.com/image.jpg"`
- Write to a specific `.txt`:
  - `papercli ocr ./my-image.png --out ./out.txt` (or `-o ./out.txt`)
  - `papercli ocr ./my-image.png --file ./out.txt` (alias for `--out`)
- Append found text to another `.txt`:
  - `papercli ocr ./my-image.png --append ./notes.txt`

---

## Scrape (`scrape`) — fuzz scan text and images → result folder

`scrape` scans one or more inputs (files and/or directories) and extracts wallet secrets from arbitrary text. It is designed for “radar-style” discovery: the input can be messy (logs, exports, chat transcripts, OCR output, mixed content), and `scrape` tries to find mnemonics and private keys inside.

### Supported input types

- **Text files**: any readable text file (content is scanned as-is)
- **Directories**: scanned **recursively** (all files inside are visited)
- **Images**: `.png`, `.jpg`, `.jpeg`
  - When OCR is enabled, images are OCR’d into text first, then scanned.
  - When OCR is disabled, image files are skipped.

### What `scrape` extracts

- **Mnemonics**
  - Detects **BIP-39 mnemonics** by fuzz scanning word sequences and validating them.
  - Supports **12 / 18 / 24-word** phrases.
  - When a mnemonic is found, `scrape` also derives an Ethereum key/address from it using `--index` (standard path m/44'/60'/0'/0/index).

- **Private keys**
  - **ERC/Ethereum**: `0x` + 64 hex chars (32 bytes). For each valid key, an Ethereum `0x...` address is derived.
  - **Tron**: 64 hex chars (32 bytes). For each valid key, a Tron base58 address is derived (Tron mainnet prefix).
  - **Solana**
    - Base58 secret keys (64 bytes, base58-encoded), or
    - 128 hex chars (64 bytes, hex-encoded).
    - For each valid key, a Solana base58 address (public key) is derived.

### De-duplication and ordering

- Results are **de-duplicated** across all inputs.
- Output files are written in a **stable sorted order** (helps diffing repeated runs).

### Output folder and files

`scrape` always creates a **new timestamped folder** and writes all results into it.

- Folder name format: `scrape_<name>_<YYYYMMDD_HHMMSS>`
- Files written inside that folder:
  - **`pk.txt`**: one key per line, with two columns:
    - column 1: key type (`erc`, `tron`, `solana`)
    - column 2: the private key in its canonical form:
      - `erc`: `0x` + 64 hex
      - `tron`: 64 hex (no `0x`)
      - `solana`: base58 (64-byte secret key)
  - **`mnemonic.txt`**: one mnemonic per line (plain text)
  - **`wallet.txt`**: one address per line (mixed chains; plain text)

### Flags

| Flag | Default | Meaning |
|------|---------|---------|
| `--out` | config `workDir` if present, else current dir | Base output directory where the scrape result folder is created. |
| `--name` | derived from first input path | Work name used in the result folder name. |
| `--timestamp` | current time | Override the timestamp portion of the result folder name. |
| `--index` | `0` | Derivation index used when converting found mnemonics into Ethereum keys/addresses. |
| `--max-bytes` | `10485760` | Max bytes to read per text file (per file limit). |
| `--ocr` | `true` | Enable OCR for `.png/.jpg/.jpeg` inputs (requires `config.json` OCR paths). |

### OCR behavior inside `scrape`

- If `--ocr=true` and an image file is encountered, `scrape` attempts OCR using the same `config.json` discovery rules as `ocr`:
  - `PAPERCLI_CONFIG`, else `./config.json`, else `~/.papercli/config.json`
- If an image file is encountered and OCR config is missing or incomplete, `scrape` fails with an error explaining how to set the config or disable OCR.
- If you do not want OCR at all, run with `--ocr=false` to skip images silently.

### Usage examples

- Scan a single text file:
  - `papercli scrape ./data/input/messy.txt`
- Scan a directory recursively (text + images, OCR if configured):
  - `papercli scrape ./data/input/`
- Write outputs under a specific base directory:
  - `papercli scrape ./data/input --out ./data/out`
- Make the output folder name explicit:
  - `papercli scrape ./data/input --name "telegram_export"`
- Use a non-zero derivation index for found mnemonics:
  - `papercli scrape ./data/input --index 5`
- Disable OCR (treat images as irrelevant):
  - `papercli scrape ./data/input --ocr=false`

