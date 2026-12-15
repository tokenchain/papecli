# Design: Supporting parameters (count, file size, prefix, mnemonic words)

Shared parameter semantics for papercli commands that generate or process batches of mnemonics, keys, or lines. Use these names and behaviors consistently so scripts and docs stay predictable.

---

## 0. Mnemonic list file format

**Mnemonic text files contain only mnemonic lines.**

- One BIP-39 phrase per line (12, 15, 18, 21, or 24 words).
- No headers, no comments, no other content. Blank lines are ignored (skipped) when reading.
- When **writing** (e.g. `mnemonic generate --out`, batch generate): output one phrase per line with no header or footer.
- When **reading** (e.g. `mnemonic count --file`, `wallet batch keys --file`, `wallet scan --file`): treat each non-empty line as one mnemonic; validate per line.

This applies to any `--file` or `--out` path used for a list of mnemonics (`.txt` mnemonic list).

---

## 1. Count

**Purpose:** Number of items to generate or process (mnemonics, addresses, lines per file).

| Param   | Flag / usage        | Type   | Default | Used by |
|---------|---------------------|--------|---------|---------|
| count   | `--count <n>`       | uint32 | command-specific | `wallet derive list`, batch generate, split (lines per chunk) |

**Semantics:**

- **wallet derive list:** `--count N` → derive N addresses (indices `start .. start+N-1`). Default e.g. 100.
- **mnemonic generate (batch):** If we add “generate N mnemonics to file”, `--count N` = number of mnemonics to generate.
- **file split:** `--lines N` (see below) = lines per output file; total number of output files = ceil(total_lines / N).
- **mnemonic count:** Not a generator; reports how many mnemonics are in a file (one phrase per line).

**Bounds:** Minimum 1; maximum can be capped (e.g. 1_000_000) to avoid runaway runs. Document per command.

---

## 2. File size (lines / bytes)

**Purpose:** Control output file size when splitting or when limiting single-file output.

| Param    | Flag / usage         | Type   | Default | Used by |
|----------|----------------------|--------|---------|---------|
| lines    | `--lines <n>`        | uint32 | —       | `file split`: max lines per output file |
| max-size | `--max-size <bytes>`  | uint64 | optional | Optional cap per file in bytes (e.g. split by size instead of lines) |

**Semantics:**

- **file split:** `--lines N` → each output file has at most N lines (last file may have fewer). See `internal/split.go` SplitFileByLines.
- **max-size:** Optional; when present, start a new file when the current file would exceed this many bytes. Can be used together with `--lines` (whichever limit is hit first) or alone.

**Units:** `--lines` in lines; `--max-size` in bytes (suffixes like `K`, `M`, `G` optional).

---

## 3. File name prefix / format

**Purpose:** Naming of generated files (single file or multiple with an index).

| Param  | Flag / usage       | Type   | Default   | Used by |
|--------|--------------------|--------|-----------|----------|
| out     | `--out <path>`     | string | —         | Single output file path |
| prefix  | `--prefix <name>`  | string | —         | Base name for generated files (no extension) |
| format  | `--format <fmt>`   | string | command-specific | Output format (txt, xlsx) or filename template |

**Single file:**

- `--out <path>`: exact path for one output file (e.g. `keys.xlsx`, `mnemonics.txt`). Used by `wallet derive list`, `mnemonic generate --out`, etc.

**Multiple files (split / batch):**

- **Prefix:** `--prefix <name>` → base name; implementation appends index and extension.
  - Example: `--prefix daix_5k` → `daix_5k_1.txt`, `daix_5k_2.txt`, …
- **Template (optional):** `--format "out_{INDEX}.txt"` (placeholder `{INDEX}` or `{COUNT_INDEX}`) for full control. Index is 1-based by default.
  - Example: `file split --input big.txt --lines 5000 --format "chunk_{INDEX}.txt"` → `chunk_1.txt`, `chunk_2.txt`, …

**Conventions:**

- Default extension for mnemonic list: `.txt`.
- Default extension for Excel: `.xlsx`.
- If only `--prefix` is given (no template), use `.txt` for txt output and a single `.xlsx` for Excel unless splitting.

**Mnemonic list content:** The text file contains **only mnemonic lines** (one phrase per line; no headers or other content). See §0 above.

---

## 4. Mnemonic word count (12 / 24 / 48)

**Purpose:** BIP-39 mnemonic length when generating or validating. Standard lengths are 12, 15, 18, 21, 24 words.

| Param | Flag / usage     | Type   | Values              | Default | Used by |
|-------|------------------|--------|---------------------|---------|---------|
| words  | `--words <n>`   | int    | 12, 15, 18, 21, 24  | 12      | `mnemonic generate` |
| (extended) | future | 48  | optional extension | —       | If we support extended mnemonics |

**Semantics:**

- **mnemonic generate:** `--words 12` (default), `15`, `18`, `21`, or `24`. Entropy size is derived from word count (BIP-39).
- **mnemonic validate / info:** Accept any valid BIP-39 phrase; report word count (and entropy bits) in `mnemonic info`.
- **12 vs 24:** Most common; 12 = 128-bit entropy, 24 = 256-bit. Document in help: “12 or 24 words (typical); 15, 18, 21 also valid.”
- **48:** Not standard BIP-39; reserve for future “extended mnemonic” support if needed. Do not implement until required.

**Help text example:** `--words 12 — Word count: 12, 15, 18, 21, or 24 (default 12; use 12 or 24 for typical wallets).`

---

## 5. Summary table (papercli usage)

| Parameter   | Flag(s)           | Commands (current / planned) |
|------------|-------------------|------------------------------|
| count      | `--count`         | wallet derive list; batch mnemonic generate; mnemonic count (reports count) |
| start      | `--start`         | wallet derive list (first index) |
| lines      | `--lines`         | file split (lines per chunk) |
| max-size   | `--max-size`      | file split (optional bytes per file) |
| out        | `--out`           | wallet derive list; mnemonic generate; export commands |
| prefix     | `--prefix`        | file split; batch mnemonic generate (multi-file) |
| format     | `--format`        | wallet derive list (txt|xlsx); file split (filename template) |
| words      | `--words`         | mnemonic generate (12/15/18/21/24) |

---

## 6. Implementation notes

- **mnemonic generate:** Add `--out <path>` to write one mnemonic to a txt file; keep `--words` as-is (12, 15, 18, 21, 24).
- **mnemonic count:** New command or `mnemonic info --count --file <path>`: read file (one mnemonic per line), validate each line, output total valid count (and optionally invalid count).
- **file split:** `--input`, `--lines`, `--format` (with `{INDEX}`), optional `--prefix` (if no format), optional `--max-size`, optional `--encrypt`.
- **wallet derive list:** Already has `--count`, `--start`, `--out`, `--format txt|xlsx`; no prefix needed (single output file).
