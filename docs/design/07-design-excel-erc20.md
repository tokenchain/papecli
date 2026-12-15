# Design: HD generation and vanity search

Use cases: (1) generate many HD-derived addresses from one mnemonic (stdout or redirect to file); (2) vanity search — find an index whose address ends with a given suffix (ERC20 or Solana). Vanity search is planned; batch generation is implemented.

## Flow (generation)

```mermaid
flowchart TB
  M[mnemonic] --> W[clitool / solana-go-sdk]
  W --> L[Loop index start..start+count-1]
  L --> Hd[DeriveWalletFromMnemonic / solana HD]
  Hd --> Out[stdout: address or address+pk]
```

## Flow (vanity search — planned)

```mermaid
flowchart TB
  M[mnemonic] --> W[clitool or solana HD]
  W --> L[Loop from_index..to_index]
  L --> Derive[derive address at index]
  Derive --> C{address ends with suffix?}
  C -->|yes| Done[print and stop]
  C -->|no| L
```

## papercli command: wallet derive list (implemented)

Generate many HD-derived Ethereum or Solana addresses/keys from one mnemonic.

| Aspect | Spec |
|--------|------|
| **Command** | `wallet derive list` |
| **Input** | `--mnemonic` or `--file` (mnemonic); `--start <index>`, `--count <n>` (defaults 0, 100). |
| **Output** | stdout — one line per index; `--show-private-key` (default true) includes private key: `address 0xPRIVATEKEY`. Set `--show-private-key=false` for address-only. |
| **Path (ERC)** | m/44'/60'/0'/0/{index} for each index in [start, start+count). |
| **Path (Solana)** | m/44'/501'/{index}'/0' (Phantom-compatible). |

**Flags:** `--mnemonic`, `--file`; `--start`, `--count`; `--chain erc|solana|tron`; `--show-private-key`.

## Implementation

- **ERC**: `github.com/morpheum-labs/standards/clitool` — `DeriveWalletFromMnemonic`.
- **Solana**: `internal/hd/solana.go`, `github.com/portto/solana-go-sdk/pkg/hdwallet`.

## Vanity search (planned)

- **Command**: `wallet derive vanity` (not yet implemented).
- **Input**: `--suffix`, `--start`, `--end`, `--mnemonic`/`--file`, `--chain erc|solana|tron`.
- **Output**: index and address on first match.

## Dependencies

- `github.com/morpheum-labs/standards/clitool` (BIP-39, BIP-32/44).
- `internal/hd/solana.go`, `github.com/portto/solana-go-sdk`.
