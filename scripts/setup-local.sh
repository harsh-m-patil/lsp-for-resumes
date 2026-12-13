#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${HOME}/.local/bin/ats-optimus-prime-lsp"
EXT_SRC="${ROOT}/editors/vscode"
EXT_DST="${HOME}/.cursor/extensions/ats-optimus-prime-lsp"

mkdir -p "${HOME}/.local/bin"

if ! command -v go >/dev/null 2>&1; then
  echo "go not found on PATH; install Go or add it to PATH" >&2
  exit 1
fi

echo "Building ${BIN}"
(cd "${ROOT}" && go build -o "${BIN}" .)

if command -v npm >/dev/null 2>&1; then
  echo "Installing Cursor/VS Code extension dependencies"
  (cd "${EXT_SRC}" && npm install --omit=dev)
  mkdir -p "$(dirname "${EXT_DST}")"
  ln -sfn "${EXT_SRC}" "${EXT_DST}"
  echo "Linked extension: ${EXT_DST} -> ${EXT_SRC}"
else
  echo "npm not found; skipped editor extension (Neovim-only is fine)"
fi

echo
echo "Setup complete."
echo "  Binary: ${BIN}"
echo "  Neovim: reload config or restart nvim (uses ~/.dotfiles/.config/nvim/plugin/lsp.lua)"
echo "  Cursor: Reload Window after first run; open a *.md resume file"
echo "  Debug:  ATS_OPTIMUS_LOG=stderr ${BIN}  # do not run manually while LSP is attached"