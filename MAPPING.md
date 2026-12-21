# marked 4.3.0 → Go

Baseline: [markedjs/marked v4.3.0, src/](https://github.com/markedjs/marked/tree/v4.3.0/src). Paths on the left are relative to `src/`; Go paths are relative to this package. The scope is non-pedantic GFM, with optional breaks.

Each named rule appears where defined, not once per spread inheriting it. A template and its compiled assignment share a row. Indented grammar fragments without upstream names are identified by their substitution site. `regex` means the same RE2-compatible pattern or literal fragment; `regex-adapted` identifies pattern changes. `scanner` means procedural Go, including ordinary method bodies that don't replace a regex. For mixed rules the note identifies the checks moved out of regex. `not-ported` means no separate implementation. These are maintenance pointers, not claims of full equivalence.

## Block grammar

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `rules.js:block.newline` | `rules.go:space` | regex | Blank lines or spaces at EOF. |
| `rules.js:block.code` | `rules.go:indented` | regex-adapted | Repeated capture made noncapturing; only the whole match is read. |
| `rules.js:block.fences` | `rules.go:fence`, `tokenizer.go:openingFence`, `tokenizer.go:fenced` | scanner | Check info-string backtick lookahead explicitly; compare the closing prefix to the opener instead of `\1`, then check the line tail. |
| `rules.js:block.hr` | `rules.go:hr`, `helpers.go:throughBreaks` | regex-adapted | Match a single line without capturing; consume newlines separately. |
| `rules.js:block.heading` | `rules.go:heading`, `tokenizer.go:nextBlock` | regex-adapted | Consume whitespace instead of positive lookahead; slice title and trailing breaks separately. |
| `rules.js:block.blockquote` | `rules.go:quote`, `tokenizer.go:blockquote` | scanner | Separate first-line markers from lazy continuations; count a tab as content before stripping it. |
| `rules.js:block.list` | `rules.go:bullet`, `tokenizer.go:nextBlock`, `list.go:list` | regex-adapted | Match one line; reject a lone separator in code. The JS edit calls for hr and def have no placeholders in this template. |
| `rules.js:block.html` | `tokenizer.go:htmlBlock`, `rules.go:htmlEnd`, `helpers.go:indent` | scanner | Dispatch seven HTML block forms by prefix, then find their terminator. |
| `rules.js:block.html[1]` | `rules.go:htmlSpecial`, `helpers.go:indexFold` | scanner | Search case-insensitively for the captured closing tag instead of `</\1>`. |
| `rules.js:block.html[2]` | `helpers.go:commentStart`, `tokenizer.go:htmlBlock` | scanner | Check negative opener lookahead, then find comment end or EOF. |
| `rules.js:block.html[3]` | `tokenizer.go:htmlBlock` | scanner | Literal processing-instruction delimiters replace lazy multiline match. |
| `rules.js:block.html[4]` | `rules.go:declaration`, `tokenizer.go:htmlBlock` | regex-adapted | Explicit ASCII cases; scan to closing angle or EOF. |
| `rules.js:block.html[5]` | `tokenizer.go:htmlBlock` | scanner | Literal CDATA delimiters replace lazy multiline match. |
| `rules.js:block.html[6]` | `rules.go:blockTag`, `rules.go:htmlStart`, `rules.go:htmlEnd` | regex-adapted | Separate case-insensitive start and blank-line end patterns. |
| `rules.js:block.html[7].open` | `rules.go:htmlStandalone`, `rules.go:htmlExcluded`, `tokenizer.go:htmlBlock` | scanner | Exclude special names and require the tag to occupy the line. |
| `rules.js:block.html[7].close` | `rules.go:htmlStandalone`, `rules.go:htmlExcluded`, `tokenizer.go:htmlBlock` | scanner | Exclude closing special tags before matching standalone tags. |
| `rules.js:block.html.attribute` | `rules.go:htmlStandalone` | regex-adapted | Require spaces between block attributes, unlike inline tags. |
| `rules.js:block.def` | `rules.go:definition`, `tokenizer.go:nextBlock` | regex-adapted | Inline label/title, use nonspace shorthand and validate nonblank label separately. |
| `rules.js:block.table` | — | not-ported | Normal grammar placeholder; GFM supplies the real rule. |
| `rules.js:block.lheading` | `rules.go:setext`, `tokenizer.go:paragraph` | scanner | Scan until an empty line instead of negative newline lookahead; match underline per line. |
| `rules.js:block._paragraph` | `tokenizer.go:paragraph`, `tokenizer.go:interrupts` | scanner | Test successive lines for interrupts instead of the template's negative lookahead. |
| `rules.js:block.text` | `helpers.go:line`, `tokenizer.go:paragraph` | scanner | Cut at first newline for non-top-level text. |
| `rules.js:block._label` | `rules.go:definition`, `tokenizer.go:nextBlock` | scanner | Replace negative whitespace-before-bracket lookahead with trimmed capture check. |
| `rules.js:block._title` | `rules.go:definition` | regex-adapted | A backslash may consume a following double quote or stand alone. |
| `rules.js:block.bullet` | `rules.go:bullet` | regex | Same unordered or one-to-nine-digit marker fragment inside the line matcher. |
| `rules.js:block.listItemStart` | — | not-ported | Unused by upstream Tokenizer; list builds its own item matcher. |
| `rules.js:block._tag` | `rules.go:blockTags` | regex | Block tag alternation shared by HTML and interruption rules. |
| `rules.js:block._comment` | `helpers.go:commentStart`, `tokenizer.go:htmlBlock` | scanner | Reject the two invalid short openers instead of `(?!-?>)`; permit EOF. |
| `rules.js:block.paragraph` | `tokenizer.go:interrupts`, `tokenizer.go:blockquote` | scanner | Normal paragraph negative lookahead survives in quote continuation; no table interrupt there. |
| `rules.js:block.paragraph.heading` | `rules.go:interrupt` | regex | ATX interruption requires a space. |
| `rules.js:block.paragraph.blockquote` | `rules.go:interrupt` | regex | Up to three spaces before quote marker. |
| `rules.js:block.paragraph.fences` | `tokenizer.go:openingFence`, `tokenizer.go:interrupts` | scanner | Check newline and backtick exclusion instead of info-string lookahead. |
| `rules.js:block.paragraph.list` | `rules.go:interrupt` | regex | Only ordered start 1 or an unordered marker can interrupt. |
| `rules.js:block.paragraph.html` | `rules.go:htmlInterrupt`, `rules.go:blockTag` | regex | Same tag and special opener alternatives; reused for GFM tables and paragraphs. |
| `rules.js:block.normal` | — | not-ported | Spread snapshot; no separate normal-mode selector. |
| `rules.js:block.gfm.table` | `tokenizer.go:table`, `tokenizer.go:interrupts`, `helpers.go:throughLine` | scanner | Replace row-start negative lookahead with interruption and indentation checks. Shares paragraph substitutions above. |
| `rules.js:block.gfm.table.header` | `tokenizer.go:tableHeader` | scanner | Trim leading spaces and require a pipe after the first byte. |
| `rules.js:block.gfm.table.align` | `rules.go:tableAlign` | regex-adapted | Anchor the alignment fragment to its own line. |
| `rules.js:block.gfm.table.code` | `helpers.go:indent`, `tokenizer.go:table` | scanner | Stop at four spaces instead of embedding code in the negative lookahead. |
| `rules.js:block.gfm.paragraph` | `tokenizer.go:paragraph`, `tokenizer.go:tableHeader` | scanner | Add a table-header check to normal negative-lookahead replacements; setext checked first. |
| `rules.js:block.pedantic.html` | — | not-ported | Pedantic paired-tag backreference and loose HTML are disabled. |
| `rules.js:block.pedantic.html.tag` | — | not-ported | Pedantic inline-tag exclusions and email lookaheads only. |
| `rules.js:block.pedantic.def` | — | not-ported | No loose pedantic definitions. |
| `rules.js:block.pedantic.heading` | — | not-ported | No space-free pedantic headings. |
| `rules.js:block.pedantic.fences` | — | not-ported | Pedantic noop; GFM supports fences. |
| `rules.js:block.pedantic.lheading` | — | not-ported | No single-line-only pedantic setext path. |
| `rules.js:block.pedantic.paragraph` | — | not-ported | Pedantic interruption set disabled. |
| `rules.js:block.pedantic.paragraph.heading` | — | not-ported | Loose ATX interruption only used in pedantic mode. |

## Inline grammar

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `rules.js:inline.escape` | `rules.go:escapes`, `inline.go:inlineToken` | regex-adapted | Compact ASCII punctuation ranges; test only the first two bytes instead of anchoring. |
| `rules.js:inline.autolink` | `rules.go:autoLink`, `inline.go:inlineToken` | regex-adapted | Inline scheme and email; distinguish mail by absence of colon rather than capture. |
| `rules.js:inline.url` | — | not-ported | Normal noop replaced by GFM bare URLs. |
| `rules.js:inline.tag` | `rules.go:htmlTag`, `inline.go:tag` | regex-adapted | Factor out anchor; use dotall for declarations, instructions and CDATA; scan comments separately. |
| `rules.js:inline.link` | `rules.go:direct`, `link.go:directLink`, `helpers.go:byteOffset` | regex-adapted | For unmatched closing parentheses, count UTF-16 units from the opening parenthesis as marked does. |
| `rules.js:inline.reflink` | `rules.go:reference`, `link.go:link` | regex-adapted | Merge explicit and shortcut forms; a whitespace-only second label falls back to a shortcut. |
| `rules.js:inline.nolink` | `rules.go:reference` | regex-adapted | Use shared nested label and optional reference suffix rather than separate shortcut regex. |
| `rules.js:inline.reflinkSearch` | `inline.go:maskEmphasis`, `rules.go:refSearch` | scanner | Mask known reference spans before scanning for emphasis. |
| `rules.js:inline.emStrong.lDelim` | `inline.go:emphasis`, `helpers.go:run`, `inline.go:white` | scanner | Count opener and classify neighbors; Unicode letter/number test for preceding rune replaces JS property test. |
| `rules.js:inline.emStrong.rDelimAst` | `inline.go:flank`, `inline.go:emphasis`, `rules.go:orphanStar` | scanner | Anchor the orphan-star check at the opener end. Treat escaped punctuation on the left as text; allow intraword stars. |
| `rules.js:inline.emStrong.rDelimUnd` | `inline.go:flank`, `inline.go:emphasis`, `rules.go:orphanUnder` | scanner | Anchor the orphan-underscore check at the opener end. Use the literal neighbor for openers before words; reject intraword underscores. |
| `rules.js:inline.code` | `inline.go:codeSpan`, `helpers.go:run` | scanner | Compare entire backtick run lengths instead of backreference and negative backtick lookahead. |
| `rules.js:inline.br` | `rules.go:lineBreak`, `inline.go:inlineToken` | scanner | Match two spaces or backslash plus newline; trimmed remainder replaces negative trailing-whitespace lookahead. |
| `rules.js:inline.del` | — | not-ported | Normal noop replaced by GFM strikethrough. |
| `rules.js:inline.text` | — | not-ported | No non-GFM text mode; GFM adds tildes and URL stops. |
| `rules.js:inline.punctuation` | `inline.go:punct`, `inline.go:emphasis` | scanner | Check whitespace and punctuation on the previous rune instead of anchored character class. |
| `rules.js:inline._punctuation` | `inline.go:punct` | scanner | Literal ASCII membership excluding both emphasis markers. |
| `rules.js:inline.blockSkip` | `rules.go:skip`, `inline.go:maskEmphasis` | regex-adapted | Globally mask link-like spans, code and angle brackets while preserving byte positions. |
| `rules.js:inline.escapedEmSt` | `rules.go:escapedMarkers`, `inline.go:maskEmphasis`, `helpers.go:escaped`, `inline.go:flank` | scanner | Mask escaped delimiters after odd backslash runs. Inspect escapes when classifying neighbors. |
| `rules.js:inline._comment` | `helpers.go:commentStart`, `inline.go:tag` | scanner | Same opener exclusion as block comment, but require closing delimiter. |
| `rules.js:inline._escapes` | `rules.go:escapes`, `helpers.go:unescape` | regex-adapted | ASCII ranges replace enumerated punctuation; global replacement for destinations and fence info. |
| `rules.js:inline._scheme` | `rules.go:autoLink` | regex | Same 2–32 character scheme fragment. |
| `rules.js:inline._email` | `rules.go:autoLink` | regex-adapted | Require alphanumeric label edges and at most 63 characters per domain label; the closing angle provides the final boundary. |
| `rules.js:inline._attribute` | `rules.go:htmlTag` | regex-adapted | Factor common assignment whitespace outside the three value alternatives. |
| `rules.js:inline._label` | `rules.go:label` | regex-adapted | Greedy rather than lazy repetition, with outer capture shared by both link rules. |
| `rules.js:inline._href` | `rules.go:direct` | regex-adapted | Exclude Unicode separator categories in addition to RE2 whitespace in bare destinations. |
| `rules.js:inline._title` | `rules.go:direct` | regex-adapted | Backslash optionally consumes the closing quote or parenthesis. |
| `rules.js:inline.normal` | — | not-ported | Spread snapshot, not a selectable grammar. |
| `rules.js:inline.pedantic.strong.start` | — | not-ported | Pedantic strong opener; GFM uses delimiter runs. |
| `rules.js:inline.pedantic.strong.middle` | — | not-ported | Pedantic strong body lookarounds disabled. |
| `rules.js:inline.pedantic.strong.endAst` | — | not-ported | Pedantic double-star closer disabled. |
| `rules.js:inline.pedantic.strong.endUnd` | — | not-ported | Pedantic double-underscore closer disabled. |
| `rules.js:inline.pedantic.em.start` | — | not-ported | Pedantic emphasis opener disabled. |
| `rules.js:inline.pedantic.em.middle` | — | not-ported | Pedantic emphasis body lookarounds disabled. |
| `rules.js:inline.pedantic.em.endAst` | — | not-ported | Pedantic star closer disabled. |
| `rules.js:inline.pedantic.em.endUnd` | — | not-ported | Pedantic underscore closer disabled. |
| `rules.js:inline.pedantic.link` | — | not-ported | No pedantic free-form destination. |
| `rules.js:inline.pedantic.reflink` | — | not-ported | No pedantic whitespace between labels. |
| `rules.js:inline.gfm.escape` | `rules.go:escapes` | regex-adapted | Compact ranges already cover tilde and pipe. |
| `rules.js:inline.gfm._extended_email` | `rules.go:email`, `link.go:bareLink` | regex-adapted | Capture just the address, matching the right boundary outside the capture so shorter suffixes remain possible. |
| `rules.js:inline.gfm.url` | `rules.go:urlStart`, `rules.go:email`, `link.go:bareLink` | regex-adapted | Separate mail branch; simplify host to first character and tail, excluding Unicode separators. |
| `rules.js:inline.gfm._backpedal` | `link.go:bareLink`, `rules.go:trailingEntity` | scanner | Protect complete parenthesized spans and repeatedly trim trailing entities, punctuation and unmatched delimiters. |
| `rules.js:inline.gfm.del` | `inline.go:strike`, `helpers.go:run` | scanner | Match equal one- or two-tilde runs and check inner whitespace instead of backreference and lookaheads. |
| `rules.js:inline.gfm.text` | `lexer.go:inline`, `rules.go:textStop` | scanner | Consume first rune or marker run then search for stops instead of nested lookaheads; both modes stop before newlines. |
| `rules.js:inline.breaks.br` | `rules.go:hardBreak`, `inline.go:inlineToken` | scanner | Allow zero spaces; reject whitespace-only tail explicitly instead of negative lookahead. |
| `rules.js:inline.breaks.text` | `rules.go:textStop`, `lexer.go:inline` | scanner | Search for spaces followed by newline instead of lookahead; break rule decides whether to consume. |

## Tokenizer

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `Tokenizer.js:outputLink` | `link.go:link`, `link.go:dest`, `link.go:destination` | scanner | Prepare title, escape image text or recursively parse link label with nested bare links disabled. |
| `Tokenizer.js:indentCodeCompensation` | `tokenizer.go:fenced` | scanner | Remove opener indentation where the body line has enough leading spaces. |
| `Tokenizer.js:constructor` | `parser.go:Parse`, `parser.go:parser` | scanner | Tokenizer state lives on the per-document parser. |
| `Tokenizer.js:space` | `tokenizer.go:nextBlock`, `rules.go:space` | scanner | Emit whitespace before other blocks. |
| `Tokenizer.js:code` | `tokenizer.go:nextBlock`, `rules.go:dedent` | scanner | Remove indentation and trailing newlines. |
| `Tokenizer.js:fences` | `tokenizer.go:openingFence`, `tokenizer.go:fenced`, `helpers.go:unescape` | scanner | Extract language info and content using the fence scanner above. |
| `Tokenizer.js:heading` | `tokenizer.go:nextBlock` | scanner | Strip optional trailing hash sequence only after whitespace or for an empty title. |
| `Tokenizer.js:hr` | `tokenizer.go:nextBlock`, `helpers.go:throughBreaks` | scanner | Consume the line and following breaks. |
| `Tokenizer.js:blockquote` | `tokenizer.go:blockquote` | scanner | Strip markers, then recursively tokenize the body. |
| `Tokenizer.js:list` | `list.go:list`, `list.go:listItem`, `list.go:listBoundary`, `list.go:TaskMarker`, `helpers.go:byteOffset` | scanner | Slice continuations by UTF-16 width; scan marker family, loose items and GFM tasks. List rule boundaries use spaces, not tabs. |
| `Tokenizer.js:html` | `tokenizer.go:htmlBlock`, `tokenizer.go:nextBlock` | scanner | Emit raw HTML without the deprecated sanitizer. |
| `Tokenizer.js:def` | `tokenizer.go:nextBlock`, `link.go:define`, `link.go:refKey` | scanner | Normalize reference keys; first definition wins. |
| `Tokenizer.js:table` | `tokenizer.go:table`, `renderer.go:renderTable` | scanner | Check column count at lex time; parse alignments and pad rows at render time. |
| `Tokenizer.js:lheading` | `tokenizer.go:paragraph` | scanner | Multiline setext scan precedes ordinary paragraph completion. |
| `Tokenizer.js:paragraph` | `tokenizer.go:paragraph` | scanner | Advance until an interruption or blank line. |
| `Tokenizer.js:text` | `tokenizer.go:paragraph`, `lexer.go:mergeBlock` | scanner | Fall back to a text line and merge adjacent text. |
| `Tokenizer.js:escape` | `inline.go:inlineToken` | scanner | Consume escaped punctuation and escape HTML. |
| `Tokenizer.js:tag` | `inline.go:tag`, `inline.go:InlineSpan` | scanner | Track anchor and raw-text state; the source scanner also recognizes tags. |
| `Tokenizer.js:link` | `link.go:directLink`, `link.go:link`, `inline.go:InlineSpan` | scanner | Correct escaped or unmatched closing delimiters; expose raw destination offset to source walkers. |
| `Tokenizer.js:reflink` | `link.go:link`, `link.go:refKey` | scanner | Try explicit or shortcut lookup and consume one byte on failure. |
| `Tokenizer.js:emStrong` | `inline.go:emphasis`, `inline.go:flank`, `inline.go:wrapEm` | scanner | Count delimiter runs, defer multiples of three, then render one or two markers. |
| `Tokenizer.js:codespan` | `inline.go:codeSpan` | scanner | Match run lengths, fold newlines and trim one surrounding space unless all spaces. |
| `Tokenizer.js:br` | `inline.go:inlineToken` | scanner | Select normal or breaks rule before testing the remaining text. |
| `Tokenizer.js:del` | `inline.go:strike` | scanner | Recurse into paired tilde content. |
| `Tokenizer.js:autolink` | `inline.go:inlineToken`, `link.go:automatic` | scanner | Angle address or scheme; mail uses numeric entities. |
| `Tokenizer.js:url` | `link.go:bareLink`, `link.go:automatic` | scanner | Backpedal punctuation, add protocol to www or mailto to email. |
| `Tokenizer.js:inlineText` | `lexer.go:inline`, `helpers.go:escape` | scanner | Consume text between stops; respect raw-text state. |

## Lexer

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `Lexer.js:smartypants` | — | not-ported | Typography substitution is disabled. |
| `Lexer.js:mangle` | `link.go:automatic` | scanner | Deterministic decimal entities replace random decimal/hex selection. |
| `Lexer.js:constructor` | `parser.go:Parse`, `parser.go:Options` | scanner | Allocate reference and slug maps, use fixed GFM with optional breaks. |
| `Lexer.js:static.rules` | — | not-ported | No runtime JS grammar registry; Go rules are package declarations. |
| `Lexer.js:static.lex` | `lexer.go:WalkBlocks`, `lexer.go:blocks` | scanner | Block visitor rather than public token array; inline parsing is deferred. |
| `Lexer.js:static.lexInline` | — | not-ported | No standalone inline lexing entry point. |
| `Lexer.js:lex` | `lexer.go:normalize`, `lexer.go:blocks`, `parser.go:Parse` | scanner | Normalize CRLF and CR, then build blocks before rendering. |
| `Lexer.js:blockTokens` | `lexer.go:blocks`, `lexer.go:mergeBlock`, `lexer.go:block`, `lexer.go:spend` | scanner | Dispatch, track source rows, coalesce text and collect definitions; Go additionally bounds resource use. |
| `Lexer.js:inline` | `parser.go:render` | scanner | Deferred block text replaces the inline queue so later definitions are visible. |
| `Lexer.js:inlineTokens` | `lexer.go:inline`, `inline.go:inlineToken`, `inline.go:maskEmphasis` | scanner | Render tokens as consumed, advancing the masked source in parallel. |

## Parser

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `Parser.js:constructor` | `parser.go:Parse` | scanner | Set renderer defaults and create a document-local slugger map. |
| `Parser.js:static.parse` | `parser.go:Parse` | scanner | Combined source-to-HTML entry point, not a public token parser. |
| `Parser.js:static.parseInline` | — | not-ported | No standalone inline parser API. |
| `Parser.js:parse` | `parser.go:render`, `renderer.go:renderList`, `renderer.go:renderTable` | scanner | Dispatch blocks; lists decide tight versus loose task placement. |
| `Parser.js:parseInline` | `lexer.go:inline`, `inline.go:inlineToken` | scanner | Inline dispatch renders immediately; heading text is derived from rendered output. |

## Renderer

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `Renderer.js:constructor` | `parser.go:Parse`, `parser.go:Options` | scanner | Install default callbacks for omitted overrides. |
| `Renderer.js:code` | `parser.go:render`, `helpers.go:Escape` | scanner | Use first info word and language prefix; normalize final newline. No highlighting callback. |
| `Renderer.js:blockquote` | `parser.go:render` | scanner | Wrap recursively rendered blocks. |
| `Renderer.js:html` | `parser.go:Parse`, `parser.go:render`, `inline.go:inlineToken` | scanner | Identity callback by default for both block and inline HTML. |
| `Renderer.js:heading` | `renderer.go:renderHeading`, `parser.go:render` | scanner | Emit heading ID with no prefix by default. |
| `Renderer.js:hr` | `parser.go:render` | scanner | HTML, not XHTML. |
| `Renderer.js:list` | `renderer.go:renderList` | scanner | Select ordered or unordered and omit start when one. |
| `Renderer.js:listitem` | `renderer.go:renderItem` | scanner | Default list item wrapper. |
| `Renderer.js:checkbox` | `renderer.go:checkbox` | scanner | Default disabled checkbox with optional checked attribute. |
| `Renderer.js:paragraph` | `parser.go:render` | scanner | Wrap top-level and loose-list text. |
| `Renderer.js:table` | `renderer.go:renderTable` | scanner | Emit tbody only for nonempty body. |
| `Renderer.js:tablerow` | `renderer.go:renderTable` | scanner | Write tr boundaries in the row loop. |
| `Renderer.js:tablecell` | `renderer.go:renderTable` | scanner | Select header/data tag and optional alignment. |
| `Renderer.js:strong` | `inline.go:wrapEm` | scanner | Double-marker branch. |
| `Renderer.js:em` | `inline.go:wrapEm` | scanner | Single-marker branch. |
| `Renderer.js:codespan` | `inline.go:codeSpan` | scanner | Escape and wrap in code. |
| `Renderer.js:br` | `inline.go:inlineToken` | scanner | Emit HTML line break. |
| `Renderer.js:del` | `inline.go:strike` | scanner | Wrap recursively rendered body. |
| `Renderer.js:link` | `link.go:link`, `link.go:automatic` | scanner | Emit encoded destination, optional title and body. |
| `Renderer.js:image` | `link.go:link` | scanner | Emit encoded source and escaped alt text. |
| `Renderer.js:text` | `lexer.go:inline` | scanner | Append inline text directly. |

## TextRenderer

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `TextRenderer.js:strong` | `slugger.go:slug`, `slugger.go:headingWrapper`, `slugger.go:headingTag` | scanner | Strip rendered wrappers before entity decoding and trimming. |
| `TextRenderer.js:em` | `slugger.go:slug` | scanner | Strip emphasis wrapper. |
| `TextRenderer.js:codespan` | `slugger.go:slug` | scanner | Strip code wrapper. |
| `TextRenderer.js:del` | `slugger.go:slug` | scanner | Strip deletion wrapper. |
| `TextRenderer.js:html` | `slugger.go:slug` | scanner | Raw tags go through the same slug cleanup as generated tags. |
| `TextRenderer.js:text` | `slugger.go:slug` | scanner | Use rendered body as text input; not a separate token pass. |
| `TextRenderer.js:link` | `slugger.go:slug` | scanner | Keep visible label after removing tags. |
| `TextRenderer.js:image` | `slugger.go:headingImage`, `slugger.go:slug` | scanner | Substitute alt text for matching rendered images before removing tags. |
| `TextRenderer.js:br` | `slugger.go:slug` | scanner | Strip break tag without inserting whitespace. |

## Slugger

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `Slugger.js:constructor` | `parser.go:Parse` | scanner | Create a fresh seen map per document. |
| `Slugger.js:serialize` | `slugger.go:slug`, `slugger.go:serialize`, `slugger.go:headingPunctuation` | scanner | Lowercase, trim and remove tags and punctuation; default callback replaces whitespace with hyphens. |
| `Slugger.js:getNextSafeSlug` | `slugger.go:slug` | scanner | Probe numeric suffixes until unused; no dry-run option. |
| `Slugger.js:slug` | `slugger.go:slug` | scanner | Apply serialization callback before reserving the ID. |

## helpers

| Marked item | Go location | Kind | Note |
|---|---|---|---|
| `helpers.js:getEscapeReplacement` | `rules.go:encoder` | scanner | Fixed replacement pairs instead of a JS object lookup. |
| `helpers.js:escape` | `helpers.go:Escape`, `helpers.go:escape`, `rules.go:entities` | scanner | Encode all special characters or preserve recognized entities by matching them positively instead of ampersand negative lookahead. |
| `helpers.js:unescape` | `slugger.go:slug`, `slugger.go:headingEntity` | scanner | Decode numeric entities and colon for heading text; Go unescape instead removes Markdown backslashes. |
| `helpers.js:edit` | — | not-ported | Patterns composed statically; no regex template engine. |
| `helpers.js:edit.replace` | — | not-ported | Static fragments do not need runtime caret stripping and substitution. |
| `helpers.js:edit.getRegex` | — | not-ported | Compile package-level expressions directly. |
| `helpers.js:cleanUrl` | `helpers.go:uri` | scanner | Encode bytes while preserving percent signs. No base URL or deprecated sanitizer. |
| `helpers.js:resolveUrl` | — | not-ported | No base URL option. |
| `helpers.js:noopTest.exec` | — | not-ported | Disabled rules have no dispatch path rather than a dummy regex object. |
| `helpers.js:splitCells` | `helpers.go:cells`, `helpers.go:escaped`, `renderer.go:trimCells`, `renderer.go:renderTable` | scanner | Split at pipes after even backslash runs, trim empty edges; row callback truncates before padding. |
| `helpers.js:rtrim` | `tokenizer.go:nextBlock`, `helpers.go:escaped` | scanner | Trim trailing hashes/newlines or count backslashes; inverted base URL case unused. |
| `helpers.js:findClosingBracket` | `helpers.go:unbalanced` | scanner | Track parenthesis depth, skipping escaped characters. |
| `helpers.js:checkSanitizeDeprecation` | — | not-ported | No deprecated sanitize option or console warning. |
| `helpers.js:repeatString` | `inline.go:maskEmphasis` | scanner | Use strings.Repeat to fill masked spans. |

## Upgrading to a newer marked

1. Run `mise exec -- oracle/upgrade X.Y.Z` and inspect the staged pin, changed case names and HTML diffs. Check upstream changes to grammar, defaults, helpers and licenses. See [the complete workflow](oracle/README.md).
2. Apply the reviewed pin with `mise exec -- oracle/upgrade X.Y.Z --apply`. Update the Go port and affected rows together. Add rows for new rules and methods. For scanners, check both sides of changed boundaries (delimiter counts, escaping, interruptions and Unicode neighbors).
3. Keep all minimized regressions. Run the live comparisons, byte-for-byte regeneration check and Go gates until conformance is 100%. TestMapping checks declarations and function coverage, not semantic equivalence.
4. Review the notices and update version references including `doc.go` and the distribution blob. Release notes must name the marked version followed.
