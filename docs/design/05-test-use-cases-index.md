# Use Cases — Index

Index of use cases and corresponding papercli commands.

## split

- **Command**: `papercli split`
- **Use case**: Split a large key file (e.g. one mnemonic or key per line) into multiple smaller files with a fixed maximum lines per file.
- **Flow**: `papercli split <input> --lines N --format "name_{COUNT_INDEX}.txt" [--encrypt --key-env VAR]`
- **Design**: [06-design-split-file.md](06-design-split-file.md)

## wallet derive list (batch HD)

- **Command**: `papercli wallet derive list`
- **Use case**: Generate many HD-derived addresses (and optionally private keys) from a single mnemonic.
- **Flow**: `papercli wallet derive list --file mnemonic.txt --count N [--chain erc|solana|tron] [--show-private-key]`
- **Design**: [07-design-excel-erc20.md](07-design-excel-erc20.md)

## vanity search (planned)

- **Command**: `wallet derive vanity` (not yet implemented)
- **Use case**: Find an HD index whose address ends with a given suffix (ERC20 or Solana).
- **Design**: [07-design-excel-erc20.md](07-design-excel-erc20.md)

## phrase → private key (scrape / wallet)

- **Command**: `papercli scrape`, `papercli wallet derive`
- **Use case**: Batch convert mnemonics to private keys; scan files for mnemonics/keys.
- **Flow**: `papercli scrape <dir>` writes `pk.txt`, `mnemonic.txt`, `wallet.txt`; `wallet derive` converts mnemonic → address + pk.
- **Design**: [08-design-reader-conversion.md](08-design-reader-conversion.md)

## key file scan (scrape)

- **Command**: `papercli scrape`
- **Use case**: Scan a key file (mnemonic or raw private key lines); derive address per line; output to timestamped folder.
- **Flow**: `papercli scrape ./data/input/` — recursively scans files, optionally OCR on images.
- **Design**: [09-design-secretworker-radar.md](09-design-secretworker-radar.md)

## mnemonic scan / OCR

- **Command**: `papercli ocr`, `papercli wallet derive`
- **Use case**: From images (OCR) or mnemonic, derive EVM or Solana keys.
- **Flow**: `papercli ocr <image>` → text; `papercli wallet derive --file <mnemonic.txt>` → address + pk.
- **Design**: [10-design-mnemonic-scan-lightning.md](10-design-mnemonic-scan-lightning.md)

## direct HD derivation (ERC / Solana)

- **Command**: `papercli wallet derive`, `papercli wallet derive list`
- **Use case**: Derive Ethereum or Solana address from mnemonic using BIP-44 paths.
- **Flow**: `papercli wallet derive --file mnemonic.txt --index 0 --chain erc|solana|tron`
- **Design**: [11-design-hdwallet-direct.md](11-design-hdwallet-direct.md)

## Summary table

| Use case | Command | Main purpose |
|----------|---------|--------------|
| split | `split` | Split key file into chunks |
| batch HD | `wallet derive list` | HD address generation (stdout or redirect) |
| vanity search | *(planned)* | Find index by address suffix |
| phrase→pk | `scrape`, `wallet derive` | Mnemonic/key conversion |
| key scan | `scrape` | Scan files for mnemonics/keys |
| OCR + derive | `ocr`, `wallet derive` | Image → mnemonic → keys |
| direct HD | `wallet derive` | BIP-44 ERC/Solana derivation |
