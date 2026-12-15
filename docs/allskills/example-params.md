# papercli — Example params (root path: `data/`)

Example invocations using **`data/`** as the root path for inputs and outputs. Use these when scripting or documenting papercli with the [papercli skill](skill.md). Paths assume you run from repo root or set `DATA=data` in the environment.

---

## Directory layout (under `data/`)

| Path | Purpose |
|------|--------|
| `data/input/` | Mnemonic list files, single mnemonic files (read by count, derive list, validate) |
| `data/genwallets/` | Generated keys/mnemonics (txt, keyphrase) — see design 07 |
| `data/output/` | Other outputs (e.g. QR, exports) |
| `data/cache/` | Split chunks, temp files (design 06, 08) |

Create dirs if missing: `mkdir -p data/input data/genwallets data/output data/cache`.

---

## Mnemonic commands

### generate (one mnemonic to file)

```bash
# 12 words (default) → data/genwallets/keyphrase.txt
papercli mnemonic generate --out data/genwallets/keyphrase.txt

# 24 words
papercli mnemonic generate --words 24 --out data/genwallets/keyphrase_24w.txt
```

### validate

```bash
# From file (prefer over --mnemonic to avoid shell history)
papercli mnemonic validate --file data/input/mnemonic.txt
```

### info

```bash
papercli mnemonic info --file data/input/mnemonic.txt
```

### count (one phrase per line; --file required)

```bash
papercli mnemonic count --file data/input/mnemonics_list.txt
papercli mnemonic count --file data/input/mnemonics_list.txt --show-invalid
```

---

## Wallet commands

### derive (single address)

```bash
# Index 0 from mnemonic file
papercli wallet derive --file data/input/mnemonic.txt --index 0

# With private key in output (use with care)
papercli wallet derive --file data/input/mnemonic.txt --index 0 --show-private-key
```

### derive list (batch → stdout; redirect to file if needed)

```bash
# 100 addresses, txt, stdout
papercli wallet derive list --file data/input/mnemonic.txt --count 100

# 100 addresses, write to file (one address per line)
papercli wallet derive list --file data/input/mnemonic.txt --count 100 > data/genwallets/addresslist.txt

# 100 addresses + private keys, space-separated per line: "<address> <0xPRIVATEKEY>"
papercli wallet derive list --file data/input/mnemonic.txt --count 100 --show-private-key > data/genwallets/pklist.txt

# Start at index 1000, 500 addresses
papercli wallet derive list --file data/genwallets/keyphrase.txt --start 1000 --count 500 > data/genwallets/addresslist_1000_500.txt
```

### role (m/44'/60'/{role}'/0/{rotation})

```bash
papercli wallet role --file data/input/mnemonic.txt --role consensus --rotation 0
papercli wallet role --file data/input/mnemonic.txt --role staking --rotation 1
```

---

## Param summary (data/ paths)

| Param | Example value | Notes |
|-------|----------------|--------|
| **Mnemonic input** | `--file data/input/mnemonic.txt` | Prefer file over `--mnemonic` |
| **Mnemonic list** | `--file data/input/mnemonics_list.txt` | One phrase per line; for count, derive list |
| **Out (mnemonic)** | `--out data/genwallets/keyphrase.txt` | Single mnemonic write |
| **count** | `--count 100` | 1..1_000_000 for derive list |
| **start** | `--start 0` | First index for derive list |
| **words** | `--words 12` or `--words 24` | For mnemonic generate |

---

## One-liner examples (copy-paste)

```bash
# Ensure data dirs exist
mkdir -p data/input data/genwallets data/output data/cache

# Generate one 12-word mnemonic
papercli mnemonic generate --out data/genwallets/keyphrase.txt

# Validate and count from list
papercli mnemonic validate --file data/input/mnemonic.txt
papercli mnemonic count --file data/input/mnemonics_list.txt --show-invalid

# Batch 100 keys to txt file (address + private key, space-separated)
papercli wallet derive list --file data/genwallets/keyphrase.txt --count 100 --show-private-key > data/genwallets/pklist.txt
```

Ref: [skill](skill.md), [13-design-supporting-params](../design/13-design-supporting-params.md), [07-design-excel-erc20](../design/07-design-excel-erc20.md).
