# Third-Party Licenses

Moonpool bundles or links against the following third-party software. Their licenses are reproduced verbatim below.

---

## mmdr (mermaid-rs-renderer)

**Project:** https://github.com/1jehuang/mermaid-rs-renderer
**Version embedded:** v0.2.2
**Asset:** `mmdr-x86_64-pc-windows-msvc.zip` (SHA256 `2473481d6e869bdaf5724026abb55f4001e598cecb8a1d0ee053ebc56074ed52`)
**Use:** the Windows binary `mmdr.exe` is embedded in moonpool via `go:embed` and extracted to a per-user cache directory at runtime to render Mermaid diagram source into PNG.

```
MIT License

Copyright (c) 2026 mermaid-rs-renderer contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## mattn/go-sixel

**Project:** https://github.com/mattn/go-sixel
**Use:** Go library used to encode rendered Mermaid PNG bytes into Sixel escape sequences for inline display in Sixel-capable terminals (Windows Terminal ≥ 1.22, WezTerm, mlterm, foot, etc.).

```
The MIT License (MIT)

Copyright (c) 2021 Yasuhiro Matsumoto

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
