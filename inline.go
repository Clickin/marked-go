// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func (p *parser) inlineToken(s, masked string, prev rune, depth int) (string, int) {
	switch s[0] {
	case '\\', ' ', '\n':
		if v := escapes.FindStringIndex(s[:min(2, len(s))]); v != nil {
			return escape(s[1:2]), 2
		}
		rule := lineBreak
		if p.opts.Breaks {
			rule = hardBreak
		}
		if br := rule.FindString(s); br != "" && strings.TrimSpace(s[len(br):]) != "" {
			return "<br>", len(br)
		}
	case '<':
		if tag := p.tag(s); tag != "" {
			return p.opts.HTML(tag), len(tag)
		}
		if m := autoLink.FindStringSubmatch(s); m != nil {
			return automatic(m[1], !strings.Contains(m[1], ":"), true), len(m[0])
		}
	case '[', '!':
		if v, n := p.link(s, depth); n > 0 {
			return v, n
		}
	case '_', '*':
		if v, n := p.emphasis(s, masked, prev, depth); n > 0 {
			return v, n
		}
	case '`':
		return codeSpan(s)
	case '~':
		return p.strike(s, depth)
	}
	if !p.inLink {
		return bareLink(s)
	}
	return "", 0
}
func (p *parser) tag(s string) string {
	if commentStart(s) {
		if i := strings.Index(s[4:], "-->"); i >= 0 {
			return s[:i+7]
		}
	}
	tag := htmlTag.FindString(s)
	lower := strings.ToLower(tag)
	switch {
	case strings.HasPrefix(lower, "<a "):
		p.inLink = true
	case lower == "</a>":
		p.inLink = false
	case rawTag.MatchString(tag):
		p.inRaw = tag[1] != '/'
	}
	return tag
}
func codeSpan(s string) (string, int) {
	n := run(s)
	for i := n; i < len(s); {
		j := strings.IndexByte(s[i:], '`')
		if j < 0 {
			break
		}
		i += j
		k := run(s[i:])
		if k != n {
			i += k
			continue
		}
		text := strings.ReplaceAll(s[n:i], "\n", " ")
		if strings.Trim(text, " ") != "" && text[0] == ' ' && text[len(text)-1] == ' ' {
			text = text[1 : len(text)-1]
		}
		return "<code>" + Escape(text) + "</code>", i + n
	}
	return "", 0
}
func (p *parser) strike(s string, depth int) (string, int) {
	n := run(s)
	if n > 2 || n == len(s) || white(s[n:]) {
		return "", 0
	}
	for i := n; i < len(s); {
		j := strings.IndexByte(s[i:], '~')
		if j < 0 {
			break
		}
		i += j
		k := run(s[i:])
		r, _ := utf8.DecodeLastRuneInString(s[:i])
		if k == n && !unicode.IsSpace(r) {
			return "<del>" + p.inline(s[n:i], depth+1) + "</del>", i + n
		}
		i += k
	}
	return "", 0
}
func white(s string) bool { r, _ := utf8.DecodeRuneInString(s); return unicode.IsSpace(r) }
func punct(r rune) bool   { return r < 128 && strings.ContainsRune("!\"#$%&'()+-.,/:;<=>?@[]`^{|}~", r) }

// Marked masks whole inline sources before tokenization, even when a
// link-like span later fails to parse. Keep byte offsets into s unchanged.
func (p *parser) maskEmphasis(s string) string {
	if !strings.ContainsAny(s, "*_") {
		return s
	}
	mask := func(v string) string { return "[" + strings.Repeat("a", len(v)-2) + "]" }
	if len(p.refs) > 0 {
		s = refSearch.ReplaceAllStringFunc(s, func(v string) string {
			if _, ok := p.refs[v[strings.LastIndexByte(v, '[')+1:len(v)-1]]; ok {
				return mask(v)
			}
			return v
		})
	}
	s = skip.ReplaceAllStringFunc(s, mask)
	return escapedMarkers.ReplaceAllStringFunc(s, func(v string) string {
		if len(v)%2 == 0 {
			return v[:len(v)-2] + "++"
		}
		return v
	})
}

// Delimiter runs replace marked's left/right lookarounds. Count nested
// openers and defer ambiguous multiples of three (CommonMark rules 9–10).
func (p *parser) emphasis(s, masked string, prev rune, depth int) (string, int) {
	n := run(s)
	p.spend(n)
	if n == len(s) || white(s[n:]) {
		return s[:n], n
	}
	next, _ := utf8.DecodeRuneInString(s[n:])
	other := rune('*')
	if s[0] == '*' {
		other = '_'
	}
	if s[0] == '_' && (unicode.IsLetter(prev) || unicode.IsNumber(prev)) {
		return "", 0
	}
	if (punct(next) || next == other) && prev != 0 && !unicode.IsSpace(prev) && !punct(prev) {
		return "", 0
	}
	// Only the first opposite strong span can mask an orphan delimiter.
	orphan := orphanStar
	if other == '*' {
		orphan = orphanUnder
	}
	total, mid := n, 0
	for i := n + len(orphan.FindString(masked[n:])); i < len(s); {
		p.spend(1)
		if masked[i] != s[0] {
			i++
			continue
		}
		k := run(masked[i:])
		open, closer := flank(masked, i, k, other)
		switch {
		case open && !closer:
			total += k
		case open && n%3 != 0 && (n+k)%3 == 0:
			mid += k
		case closer:
			total -= k
			if total <= 0 {
				return p.wrapEm(s, n, i, min(k, k+total+mid), depth)
			}
		}
		i += k
	}
	return "", 0
}
func flank(s string, i, k int, other rune) (bool, bool) {
	a, _ := utf8.DecodeLastRuneInString(s[:i])
	var b rune
	if i+k < len(s) {
		b, _ = utf8.DecodeRuneInString(s[i+k:])
	}
	left, right := unicode.IsSpace(a), b == 0 || unicode.IsSpace(b)
	lp, rp := punct(a) || a == other, punct(b) || b == other
	// An escape pair counts as text for closers and intraword stars.
	// Underscores before a word can only open, using the literal neighbor.
	if (right || rp || other == '_') && a != '\n' && escaped(s, i-1) {
		left, lp = false, false
	}
	if other == '*' && !left && !right && !lp && !rp {
		return false, false
	}
	return !right && (!rp || left || lp), !left && (!lp || right || rp)
}
func (p *parser) wrapEm(s string, n, i, k, depth int) (string, int) {
	tag, size := "em", 1
	if min(n, k)%2 == 0 {
		tag, size = "strong", 2
	}
	return "<" + tag + ">" + p.inline(s[size:i+k-size], depth+1) + "</" + tag + ">", i + k
}

// InlineSpan matches a code span, HTML tag or direct link at the start of s.
// It returns the consumed byte count and the raw destination's byte offset
// (-1 for non-links).
func InlineSpan(s string) (size, offset int, href string) {
	if s == "" {
		return 0, -1, ""
	}
	switch s[0] {
	case '`':
		_, n := codeSpan(s)
		return n, -1, ""
	case '<':
		var p parser
		return len(p.tag(s)), -1, ""
	case '[':
		if m, pos := directLink(s); pos >= 0 {
			return len(m[0]), pos, m[2]
		}
	}
	return 0, -1, ""
}
