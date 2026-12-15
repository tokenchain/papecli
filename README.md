# papercli

`papercli` is a Go CLI for **turning “paper-ish” inputs into structured, automatable outputs**—especially when you need to deal with scans/images (OCR), messy text exports, and large files—plus a set of wallet/mnemonic utilities used in Morpheum Labs workflows.

It’s designed to be **agent-friendly**: most commands are deterministic, scriptable, and either emit structured-ish stdout (`key=value` lines) or write well-known output files.

## Why it’s useful for agents (e.g. OpenClaude)

Agents are good at reasoning, but they struggle with:

- **Huge inputs** (token limits)
- **Non-text sources** (images, screenshots)
- **Repetitive/unsafe parsing** of secrets from messy data
- **API glue code** (auth headers, URL building, parameter plumbing)

`papercli` helps by providing a small set of reliable primitives agents can call:

- **OCR**: convert an image (path or URL) into a `.txt` file (`papercli ocr ...`).
- **Scrape**: fuzz-scan messy text (and optionally images via OCR) to extract **mnemonics** and **private keys**, and write normalized result files (`papercli scrape ...`).
- **Split / join**: chunk large `.txt` files into smaller parts (optionally encrypt each chunk) and later reassemble them (`papercli split`, `papercli join`).
- **Arkham client**: call Arkham Intel API endpoints generically by `operationId` from an OpenAPI spec (`papercli ark ops`, `papercli ark call ...`)—useful for agents because it avoids custom integration code.

In an agent loop (like OpenClaude), you typically:

1. Run `papercli` as a tool call.
2. Read stdout lines like `written=...`, `address=...`, `pk=...`.
3. Load the produced files (OCR text, scrape outputs, split chunks) as the agent’s next-step inputs.

## Install

From repo root:

- **Build**: `make build` (outputs `bin/papercli`)
- **Install**: `make install` (copies to `$(go env GOPATH)/bin/papercli`)

Then:

- `papercli version`
- `papercli --help`

## Configuration (`config.json`)

Some commands (notably **OCR** and **Arkham**) require a `config.json`.

`papercli` searches for config in this order:

1. `PAPERCLI_CONFIG=/path/to/config.json`
2. `./config.json`
3. `~/.papercli/config.json`

Minimal example:

```json
{
  "workDir": "./data",
  "ocr": {
    "onnxLibPath": "./lib/onnxruntime_arm64.dylib",
    "detModel": "./paddle_weights/det.onnx",
    "recModel": "./paddle_weights/rec.onnx",
    "dictPath": "./paddle_weights/dict.txt"
  },
  "arkham": {
    "apiKey": "YOUR_ARKHAM_API_KEY",
    "baseURL": "https://api.arkm.com"
  }
}
```

Security note: don’t commit secrets (like `arkham.apiKey`) to git—prefer a local config + `PAPERCLI_CONFIG`.

## Command overview

### OCR: image → text

- `papercli ocr <image-path-or-url>`
- Default output: `<workDir>/ocr/<input-basename>.txt`
- Stdout: `written=<path>`

### Scrape: messy inputs → extracted secrets + derived wallets

- `papercli scrape <text-file-or-dir...>`
- Scans text files; can also OCR `.png/.jpg/.jpeg` when `--ocr=true` and OCR config is set.
- Output: a new timestamped folder containing:
  - `pk.txt` (key type + private key)
  - `mnemonic.txt` (one mnemonic per line)
  - `wallet.txt` (derived addresses)
- Stdout includes paths and counts, e.g. `written_dir=...`, `counts keys=...`

### Split / join: chunk and reassemble large `.txt` files

- `papercli split <input-file> --lines 5000 --format "split_{COUNT_INDEX}.txt" [--out-dir ...]`
- `papercli join <input-dir | split-files...> [--format "split_{COUNT_INDEX}.txt"]`

Optional per-chunk encryption:

- `papercli split ... --encrypt --key-env PAPERCLI_SPLIT_KEY`
- `papercli join ... --decrypt --key-env PAPERCLI_JOIN_KEY`

### Wallet + mnemonic utilities

- `papercli mnemonic ...` (generate/validate/info/count)
- `papercli wallet ...` (derive Ethereum addresses, import/export encrypted wallet files, ERC/Solana helpers)

### Arkham Intel API client (OpenAPI-driven)

- Discover operations: `papercli ark ops --search "<keyword>"`
- Call by operation id: `papercli ark call <operationId> --arg name=value ...`

Docs: `docs/agentskill/intell.md`

## Agent workflow examples

### OCR → scrape → structured outputs

```bash
# OCR image to text file under workDir
papercli ocr ./scan.png

# Then scrape a directory (text + images)
papercli scrape ./data/input --out ./data/out --name intake --index 0
```

### Split large text for agent-friendly chunking

```bash
papercli split ./big.txt --lines 2000 --format "big_{COUNT_INDEX}.txt" --out-dir ./chunks
```

This is handy when an agent needs to process a huge file safely: the agent can iterate chunks one at a time.

## Further docs

- **Agent/operator docs**: `docs/agentskill/`
  - `docs/agentskill/skill.md` (command tree + conventions)
  - `docs/agentskill/scrape.md` (deep dive: OCR + scrape)
  - `docs/agentskill/intell.md` (Arkham API usage)
- **Design notes**: `docs/design/`

## Safety notes

`papercli` can handle **highly sensitive material** (mnemonics/private keys). Treat outputs as secrets:

- Prefer `--file` inputs over `--mnemonic` to avoid shell history.
- Keep outputs in a protected directory (and don’t commit them).
- If you use `split --encrypt`, note it is meant for confidentiality of chunks; still use standard operational security (disk encryption, access control, secret scanning, etc.).

