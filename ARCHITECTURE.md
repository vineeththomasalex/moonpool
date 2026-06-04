---
title: Moonpool Architecture
description: How the markdown pipeline, mermaid renderer, and TUI fit together
audience: contributors
status: living document
---

# 🌊 Moonpool Architecture

> Moonpool is a markdown renderer for the terminal, focused on first-class Windows Terminal support — most notably **inline Mermaid diagrams** via the Sixel graphics protocol. It began life as a hard fork of charmbracelet/glow and has diverged from there.

This document is both the canonical architecture reference *and* the project's "kitchen-sink" markdown fixture: it exercises every rendering feature moonpool supports, so opening it should be a single-glance smoke test for the renderer.

---

## Table of Contents

1. [Goals](#goals)
2. [High-Level Pipeline](#high-level-pipeline)
3. [Package Layout](#package-layout)
4. [Runtime Flow](#runtime-flow)
5. [Mermaid Subsystem](#mermaid-subsystem)
6. [Image Subsystem (`internal/images/`)](#image-subsystem-internalimages)
7. [Present Subsystem (`internal/present/`)](#present-subsystem-internalpresent)
8. [Build & Test Flow](#build--test-flow)
9. [Configuration Surface](#configuration-surface)
10. [Roadmap](#roadmap)

---

## Goals

Moonpool exists because *nothing* renders Mermaid inline on Windows Terminal today — and that's a daily annoyance when reading technical READMEs. The project has three load-bearing constraints:

- **Single self-contained `.exe`** — no Node, no Chromium, no `mmdc` on PATH.
- **Airgap-safe** — once installed, zero network calls are required to render anything.
- **Graceful degradation** — on terminals without Sixel, mermaid blocks remain as readable code fences.

> [!NOTE]
> Moonpool preserves the **classic CLI surface** it inherited — every flag, style, and keybinding still works the same way; the mermaid pipeline and Windows-Terminal-specific bits are layered on top.

> [!TIP]
> If you're contributing for the first time, start with [Mermaid Subsystem](#mermaid-subsystem) — that's where the interesting code lives. Everything else is the inherited renderer plus thin pre/post-processors.

> [!IMPORTANT]
> The embedded `mmdr.exe` binary is licensed under MIT — see `THIRD_PARTY_LICENSES.md` for the verbatim notice. Do **not** rebuild it from a non-MIT fork.

> [!WARNING]
> On non-Windows builds the mermaid renderer is a no-op stub. Cross-platform support is on the roadmap but not shipped.

> [!CAUTION]
> Never invoke the embedded `mmdr.exe` directly from user input without going through `internal/mermaid.Render` — it strips dangerous flags and enforces a 20-second timeout.

---

## High-Level Pipeline

Reading a markdown file end-to-end looks like this:

```mermaid
flowchart LR
    A[Source file or URL] --> B[Read bytes]
    B --> C[Strip frontmatter]
    C --> D[Pre-processors]
    D --> E[glamour.Render]
    E --> F[Post-processors]
    F --> G{Output mode}
    G -->|pipe| H[stdout]
    G -->|tty| I[Bubble Tea pager]

    subgraph Pre["Pre-processors (text → text)"]
        D1[alerts]
        D2[highlight]
        D3[typography]
        D4[mermaid.Preprocess]
        D5[images.Preprocess]
    end

    subgraph Post["Post-processors (ANSI → ANSI)"]
        F1[links.AddOSC8Links]
        F2[mermaid.PostProcess]
        F3[images.PostProcess]
    end

    D --> D1 --> D2 --> D3 --> D4 --> D5 --> E
    E --> F1 --> F2 --> F3 --> G
```

A few invariants make this work cleanly:

1. **Pre-processors are pure string-to-string** and run *before* glamour, so they never need to understand ANSI escape sequences.
2. **Post-processors are ANSI-aware** and only run *after* glamour, so they can splice escape sequences (OSC 8 hyperlinks, Sixel DCS) into the rendered output.
3. **Mermaid and images are split across both phases** — `Preprocess` swaps fenced blocks / image refs for unique SHA-keyed placeholders; `PostProcess` substitutes those placeholders with the actual Sixel sequences after glamour has done its layout.

---

## Package Layout

The repository is organised by *responsibility*, not by file count:

| Package | Responsibility | Notable types / functions |
|:--------|:---------------|--------------------------:|
| `main` (root) | CLI flags, env, dispatch to pipe vs TUI | `executeCLI`, `sixelMode` |
| `ui/` | Bubble Tea pager, key map, stash | `Pager`, `glamourRender` |
| `utils/` | Pure helpers (frontmatter, wrapping) | `RemoveFrontmatter`, `WrapCodeBlock` |
| `internal/alerts/` | `> [!NOTE]`-style admonitions | `Process` |
| `internal/highlight/` | `==text==` → bold + 🟡 | `Process` |
| `internal/typography/` | Smart quotes / dashes / ellipsis | `Process` |
| `internal/links/` | URLs → OSC 8 hyperlinks | `AddOSC8Links` |
| `internal/mermaid/` | Embedded `mmdr.exe` + Sixel pipeline | `Render`, `Preprocess`, `PostProcess` |
| `internal/images/` | Local-file image rendering (PNG/JPEG/GIF) via Sixel | `Render`, `Preprocess`, `PostProcess`, `Resolve` |
| `internal/present/` | `.mdp` slide-deck parser + Bubble Tea presenter | `Parse`, `Slide`, `Run`, `Model` |
| `internal/moonpoolstyle/` | Custom heading colours | `Style` |
| `internal/screencap/` | Win32 window capture (tests only) | `CaptureCommand` |

The package graph itself, simplified:

```mermaid
classDiagram
    class main {
        +executeCLI()
        --sixel flag
    }
    class ui {
        +Pager
        +glamourRender()
    }
    class mermaid {
        +Render(src) []byte
        +Preprocess(md, render)
        +PostProcess(out, subs)
        +SixelSupported() bool
    }
    class images {
        +Render(absPath, w) string
        +Preprocess(md, mdDir, w)
        +PostProcess(out, subs)
        +Resolve(mdDir, src)
    }
    class alerts
    class highlight
    class typography
    class links
    class utils

    main --> mermaid
    main --> images
    main --> alerts
    main --> highlight
    main --> typography
    main --> links
    main --> utils
    ui --> mermaid
    ui --> images
    ui --> alerts
    ui --> highlight
    ui --> typography
    ui --> links
    ui --> utils
```

---

## Runtime Flow

The interesting interaction is "user opens a file containing a mermaid block in Windows Terminal". Step-by-step:

```mermaid
sequenceDiagram
    autonumber
    participant U as User
    participant M as moonpool.exe
    participant Pre as mermaid.Preprocess
    participant G as glamour
    participant R as mmdr.exe
    participant S as go-sixel
    participant Post as mermaid.PostProcess
    participant T as Windows Terminal

    U->>M: moonpool README.md
    M->>Pre: extract mermaid blocks
    Pre->>R: stdin pipe per block
    R-->>Pre: PNG bytes
    Pre->>S: encode PNG
    S-->>Pre: Sixel DCS string
    Pre-->>M: stripped markdown + subs map
    M->>G: Render(stripped)
    G-->>M: ANSI output with placeholders
    M->>Post: splice subs into ANSI
    Post-->>M: final output
    M->>T: write to stdout
    T-->>U: inline diagram appears 🎉
```

The whole loop is single-threaded today; a future optimisation would be to fan out diagram rendering across goroutines, since `mmdr` invocations are independent.

---

## Mermaid Subsystem

This is the new code that justifies the fork. The subsystem owns seven jobs:

1. **Capability detection** — am I running in a Sixel-capable terminal?
2. **Binary management** — extract the embedded `mmdr.exe` and `dark.json` once, reuse forever.
3. **Theming** — pass a Mermaid `themeVariables` config to mmdr so diagrams match moonpool's palette.
4. **Sizing** — pick a cell-aligned target width from the current terminal columns.
5. **Rendering** — pipe a single mermaid block through `mmdr`, capture the PNG, and resample to the target width.
6. **Caching** — SHA-key (source + width + theme + mmdr version) → on-disk PNG so warm renders are ~25× faster.
7. **Splicing** — keep the rendered image lined up with the markdown structure.

### Capability detection

The `--sixel` flag has three modes:

- `auto` *(default)* — enabled unless `MOONPOOL_SIXEL=off`. Earlier versions of moonpool probed `wt.exe --version` here, but that argument isn't recognised by Windows Terminal — invoking it spawns a help-dialog window on every run. The probe is gone; in 2026 it's safe to assume modern WT or a Sixel-capable terminal, and users on a hostile terminal can opt out via `--sixel=never` or `MOONPOOL_SIXEL=off`.
- `always` — emit Sixel unconditionally (useful for piping into a file or another terminal).
- `never` — disable the mermaid pipeline entirely; blocks fall back to syntax-highlighted code fences.

> "Auto" is not "yes if it might work". If detection fails for *any* reason, moonpool refuses to emit Sixel — silent corruption of the output stream is far worse than a missing diagram.

### Binary management

On first render, the embedded `mmdr.exe` is written to:

`%LOCALAPPDATA%\moonpool\mmdr-v0.2.2-<sha12>.exe`

The SHA prefix lets us version safely: a future moonpool release with a newer `mmdr` won't collide, and rolling back is just a directory cleanup. If the cached file already exists and its SHA matches, we skip the write — useful when launching moonpool dozens of times per minute (e.g. in `watch` mode).

The embedded `themes/dark.json` is extracted with the same scheme alongside `mmdr.exe` and is passed to mmdr via `-c` on each render.

### Theming

Mermaid's default palette is built for light terminals. Moonpool ships a **dark** themeVariables block (`internal/mermaid/themes/dark.json`) covering flowchart/sequence/class/state diagrams (generic `primaryColor` does NOT propagate to sequence actors — we set `actorBkg`, `signalColor`, `noteBkgColor`, etc. explicitly).

The theme is selected via `MOONPOOL_MERMAID_THEME` (case-insensitive):

| Value | Behavior |
|:------|:---------|
| *(unset)* / `dark` | Use the bundled dark theme (default) |
| `light` / `none` / `default` | Pass no `-c` — mmdr's stock palette |
| *path to a `.json` file* | Use the user's own Mermaid config |

User overrides inside the diagram source — `%%{init: {'themeVariables': {...}}}%%`, `style NodeId fill:#...`, and `classDef` — still take precedence per-variable, so the dark default never blocks a doc author from picking a specific accent color.

### Sizing — auto-fit to the terminal

`mmdr -w` is silently ignored for PNG output (it always emits at the natural SVG dimensions), so width handling is done client-side:

1. `TargetWidthPx(cols)` maps the current terminal column count to a pixel width using a cell-width estimate (default 10 px, override with `MOONPOOL_MERMAID_CELL_PX`).
2. The result is clamped: `min 400 px`, `max 1600 px` (override with `MOONPOOL_MERMAID_MAX_PX`).
3. After mmdr returns the PNG, `resizePNGIfWider` uses `golang.org/x/image/draw.CatmullRom` to resample down to the target. Aspect ratio is preserved; if the natural width is already ≤ target, the PNG is returned untouched.

The TUI delivers resize awareness for free: Bubble Tea fires `WindowSizeMsg` on every pane resize → the pager's `glamourRender()` re-runs → `Preprocess` is called again with the new `width` → the cache (keyed on width) makes the second visit near-instant.

### Caching

`%LOCALAPPDATA%\moonpool\mermaid-cache\<sha256>.png` (from `os.UserCacheDir()/moonpool/mermaid-cache`). The key is `sha256(source + widthPx + themePath + mmdrVersion)`; any of those changing produces a fresh entry. Writes go through a temp-file + rename for atomicity, and all cache errors are swallowed silently — a corrupt cache should never break rendering. There is no eviction policy today (entries are tiny PNGs).

Measured cold path ~228 ms; warm path ~9 ms (26× speedup) on the ARCHITECTURE.md smoke test.

### Rendering states

Each mermaid block walks through a small state machine:

```mermaid
stateDiagram-v2
    [*] --> Extracted
    Extracted --> Rendered: mmdr ok
    Extracted --> Failed: mmdr error / timeout
    Rendered --> Encoded: go-sixel ok
    Encoded --> Spliced: PostProcess
    Failed --> Spliced: render-error annotation
    Spliced --> [*]
```

The `Failed` transition is critical: a single broken diagram must never blow up the whole document. The fallback substitutes the original source as a fenced code block with an italic `> render failed: <reason>` annotation underneath.

---

## Image Subsystem (`internal/images/`)

Phase 1 sibling of the mermaid subsystem. Renders local PNG / JPEG / static GIF images referenced by `![alt](path)` markdown syntax as inline Sixel, reusing the same preprocess-render-postprocess shape so the wiring in `main.go` and `ui/pager.go` mirrors the mermaid hooks line-for-line.

### Pipeline

```mermaid
flowchart LR
    md["![alt](./pic.png)"] --> P[Preprocess scans whole-line image refs]
    P -->|"resolves locally?"| R{Resolve}
    R -->|local file| Load[os.ReadFile + image.Decode]
    R -->|URL / unsupported| Skip[leave markdown unchanged]
    Load --> Resize[CatmullRom downsample if wider than target]
    Resize --> Flatten[composite alpha onto white]
    Flatten --> Sixel[mattn/go-sixel encode]
    Sixel --> Sub[(placeholder → sixel map)]
    P --> Glamour
    Sub --> Post[PostProcess splices in]
    Glamour --> Post
    Post --> Out[ANSI + Sixel]
```

### Security boundary — local only

The `Resolve` function **never reaches the network or any non-file URI scheme**. It rejects, in this order:

1. Anything containing `://` (catches `http`, `https`, `data`, `file`, ...)
2. Anything with a leading short ASCII scheme followed by `:` (`mailto:`, `tel:`, `javascript:`, ...) — except Windows drive-letter paths like `C:\foo.png` where the colon is followed by a path separator
3. Any extension not in `{.png, .jpg, .jpeg, .gif}`
4. Any path that doesn't exist on disk or that points at a directory

Remote references fall through untouched to glamour, which renders them as alt-text-with-URL. There is no opt-in flag for network fetching, and there isn't going to be one — moonpool views local markdown and refuses to act as an HTTP client for the user's terminal session.

### Whole-line restriction (Phase 1)

The preprocess regex matches `^(\s*)!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)\s*$` — note the line anchors. Inline image references (`See ![pic](x.png) here.`) are left as-is. Splicing a multi-row Sixel block into the middle of a paragraph would tear the layout; whole-line images sit on their own row, which is how 95 %+ of real-world markdown uses them anyway.

### Sizing

`images.TargetWidthPx(cols)` mirrors `mermaid.TargetWidthPx` but **without a minimum floor** — a 32×32 icon must stay 32×32, not balloon to 400 px. Override via `MOONPOOL_IMAGE_CELL_PX` and `MOONPOOL_IMAGE_MAX_PX` if your font/zoom needs it.

### What Phase 1 deliberately does NOT do

- Animated GIF playback — Sixel has no frame protocol, WT supports neither kitty-graphics nor iTerm2 inline images. First frame only; full animation is tracked as a reach feature pending terminal-protocol support.
- SVG — needs an `oksvg` rasteriser path; trivial extension to `Render` when wanted.
- Disk cache — the render is cheap enough (file read + decode + resize + sixel encode) that the cache from mermaid (which has a mmdr subprocess) is overkill. Add later if profiling shows it.

---

## Present Subsystem (`internal/present/`)

The presenter renders `.mdp` files (or any markdown with `--present`/`-P`) as a paged slide deck. It is intentionally decoupled from the renderer pipeline — the package contains pure parsing + a Bubble Tea model, and the caller injects a `Renderer` closure that owns glamour, mermaid, images, and OSC 8.

### Format

A `.mdp` file is a strict markdown subset, so every deck doubles as a regular doc:

- `---` on its own line is the **page separator** (markdown thematic break).
- The first heading on a page (`#`–`######`) becomes the page title.
- Optional YAML frontmatter at the very top is stripped (it is **not** a page break).
- `---` inside a fenced code block (``` ``` ``` or `~~~`) is **not** a page break.
- `***` and `___` thematic breaks are deliberately **not** page breaks — keeping them as stylistic dividers means existing docs don't accidentally tear into 30 slides when force-presented.

### Files

| File | Responsibility |
|------|----------------|
| `parse.go` | Fence-aware page splitter; strips frontmatter; extracts page titles; `StripTitleHeading` helper. Stdlib only. |
| `model.go` | Bubble Tea `Model`: ASCII-art title (`go-figure`), centred layout, viewport body, separators, footer. |
| `present.go` | `Run(slides, filename, renderer)` — alt-screen entry point. |
| `parse_test.go` | 22 cases: page splitting + frontmatter + heading stripping. |

### Renderer injection

```go
type Renderer func(body string, termWidth int) (string, error)
```

The presenter handles the title separately (as ASCII art) — the renderer receives the slide body with the title heading already stripped via `StripTitleHeading`, so glamour doesn't double-render it. `main.runPresent` builds a closure that runs the same pipeline as `executeCLI` (alerts → highlight → typography → mermaid preprocess → images preprocess → glamour → OSC 8 → mermaid postprocess → images postprocess). The renderer is invoked on demand per slide and re-runs on resize, so word-wrap always re-fits to the current terminal width without retaining mutable renderer state in the model.

### Layout

Each frame is composed top-to-bottom with `lipgloss.JoinVertical`:

```
┌─ ASCII-art title  (`go-figure` "small" font, centred, purple bold)
├─ ─────────────── separator
├─ body            (viewport, scrollable, 2-col padding)
├─ ─────────────── separator
└─ footer          (page count · filename · nav hint)
```

Every region's width and height is enforced with `lipgloss.NewStyle().Width(W).Height(H).MaxHeight(H)` so each frame occupies *exactly* (terminal-height) rows. This matters because bubbletea's diff renderer leaves stale content in any row a new frame doesn't touch — without fixed dimensions, navigating between slides leaves ghost footers and orphaned mermaid pixels behind.

If the title is too wide for the terminal in `small` font, the presenter falls back to lipgloss-styled bold text. Below 60 cols (very narrow window) it skips ASCII art entirely.

### Sixel + diff-renderer interaction

Sixel pixels live below bubbletea's cell-grid abstraction — the renderer can't track them. Two consequences:

1. **Frame-to-frame ghosting**: previous slide's mermaid/image pixels stay on screen because no cell got "dirty" to trigger a repaint. Fix: every navigation returns `tea.ClearScreen`, forcing a `\x1b[2J` before the next render.
2. **Footer drift**: a single Sixel sequence costs 1 text line but consumes ~20 visual rows, pushing footer placement off and leaving multiple footer copies after navigation. Fix: the fixed-dimension layout above + `tea.ClearScreen` together ensure every frame fully owns the screen.

### TTY fallback

`tea.WithAltScreen()` requires a real terminal. If `--present` is set but stdout is not a TTY (piping, redirect), the dispatch in `executeCLI` falls through to the normal pipeline so the output stays grep-friendly. The user sees the deck rendered as a long document with horizontal rules between slides — which is exactly what every other markdown viewer would also do.

### Navigation

| Key | Action |
|-----|--------|
| `→` `space` `n` `l` `PgDn` | Next slide |
| `←` `b` `p` `h` `PgUp` | Previous slide |
| `1`–`9` | Jump to slide N |
| `g` `Home` | First slide |
| `G` `End` | Last slide |
| `r` | Re-render current slide (force refresh + clear screen) |
| `q` `Esc` `Ctrl+C` | Quit |

---

## Build & Test Flow

The project is plain Go modules — no Make, no Bazel, no codegen.

```mermaid
flowchart TB
    A[git clone] --> B[go mod download]
    B --> C{Target OS?}
    C -->|Windows| D[go build -o moonpool.exe .]
    C -->|Linux / macOS| E[GOOS=... go build .]
    D --> F[go test ./...]
    E --> F
    F --> G{All green?}
    G -->|yes| H[Ready to release]
    G -->|no| I[Fix and loop]
    I --> F
```

Test commands you'll actually run:

| Command | What it does |
|:--------|:-------------|
| `go test ./...` | Full suite (~30 s) |
| `go test ./internal/mermaid/...` | Mermaid-only tests, including a real `mmdr` subprocess |
| `go test -run TestRenderMermaid ./...` | The end-to-end fixture test |
| `go test -tags screencap ./internal/screencap` | Real WT window capture (Windows only) |

> ~~In a previous life~~ Earlier in the project we had a Make-based pipeline; that was removed in favour of plain `go test`. **Don't add it back without a strong reason** — discoverability suffered.

### Coverage targets

- [x] `internal/alerts` — 100 %
- [x] `internal/highlight` — 100 %
- [x] `internal/typography` — 100 %
- [x] `internal/mermaid` — 92 % (the unreachable 8 % is the WT version sniff)
- [x] `internal/images` — 16 tests, all public functions covered (resolve / render / preprocess / postprocess / sizing)
- [ ] `ui/pager.go` — ~0 % (Bubble Tea TUI; needs `teatest` harness)
- [ ] `internal/screencap` — gated behind a build tag; only runs locally

---

## Configuration Surface

Every flag, mapped to where it lives:

| Flag | Default | Lives in | Purpose |
|-----:|:--------|:---------|:--------|
| `-s, --style` | `auto` | `main.go` | Glamour style (dark, light, dracula, …) |
| `-w, --width` | `0` (term width) | `main.go` | Hard word-wrap column |
| `-p, --pager` | `false` | `main.go` | Force TUI pager even when piping |
| `--sixel` | `auto` | `main.go` | Mermaid Sixel mode (auto/always/never) |
| `-l, --local` | `false` | `main.go` | Filesystem browser for stash |
| `-r, --remote` | `false` | `main.go` | Allow `https://` arguments |

Environment overrides (mermaid subsystem only):

| Env var | Default | Purpose |
|:--------|:--------|:--------|
| `MOONPOOL_MERMAID_THEME` | `dark` | `dark` / `light` / `none` / `default` / path to `-c` JSON |
| `MOONPOOL_MERMAID_CELL_PX` | `10` | Estimated terminal cell width in pixels |
| `MOONPOOL_MERMAID_MAX_PX` | `1600` | Upper bound on PNG render width |

> [!TIP]
> Flags are sticky per invocation only — there's no config file by design. If you want repeatable defaults, alias `moonpool` in your shell profile.

---

## Roadmap

The "next-up" list, roughly in priority order:

1. **Linux/macOS mermaid support** — bundle platform-specific `mmdr` binaries.
2. **Concurrent diagram rendering** — fan out across goroutines; today it's serial.
3. **Kitty graphics protocol** — alternative to Sixel for terminals that prefer it.
4. **Light theme variant** — pair with terminal background detection.
5. **CSI 14t cell-size query** — replace the 10 px/cell estimate with a real measurement (must run before bubbletea grabs stdin).
6. **Cache eviction policy** — today the mermaid PNG cache grows unbounded (entries are small; not yet a problem).

Recently shipped:

- ✅ Diagram caching — content-addressed PNG cache keyed by source + width + theme.
- ✅ In-pager re-render on resize — TUI re-runs Preprocess on every `WindowSizeMsg`; cache makes it cheap.
- ✅ Dark theme by default with per-variable user override support.
- ✅ Auto-fit to terminal width with cell-aligned PNG sizing.
- ✅ **Local image rendering (Phase 1)** — PNG / JPEG / static GIF via `internal/images/`, no remote fetching ever.

Got an idea? File an issue or open a PR. Useful reading material before contributing:

- Original upstream (pre-fork): https://github.com/charmbracelet/glow
- Glamour internals: https://github.com/charmbracelet/glamour
- mmdr (the renderer): https://github.com/1jehuang/mermaid-rs-renderer
- Sixel reference: https://en.wikipedia.org/wiki/Sixel
- Windows Terminal Sixel notes: https://github.com/microsoft/terminal/issues/448

---

## Appendix A — A Tiny Sample of "Everything Else"

Because this file moonlights as the renderer's smoke test, here is a deliberate grab-bag of formatting you might not otherwise see together.

### Inline formatting

You can combine **bold**, *italic*, ***both***, ~~strike~~, `inline code`, and ==highlighted text== in one sentence — and moonpool will render it without losing the typographic "smart quotes" or em-dashes... like this.

### Nested quotes & lists

> First-level quote.
>
> > Nested quote — moonpool keeps the bars aligned.
> >
> > - Bullet inside a nested quote
> >   1. Ordered child
> >   2. Ordered child with `code`
> >      - Even deeper bullet
>
> Back to first level.

### Task list

- [x] Render mermaid inline on WT
- [x] Add `--sixel` flag
- [x] Document the architecture
- [ ] Ship Linux binary
- [ ] Concurrent diagram rendering

### Emoji

Shortcodes: :rocket: :sparkles: :bug: :tada:
Unicode: 🌊 📎 🎉 🧪 🛠️

### Horizontal rules

Three styles, all equivalent:

---

***

___

### Code blocks

```go
// mmdr subprocess wrapper — see internal/mermaid/mmdr.go
func Render(source []byte) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
    defer cancel()

    cmd := exec.CommandContext(ctx, binaryPath(), "-i", "-", "-o", tmpPNG)
    cmd.Stdin = bytes.NewReader(source)
    if err := cmd.Run(); err != nil {
        return nil, fmt.Errorf("mmdr: %w", err)
    }
    return os.ReadFile(tmpPNG)
}
```

```json
{
  "name": "moonpool",
  "version": "0.2.0",
  "features": ["sixel-mermaid", "osc8-links", "github-alerts"]
}
```

```bash
# Render this very document inline
moonpool --sixel=always ARCHITECTURE.md
```

### Links & images

Inline: [Glamour](https://github.com/charmbracelet/glamour) (the renderer moonpool wraps).
Reference: see [the mmdr repo][mmdr] for the renderer source.
Autolink: <https://github.com/charmbracelet/glamour>.
Image alt text: ![Moonpool logo](https://example.invalid/logo.png)

[mmdr]: https://github.com/1jehuang/mermaid-rs-renderer

---

*That's the whole tour.* If anything in this document didn't render cleanly, you've just found a bug — please file it. 📎
