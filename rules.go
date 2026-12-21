// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"regexp"
	"strings"
)

var (
	tabs       = regexp.MustCompile(`(?m)^ *\t+`)
	space      = regexp.MustCompile(`^(?: *(?:\n|$))+`)
	indented   = regexp.MustCompile(`^(?: {4}[^\n]+(?:\n(?: *(?:\n|$))*)?)+`)
	dedent     = regexp.MustCompile(`(?m)^ {1,4}`)
	fence      = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)")
	heading    = regexp.MustCompile(`^ {0,3}(#{1,6})(?:\s|$)`)
	hr         = regexp.MustCompile(`^ {0,3}(?:(?:-[\t ]*){3,}|(?:_[ \t]*){3,}|(?:\*[ \t]*){3,})$`)
	setext     = regexp.MustCompile(`^ {0,3}(=+|-+) *$`)
	quote      = regexp.MustCompile(`^ {0,3}>[ \t]?`)
	interrupt  = regexp.MustCompile(`^ {0,3}(?:#{1,6} |>|(?:[*+-]|1[.)]) )`)
	definition = regexp.MustCompile(`^ {0,3}\[((?:\\.|[^\[\]\\])+)\]: *(?:\n *)?([^<\s]\S*|<.*?>)(?:(?: +(?:\n *)?| *\n *)("(?:\\"?|[^"\\])*"|'[^'\n]*(?:\n[^'\n]+)*\n?'|\([^()]*\)))? *(?:\n+|$)`)
	tableAlign = regexp.MustCompile(`^ {0,3}(?:\| *)?(:?-+:? *(?:\| *:?-+:? *)*)(?:\| *)?$`)
)

const blockTags = `address|article|aside|base|basefont|blockquote|body|caption|center|col|colgroup|dd|details|dialog|dir|div|dl|dt|fieldset|figcaption|figure|footer|form|frame|frameset|h[1-6]|head|header|hr|html|iframe|legend|li|link|main|menu|menuitem|meta|nav|noframes|ol|optgroup|option|p|param|section|source|summary|table|tbody|td|tfoot|th|thead|title|tr|track|ul`
const blockTag = `</?(?:` + blockTags + `)(?: +|\n|/?>)`

var (
	htmlInterrupt  = regexp.MustCompile(`^(?:` + blockTag + `|<(?:script|pre|style|textarea|!--))`)
	htmlStandalone = regexp.MustCompile(`(?i)^(?:<[a-z][\w-]*(?: +[a-zA-Z:_][\w.:-]*(?: *= *(?:"[^"\n]*"|'[^'\n]*'|[^\s"'=<>\x60]+))?)* */?>|</[a-z][\w-]*\s*>)[ \t]*(?:\n|$)`)
	htmlExcluded   = regexp.MustCompile(`(?i)^</?(?:script|pre|style|textarea)`)
	htmlStart      = regexp.MustCompile(`(?i)^` + blockTag)
	htmlSpecial    = regexp.MustCompile(`(?i)^<(script|pre|style|textarea)[\s>]`)
	htmlEnd        = regexp.MustCompile(`(?:\n *)+\n`)
	declaration    = regexp.MustCompile(`^<![a-zA-Z]`)
)

var (
	bullet   = regexp.MustCompile(`^ {0,3}([*+-]|\d{1,9}[.)])([ \t].*|)$`)
	task     = regexp.MustCompile(`^\[[ xX]\] +`)
	blankEnd = regexp.MustCompile(`\n *\n *$`)
)

var (
	encoder   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	entities  = regexp.MustCompile(`&(?:#\d{1,7}|#[xX][a-fA-F0-9]{1,6}|\w+);`)
	escapes   = regexp.MustCompile(`\\([!-/:-@\[-` + "`" + `{-~])`)
	htmlTag   = regexp.MustCompile(`^(?:</[a-zA-Z][\w:-]*\s*>|<[a-zA-Z][\w-]*(?:\s+[a-zA-Z:_][\w.:-]*(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'=<>\x60]+))?)*\s*/?>|(?s:<\?.*?\?>|<![a-zA-Z]+\s.*?>|<!\[CDATA\[.*?\]\]>))`)
	rawTag    = regexp.MustCompile(`(?i)^</?(?:pre|code|kbd|script)(?:\s|>)`)
	textStop  = regexp.MustCompile("[\\\\<!\\[`*~_]| *\n|https?://|ftp://|www\\.|[a-zA-Z0-9.!#$%&'*+/?=_`{|}~-]+@")
	lineBreak = regexp.MustCompile(`^(?: {2,}|\\)\n`)
	hardBreak = regexp.MustCompile(`^(?: *|\\)\n`)
)

var escapedMarkers = regexp.MustCompile(`\\+[*_]`)
var skip = regexp.MustCompile("(?:\\[[^\\]]*\\]\\([^)]*\\)|`[^`]*`|<[^>]*>)")

var orphanStar = regexp.MustCompile(`^(?:[^_*\\]|\\.)*__(?:[^_*\\]|\\.)*\*(?:[^_*\\]|\\.)*__`)
var orphanUnder = regexp.MustCompile(`^(?:[^_*\\]|\\.)*\*\*(?:[^_*\\]|\\.)*_(?:[^_*\\]|\\.)*\*\*`)

const label = `((?:\[(?:\\.|[^\[\]\\])*\]|\\.|\x60[^\x60]*\x60|[^\[\]\\\x60])*)`

var (
	direct         = regexp.MustCompile(`^!?\[` + label + `\]\([\s\p{Z}]*(<(?:\\.|[^\n<>\\])+>|[^\s\p{Z}\x00-\x1f]*)(?:[\s\p{Z}]+("(?:\\"?|[^"\\])*"|'(?:\\'?|[^'\\])*'|\((?:\\\)?|[^)\\])*\)))?[\s\p{Z}]*\)`)
	reference      = regexp.MustCompile(`^!?\[` + label + `\](?:\[((?:\\.|[^\[\]\\])*)\])?`)
	refSearch      = regexp.MustCompile(strings.TrimPrefix(reference.String(), "^"))
	blanks         = regexp.MustCompile(`\s+`)
	brackets       = strings.NewReplacer(`\[`, `[`, `\]`, `]`)
	autoLink       = regexp.MustCompile(`^<([a-zA-Z][a-zA-Z0-9+.\-]{1,31}:[^\s\x00-\x1f<>]*|[a-zA-Z0-9.!#$%&'*+/=?^_\x60{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+)>`)
	urlStart       = regexp.MustCompile(`(?i)^((?:ftp|https?)://|www\.)[a-z0-9-][^\s<\p{Z}]*`)
	email          = regexp.MustCompile(`(?i)^([a-z0-9._+\-]+@[a-z0-9_\-]+(?:\.[a-z0-9_\-]*[a-z0-9])+)(?:[^_-]|$)`)
	trailingEntity = regexp.MustCompile(`&[a-zA-Z0-9]+;$`)
)
