# 🌊 moonpool

> Render markdown — *with inline Mermaid diagrams and local images* — on the command line.

`moonpool` is a terminal markdown renderer purpose-built for **Windows Terminal**, with first-class support for inline **Mermaid diagrams** and **local images (PNG/JPEG/static GIF)** via the Sixel graphics protocol. It also does everything you'd expect from a TUI markdown viewer: a scrollable pager, OSC 8 clickable links, syntax-highlighted code blocks, themed styles, file browser, and remote URL fetching.

```mermaid
flowchart LR
    md[markdown file] --> pre[Preprocess]
    pre --> mmd[Mermaid → PNG]
    pre --> glamour[Glamour render]
    glamour --> post[OSC8 + Sixel splice]
    mmd --> post
    post --> term[Windows Terminal]
```

## Install

There are no published binaries yet — build from source:

```bash
git clone https://github.com/vineeththomasalex/moonpool.git
cd moonpool
go build -o moonpool .
```

Requires Go 1.25+. On Windows you'll want `moonpool.exe`.

## Quick start

```bash
# Pipe-friendly: render to stdout
moonpool README.md

# Interactive TUI (file watcher + status bar + auto-reload)
moonpool -t README.md

# Browse the current directory
moonpool

# Fetch a GitHub README
moonpool github.com/vineeththomasalex/moonpool

# Render with inline mermaid (Windows Terminal 1.22+, auto-detected)
moonpool --sixel=auto ARCHITECTURE.md
```

## Common flags

| Flag | Purpose |
|------|---------|
| `-t`, `--tui` | Force the bubbletea TUI (enables fsnotify auto-reload + status bar) |
| `-P`, `--present` | Render as a slide deck (auto-enabled for `.mdp` files) |
| `-w N`, `--width N` | Hard word-wrap at N columns (0 = disabled) |
| `-s NAME`, `--style NAME` | Built-in theme: `dark`, `light`, `auto`, or path to JSON |
| `--sixel auto\|always\|never` | Inline mermaid + image rendering via Sixel (default `auto`) |
| `-p`, `--pager` | Pipe output through `$PAGER` (CLI mode) |
| `-l`, `--line-numbers` | Show line numbers (TUI mode) |
| `-a`, `--all` | Show hidden/ignored files in stash |
| `-h`, `--help` | Full flag reference |

## Mermaid rendering

When Windows Terminal advertises Sixel support (`WT_SESSION` set + a recent version), moonpool will:

1. Extract every ` ```mermaid ` fence into a placeholder.
2. Shell out to an embedded `mmdr.exe` (a tiny Rust renderer) to produce a PNG.
3. Auto-fit the PNG to the available pane width, resampled with Catmull-Rom.
4. Encode to Sixel and splice it back into the rendered output.
5. Cache the result keyed by `sha256(source + width + theme)` so re-renders are instant.

Knobs:

| Env var | Default | Purpose |
|---------|---------|---------|
| `MOONPOOL_MERMAID_THEME` | dark | Path to a Mermaid theme JSON (or `dark` / `light`) |
| `MOONPOOL_MERMAID_CELL_PX` | 10 | Pixel width per terminal column (for auto-fit) |
| `MOONPOOL_MERMAID_MAX_PX` | 1600 | Hard cap on PNG width |

On terminals without Sixel, mermaid blocks fall through as readable code fences.

## Local images

`![alt](./screenshot.png)` references that resolve to a **local** PNG, JPEG, or static GIF are decoded, resized to fit the terminal width, and rendered inline as Sixel — same pipeline as mermaid. Honours the same `--sixel` gate.

- **Local files only.** Remote URLs (`http://`, `https://`, `data:`, `file://`) are never fetched — they fall through to glamour's default alt-text rendering. This is a hard security boundary.
- **Whole-line image references only** for Phase 1 — `![pic](x.png)` on its own line. Inline images (`See ![pic](x.png) here.`) keep their alt-text rendering to avoid layout tearing.
- **Static frame for GIFs.** Animated playback is a reach feature pending kitty-graphics / iTerm2 protocol support in Windows Terminal.
- Transparent PNGs are flattened onto white to avoid Sixel quantisation artifacts.

Knobs:

| Env var | Default | Purpose |
|---------|---------|---------|
| `MOONPOOL_IMAGE_CELL_PX` | 10 | Pixel width per terminal column |
| `MOONPOOL_IMAGE_MAX_PX` | 1600 | Hard cap on render width |

## Slide-deck presentation (`.mdp`)

`.mdp` files are markdown files structured as a slide deck — every `---` thematic break starts a new slide, and the first heading on a slide becomes its title. Moonpool renders them as a paged, navigable presentation with one slide at a time on screen: **ASCII-art title** at the top (rendered via [`go-figure`](https://github.com/common-nighthawk/go-figure)), scrollable body, status footer at the bottom.

```bash
moonpool deck.mdp        # auto-detected by extension
moonpool -P any.md       # force present mode on any markdown file
```

- Every `.mdp` is also valid markdown — opens unchanged in any markdown viewer.
- Optional YAML frontmatter at the top is stripped from the deck (not a page break).
- Mermaid diagrams and local images render inside slides exactly like in regular markdown.
- Navigation: `→ space n PgDn` next · `← b p PgUp` prev · `1`–`9` jump to slide · `g/G` first/last · `r` re-render · `q/Esc` quit.
- Long titles auto-fall-back to bold lipgloss text when the ASCII art won't fit; narrow terminals (< 60 cols) skip ASCII art entirely.
- Falls back to regular pipeline when stdout isn't a TTY (piping stays grep-friendly).

**Want to turn an existing doc into a deck?** Ask Copilot — the `create-mdp` brain skill writes a lean 3–7-slide `.mdp` from a long markdown source.

## Config file

Run `moonpool config` to open `moonpool.yml` in `$EDITOR`. Default location is platform-dependent — `moonpool --help` tells you exactly where.

```yaml
style: "dark"
mouse: false
pager: false
width: 100
all: false
```

The env-var prefix is `MOONPOOL_` (e.g. `MOONPOOL_STYLE=light`).

## Documentation

- [`ARCHITECTURE.md`](ARCHITECTURE.md) — pipeline, package layout, mermaid subsystem, roadmap.
- [`FEATURES.md`](FEATURES.md) — capability matrix and prioritised wishlist.
- [`TESTING.md`](TESTING.md) — golden files, visual test reports, screencap pipeline.
- [`AGENTS.md`](AGENTS.md) — guidance for AI agents working on the codebase.

## Attribution

moonpool began as a hard fork of [charmbracelet/glow](https://github.com/charmbracelet/glow) — the original "render markdown on the CLI with pizzazz" tool by [Charm](https://charm.sh). The rendering pipeline owes most of its style and a chunk of its structure to glow; the rest of the moonpool codebase has diverged. The original `LICENSE` (MIT, © 2019-2024 Charmbracelet, Inc.) is preserved at the root of the repo.

The embedded mermaid renderer (`mmdr`) is also MIT — see [`THIRD_PARTY_LICENSES.md`](THIRD_PARTY_LICENSES.md).

## License

MIT — see [`LICENSE`](LICENSE).
