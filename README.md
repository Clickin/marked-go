# marked-go

[![Go Reference](https://pkg.go.dev/badge/github.com/Clickin/marked-go.svg)](https://pkg.go.dev/github.com/Clickin/marked-go)

A pure Go port of [marked v4.3.0](https://github.com/markedjs/marked/tree/v4.3.0) for non-pedantic GitHub Flavored Markdown (GFM). It uses only the standard library, without cgo. Output is byte-identical to marked on the [conformance suite](oracle/README.md), including 794 spec inputs rendered with and without `breaks`. Email mangling always uses decimal entities rather than randomly mixing decimal and hexadecimal.

## Quick start

Requires Go 1.24 or later. The package name is `marked`.

```sh
go get github.com/Clickin/marked-go
```

```go
package main

import (
    "fmt"

    "github.com/Clickin/marked-go"
)

func main() {
    html := marked.Parse("Hello, **world**!\nNext line", marked.Options{Breaks: true})
    fmt.Print(html) // <p>Hello, <strong>world</strong>!<br>Next line</p>
}
```

## Security

**`Parse` does not sanitize HTML or filter unsafe URLs.** Like marked.js, marked-go leaves HTML sanitization to dedicated libraries. Before displaying untrusted Markdown, sanitize the **generated HTML** with a library such as [bluemonday](https://github.com/microcosm-cc/bluemonday):

```go
// Import "github.com/microcosm-cc/bluemonday" in your application.
policy := bluemonday.UGCPolicy()
html := policy.Sanitize(marked.Parse(input, marked.Options{}))
```

Choose a policy that fits your application. `EscapeRawText` and `Escape` are not substitutes for sanitization.

`Parse` and `WalkBlocks` panic if nesting or expansion limits are exceeded.

## Options and helpers

`Options{}` enables GFM and preserves soft line breaks. Nil callbacks use the built-in behavior.

- `Breaks` turns soft line breaks into `<br>`. `EscapeRawText` escapes text inside `pre`, `code`, `kbd` and `script`.
- `HTML`, `Heading`, `ListItem` and `Checkbox` replace the corresponding HTML renderers. `Slug` builds heading IDs before deduplication.
- `TableRow` receives cell sources and the column count before padding and inline rendering. `OnTask` reports zero-based source lines in lexer order.
- `WalkBlocks` visits normalized blocks. `InlineSpan` recognizes a leading code span, HTML tag or direct link. `TaskMarker` finds a task prefix. `Escape` encodes HTML special characters, including existing entities.

Go's RE2-style regular expressions take linear time per match. Hand-written scanners replace lookaround and backreferences; the linear-time guarantee does not cover the entire parser.

There is no pedantic or non-GFM mode, smartypants, base URL resolution, highlighting option, standalone inline parser or JavaScript plugin API. See [MAPPING.md](MAPPING.md) for rule-level differences.

## Conformance and upgrades

`go test ./...` runs the checked-in spec, plain and minimized fuzz cases offline. To reproduce the reference outputs and run live differential tests:

```sh
mise install
mise exec -- node oracle/generate.mjs --check
MARKED_CONFORMANCE=1 mise exec -- go test -count=1 ./...
```

The oracle verifies the Node version, marked tarball SHA-512 and Git tag commit. Each live run compares 200,000 distinct Markdown inputs in both break modes. Verification is by testing, not formal proof.

To follow a new marked release:

1. Run `mise exec -- oracle/upgrade X.Y.Z`. Inspect the proposed pin, changed case names and staged HTML in `.oracle/upgrade-X.Y.Z/`.
2. Run the same command with `--apply` only after review. Fix the Go port and update [MAPPING.md](MAPPING.md), notices and version references.
3. Keep the minimized regressions and require 100% conformance, including the live run and the regeneration check. Tag a release whose notes name the marked version followed.

See [oracle/README.md](oracle/README.md) for pins, selection rules and the complete procedure.

## Versions and license

The Go module's major version does not track marked's. Each release tag's notes identify the marked version it ports.

The port is MIT licensed. See [LICENSE](LICENSE) for upstream terms and [testdata/NOTICE](testdata/NOTICE) for the separately licensed examples.
