---
name: papercli
description: Papercli CLI command set, build/install, and design context. Use when working on papercli commands, adding wallet/mnemonic features, build or install, or when the user asks about papercli CLI structure or docs.
---

# papercli — Agent skill

Context for working on **papercli**: command tree, build/install, and pointers to design docs. Scope: standalone CLI; no TUI, no signature service, no in-process cache. Design context: [01–04](../design/01-overview.md), optional batch flows [05–11](../design/05-test-use-cases-index.md).

**Example params (root path `data/`):** [example-params.md](example-params.md) — copy-paste invocations for mnemonic/wallet commands using `data/input/`, `data/genwallets/`, etc.

---

## Build & install

From repo root:

- **Build (from source):** `make build` → `bin/papercli`
- **Install (prebuilt binary; allowed method):** run the bash installer script:
  - `curl -fsSL "https://gist.githubusercontent.com/corewarex/50fa577143a18553643bb64a5a90640a/raw/19de37f71adf22435368c981d8ff2bbb28f11596/install-papercli.sh" | bash`

Makefile sets `GOWORK=off` for the build. Use it if the repo is outside `go.work`.

---

## Repo layout

- **CLI entry:** `cmd/papercli/` — `main.go` (entrypoint) and `internal/cli/` (Cobra command tree).
- **Internal:** `internal/` — keystore, password, solana (encrypted wallet, key handling).
- **Design docs:** `docs/design/` — overview, wallet lifecycle, integration, use-case index, split/join/stego and HD design docs.

---

## Command overview

High-level view of the command tree. For **all commands + copy-paste examples**, see **Appendix A**.

| Area | Commands | Notes |
|------|----------|------|
| Mnemonic | `mnemonic generate`, `mnemonic validate`, `mnemonic info`, `mnemonic count` | BIP-39 generation/validation and file-based batch counting. |
| Wallet | `wallet mnemonic import/export`, `wallet erc import/export`, `wallet solana import/export`, `wallet derive`, `wallet derive list`, `wallet role` | Import/export (optionally encrypted), derive HD / role-based keys. |
| OCR | `ocr` | Image OCR (local path or URL). **Requires `config.json`** and writes to `.txt` by default. |
| Scrape | `scrape` | Fuzz-scan text files (and optionally images via OCR) for mnemonics/private keys; writes `pk.txt`, `mnemonic.txt`, `wallet.txt` into a timestamped folder. |
| Track | `track eth`, `track sol`, `track portfolio` | Address tracking via scan APIs (EVM) and JSON-RPC (Solana). Requires API keys / RPC URL in `config.json` (or per-command flags). |
| Split | `split` | Split a text file into multiple `.txt` files with max lines per file; filename uses `{COUNT_INDEX}`. Optional per-split encryption. |
| Join | join | Join split fragments back into one plaintext file; supports optional decrypt and optional 12-word-per-line validation. |
| Stego | `stego encode`, `stego decode` | LSB steganography: embed secrets into images; optional `--encrypt` with `--password`/`--password-env` or `--key`. See [15-design-steganography-integration](../design/15-design-steganography-integration.md). |
| Misc | `version` | Version + commit. |

---

### track (wallet tracker)

`papercli track` provides lightweight address tracking for:

- **EVM chains** via Etherscan-style APIs (Etherscan/Polygonscan/BscScan/Arbiscan): transactions, ERC-20 transfers, native balance
- **Solana** via JSON-RPC: recent signatures, SOL balance, (optional) SPL token accounts snapshot

**Config fields (recommended):**

- `scans.etherscan.apiKey` (and optional `scans.etherscan.baseURL`)
- `rpc.solana.url` (optional; defaults to `https://api.mainnet-beta.solana.com`)

**Examples:**

- EVM (Etherscan-style):
  - `papercli track eth 0xYourAddress --scan etherscan --limit 10`
  - `papercli track eth watch 0xYourAddress --scan etherscan --interval 60s --whale-eth 100`
