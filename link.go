// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strconv"
	"strings"
	"unicode/utf16"
)

type destination struct{ href, title string }

func refKey(v string) string { return strings.ToLower(blanks.ReplaceAllString(v, " ")) }
func dest(href, title string) destination {
	if strings.HasPrefix(href, "<") && strings.HasSuffix(href, ">") {
		href = href[1 : len(href)-1]
	}
	if title != "" {
		title = title[1 : len(title)-1]
	}
	return destination{unescape(href), escape(unescape(title))}
}
func (p *parser) define(raw string) {
	m := definition.FindStringSubmatch(raw)
	key := refKey(m[1])
	if _, ok := p.refs[key]; !ok {
		p.refs[key] = dest(m[2], m[3])
	}
}
func directLink(s string) ([]string, int) {
	idx := direct.FindStringSubmatchIndex(s)
	if idx == nil {
		return nil, -1
	}
	m := []string{s[:idx[1]], s[idx[2]:idx[3]], s[idx[4]:idx[5]], ""}
	if idx[6] >= 0 {
		m[3] = s[idx[6]:idx[7]]
	}
	href := m[2]
	if strings.HasPrefix(href, "<") {
		if !strings.HasSuffix(href, ">") || escaped(href, len(href)-1) {
			return nil, -1
		}
	} else if i := unbalanced(href); i >= 0 {
		// Marked counts from the opening parenthesis, ignoring leading
		// whitespace in the destination when computing the consumed length.
		start := idx[3] + 2
		units := 0
		for _, r := range href[:i+1] {
			units += utf16.RuneLen(r)
		}
		m[0] = strings.TrimRight(s[:start+byteOffset(s[start:], units)], " \t\n\r")
		m[2] = href[:i]
		m[3] = ""
	}
	return m, idx[4]
}

func (p *parser) link(s string, depth int) (string, int) {
	m, pos := directLink(s)
	var d destination
	if pos >= 0 {
		d = dest(m[2], m[3])
	} else {
		m = reference.FindStringSubmatch(s)
		if m == nil {
			return "", 0
		}
		name := m[2]
		if name != "" && strings.TrimSpace(name) == "" {
			m[0] = m[0][:len(m[0])-len(name)-2]
			name = ""
		}
		if name == "" {
			name = m[1]
		}
		var ok bool
		d, ok = p.refs[refKey(name)]
		if !ok {
			return s[:1], 1
		}
	}
	text := brackets.Replace(m[1])
	title := ""
	if d.title != "" {
		title = ` title="` + d.title + `"`
	}
	if s[0] == '!' {
		return `<img src="` + uri(d.href) + `" alt="` + escape(text) + `"` + title + `>`, len(m[0])
	}
	p.inLink = true
	body := p.inline(text, depth+1)
	p.inLink = false
	return `<a href="` + uri(d.href) + `"` + title + `>` + body + `</a>`, len(m[0])
}
func automatic(s string, mail, angle bool) string {
	text := escape(s)
	href := s
	switch {
	case mail:
		// Marked chooses decimal or hex randomly for each byte. Decimal is stable.
		var b strings.Builder
		for _, r := range s {
			b.WriteString("&#" + strconv.Itoa(int(r)) + ";")
		}
		text = b.String()
		href = "mailto:" + text
	case angle:
		href = text
	case strings.HasPrefix(s, "www."):
		href = "http://" + s
	}
	return `<a href="` + uri(href) + `">` + text + `</a>`
}
func bareLink(s string) (string, int) {
	if v := urlStart.FindString(s); v != "" {
		// GFM treats each parenthesized span as a unit, even after a backslash.
		tail := 0
		for i := 0; i < len(v); i++ {
			if v[i] != '(' {
				continue
			}
			paren := strings.IndexByte(v[i:], ')')
			if paren < 0 {
				v = v[:i]
				break
			}
			i += paren
			tail = i + 1
		}
		for {
			end := len(v)
			v = trailingEntity.ReplaceAllString(v, "")
			v = v[:tail+len(strings.TrimRight(v[tail:], "?!.,:;*_'\"~)"))]
			if end == len(v) {
				break
			}
		}
		return automatic(v, false, false), len(v)
	}
	// Capture the address separately from the byte testing the right boundary.
	if m := email.FindStringSubmatch(s); m != nil {
		return automatic(m[1], true, false), len(m[1])
	}
	return "", 0
}
