# ATS Optimus Prime LSP (Go)

A Language Server for **resume and ATS optimization** in your editor. All rules and documentation live in this repository—no third-party skill packs required.

## Features

### Diagnostics (`textDocument/publishDiagnostics`)
- **Metrics** — bullets without numbers, percentages, or scale (`resume/no-metrics`)
- **Weak / passive phrasing** — e.g. "responsible for", "helped with", "was responsible for"
- **Clichés** — team player, detail-oriented, synergy, …
- **Action verbs** — flags overused verbs (3+ occurrences) with synonym guidance
- **ATS formatting** — tables/pipes, tabs, emoji, skill bars
- **Section headers** — non-standard titles that parsers miss
- **Tech resumes** — suggests a GitHub line when technical skills appear without a link

### Editor integrations
- **Hover** — expanded guidance per diagnostic (see [docs/GUIDANCE.md](/home/harshmpatil/lsp-for-resumes/docs/GUIDANCE.md))
- **Code actions** — replace weak phrases, swap verb synonyms, append metric placeholders, insert GitHub line
- **Completion** — strong action verbs for bullet lines

### LSP lifecycle
- `initialize` / `initialized`
- `shutdown` / `exit`
- `textDocument/didOpen` / `didChange` / `didClose`

## Project layout

| Path | Role |
|------|------|
| [`main.go`](/home/harshmpatil/lsp-for-resumes/main.go) | stdio JSON-RPC loop |
| [`rpc/`](/home/harshmpatil/lsp-for-resumes/rpc) | Content-Length framing |
| [`lsp/`](/home/harshmpatil/lsp-for-resumes/lsp) | Protocol types |
| [`analysis/`](/home/harshmpatil/lsp-for-resumes/analysis) | Rules, diagnostics, hovers, fixes |
| [`docs/GUIDANCE.md`](/home/harshmpatil/lsp-for-resumes/docs/GUIDANCE.md) | First-party resume/ATS reference |

## Requirements

- Go 1.24+

## Local setup (this machine)

One-shot install of the binary and Cursor extension link:

```sh
./scripts/setup-local.sh
```

This builds `~/.local/bin/ats-optimus-prime-lsp` and links [`editors/vscode`](/home/harshmpatil/lsp-for-resumes/editors/vscode) into `~/.cursor/extensions/ats-optimus-prime-lsp`.

**Neovim** (already wired in `~/.dotfiles/.config/nvim`):

- [`plugin/lsp.lua`](/home/harshmpatil/.dotfiles/.config/nvim/plugin/lsp.lua) — enables `ats_optimus_prime` when the binary exists  
- [`plugin/resume.lua`](/home/harshmpatil/.dotfiles/.config/nvim/plugin/resume.lua) — `resume` filetype for `*resume*.md`, `*cv*.md`, etc.

Restart Neovim (or `:source` those plugins) and open a markdown/plaintext résumé. Use `g.` for code actions (your existing LSP keymap).

**Cursor / VS Code**

1. Run `./scripts/setup-local.sh` once  
2. **Developer: Reload Window**  
3. Open a résumé (`.md` or use patterns in [`.vscode/settings.json`](/home/harshmpatil/lsp-for-resumes/.vscode/settings.json))

Try [`examples/sample-resume.md`](/home/harshmpatil/lsp-for-resumes/examples/sample-resume.md) in this repo.

**Logging:** `ATS_OPTIMUS_LOG` = file path or `stderr`. Unset = silent (required for stdio LSP).

**Manual build:**

```sh
go build -o ~/.local/bin/ats-optimus-prime-lsp .
```

## Testing

```sh
go test ./...
```

## Supported methods

- `initialize`, `shutdown`, `exit`
- `textDocument/didOpen`, `didChange`, `didClose`
- `textDocument/hover`, `definition`, `codeAction`, `completion`