- Solana:
  - `papercli track sol YourSolanaAddress --limit 10`
  - `papercli track sol watch YourSolanaAddress --interval 30s`
- Multi-chain balances:
  - `papercli track portfolio --eth 0xAddr1 --eth 0xAddr2 --sol SolAddr1`

### mnemonic generate (--out)

Write one mnemonic to a txt file: `--out <path>`. File contains only that mnemonic line (mnemonic-only content per [13-design-supporting-params](../design/13-design-supporting-params.md)). When `--out` is set, the command writes the file and produces no stdout/stderr output. `--words` default 12; 12 or 24 typical.

### mnemonic count

Read file (one mnemonic per line; blank lines skipped), validate each line, output `count=N`. **--file** required; **--show-invalid** reports invalid line count. File format: mnemonic-only lines (§0 in design 13).

### wallet derive list (batch; stdout only)

Batch derive addresses; output to **stdout only**. Use `--chain erc` (default, path m/44'/60'/0'/0/{index}), `--chain solana` (path m/44'/501'/{index}'/0'), or `--chain tron` (path m/44'/195'/0'/0/{index}).

- Default output: one `address` per line.
- With `--show-private-key`: `address<space>0x...` per line.

Default `--mnemonic` is the BIP-39 test phrase `abandon ... about` (safe for docs and examples; override with `--file` for real keys). **--count** must be 1..1_000_000 (design 13).

| Flag | Purpose |
|------|--------|
| `--mnemonic` / `--file` | Mnemonic source |
| `--chain` | Chain: `erc` (EVM, default) or `solana` |
| `--start` | First index (default 0) |
| `--count` | Number of addresses (default 100; min 1, max 1_000_000) |
| `--show-private-key` | Include private key in output (space-separated) |

Example: `papercli wallet derive list --file mnemonic.txt --count 5 --show-private-key`. To write to a file, use shell redirection: `... > pklist.txt`.

### ocr + scrape docs

Detailed operator docs for `ocr` and `scrape` (config, flags, outputs, examples) live in:

- `docs/agentskill/scrape.md`

### split (text file → split files)

Split one input text file into multiple output `.txt` files, up to `--lines` lines per file. Output naming uses `--format` which **must include** `{COUNT_INDEX}` and produces `..._1.txt`, `..._2.txt`, ...

**Synopsis:**

- `papercli split <input-file> [--lines N] [--format "name_{COUNT_INDEX}.txt"] [--out-dir <dir>] [--encrypt --key <key> | --encrypt --key-env VAR] [--validate-12w]`

**Stdout output:**

- Prints one line per created file: `written=<full-path>`

**Required fields (enforced by the command):**

- **Positional arg**: `<input-file>` (must exist)
- **When `--encrypt` is set**: an encryption key must be provided via either:
  - `--key "<key>"`, or
  - environment variable named by `--key-env` (default: `PAPERCLI_SPLIT_KEY`)

**Flags:**

| Flag | Default | Meaning |
|------|---------|---------|
| `--lines` | `5000` | Maximum lines per output file; must be \(\ge 1\). |
| `--format` | `split_{COUNT_INDEX}.txt` | Output filename format; **must include** `{COUNT_INDEX}` (replaced with 1..N). |
| `--out-dir` | *(empty)* | Output directory. If empty: use config `workDir` if available, else use the input file’s directory. |
| `--encrypt` | `false` | Encrypt each split file after writing (AES-CFB; overwrites file contents). |
| `--key` | *(empty)* | Encryption key (string length must be 16/24/32 bytes for AES-128/192/256). |
| `--key-env` | `PAPERCLI_SPLIT_KEY` | Name of env var holding the key (only used when `--key` is **not** provided). |
| `--validate-12w` | `false` | After encryption: decrypt and ensure each **non-empty** line has exactly 12 words (useful for mnemonic lists). |

**Constraints (validated at runtime):**

- `--lines` must be \(\ge 1\) (default: `5000`)
- `--format` must contain `{COUNT_INDEX}` (default: `split_{COUNT_INDEX}.txt`)
- `--key` length must be **16/24/32 bytes** (AES-128/192/256) when encryption is enabled

