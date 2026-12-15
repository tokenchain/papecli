#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
WORK_DIR="$ROOT_DIR/data/steo"
INPUT="$WORK_DIR/key-x.jpg"
MESSAGE="$WORK_DIR/message.txt"
OUTPUT="$WORK_DIR/encoded-x-key.png"

usage() {
  cat <<'EOF'
Encode a secret message into key-x.jpg using papercli stego (with password encryption).

Requires papercli to be installed (see scripts/install-papercli.sh).
Working path is always data/steo (relative to repo root).
Uses: data/steo/key-x.jpg (carrier), data/steo/message.txt (content), outputs data/steo/encoded-x-key.png.
Prompts for password interactively.

Usage:
  bash scripts/stego-encode.sh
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
  die "carrier image not found: $INPUT"
fi

if [[ ! -f "$MESSAGE" ]]; then
  die "message file not found: $MESSAGE"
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

"$PAPERCLI" stego encode -i "$INPUT" -m "$MESSAGE" -o "$OUTPUT" --encrypt --password "$PASSWORD"
echo "done: $OUTPUT"
