// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strings"
	"unicode/utf8"
)

// Block lexing precedes inline parsing so references may point forward.
type block struct {
	kind, text, info string
	children         []block
	rows             [][]string
	task             byte
	loose            bool
}

func normalize(source string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
}

// WalkBlocks visits normalized tokens in lexer order (children before containers).
// Row is zero-based. Info is the token metadata (for definitions, the href
// including delimiters). Like Parse, WalkBlocks panics on resource limits.
func WalkBlocks(source string, visit func(kind string, row int, raw, info string)) {
	p := parser{refs: make(map[string]destination), visit: visit}
	p.blocks(normalize(source), true, 0, 0)
}

// Bound speculative scans and output amplification (notably short table
// rows padded to a wide header).
func (p *parser) spend(n int) {
	p.budget -= n
	if p.budget < 0 {
		panic("markdown expansion limit")
	}
}

func (p *parser) blocks(s string, top bool, row, depth int) []block {
	if depth == 0 {
		p.budget = (1 << 20) + 64*len(s)
	}
	if depth > 128 {
		panic("markdown nesting")
	}
	s = tabs.ReplaceAllStringFunc(s, func(t string) string { return strings.ReplaceAll(t, "\t", "    ") })
	var out []block
	for len(s) > 0 {
		b, n := p.nextBlock(s, top, row, depth)
		if top && b.kind == "text" {
			b.kind = "paragraph"
		}
		if n == 0 {
			panic("markdown lexer stalled")
		}
		raw := s[:n]
		if p.visit != nil {
			p.visit(b.kind, row, raw, b.info)
		}
		s = s[n:]
		row += strings.Count(raw, "\n")
		if mergeBlock(out, b, raw) {
			continue
		}
		if b.kind == "def" {
			p.define(raw)
			continue
		}
		// A nested list returns marked's lexer to top-level paragraph mode.
		top = top || b.kind == "list"
		out = append(out, b)
	}
	return out
}

func mergeBlock(out []block, b block, raw string) bool {
	if len(out) == 0 {
		return false
	}
	if b.kind == "space" && len(raw) == 1 {
		return true
	}
	last := &out[len(out)-1]
	if last.kind != "text" && last.kind != "paragraph" {
		return false
	}
	switch b.kind {
	case "def":
		b.text = raw
	case "indent", "text":
	default:
		return false
	}
	last.text += "\n" + b.text
	return true
}

func (p *parser) inline(s string, depth int) string {
	if depth > 128 {
		panic("markdown nesting")
	}
	var out strings.Builder
	masked := p.maskEmphasis(s)
	var prev rune
	for len(s) > 0 {
		token, n := p.inlineToken(s, masked, prev, depth)
		if n > 0 {
			prev = 0
		} else {
			_, n = utf8.DecodeRuneInString(s)
			if s[0] == '`' || s[0] == '~' {
				n = len(s) - len(strings.TrimLeft(s, "`~"))
			}
			if m := textStop.FindStringIndex(s[n:]); m != nil {
				n += m[0]
			} else {
				n = len(s)
			}
			token = s[:n]
			if token[n-1] != '_' {
				prev, _ = utf8.DecodeLastRuneInString(token)
			}
			if !p.inRaw || p.opts.EscapeRawText {
				token = escape(token)
			}
		}
		p.spend(len(token))
		out.WriteString(token)
		s = s[n:]
		masked = masked[n:]
	}
	return out.String()
}
