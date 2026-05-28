---
title: Moonpool Architecture
description: How the markdown pipeline, mermaid renderer, and TUI fit together
audience: contributors
status: living document
---

# 🌊 Moonpool Architecture

> Moonpool is a fork of **charmbracelet/glow** focused on first-class Windows Terminal support — most notably **inline Mermaid diagrams** via the Sixel graphics protocol.

This document is both the canonical architecture reference *and* the project's "kitchen-sink" markdown fixture: it exercises every rendering feature moonpool supports, so opening it should be a single-glance smoke test for the renderer.

---

## Table of Contents

1. [Goals](#goals)
2. [High-Level Pipeline](#high-level-pipeline)
3. [Package Layout](#package-layout)
4. [Runtime Flow](#runtime-flow)
5. [Mermaid Subsystem](#mermaid-subsystem)
6. [Build & Test Flow](#build--test-flow)
7. [Configuration Surface](#configuration-surface)
8. [Roadmap](#roadmap)

---

## Goals

Moonpool exists because *nothing* renders Mermaid inline on Windows Terminal today — and that's a daily annoyance when reading technical READMEs. The project has three load-bearing constraints:

- **Single self-contained `.exe`** — no Node, no Chromium, no `mmdc` on PATH.
- **Airgap-safe** — once installed, zero network calls are required to render anything.
- **Graceful degradation** — on terminals without Sixel, mermaid blocks remain as readable code fences.

> [!NOTE]
> Moonpool stays a **strict superset** of upstream glow's behaviour. Every glow flag, style, and keybinding still works; we only *add*.

> [!TIP]
> If you're contributing for the first time, start with [Mermaid Subsystem](#mermaid-subsystem) — that's where the interesting code lives. Everything else is glow plus thin pre/post-processors.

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
    end

    subgraph Post["Post-processors (ANSI → ANSI)"]
        F1[links.AddOSC8Links]
        F2[mermaid.PostProcess]
    end

    D --> D1 --> D2 --> D3 --> D4 --> E
    E --> F1 --> F2 --> G
```

A few invariants make this work cleanly:

1. **Pre-processors are pure string-to-string** and run *before* glamour, so they never need to understand ANSI escape sequences.
2. **Post-processors are ANSI-aware** and only run *after* glamour, so they can splice escape sequences (OSC 8 hyperlinks, Sixel DCS) into the rendered output.
3. **Mermaid is split across both phases** — `Preprocess` swaps fenced blocks for unique SHA-keyed placeholders; `PostProcess` substitutes those placeholders with the actual Sixel sequences after glamour has done its layout.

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
    class alerts
    class highlight
    class typography
    class links
    class utils

    main --> mermaid
    main --> alerts
    main --> highlight
    main --> typography
    main --> links
    main --> utils
    ui --> mermaid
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

This is the new code that justifies the fork. The subsystem owns four jobs:

1. **Capability detection** — am I running in a Sixel-capable terminal?
2. **Binary management** — extract the embedded `mmdr.exe` once, reuse forever.
3. **Rendering** — pipe a single mermaid block through `mmdr` and capture the PNG.
4. **Splicing** — keep the rendered image lined up with the markdown structure.

### Capability detection

The `--sixel` flag has three modes:

- `auto` *(default)* — use Sixel **only** if `wt.exe --version` reports ≥ 1.22.
- `always` — emit Sixel unconditionally (useful for piping into a file or another terminal).
- `never` — disable the mermaid pipeline entirely; blocks fall back to syntax-highlighted code fences.

> "Auto" is not "yes if it might work". If detection fails for *any* reason, moonpool refuses to emit Sixel — silent corruption of the output stream is far worse than a missing diagram.

### Binary management

On first render, the embedded `mmdr.exe` is written to:

`%LOCALAPPDATA%\moonpool\mmdr-v0.2.2-<sha12>.exe`

The SHA prefix lets us version safely: a future moonpool release with a newer `mmdr` won't collide, and rolling back is just a directory cleanup. If the cached file already exists and its SHA matches, we skip the write — useful when launching moonpool dozens of times per minute (e.g. in `watch` mode).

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

> [!TIP]
> Flags are sticky per invocation only — there's no config file by design. If you want repeatable defaults, alias `moonpool` in your shell profile.

---

## Roadmap

The "next-up" list, roughly in priority order:

1. **Linux/macOS mermaid support** — bundle platform-specific `mmdr` binaries.
2. **Concurrent diagram rendering** — fan out across goroutines; today it's serial.
3. **Kitty graphics protocol** — alternative to Sixel for terminals that prefer it.
4. **Diagram caching** — content-addressed PNG cache keyed by source hash.
5. **In-pager re-render on resize** — currently the TUI doesn't reflow Sixel on width change.

Got an idea? File an issue or open a PR. Useful reading material before contributing:

- Glow upstream: https://github.com/charmbracelet/glow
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

Inline: [Glow upstream](https://github.com/charmbracelet/glow).
Reference: see [the mmdr repo][mmdr] for the renderer source.
Autolink: <https://github.com/charmbracelet/glamour>.
Image alt text: ![Moonpool logo](https://example.invalid/logo.png)

[mmdr]: https://github.com/1jehuang/mermaid-rs-renderer

---

*That's the whole tour.* If anything in this document didn't render cleanly, you've just found a bug — please file it. 📎
