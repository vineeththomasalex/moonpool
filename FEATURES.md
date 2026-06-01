# Moonpool Feature Gap Analysis

> What's missing compared to a "perfect markdown viewer", why, and how hard is it to fix?

## How to Read This Document

Each feature is rated on three dimensions:

- **Relevance** — How commonly is this feature used in real markdown files?
  - 🔴 Critical — appears in nearly every README/doc
  - 🟡 Common — appears in many docs, especially technical ones
  - 🟢 Niche — specialized or rarely used

- **Difficulty** — How hard is it to implement in moonpool?
  - ⬜ Trivial (< 1 day, few lines of code)
  - 🟦 Easy (1–2 days, existing libraries/patterns)
  - 🟨 Medium (3–5 days, new components needed)
  - 🟧 Hard (1–2 weeks, significant architecture work)
  - 🟥 Very Hard (weeks+, major dependencies or platform blockers)

- **Blocker** — What makes it hard?
  - ⚙️ Glamour limitation (unexported internals, needs fork or pre/post-processing)
  - 🖥️ Terminal limitation (character grid, no pixel rendering)
  - 📺 Windows Terminal limitation (no Sixel/Kitty graphics protocol) — *partly stale: WT 1.22+ ships Sixel and moonpool now uses it for mermaid*
  - 📦 External dependency (Node.js, headless browser, etc.)

---

## Currently Supported ✅

These features work today in moonpool — no gaps.

| Feature | Quality | Notes |
|---------|---------|-------|
| ATX Headings (H1–H6) | ✅ Excellent | Color + prefix per level, H1 gets background bar |
| Setext Headings | ✅ Good | Parsed by Goldmark, rendered same as ATX |
| Bold / Italic / Bold+Italic | ✅ Excellent | ANSI bold, italic, combined |
| Strikethrough `~~text~~` | ✅ Good | ANSI crossedout attribute |
| Inline code `` `code` `` | ✅ Excellent | Colored foreground on dark background |
| Fenced code blocks + syntax highlighting | ✅ Excellent | Chroma supports 200+ languages |
| Indented code blocks | ✅ Good | Basic rendering |
| Ordered / Unordered lists | ✅ Excellent | Bullet/number prefix, all markers (- * +) |
| Nested lists | ✅ Good | Proper indentation tracking |
| Block quotes | ✅ Good | `│` left border |
| Thematic break (horizontal rule) | ✅ Good | `────────` line |
| Links (inline + reference) | ✅ Good | Text shown + URL displayed |
| Autolinks | ✅ Good | Auto-detected by GFM |
| Task lists `- [x]` / `- [ ]` | ✅ Good | `[✓]` / `[ ]` checkboxes |
| Emoji shortcodes `:rocket:` | ✅ Good | Unicode substitution via goldmark-emoji |
| Front matter (YAML) | ✅ Good | Stripped before rendering |
| Tables (GFM) | ✅ Good | Unicode box borders, column alignment |
| Hard/soft line breaks | ✅ Good | Standard handling |
| Backslash escapes | ✅ Good | Standard handling |
| Entity references `&amp;` | ✅ Good | Unicode substitution |
| Pager (scroll, j/k, PgUp/PgDn) | ✅ Excellent | Full vim-style TUI pager |
| File browser / stash | ✅ Good | Fuzzy search, directory scanning |
| Multiple styles (dark/light/dracula/etc.) | ✅ Good | 6+ built-in + custom JSON |
| Remote URL / GitHub fetching | ✅ Good | `moonpool https://...` works |
| **Local images** (PNG/JPEG/static GIF) | ✅ Good | Inline Sixel rendering, auto-fit width, never fetches remote URLs |
| **`.mdp` slide-deck rendering** | ✅ Good | Paged presentation; `---` separates slides; ASCII-art titles via `go-figure`; `-P` forces on any `.md`; auto-falls-back when not a TTY |
| Word wrap control | ✅ Good | `-w` flag |
| Line numbers | ✅ Good | Config option |
| Mouse support | ✅ Good | Scroll wheel, configurable |
| Config file | ✅ Good | `moonpool.yml` |

---

## Missing Features

### Tier 1 — High Impact, Low Difficulty (Quick Wins)

These are commonly used features that can be implemented with minimal effort.

