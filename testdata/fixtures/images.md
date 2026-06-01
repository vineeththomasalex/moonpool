# Image rendering smoke test

This fixture exercises moonpool's Phase 1 local-image pipeline.

## Local PNG (should render inline as Sixel)

![Moonpool sample logo](sample.png)

## Remote URL (must NOT be fetched — security)

![Remote image](https://example.com/never-fetched.png)

## Inline image (Phase 1 falls back to alt text)

Here is an inline ![Inline alt](sample.png) reference in the middle of a sentence — Phase 1 only renders whole-line images.

## Inside a code fence (must not render)

```markdown
![Inside fence](sample.png)
```

## Unsupported extension (must fall back to alt text)

![SVG not supported in Phase 1](sample.svg)
