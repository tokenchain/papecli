# Design Alignment Report — papercli

**Date:** 2025-03-04  
**Scope:** `docs/design/` vs implementation in `internal/`, `cmd/`

---

## Summary

| Category | Count |
|----------|-------|
| Terminology / scope mismatches | 4 |
| Design–implementation gaps | 5 |
| Undocumented implementation | 3 |
| Minor / clarification | 2 |

---

## 1. Terminology and Scope Mismatches

### 1.1 WalletKeeper / dexcli / terminal vs papercli

**Docs affected:** `01-overview.md`, `03-wallet-lifecycle.md`, `04-integration.md`

**Issue:** Design docs use "WalletKeeper", "dexcli", and "terminal" as primary concepts. papercli is a **standalone CLI** with no TUI, no MnemonicCache, no FindMnemonicForAddress, and no EIP712Signer.

**Recommendation:** Add a short "papercli scope" note to 01-overview and 04-integration stating that papercli implements the wallet/mnemonic/derivation subset; EIP712Signer, TUI, MnemonicCache, and dexcli are out of scope. Optionally rename or reframe 03/04 as "legacy/upstream context" if they describe a different product.

### 1.2 04-integration.md — EIP712Signer, TUI, dexcli

**Issue:** 04-integration describes `terminal/pkg/common/signature/eip712_signer.go`, `terminal/cmd/dexcli/cmd/wallet.go`, and TUI integration. papercli has none of these.

**Recommendation:** Either (a) mark 04 as "upstream/terminal context" and add a papercli-specific integration section, or (b) move it to a separate "legacy" or "related systems" doc.

---

## 2. Design–Implementation Gaps

### 2.1 wallet derive list — `--out` and `--format txt|xlsx` (design 13)

**Doc:** `13-design-supporting-params.md` §5 Summary table

**Issue:** Design states: "wallet derive list: Already has `--count`, `--start`, `--out`, `--format txt|xlsx`". Implementation has `--count` and `--start` only. Output is **stdout-only**; no `--out` or `--format`.

**Recommendation:** Update design 13 to match implementation: "wallet derive list: stdout-only; use shell redirection for file output. Has `--count`, `--start`; no `--out` or `--format`." Or implement `--out` and `--format txt|xlsx` if that is desired.

### 2.2 wallet batch keys / wallet scan (design 08, 09; skill.md Phase 2)

**Docs:** `08-design-reader-conversion.md`, `09-design-secretworker-radar.md`, `docs/allskills/skill.md` Phase 2

**Issue:** skill.md Phase 2 lists `wallet batch keys` and `wallet scan` as planned. These commands do not exist. The use case is covered by `scrape` (batch scan) and `wallet derive` / `wallet derive list` (single/batch derive).

**Recommendation:** Either (a) remove `wallet batch keys` and `wallet scan` from Phase 2 and document that `scrape` + `wallet derive list` cover these flows, or (b) add design docs and implement them if distinct behavior is needed.

### 2.3 split — `--max-size` (design 13)

**Doc:** `13-design-supporting-params.md` §2

**Issue:** Design mentions optional `--max-size <bytes>` for split (start new file when current file would exceed N bytes). Implementation has only `--lines`; no `--max-size`.

**Recommendation:** Either implement `--max-size` or remove it from design 13 and note that split is line-based only.

### 2.4 join — explicit file list ordering when format does not match

**Doc:** `14-design-join-file.md`

**Issue:** Design says: "If any input does not match the format, join preserves the user-provided order exactly." Implementation (`orderJoinInputs` in `internal/cli/join.go`) does this. However, when joining explicit files without a format, `JoinFiles` requires `OutPath` and uses the provided order. The design could be clearer that when format is empty or doesn't match, user order is preserved.

**Recommendation:** Minor clarification in 14: explicitly state that for explicit file list input, when `--format` is empty or any file doesn't match, join uses the user-provided order.

### 2.5 Steganography — payload format (design 15 vs stego_crypt)