**Input resolution:**

- If `<input-file>` is an absolute path, it must exist.
- If `<input-file>` is a relative path, `papercli split` first tries it relative to the current working directory; if not found and `config.json` exists with `workDir`, it tries `<workDir>/<input-file>`.

**Output directory default:**

- If `--out-dir` is set: use it.
- Else if `config.json` exists and has `workDir`: use `workDir`.
- Else: use the input file’s directory.

**Usage:**

- Split into 5k-line chunks (matches design 06 style):
  - `papercli split bank_cap_daix_op_60k.txt --lines 5000 --format "daix_5k_{COUNT_INDEX}.txt"`
- Write to a specific output directory:
  - `papercli split ./data/input/mnemonics_list.txt --lines 1000 --format "mn_{COUNT_INDEX}.txt" --out-dir ./data/out`

**Optional encryption (per split file):**

- `--encrypt` overwrites each split file with base64 AES-CFB encrypted content (key length must be 16/24/32 bytes).
- Key resolution order:
  - If you pass `--key`, that value is used (even if an env var exists).
  - If you do **not** pass `--key`, `papercli split` reads the env var named by `--key-env` (default `PAPERCLI_SPLIT_KEY`).
- `--validate-12w` decrypts after encrypting and ensures each non-empty line has exactly 12 words (sanity-check for mnemonic lists).

**Encryption examples:**

- Use the default env var:
  - `PAPERCLI_SPLIT_KEY="1234567890abcdef" papercli split ./mnemonics.txt --lines 1000 --format "mn_{COUNT_INDEX}.txt" --encrypt --validate-12w`
- Use an explicit key (recommended to avoid leaving secrets in shell history: prefer `--key-env`):
  - `papercli split ./mnemonics.txt --lines 1000 --format "mn_{COUNT_INDEX}.txt" --encrypt --key "1234567890abcdef"`

### join (split fragments → one file)

Join split fragments back into a single output file. This is intended to be the inverse of split when you join the same fragments produced by split using the same filename format.

Inputs:

- Directory input: provide a directory that contains the fragments. Join discovers and orders fragments by applying a filename format that includes the index token {COUNT_INDEX}.
- Explicit file list input: provide the fragment files directly. Join uses the given order, and can also safely reorder by numeric index if a matching filename format is provided and all inputs match it.

Directory discovery details:

- Join looks only at files whose names match the provided format shape (fixed prefix, numeric index, fixed suffix).
- The numeric index must start at 1 and increase contiguously without gaps.
- Duplicate indices are treated as errors to avoid silently mixing fragments.

Explicit file list ordering details:

- If a format is provided and every input filename matches it, join orders the inputs by numeric index (1, 2, 3, …).
- If any input does not match the format, join preserves the user-provided order exactly.

Output:

- On success, join prints a single line indicating where it wrote the output file (written=…).

Safety rules:

- Join must fail if any fragment is missing or duplicated (gaps and duplicates are treated as errors).
- Join orders by numeric index, not lexicographic order, to avoid incorrect sequences.

Output naming (default):

- If an explicit output path is not provided, join chooses a meaningful name automatically in the input directory.
- The default name begins with “joined_” and attempts to keep a txt-style extension.
- If the chosen output name already exists, join picks a non-conflicting name by adding a numeric suffix.

Optional decrypt mode:

- If the fragments were produced with per-fragment encryption, enable decrypt mode so each fragment is decrypted before joining.
- Decrypt mode requires a key. Keys are sensitive; prefer passing them via an environment variable.
- Key selection rules:
  - If a key is provided via the key flag, that value is used.
  - Otherwise, join reads the environment variable named by the key-env flag.

Optional mnemonic validation:

- When enabled, join validates the final joined plaintext output: each non-empty line must contain exactly 12 words.
- This is useful to detect wrong keys, corrupted fragments, or wrong inputs early.

Flags:

