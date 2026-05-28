# Mermaid Diagram Showcase

A small fixture exercising the three most common Mermaid diagram families that mmdr renders with high fidelity. When this file is viewed in Windows Terminal ≥ 1.22 (Sixel-capable) each block should render as an inline image; otherwise it falls back to the original source as a fenced code block.

## Flowchart

```mermaid
flowchart LR
    A[Start] --> B{Decision}
    B -->|Yes| C[Run]
    B -->|No| D[Stop]
```

## Sequence

```mermaid
sequenceDiagram
    participant User
    participant Moonpool
    participant mmdr
    User->>Moonpool: open README.md
    Moonpool->>mmdr: render mermaid block
    mmdr-->>Moonpool: PNG bytes
    Moonpool-->>User: inline Sixel image
```

## Class

```mermaid
classDiagram
    class Renderer {
        +Render(source []byte) ([]byte, error)
    }
    class Encoder {
        +EncodePNGToSixel(png []byte) (string, error)
    }
    Renderer --> Encoder : pipes PNG to
```
