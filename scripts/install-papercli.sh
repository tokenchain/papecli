#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Install papercli from a prebuilt binary URL (auto-detect OS/arch).

By default, it resolves the correct download URL from the published IPFS CID and installs into:
  - $GOBIN, else
  - first entry of $GOPATH/bin, else
  - ~/go/bin
If that isn't writable/creatable, it falls back to common system/user bin paths.

Usage:
  bash scripts/install-papercli.sh

Options:
  --url <url>        Direct download URL (overrides auto-resolved URL)
  --bin-dir <dir>    Install directory override
  --force            Overwrite existing binary if present
  --print-url        Print resolved URL and exit
  --dry-run          Print actions without changing anything
  -h, --help         Show help

Examples:
  bash scripts/install-papercli.sh
  bash scripts/install-papercli.sh --bin-dir ~/.local/bin
  bash scripts/install-papercli.sh --url "https://ipfs.filebase.io/ipfs/<CID>"
EOF
}

DIRECT_URL=""
BIN_DIR=""
FORCE="0"
PRINT_URL="0"
DRY_RUN="0"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --url)
      DIRECT_URL="${2:-}"
      shift 2
      ;;
    --bin-dir)
      BIN_DIR="${2:-}"
      shift 2
      ;;
    --force)
      FORCE="1"
      shift
      ;;
    --print-url)
      PRINT_URL="1"
      shift
      ;;
    --dry-run)
      DRY_RUN="1"
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: unknown arg: $1" >&2
      echo >&2
      usage >&2
      exit 2
      ;;
  esac
done

die() {
  echo "error: $*" >&2
  exit 1
}

note() {
  printf '%s\n' "$*" >&2
}

run() {
  if [[ "${DRY_RUN}" == "1" ]]; then
    note "[dry-run] $*"
    return 0
  fi
  "$@"
}

detect_os() {
  local s
  s="$(uname -s 2>/dev/null || true)"
  case "${s}" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    MINGW*|MSYS*|CYGWIN*) echo "windows" ;;
    *) die "unsupported OS: ${s}" ;;
  esac
}

detect_arch() {
  local m
  m="$(uname -m 2>/dev/null || true)"
  case "${m}" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *) die "unsupported arch: ${m}" ;;
  esac
}

choose_cid() {
  local os="$1"
  local arch="$2"

  # These CIDs correspond to the 5 artifacts shown in Filebase:
  # - papercli_*_windows_amd64.exe.gz
  # - papercli_*_linux_amd64.gz
  # - papercli_*_darwin_amd64.gz
  # - papercli_*_linux_arm64.gz
  # - papercli_*_darwin_arm64.gz
  case "${os}_${arch}" in
    windows_amd64) echo "QmNYM5CbnbEjEUzoLgaXvw4uypCQYxw9t68jakSAn99wMU" ;;
    linux_amd64)   echo "QmSmV4E4ghY3Aj52qd97mGTk6hkQr34di7ouWJFDPc4Xv8" ;;
    darwin_amd64)  echo "QmZ5QqRrrHbtCeGoctBuAHNcqZNjmkGCdntuED1HkV27ff" ;;
    linux_arm64)   echo "QmZ99hyitD3xpvWA483XETx9ty3p3goAEU96ioanK7B3qH" ;;
    darwin_arm64)  echo "QmdtLTH6VLc8Q94298Bff3gss4DL7Q8Fm9P3HcUjEBjbTB" ;;
    *) die "no published binary for ${os}_${arch}" ;;
  esac
}

default_url_for_cid() {
  local cid="$1"
  # Filebase IPFS gateway (works without any local metadata files).
  printf 'https://ipfs.filebase.io/ipfs/%s' "${cid}"
}

default_go_bin_dir() {
  if [[ -n "${BIN_DIR}" ]]; then
    printf '%s' "${BIN_DIR}"
    return 0
  fi

  if [[ -n "${GOBIN:-}" ]]; then
    printf '%s' "${GOBIN}"
    return 0
  fi

  if [[ -n "${GOPATH:-}" ]]; then
    # Take first GOPATH entry if it's a list.
    printf '%s' "${GOPATH%%:*}/bin"
    return 0
  fi

  if command -v go >/dev/null 2>&1; then
    local gp
    gp="$(go env GOPATH 2>/dev/null || true)"
    if [[ -n "${gp}" ]]; then
      printf '%s' "${gp%%:*}/bin"
      return 0
    fi
  fi

  printf '%s' "${HOME}/go/bin"
}