| Flag | Default | Meaning |
|------|---------|---------|
| --format | split_{COUNT_INDEX}.txt | Fragment filename format used for discovery (directory input) and safe numeric ordering (file list input when all files match). Must include {COUNT_INDEX} exactly once. |
| --out | (empty) | Output file path. If empty, join generates a meaningful output filename automatically. |
| --decrypt | false | Treat each fragment file as encrypted text and decrypt it before joining. |
| --key | (empty) | Decryption key (must be 16/24/32 bytes for AES-128/192/256). Required when decrypt is enabled. |
| --key-env | PAPERCLI_JOIN_KEY | Environment variable name holding the key (only used when --key is not provided). |
| --validate-12w | false | After joining (and after decrypt when enabled), validate that each non-empty output line has exactly 12 words. |

---

## Phase 1 target (wallet lifecycle)

Align with [03-wallet-lifecycle](../design/03-wallet-lifecycle.md) and [04-integration](../design/04-integration.md).

| Command | Purpose |
|---------|--------|
| `mnemonic generate` | + optional --passphrase, **--out** (write to txt; implemented) |
| `mnemonic validate` | (unchanged) |
| `mnemonic info` | (unchanged) |
| `wallet mnemonic import` | Load mnemonic; optional --encrypt-to |
| `wallet mnemonic export` | Decrypt --from-file → mnemonic |
| `wallet erc import` | Mnemonic or --private-key; optional --encrypt-to |
| `wallet erc export` | From file or --private-key; optional --show-private-key |
| `wallet solana import` | Raw key; optional --encrypt-to |
| `wallet solana export` | From file or key; optional --show-private-key |
| `wallet derive` | (unchanged) |
| `wallet role` | (unchanged) |
| `version` | (unchanged) |

**Mnemonic import/export flags:** `--mnemonic`, `--file`; `--encrypt-to`, `--from-file`; `--password` / `--password-env`; `--out` for export. **ERC/Solana:** same idea; ERC uses `--index`, `--private-key` (0x-hex); Solana key base58 or 0x-hex.

---

## Phase 2 (optional batch / file)

From [05–11](../design/05-test-use-cases-index.md); implement only if needed.

| Command | Purpose |
|---------|--------|
| `split` | **(implemented)** Split file by max lines; `--lines`, `--format` (must include `{COUNT_INDEX}`); optional `--encrypt`. Ref: [06](../design/06-design-split-file.md) |
| join | **(implemented)** Join split fragments back into one file; supports directory discovery with a format token, optional decrypt, and optional 12-word-per-line validation. Ref: [14](../design/14-design-join-file.md) |
| `scrape` | **(implemented)** Fuzz-scan text (and optionally images via OCR) for mnemonics/private keys; output `pk.txt`, `mnemonic.txt`, `wallet.txt`. Ref: [08](../design/08-design-reader-conversion.md), [09](../design/09-design-secretworker-radar.md) |
| `wallet derive list` | **(implemented)** Batch HD; stdout output; optional `--show-private-key` (space-separated). |
| `wallet derive vanity` | --suffix. Ref: [07](../design/07-design-excel-erc20.md) |
| `wallet batch keys` | --file mnemonics. Ref: [08](../design/08-design-reader-conversion.md) |
| `wallet scan` | --file; mnemonic or pk per line. Ref: [09](../design/09-design-secretworker-radar.md) |

---

## Shared conventions

- **Mnemonic source:** `--mnemonic <phrase>` or `--file <path>`; prefer --file to avoid shell history.
- **Mnemonic list file:** Text files used for multiple mnemonics contain **only mnemonic lines** — one BIP-39 phrase per line; no headers, comments, or other content. Blank lines are skipped when reading.
- **Password:** `--password <string>` or `--password-env VAR`; if neither, prompt (stderr, no echo).
- **Private key output:** Behind a flag (e.g. `--show-private-key`); warn in help.
- **Output:** stdout by default; for commands that write files, use `--out <path>`. `ocr` is **file-first by default** (writes to `<workDir>/ocr/<input>.txt` unless `--out/--file` is provided). For commands that are stdout-only (e.g. `wallet derive list`), use shell redirection (`> file.txt`) if you need a file.