#### ~~1. GitHub Alerts / Admonitions~~ ✅ IMPLEMENTED
```markdown
> [!NOTE]
> This is a note callout.

> [!WARNING]
> This is a warning.
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🔴 Critical — used heavily in GitHub READMEs, docs, and wikis |
| Difficulty | 🟦 Easy |
| Blocker | ⚙️ Glamour renders these as plain blockquotes. Needs a Goldmark extension or pre-processing to detect `[!TYPE]` and apply color + icon |

**Current behavior:** Renders as a plain `│ [!NOTE]` blockquote with no color differentiation.
**Target behavior:** Color-coded left border + icon prefix (ℹ️ NOTE, ⚠️ WARNING, 💡 TIP, ❗ IMPORTANT, 🔴 CAUTION).
**Approach:** Pre-process markdown to detect `> [!TYPE]` pattern, or write a Goldmark AST transformer. Apply ANSI color based on alert type.
**Supported by:** GitHub ✅, VS Code ✅, Obsidian ✅, Typora ✅ — none of the terminal viewers support this yet, so moonpool would be first.

---

#### ~~2. OSC 8 Clickable Hyperlinks~~ ✅ IMPLEMENTED
```
Regular link: [click me](https://example.com)
Currently shows: click me (https://example.com)
Should emit: \e]8;;https://example.com\aclick me\e]8;;\a
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🔴 Critical — every doc has links |
| Difficulty | ⬜ Trivial |
| Blocker | None — Windows Terminal supports OSC 8 natively |

**Current behavior:** Links show as `text (URL)` in plain text.
**Target behavior:** Ctrl+clickable hyperlinks in Windows Terminal.
**Approach:** Post-process glamour output to wrap URLs in OSC 8 escape sequences. Glamour v2 may already support this — needs verification.
**Supported by:** mdcat ✅, moonpool ✅ — every modern terminal markdown viewer now emits OSC 8.

---

#### ~~3. Live Reload / File Watching~~ ✅ ALREADY IMPLEMENTED *(TUI mode only)*
| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — useful when editing markdown |
| Difficulty | ⬜ Trivial |
| Blocker | None — `fsnotify` is already in `go.mod` |

**Current behavior:** `moonpool -t file.md` (TUI mode) auto-reloads when the file changes on disk via fsnotify. **CLI mode (`moonpool file.md` without `-t`) renders to stdout and exits — no watcher.** The status bar shows the file's relative modtime ("modified 2 minutes ago") and refreshes on each reload, so freshness is visible at a glance.
**Target behavior:** Same, but the gotcha is documented now — see ARCHITECTURE.md "Live reload" section.
**Approach:** Already wired in `ui/pager.go`: `fsnotify.Watcher` per pager session, triggers `reloadMsg` → `loadLocalMarkdown` → re-render. `loadLocalMarkdown` also refreshes `Modtime` so the status bar stays current.

---

#### ~~4. Clipboard Copy~~ ✅ ALREADY IMPLEMENTED
| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — useful for copying code snippets |
| Difficulty | ⬜ Trivial |
| Blocker | None — `atotto/clipboard` is already in `go.mod` |

**Current behavior:** Pager has OSC 52 copy but it's limited.
**Target behavior:** `y` keybinding copies current selection or visible content to system clipboard.
**Approach:** Wire `atotto/clipboard` in pager keybindings.

---

#### ~~5. Highlight / Mark `==text==`~~ ✅ IMPLEMENTED
```markdown
This is ==highlighted text== in a sentence.
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟢 Niche — Obsidian/Typora users, not in GFM spec |
| Difficulty | 🟦 Easy |
| Blocker | ⚙️ Needs Goldmark extension + glamour style for background color |

**Current behavior:** `==text==` renders as literal `==text==`.
**Target behavior:** Yellow/colored background highlight via ANSI.

---

#### ~~6. Smart Typography (Typographer)~~ ✅ IMPLEMENTED
| Dimension | Rating |
|-----------|--------|
| Relevance | 🟢 Niche — nice to have |
| Difficulty | ⬜ Trivial |
| Blocker | None — Goldmark has `extension.Typographer` built-in |

**Current behavior:** `"hello"` stays as `"hello"`, `--` stays as `--`.
**Target behavior:** `"hello"` → `"hello"`, `--` → `–`, `---` → `—`.
**Approach:** Add `extension.Typographer` to Goldmark initialization.

---

### Tier 2 — High Impact, Medium Difficulty

> **Next-up priority (post-mermaid):** **#8 Search → #9 TOC → #11 Color Swatches → #10 Definition Lists → #7 Footnotes.**
> Search jumps to #1 because it's the most-asked-for pager feature and has no platform blockers.

#### 8. In-Document Search ⭐ NEXT PRIORITY
| Dimension | Rating |
|-----------|--------|
| Relevance | 🔴 Critical — expected in any pager/viewer |
| Difficulty | 🟨 Medium |
| Blocker | None — pure TUI feature |

**Current behavior:** No search. Stash has fuzzy file search, but the pager has no text search.
**Target behavior:** `/` to search, `n`/`N` to next/prev match, highlighted matches.
**Approach:** Bubble Tea pager enhancement. Search the rendered text, scroll viewport to match, apply ANSI highlight to matches.

---

#### 9. Table of Contents / Outline Navigation
| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — useful for long documents (this very repo's ARCHITECTURE.md would benefit) |
| Difficulty | 🟨 Medium |
| Blocker | None — pure TUI feature |

**Current behavior:** No TOC. No way to jump to headings.
**Target behavior:** `o` or sidebar pane showing headings, Enter to jump. Or `[TOC]` placeholder expansion.
**Approach:** Parse headings from the markdown AST, build a jump list, integrate with pager viewport.

---

#### 7. Footnotes
```markdown
Here is a statement[^1].

[^1]: This is the footnote content.
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — used in academic/technical docs, supported by GitHub |
| Difficulty | 🟨 Medium |
| Blocker | ⚙️ Goldmark has `extension.Footnote` but glamour's unexported `md` field blocks adding it without a fork or pre-processing |

**Current behavior:** `[^1]` renders as literal text.
**Target behavior:** Superscript number inline + numbered footnote list at document end.
**Approach:** Either fork glamour to add `WithFootnotes()` option (trivial 3-line change), or pre-process markdown to convert footnotes to a rendered format glamour can handle.

---

#### 10. Definition Lists
```markdown
Term
: Definition text here
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟢 Niche — Pandoc/PHP Markdown Extra, not GFM |
| Difficulty | ⬜ Trivial |
| Blocker | ⚙️ Goldmark has `extension.DefinitionList` which glamour already enables, but moonpool may not be rendering it properly |

**Current behavior:** Goldmark extension is enabled in glamour. Should work — needs testing.
**Target behavior:** Bold term + indented definition with `🠶` prefix.

---

#### 11. Color Preview Swatches
```markdown
Use `#FF5733` for the accent color.
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟢 Niche — useful in design/CSS docs |
| Difficulty | 🟦 Easy |
| Blocker | None — can post-process code spans |

**Current behavior:** `#FF5733` renders as plain inline code.
**Target behavior:** Inline code with an ANSI background color swatch matching the hex value.
**Approach:** Post-process glamour output — detect hex color patterns in code spans, prepend a colored `██` block.

---

### Tier 3 — High Impact, Hard *(was Platform Constrained — WT 1.22+ now ships Sixel)*

#### 12. Mermaid Diagrams ⭐ PRIMARY GOAL — ✅ IMPLEMENTED
```markdown
```mermaid
graph LR
    A --> B --> C
```​
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🔴 Critical — used extensively in GitHub READMEs and technical docs |
| Difficulty | 🟥 Very Hard (was) — ✅ Shipped |
| Status | ✅ **Implemented for Windows Terminal ≥ 1.22** (Sixel) |

**Behavior today:** Mermaid blocks are rendered inline as Sixel images on Sixel-capable terminals. On other terminals they remain as fenced code blocks. A `--sixel=auto|always|never` flag controls the mode (default `auto`). Diagrams render with a **dark theme** by default, are **auto-fitted** to the current terminal width, and are **disk-cached** so repeat views are near-instant.

**Architecture:**
- The `mmdr` Windows binary (1jehuang/mermaid-rs-renderer, MIT, v0.2.2) is embedded into `moonpool.exe` via `go:embed` and extracted to the user cache dir on first run.
- `mattn/go-sixel` (MIT) encodes the rendered PNG to Sixel.
- `internal/mermaid.Preprocess` extracts ```mermaid blocks, swaps each for a unique SHA-based placeholder, and the `PostProcess` step splices the Sixel sequence back into glamour's ANSI output.
- A bundled `themes/dark.json` (also `go:embed`-extracted) is passed to mmdr via `-c` so flowchart/sequence/class/state diagrams match moonpool's palette out of the box. User-supplied colors (`%%{init}%%`, inline `style`, `classDef`) take precedence per-variable.
- `TargetWidthPx(cols)` maps the current terminal width to a cell-aligned PNG width; `golang.org/x/image/draw` (CatmullRom) resamples the mmdr output to fit (mmdr's `-w` is silently ignored for PNG, so resize happens client-side).
- A SHA-keyed disk cache under `%LOCALAPPDATA%\moonpool\mermaid-cache\` makes warm renders ~25× faster than cold. The key includes source + width + theme + mmdr version, so any of those changing invalidates the entry.
- The TUI threads `WindowSizeMsg` → re-runs Preprocess on resize, so diagrams reflow on pane resize at cache speed.
- On render failure the original source is shown plus an italic error annotation — the document never crashes.

**Environment overrides** (all optional):

| Env var | Default | Purpose |
|:--------|:--------|:--------|
| `MOONPOOL_MERMAID_THEME` | `dark` | Theme: `dark`, `light`/`none` (mmdr default), or path to a custom `-c` JSON |
| `MOONPOOL_MERMAID_CELL_PX` | `10` | Estimated terminal cell width in pixels — tune for very large/small fonts |
| `MOONPOOL_MERMAID_MAX_PX` | `1600` | Upper bound on PNG width so giant terminals don't render absurdly large diagrams |

**Limitations:**
- Windows-only today (cross-compiled binary for `mmdr` on non-Windows hosts is not bundled).
- mmdr is still maturing — fidelity vs `mmdc` is improving release over release, but complex flowcharts may differ in layout.
- No CSI 14t cell-size query; the 10 px/cell default works for default WT zoom. Override via `MOONPOOL_MERMAID_CELL_PX` if your zoom is unusual.

---

#### ~~13. Images (Inline Rendering)~~ ✅ PHASE 1 IMPLEMENTED
```markdown
![Architecture diagram](./diagram.png)
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🔴 Critical — images are everywhere in docs |
| Difficulty | 🟧 Hard *(was 🟥)* — ✅ Shipped Phase 1 |
| Status | ✅ **Implemented for local PNG / JPEG / static GIF** via the existing mermaid Sixel pipeline |

**Behaviour today (Phase 1):**
- Whole-line image references like `![alt](./screenshot.png)` are decoded, resized to fit the terminal width, and rendered inline as Sixel.
- Supported formats: PNG, JPEG, static GIF (first frame).
- **Local files only — moonpool never fetches `http://`, `https://`, `data:`, or `file://` URLs.** Those references are left to glamour's default alt-text rendering. This is a hard security boundary, not an oversight.
- Animated GIFs surface as their first frame; full animation is tracked as a Phase 2 reach feature (see #16 below).
- Honours the same `--sixel=auto|always|never` gate as mermaid (`MOONPOOL_SIXEL=off` disables).
- Inline-in-paragraph image refs (`See ![pic](x.png) here.`) fall back to alt text in Phase 1 — splicing a multi-row Sixel block mid-paragraph would tear the layout.
- Transparent PNGs are flattened onto a white background to avoid sixel-quantisation artifacts.

**Architecture:** `internal/images/` mirrors the mermaid package shape — `Preprocess` swaps each resolvable whole-line image for a SHA-keyed placeholder, glamour renders the rest, `PostProcess` splices Sixel back in. Reuses `mattn/go-sixel` (already vendored) and `golang.org/x/image/draw` for CatmullRom resampling.

**Environment overrides:**

| Env var | Default | Purpose |
|:--------|:--------|:--------|
| `MOONPOOL_IMAGE_CELL_PX` | `10` | Estimated terminal cell width in pixels |
| `MOONPOOL_IMAGE_MAX_PX` | `1600` | Upper bound on render width |

**Smoke test fixture:** `testdata/fixtures/images.md` exercises local PNG, remote URL (must NOT fetch), inline image (must skip), code-fence image (must skip), and unsupported extension (must skip).

---

#### 16. Animated GIF Playback (Phase 2 — reach)
```markdown
![spinner](./loading.gif)
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟢 Niche — fun, occasionally illustrative in tutorials |
| Difficulty | 🟥 Very Hard — terminal-protocol blocker |
| Blocker | 📺 Sixel has no frame concept (only a flicky "re-emit at cursor" hack). True animation needs the **kitty graphics protocol** or **iTerm2 inline images** — neither is supported by Windows Terminal. |

**Status:** Deliberately deferred. Standard practice in `chafa`, `viu`, `kitty +kitten icat`, `timg` is **first-frame static** when the terminal can't animate natively — that's what Phase 1 already ships.

**When to revisit:** If/when Windows Terminal adds the kitty graphics or iTerm2 protocol, *or* if the user switches their daily driver to kitty / ghostty / WezTerm. The work would be a new render path that:
1. Detects terminal protocol support (env-only — must not spawn any subprocesses, per the wt.exe-popup lesson).
2. For kitty/ghostty: emit `_G` graphics frames with the animation control codes.
3. For iTerm2/WezTerm: base64-encode the raw GIF bytes and wrap in the iTerm2 `]1337;File=` OSC.
4. Drive playback from the TUI render loop (CLI mode emits first frame as today).

---

#### 14. Math / LaTeX
```markdown
Inline: $E = mc^2$
Display: $$\int_0^\infty e^{-x^2} dx = \frac{\sqrt{\pi}}{2}$$
```

| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — critical for academic/scientific docs, supported by GitHub |
| Difficulty | 🟦 Easy (Phase 1) / 🟧 Hard (Phase 2) |
| Blocker | 🖥️ Unicode math symbols cover only basic expressions. Phase 2 needs a LaTeX→PNG external tool (typst, pandoc+dvipng, mathjax-node) — no pure-Go renderer exists. |

**Current behavior:** `$E = mc^2$` renders as literal text with dollar signs.
**Target behavior (basic):** Unicode substitution: `E = mc²`, Greek letters (α, β, γ), common operators (∑, ∫, ∂, ∞, ≤, ≥, ≠).
**Target behavior (full):** Render LaTeX to PNG via external tool, pipe through the existing Sixel pipeline. Same reuse pattern as Images.

**Phased approach:**
1. **Phase 1 (Easy):** Detect `$...$` blocks, apply basic Unicode substitution for superscripts, subscripts, Greek, and operators
2. **Phase 2 (Hard):** Shell out to `typst compile` or `pandoc --to png` for full LaTeX → PNG → Sixel (same pipeline as mermaid). External tool dependency.

---

#### 15. SVG Rendering
| Dimension | Rating |
|-----------|--------|
| Relevance | 🟡 Common — many GitHub repos use SVG badges and diagrams |
| Difficulty | 🟧 Hard *(was 🟥)* — image Sixel pipeline now exists; just need a Go SVG rasterizer |
| Blocker | ~~📺 Same as images~~ — pure-Go SVG rasterizers exist (`oksvg`, `svgo`), they're just imperfect. With #13 shipped, this is now a localised add-on to `internal/images/`. |

**Current behavior:** SVG images fall through to glamour's alt-text rendering (Phase 1 `internal/images/` explicitly skips non-PNG/JPEG/GIF extensions).
**Approach:** Add `.svg` to the supported set in `internal/images/resolve.go`; add an SVG path in `Render` that goes `oksvg.ReadIcon(absPath) → rasterize to image.RGBA → EncodeToSixel`. No other changes needed — preprocess/postprocess/sizing all already work.

---

### Tier 4 — Lower Priority / Very Niche

| Feature | Relevance | Difficulty | Blocker | Notes |
|---------|-----------|------------|---------|-------|
| Subscript/Superscript `<sub>`/`<sup>` | 🟢 Niche | 🟦 Easy | ⚙️ HTML stripped | Unicode mapping for digits/common letters |
| WikiLinks `[[Page]]` | 🟢 Niche | 🟦 Easy | ⚙️ Goldmark extension | Obsidian-specific |
| Abbreviations `*[HTML]: ...` | 🟢 Niche | 🟨 Medium | ⚙️ Goldmark extension | PHP Markdown Extra feature |
| Custom containers `:::` | 🟢 Niche | 🟨 Medium | ⚙️ Goldmark extension | VuePress/MkDocs feature |
| Grid tables (colspan/rowspan) | 🟢 Niche | 🟧 Hard | 🖥️ Character grid | Pandoc-only feature |
| @Mentions highlighting | 🟢 Niche | ⬜ Trivial | Post-process | GitHub-specific |
| SHA/Issue autolinks `#123` | 🟢 Niche | 🟨 Medium | Needs repo context | GitHub-specific |
| GeoJSON/TopoJSON/STL | 🟢 Niche | 🟥 Very Hard | 🖥️ 📺 | GitHub-specific, impossible in terminal |
| Video/Audio embeds | 🟢 Niche | 🟥 Very Hard | 🖥️ | Impossible in terminal |
| Export to HTML/PDF | 🟡 Common | 🟨 Medium | None | glamour renders ANSI; would need HTML renderer |
| Print support | 🟢 Niche | 🟦 Easy | None | Strip ANSI, pipe to printer |
| Split view (source + preview) | 🟡 Common | 🟧 Hard | None | TUI layout work |
| Multiple tabs | 🟡 Common | 🟧 Hard | None | TUI architecture change |

---

## Nested Blockquote Bug

Worth noting: glamour has a known bug (issue #313) where nested blockquotes are not visually distinguished. Inner blockquotes render with the same style as outer ones. This affects existing "supported" functionality.

---

## Summary Matrix

| # | Feature | Relevance | Difficulty | Status |
|---|---------|-----------|------------|--------|
| ~~1~~ | ~~GitHub Alerts/Admonitions~~ | 🔴 Critical | 🟦 Easy | ✅ Done |
| ~~2~~ | ~~OSC 8 Clickable Links~~ | 🔴 Critical | ⬜ Trivial | ✅ Done |
| ~~3~~ | ~~Live Reload~~ | 🟡 Common | ⬜ Trivial | ✅ Already existed |
| ~~4~~ | ~~Clipboard Copy~~ | 🟡 Common | ⬜ Trivial | ✅ Already existed |
| ~~5~~ | ~~Highlight `==text==`~~ | 🟢 Niche | 🟦 Easy | ✅ Done |
| ~~6~~ | ~~Smart Typography~~ | 🟢 Niche | ⬜ Trivial | ✅ Done |
| ~~12~~ | ~~**Mermaid Diagrams**~~ | 🔴 Critical | 🟥 Very Hard | ✅ Done + dark theme + auto-fit + cache |
| ~~13~~ | ~~**Local Images** (PNG/JPEG/static GIF)~~ | 🔴 Critical | 🟧 Hard | ✅ Done (Phase 1) — local files only, no remote fetch |
| **8** | **In-Document Search** ⭐ | 🔴 Critical | 🟨 Medium | **Next up** |
| 9 | TOC / Outline Nav | 🟡 Common | 🟨 Medium | Next up |
| 11 | Color Preview Swatches | 🟢 Niche | 🟦 Easy | Quick win |
| 10 | Definition Lists | 🟢 Niche | ⬜ Trivial | Verify; may already work |
| 7 | Footnotes | 🟡 Common | 🟨 Medium | Needs glamour fork or preproc |
| 14 | Math / LaTeX | 🟡 Common | 🟦 Easy (P1) / 🟧 Hard (P2) | Phase 2 reuses Sixel pipeline |
| 15 | SVG Rendering | 🟡 Common | 🟧 Hard *(was 🟥)* | Add SVG codec to `internal/images/` |
| 16 | Animated GIF playback | 🟢 Niche | 🟥 Very Hard | 📺 Reach: needs kitty-graphics or iTerm2 protocol (not in WT) |

### The new 80/20

Mermaid + local images (the two tentpole content features) plus the seven completed Tier-1 items already cover the "first impression" gap vs GitHub's preview. To close the rest:

1. **#8 In-Document Search** — biggest visible gap in the TUI itself.
2. **#9 TOC / Outline** — pairs naturally with search; both are pure TUI.
3. **#11 Color Swatches** — half a day of post-processing for a fun design-doc feature.
4. **#15 SVG** — small extension to `internal/images/` once `oksvg` is wired.

Doing 8, 9, 11, 15 in that order would push moonpool past `mdcat` and into "best terminal markdown viewer on Windows" territory.
