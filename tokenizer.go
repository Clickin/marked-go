// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strings"
)

func (p *parser) nextBlock(s string, top bool, row, depth int) (block, int) {
	l := line(s)
	if v := space.FindString(s); v != "" {
		return block{kind: "space", text: v}, len(v)
	}
	if v := indented.FindString(s); v != "" {
		return block{kind: "indent", text: strings.TrimRight(dedent.ReplaceAllString(v, ""), "\n")}, len(v)
	}
	if m := openingFence(l); m != nil {
		return fenced(s, m)
	}
	if m := heading.FindStringSubmatch(l); m != nil {
		text := strings.TrimSpace(l[len(m[0]):])
		trim := strings.TrimRight(text, "#")
		if trim == "" || strings.HasSuffix(trim, " ") {
			text = strings.TrimSpace(trim)
		}
		return block{kind: "heading", text: text, info: m[1]}, throughBreaks(s, len(l))
	}
	if hr.MatchString(l) {
		return block{kind: "hr"}, throughBreaks(s, len(l))
	}
	if quote.MatchString(l) {
		return p.blockquote(s, row, depth)
	}
	if m := bullet.FindStringSubmatch(l); m != nil && len(m[2]) != 1 {
		return p.list(s, m[1], row, depth)
	}
	if n := htmlBlock(s); n > 0 {
		return block{kind: "html", text: s[:n]}, n
	}
	if m := definition.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
		return block{kind: "def", info: m[2]}, len(m[0])
	}
	if b, n := table(s); n > 0 {
		return b, n
	}
	return p.paragraph(s, top)
}

func openingFence(s string) []string {
	m := fence.FindStringSubmatch(s)
	if m != nil && m[1][0] == '`' && strings.Contains(m[2], "`") {
		return nil
	}
	return m
}
func fenced(s string, m []string) (block, int) {
	b := block{kind: "code", info: unescape(strings.TrimSpace(m[2]))}
	start := throughLine(s)
	end := start
	for end < len(s) {
		l := line(s[end:])
		tail, ok := strings.CutPrefix(strings.TrimLeft(l, " "), m[1])
		if ok && indent(l) <= 3 && strings.Trim(strings.TrimLeft(tail, "`~"), " ") == "" {
			break
		}
		end += throughLine(s[end:])
	}
	b.text = strings.TrimSuffix(s[start:end], "\n")
	if n := indent(s); n > 0 && m[1][0] == '`' {
		lines := strings.Split(b.text, "\n")
		for i, l := range lines {
			if indent(l) >= n {
				lines[i] = l[n:]
			}
		}
		b.text = strings.Join(lines, "\n")
	}
	return b, end + len(line(s[end:]))
}
func interrupts(s string) bool {
	l := line(s)
	return (len(l) < len(s) && strings.Trim(l, " ") == "") || hr.MatchString(l) || interrupt.MatchString(l) || htmlInterrupt.MatchString(s) || (len(l) < len(s) && openingFence(l) != nil)
}
func (p *parser) paragraph(s string, top bool) (block, int) {
	end := len(line(s))
	n := end
	// marked tests a multiline setext heading before paragraph interrupts.
	for n < len(s) {
		rest := s[n+1:]
		l := line(rest)
		p.spend(len(l) + 1)
		if l == "" {
			break
		}
		if m := setext.FindStringSubmatch(l); m != nil {
			level := "#"
			if m[1][0] == '-' {
				level = "##"
			}
			return block{kind: "heading", info: level, text: s[:n]}, throughBreaks(s, n+1+len(l))
		}
		if top && end == n && !interrupts(rest) && tableHeader(rest) == "" {
			end += 1 + len(l)
		}
		n += 1 + len(l)
	}
	return block{kind: "text", text: s[:end]}, end
}
func (p *parser) blockquote(s string, row, depth int) (block, int) {
	var body strings.Builder
	n := 0
	for n < len(s) {
		prefix := quote.FindString(s[n:])
		if prefix == "" {
			break
		}
		n += len(prefix)
		nonempty := len(line(s[n:])) > 0 || strings.HasSuffix(prefix, "\t")
		first := true
		for {
			size := throughLine(s[n:])
			part := s[n : n+size]
			if v, ok := strings.CutPrefix(strings.TrimLeft(part, " "), ">"); ok && !first && strings.HasPrefix(part, "    ") {
				part = strings.TrimPrefix(v, " ")
			}
			first = false
			body.WriteString(part)
			n += size
			if !nonempty || n == len(s) || interrupts(s[n:]) {
				break
			}
		}
	}
	return block{kind: "quote", children: p.blocks(body.String(), true, row, depth+1)}, n
}

func htmlBlock(s string) int {
	i := indent(s)
	if i > 3 || !strings.HasPrefix(s[i:], "<") {
		return 0
	}
	v := s[i:]
	var closer string
	whole := false
	switch {
	case htmlSpecial.MatchString(v):
		closer = "</" + strings.ToLower(htmlSpecial.FindStringSubmatch(v)[1]) + ">"
		whole = true
	case commentStart(v):
		closer = "-->"
		whole = true
	case strings.HasPrefix(v, "<?"):
		closer = "?>"
	case strings.HasPrefix(v, "<![CDATA["):
		closer = "]]>"
	case declaration.MatchString(v):
		closer = ">"
	default:
		start := i + len(htmlStart.FindString(v))
		if start == i && (htmlExcluded.MatchString(v) || !htmlStandalone.MatchString(v)) {
			return 0
		}
		if m := htmlEnd.FindStringIndex(s[start:]); m != nil {
			return start + m[1]
		}
		return len(s)
	}
	from := 0
	if closer == "-->" {
		from = 4
	}
	j := strings.Index(v[from:], closer)
	if strings.HasPrefix(closer, "</") {
		j = indexFold(v, closer)
	}
	if j < 0 {
		return len(s)
	}
	n := i + from + j + len(closer)
	if whole {
		n += len(line(s[n:]))
	}
	return throughBreaks(s, n)
}
func tableHeader(s string) string {
	header, rest, ok := strings.Cut(s, "\n")
	header = strings.TrimLeft(header, " ")
	if !ok || len(header) < 2 || !strings.Contains(header[1:], "|") {
		return ""
	}
	if a := tableAlign.FindStringSubmatch(line(rest)); a != nil {
		return a[1]
	}
	return ""
}
func table(s string) (block, int) {
	align := tableHeader(s)
	if align == "" {
		return block{}, 0
	}
	header := cells(line(s))
	if len(header) != strings.Count(align, "|")+1 {
		return block{}, 0
	}
	b := block{kind: "table", info: align, rows: [][]string{header}}
	n := throughLine(s)
	n += throughLine(s[n:])
	for n < len(s) && !interrupts(s[n:]) && indent(s[n:]) < 4 {
		if strings.Trim(line(s[n:]), " \t") != "" {
			b.rows = append(b.rows, cells(line(s[n:])))
		}
		n += throughLine(s[n:])
	}
	return b, throughBreaks(s, n)
}