## Supporting parameters (design)

Consistent params across batch/file commands. Full spec: [13-design-supporting-params](../design/13-design-supporting-params.md).

| Param | Flag(s) | Meaning |
|-------|--------|--------|
| **count** | `--count <n>` | Number of items (addresses, mnemonics, or lines per chunk). uint32; min 1; e.g. wallet derive list max 1_000_000. |
| **file size** | `--lines <n>`, `--max-size <bytes>` | `--lines`: max lines per output file (split). `--max-size`: optional max bytes per file. |
| **file name** | `--out <path>`, `--prefix <name>`, `--format <fmt>` | Single file: `--out`. Multiple files: `--prefix` (e.g. `daix_5k` → `daix_5k_1.txt`) or `--format "out_{COUNT_INDEX}.txt"` (split). |
| **mnemonic words** | `--words <n>` | 12, 15, 18, 21, or 24 (BIP-39). Default 12; typical 12 or 24. 48 reserved for future. |

---

## Out of scope for papercli

- Signature service / EIP-712 (terminal/dex).
- MnemonicCache / FindMnemonicForAddress (daemon concern).
- TUI / FocusKeyManager (terminal).
- Balance checks in CLI (design 09; omit or later plugin).

---

## Implementation order (recommended)

1. **Phase 1a** — `mnemonic generate --passphrase`; encrypted wallet format + `wallet mnemonic import/export`.
2. **Phase 1b** — `wallet erc import/export` (mnemonic + raw key, optional encrypt).
3. **Phase 1c** — `wallet solana import/export` (raw key only).
4. **Phase 2** — Batch/vanity/split/scan as needed.

---

## Design doc index

| Doc | Purpose |
|-----|--------|
| [01-overview](../design/01-overview.md) | System overview, scope, architecture |
| [02-private-key-generators](../design/02-private-key-generators.md) | Key generation, paths |
| [03-wallet-lifecycle](../design/03-wallet-lifecycle.md) | Wallet lifecycle |
| [04-integration](../design/04-integration.md) | EIP712Signer, dexcli wallet, TUI |
| [05-test-use-cases-index](../design/05-test-use-cases-index.md) | Index of use cases and design 06–11 |
| [06–11](../design/05-test-use-cases-index.md) | Split, join, HD generation, scrape, OCR, derivation |
| [13-design-supporting-params](../design/13-design-supporting-params.md) | Count, file size, file name prefix, mnemonic words (12/24) |
| [14-design-join-file](../design/14-design-join-file.md) | Join split fragments back into one plaintext file; optional decrypt and mnemonic sanity checks |

---

## Appendix A — Full command table (with examples)

All commands implemented in the current repo (copy-paste friendly examples).

