# Byte-for-byte conformance

The reference is the HTML returned by marked itself, not the spec authors' expected HTML or upstream pass/fail flags. Every comparison must match exactly, including whitespace, entities and trailing newlines. There are no allowed failures. A passing run covers the tested inputs, not all possible Markdown.

## Reproduce a run

From the repository root:

```sh
go test ./...                                    # offline, standard library only
mise install                                    # Node pinned in .tool-versions
mise exec -- node oracle/generate.mjs --check
MARKED_CONFORMANCE=1 mise exec -- go test -count=1 -v ./...
```

The live tools use Git, tar and diff. The first run fetches the release and tag into the ignored `.oracle/` cache. No package manager or installed JavaScript dependencies are needed. To reuse a clean, tagged checkout, set `MARKED_CHECKOUT` or pass its path to `generate.mjs`. Delete a corrupt cache entry to fetch it again.

- `.tool-versions` pins Node 22.22.0. The generator refuses other versions.
- [pin.json](pin.json) records marked 4.3.0, the commit behind `v4.3.0`, and the registry tarball's SHA-512 integrity. `runtime.mjs` checks both HEAD and the tag against the commit and rejects changes under `test/specs`. It verifies the compressed tarball **before** extracting and importing `package/lib/marked.esm.js`. The checkout supplies the specs, not the renderer.
- In `src/Lexer.js`, `mangle()` selects hexadecimal entities only if `Math.random() > 0.5`. The oracle sets `Math.random = () => 0` before loading marked. This preserves email mangling but always selects decimal entities. Fuzz input selection uses a separate seeded generator.
- `--check` renders all three JSON files in a temporary directory, compares bytes using `diff -u` and exits nonzero on any difference. Without a flag, `generate.mjs` writes the fixtures to `testdata/`. Review changes before accepting them.

## Inputs

`go test ./...` compares `specs.json`, `plain.json` and `fuzz.json` against Go's `Parse`. `MARKED_CONFORMANCE=1` also runs the original suite and live differential fuzzing. Setting only `MARKED_CHECKOUT` adds the original suite without fuzzing. Use `-count=1` to bypass Go's test cache.

- `specs.json` contains 652 CommonMark 0.30 examples, 24 GFM 0.29 extensions and 104 `new` inputs. The duplicate CommonMark file under `gfm/` has the same inputs. Strip Markdown front matter, skip explicit `pedantic: true` cases and ignore other fixture-specific settings.
- `generate.mjs --original` emits 14 more inputs in both modes on stdout, never into the repository. See [testdata/NOTICE](../testdata/NOTICE).
- Each spec is rendered with `gfm: true`, `pedantic: false` and both `breaks` values. Other options keep their marked defaults. `plain.json` retains its original 23 inputs and `breaks: true` format.
- `fuzz.json` stores minimized counterexamples. Regeneration replays these sources and their options; it does not rediscover or discard regressions when the port passes.

## Differential fuzzing

```sh
mise exec -- node oracle/fuzz.mjs            # 200,000 distinct sources, both modes
mise exec -- node oracle/fuzz.mjs 1000000    # extend the same deterministic sequence
```

`fuzz.mjs` uses xorshift32 seeded with `0x43ab19`. It combines nested delimiters, links and references, Unicode punctuation, HTML, headings, fences, quotes, tasks, lists, tables, tabs and line breaks. It also inserts, deletes or replaces characters in checked-in spec inputs. The same seed, spec order and budget reproduce the input sequence.

`compare.go` compares batches in one Go process. A parser panic also counts as a mismatch. On a mismatch the driver deletes progressively smaller chunks of Unicode code points while preserving a mismatch in the same mode. It appends each distinct reduced source and mode under a content-derived key and exits unsuccessfully. Keep those cases, fix Go, then rerun both the regressions and the full live budget. A focused replay looks like `go test -run 'TestFuzzRegressions/<key>/default'`.

## Upgrade marked

1. Run `mise exec -- oracle/upgrade X.Y.Z` with an exact release version. This downloads the candidate metadata, verifies its `gitHead` against the tag and checks the tarball. It stages `pin.json` and the three JSON files in `.oracle/upgrade-X.Y.Z/`. The summary lists counts and names for changed HTML, new, removed and input-only changes. Original-suite comparisons stay in memory.
2. Inspect the staged pin, `diff -u testdata/specs.json .oracle/upgrade-X.Y.Z/specs.json` and the equivalent fuzz and plain diffs. Review changes to upstream grammar, defaults, email mangling, test layout and redistribution rights. If the release layout no longer matches, update the loader and selection rules first; do not silently skip suites.
3. Run `mise exec -- oracle/upgrade X.Y.Z --apply` to regenerate and install the candidate. Unset any checkout override for subsequent runs, or point it at the new tag. Fix the Go port and [MAPPING.md](../MAPPING.md) to match the new reference. Keep every minimized regression. Update notices, version references and release documentation.
4. Repeat the offline and live commands above, `gofmt -l .`, `go vet ./...` and `go test -race ./...`. Require 100% byte equality and a clean `--check` before tagging a release. State the marked version followed in its release notes.