**Doc:** `15-design-steganography-integration.md` Phase 2

**Issue:** Design says: "Salt is random per encode and prepended to the embedded payload (`salt(16) || base64(iv||ciphertext)`)." Implementation (`stego_crypt.go` `EncryptWithPassword`) uses raw binary: `salt(16) || iv(16) || ciphertext` (no base64 around iv||ciphertext).

**Recommendation:** Either (a) update design 15 to match implementation: "salt(16) || iv(16) || ciphertext" (raw), or (b) change implementation to use base64(iv||ciphertext) if that was intended for compatibility or readability.

---

## 3. Undocumented Implementation

### 3.1 arkham command

**Implementation:** `internal/cli/arkham.go`

**Issue:** `papercli arkham` (Arkham Intel API client) is implemented but not mentioned in design docs or the Implementation map in `readme.md`.

**Recommendation:** Add `arkham` to the Implementation map in `readme.md` and optionally add a short design note or "misc commands" section.

### 3.2 track command

**Implementation:** `internal/cli/track.go`

**Issue:** `papercli track` (eth, sol, portfolio, watch) is implemented and documented in `skill.md`, but not in design docs. Design 09 mentions "Balance checks in CLI" as "omit or later plugin" — track provides balance/tx tracking.

**Recommendation:** Add `track` to the Implementation map in `readme.md`. Consider a short design doc for track (EVM scan APIs, Solana JSON-RPC) or note it in 05-test-use-cases-index as an extended use case.

### 3.3 tron.go

**Implementation:** `internal/hd/tron.go`

**Issue:** `TronAddressFromPrivateKeyHex` exists but there is no `wallet tron` or equivalent CLI command. May be used internally (e.g. scrape) or planned.

**Recommendation:** Document intended use (internal only vs future CLI) or add a design note.

---

## 4. Minor / Clarification

### 4.1 03-wallet-lifecycle — encrypted wallet location

**Doc:** `03-wallet-lifecycle.md` §2

**Issue:** Says "Location: `terminal/cmd/dexcli/internal`". papercli uses `internal/keystore.go`.

**Recommendation:** Add a note: "For papercli, encrypted wallet logic is in `internal/keystore.go`."

### 4.2 readme Implementation map — track, arkham

**Doc:** `readme.md` §5 Implementation map

**Issue:** Lists `mnemonic, wallet, split, join, stego, ocr, scrape, track` but not `arkham`. The table says "internal/cli/**" with "Cobra commands: mnemonic, wallet, split, join, stego, ocr, scrape, track" — track is listed, arkham is not.

**Recommendation:** Add `arkham` to the CLI commands list in readme.

---

## 5. Aligned Areas (No Changes Needed)

- **02-private-key-generators.md** — Matches implementation (paths, role constants, keystore format).
- **06-design-split-file.md** — Matches `internal/split.go`, `internal/crypt_cfb.go`.
- **14-design-join-file.md** — Matches `internal/join.go` (directory + explicit file list, decrypt, validate-12w).
- **15-design-steganography-integration.md** — Phases 1–3 implemented; only payload format wording differs (see 2.5).
- **07, 08, 09, 10, 11** — Use cases and flows align with `scrape`, `ocr`, `wallet derive`, `wallet derive list`.
- **mnemonic count** — Implemented per design 13 §0, §1.
- **split/join** — `{COUNT_INDEX}` format, encryption, validate-12w all match.

---

## 6. Recommended Actions (Priority)

| Priority | Action |
|----------|--------|
| High | Fix design 13: remove or correct `--out` / `--format txt|xlsx` for wallet derive list. |
| High | Add papercli scope note to 01-overview and 04-integration (WalletKeeper/dexcli vs papercli). |
| Medium | Add arkham and track to readme Implementation map. |
| Medium | Resolve stego payload format (design vs implementation). |
| Low | Clarify or remove wallet batch keys / wallet scan from Phase 2. |
| Low | Add `--max-size` to split or remove from design 13. |
