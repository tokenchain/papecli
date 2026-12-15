#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
WORK_DIR="$ROOT_DIR/data/steo"
INPUT="$WORK_DIR/encoded-x-key.png"

usage() {
  cat <<'EOF'
Decode a secret message from encoded-x-key.png using papercli stego (with password decryption).

Requires papercli to be installed (see scripts/install-papercli.sh).
Working path is always data/steo (relative to repo root).
Uses: data/steo/encoded-x-key.png (stego image), prints decoded message to stdout.
Prompts for password interactively.

Usage:
  bash scripts/stego-decode.sh
  -h, --help   Show help
EOF
}

case "${1:-}" in
  -h|--help)
    usage
    exit 0
    ;;
  "")
    ;;
  *)
    echo "error: unknown arg: $1" >&2
    usage >&2
    exit 2
    ;;
esac

die() {
  echo "error: $*" >&2
  exit 1
}

if [[ ! -f "$INPUT" ]]; then
  die "stego image not found: $INPUT"
fi

# Resolve papercli
PAPERCLI=""
if command -v papercli &>/dev/null; then
  PAPERCLI="papercli"
elif [[ -x "${GOBIN:-$HOME/go/bin}/papercli" ]]; then
  PAPERCLI="${GOBIN:-$HOME/go/bin}/papercli"
elif [[ -n "${GOPATH:-}" ]] && [[ -x "${GOPATH%%:*}/bin/papercli" ]]; then
  PAPERCLI="${GOPATH%%:*}/bin/papercli"
fi

if [[ -z "$PAPERCLI" ]]; then
  die "papercli not found. Install with: bash scripts/install-papercli.sh"
fi

read -rs -p "Password: " PASSWORD
echo
if [[ -z "$PASSWORD" ]]; then
  die "password required"
fi

"$PAPERCLI" stego decode -i "$INPUT" --decrypt --password "$PASSWORD"
