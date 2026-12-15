# papercli-mcp

A Model Context Protocol (MCP) server that exposes the `papercli` CLI as MCP tools.
It runs as its own Go module so it can be built even when the main `papercli`
module cannot resolve its local `standards` replacement.

## Build

```bash
cd mcp
GOWORK=off go build -o ../bin/papercli-mcp .
```

## Run

```bash
# stdio (default, used by OpenCode/Cursor/Claude Desktop)
../bin/papercli-mcp --bin ../bin/papercli

# streamable HTTP
../bin/papercli-mcp --transport http --addr 127.0.0.1:8099
```

Flags / environment:

| Flag | Environment | Default |
| --- | --- | --- |
| `--bin` | `PAPERCLI_BIN` | sibling `papercli` binary, then `PATH` |
| `--cwd` | `PAPERCLI_MCP_CWD` | `papercli` project root when the binary is in `bin/` |
| `--transport` | `PAPERCLI_MCP_TRANSPORT` | `stdio` |
| `--addr` | `PAPERCLI_MCP_ADDR` | `127.0.0.1:8099` (http only) |

## Tools

Each tool invokes the matching `papercli` command (no shell) and returns its
stdout/stderr:

- `version`
- `mnemonic_generate`, `mnemonic_validate`, `mnemonic_info`, `mnemonic_count`
- `wallet_derive`, `wallet_derive_list`, `wallet_role`
- `wallet_mnemonic_import`, `wallet_mnemonic_export`
- `wallet_erc_import`, `wallet_erc_export`
- `wallet_solana_import`, `wallet_solana_export`
- `split_file`, `join_files`
- `ocr_image`, `scrape_secrets`
- `arkham_ops`, `arkham_call`
- `track_eth`, `track_sol`, `track_portfolio`
- `stego_encode`, `stego_decode`

Safety defaults: `show_private_key` defaults to `false`; prefer `file`,
`password_env`, and `key_env` arguments over inline secrets.

## OpenCode config

```jsonc
{
  "mcp": {
    "servers": {
      "papercli": {
        "type": "local",
        "command": ["/Users/hesdx/Documents/toolings/papercli/bin/papercli-mcp"],
        "cwd": "/Users/hesdx/Documents/toolings/papercli",
        "environment": {
          "PAPERCLI_BIN": "/Users/hesdx/Documents/toolings/papercli/bin/papercli",
          "PAPERCLI_MCP_CWD": "/Users/hesdx/Documents/toolings/papercli"
        }
      }
    }
  }
}
```