| Command | Example | Output / notes |
|--------|---------|----------------|
| `version` | `papercli version` | Prints `papercli <version> (<commit>)` |
| `mnemonic generate` | `papercli mnemonic generate --words 24 --out ./mnemonic.txt` | Writes a one-line mnemonic to a txt file |
| `mnemonic validate` | `papercli mnemonic validate --file ./mnemonic.txt` | Prints `valid` or exits non-zero |
| `mnemonic info` | `papercli mnemonic info --file ./mnemonic.txt` | Prints `words=N entropy_bits=N` |
| `mnemonic count` | `papercli mnemonic count --file ./mnemonics_list.txt --show-invalid` | Prints `count=N` (and `invalid=N` when enabled) |
| `wallet mnemonic import` | `papercli wallet mnemonic import --file ./mnemonic.txt --encrypt-to ./wallet.enc --password-env WALLET_PASS` | Encrypts mnemonic to file (when `--encrypt-to` set) |
| `wallet mnemonic export` | `papercli wallet mnemonic export --from-file ./wallet.enc --out ./mnemonic_out.txt --password-env WALLET_PASS` | Decrypts mnemonic to file (or stdout if `--out` omitted) |
| `wallet erc import` | `papercli wallet erc import --file ./mnemonic.txt --index 0 --encrypt-to ./wallet_erc.enc --password-env WALLET_PASS` | Prints `address=0x...` and optionally encrypts key |
| `wallet erc export` | `papercli wallet erc export --from-file ./wallet_erc.enc --password-env WALLET_PASS` | Prints `address=...` (and private key unless `--show-private-key=false`) |
| `wallet solana import` | `papercli wallet solana import --private-key "<base58-or-0xhex>" --encrypt-to ./wallet_sol.enc --password-env WALLET_PASS` | Prints `address=...` and optionally encrypts key |
| `wallet solana export` | `papercli wallet solana export --from-file ./wallet_sol.enc --password-env WALLET_PASS` | Prints `address=...` (and key unless `--show-private-key=false`) |
| `wallet derive` | `papercli wallet derive --file ./mnemonic.txt --index 0` | Prints `address=...` (and private key unless `--show-private-key=false`) |
| `wallet derive list` | `papercli wallet derive list --file ./mnemonic.txt --count 5 --show-private-key > ./pklist.txt` | Stdout-only; use redirection for files |
| `wallet role` | `papercli wallet role --file ./mnemonic.txt --role staking --rotation 0` | Prints `address=... role=... rotation=...` (and private key unless `--show-private-key=false`) |
| `ocr` | `papercli ocr ./my-image.png` | Writes to `<workDir>/ocr/<input-basename>.txt` (requires `config.json`) |
| `ocr` (URL) | `papercli ocr "https://example.com/image.jpg"` | Same behavior as local file |
| `ocr` (explicit output) | `papercli ocr ./my-image.png -o ./out.txt` | `--out/--file` must be `.txt` |
| `ocr` (append) | `papercli ocr ./my-image.png --append ./notes.txt` | Appends only if extracted text is non-empty |
| `scrape` | `papercli scrape ./data/input/messy.txt` | Creates a timestamped folder and writes `pk.txt`, `mnemonic.txt`, `wallet.txt` |
| `scrape` (directory) | `papercli scrape ./data/input/` | Recursively scans files; OCR on images when configured (disable with `--ocr=false`) |
| `scrape` (custom output) | `papercli scrape ./data/input --out ./data/out --name export_a --index 0` | Output folder: `scrape_export_a_<timestamp>` under `--out` |
| `track eth` | `papercli track eth 0xYourAddress --scan etherscan --limit 10` | Prints balance + recent txs + ERC-20 transfers (scan API key required via config or flags) |
| `track eth watch` | `papercli track eth watch 0xYourAddress --scan etherscan --interval 60s --whale-eth 100` | Polls for new txs and prints whale txs (CTRL+C to stop) |
| `track sol` | `papercli track sol YourSolanaAddress --limit 10` | Prints SOL balance + recent signatures (RPC URL optional via config or flags) |
| `track sol watch` | `papercli track sol watch YourSolanaAddress --interval 30s` | Polls SOL balance and prints changes (CTRL+C to stop) |
| `track portfolio` | `papercli track portfolio --eth 0xAddr1 --sol SolAddr1` | Prints balances for a list of ETH/SOL addresses |
| `split` | `papercli split ./data/input/mnemonics_list.txt --lines 5000 --format "mn_5k_{COUNT_INDEX}.txt" --out-dir ./data/out` | Prints `written=...` per output file |
| join | Join fragments from a directory using a format token; optionally decrypt; optionally validate 12 words per line. | Prints `written=...` for the joined output file |
| `stego encode` | `papercli stego encode -i photo.png -m mnemonic.txt -o backup.png` | Embeds message into image; add `--encrypt --password-env STEGO_PASS` for encryption |
| `stego decode` | `papercli stego decode -i backup.png -o recovered.txt` | Extracts message; add `--decrypt --password-env STEGO_PASS` if encrypted; `--validate-12w` for BIP-39 check |