fallback_bin_dirs_for_os() {
  local os="$1"
  case "${os}" in
    darwin)
      printf '%s\n' "/usr/local/bin" "/opt/homebrew/bin" "${HOME}/.local/bin"
      ;;
    linux)
      printf '%s\n' "/usr/local/bin" "${HOME}/.local/bin"
      ;;
    windows)
      # For Git Bash / MSYS environments.
      printf '%s\n' "${HOME}/go/bin" "${HOME}/bin"
      ;;
    *)
      return 0
      ;;
  esac
}

ensure_install_dir() {
  local os="$1"
  local preferred="$2"
  local d

  if [[ "${DRY_RUN}" == "1" ]]; then
    # In dry-run mode we don't attempt to create dirs or check permissions.
    printf '%s' "${preferred}"
    return 0
  fi

  if run mkdir -p "${preferred}" 2>/dev/null && [[ -w "${preferred}" ]]; then
    printf '%s' "${preferred}"
    return 0
  fi

  while IFS= read -r d; do
    [[ -n "${d}" ]] || continue
    if run mkdir -p "${d}" 2>/dev/null && [[ -w "${d}" ]]; then
      printf '%s' "${d}"
      return 0
    fi
  done < <(fallback_bin_dirs_for_os "${os}")

  die "no writable install dir found. Try --bin-dir <dir> (or run with sudo for /usr/local/bin)."
}

download_to() {
  local url="$1"
  local out="$2"
  if command -v curl >/dev/null 2>&1; then
    run curl -fL --retry 3 --retry-delay 1 -o "${out}" "${url}"
    return 0
  fi
  if command -v wget >/dev/null 2>&1; then
    run wget -O "${out}" "${url}"
    return 0
  fi
  die "need curl or wget"
}

main() {
  local os arch cid url
  os="$(detect_os)"
  arch="$(detect_arch)"
  cid="$(choose_cid "${os}" "${arch}")"

  if [[ -n "${DIRECT_URL}" ]]; then
    url="${DIRECT_URL}"
  else
    url="$(default_url_for_cid "${cid}")"
  fi

  if [[ "${PRINT_URL}" == "1" ]]; then
    printf '%s\n' "${url}"
    exit 0
  fi

  local bin_dir install_dir bin_name install_path
  bin_dir="$(default_go_bin_dir)"
  install_dir="$(ensure_install_dir "${os}" "${bin_dir}")"

  bin_name="papercli"
  if [[ "${os}" == "windows" ]]; then
    bin_name="papercli.exe"
  fi
  install_path="${install_dir%/}/${bin_name}"

  if [[ "${DRY_RUN}" != "1" && -e "${install_path}" && "${FORCE}" != "1" ]]; then
    die "already exists: ${install_path} (re-run with --force to overwrite)"
  fi

  local tmpdir gz_path out_path
  tmpdir="$(mktemp -d 2>/dev/null || mktemp -d -t papercli)"
  gz_path="${tmpdir}/${bin_name}.gz"
  out_path="${tmpdir}/${bin_name}"

  note "Downloading ${url}"
  download_to "${url}" "${gz_path}"

  if ! command -v gzip >/dev/null 2>&1; then
    die "gzip not found (required to unpack .gz artifact)"
  fi

  note "Unpacking"
  run gzip -dc "${gz_path}" >"${out_path}"

  note "Installing to ${install_path}"
  if command -v install >/dev/null 2>&1; then
    run install -m 0755 "${out_path}" "${install_path}"
  else
    run cp "${out_path}" "${install_path}"
    run chmod 0755 "${install_path}"
  fi

  if [[ "${DRY_RUN}" != "1" ]]; then
    if [[ ":${PATH}:" != *":${install_dir}:"* ]]; then
      note "Note: ${install_dir} is not on your PATH."
      note "Add it (bash/zsh): export PATH=\"${install_dir}:\$PATH\""
    fi
    if command -v "${install_path}" >/dev/null 2>&1; then
      "${install_path}" version >/dev/null 2>&1 || true
    fi
  fi

  note "Done: ${install_path}"
}

main "$@"
