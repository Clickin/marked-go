// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strings"
	"unicode"
)

// TaskMarker returns the GFM checkbox prefix of list item content.
func TaskMarker(text string) string { return task.FindString(text) }

func (p *parser) list(s, marker string, row, depth int) (block, int) {
	b := block{kind: "list", info: marker}
	n := 0
	for n < len(s) {
		rest := s[n:]
		l := line(rest)
		m := bullet.FindStringSubmatch(l)
		if m == nil || !strings.HasSuffix(m[1], marker[len(marker)-1:]) || hr.MatchString(l) {
			break
		}
		text, size := listItem(rest, m[2])
		raw := rest[:size]
		n += size
		next := bullet.FindStringSubmatch(line(s[n:]))
		last := next == nil || !strings.HasSuffix(next[1], marker[len(marker)-1:]) || hr.MatchString(line(s[n:]))
		if !last && blankEnd.MatchString(raw) {
			b.loose = true
		}
		item := block{}
		if box := TaskMarker(text); box != "" {
			item.task = box[1]
			text = text[len(box):]
			if p.opts.OnTask != nil {
				p.opts.OnTask(row)
			}
		}
		if last {
			text = strings.TrimRightFunc(text, unicode.IsSpace)
		}
		item.children = p.blocks(text, false, row, depth+1)
		for _, child := range item.children {
			if child.kind == "space" && strings.Count(child.text, "\n") >= 2 {
				b.loose = true
			}
		}
		b.children = append(b.children, item)
		row += strings.Count(raw, "\n")
		if last {
			break
		}
	}
	return b, len(strings.TrimRightFunc(s[:n], unicode.IsSpace))
}
func listBoundary(l string, width int) bool {
	n := indent(l)
	if n >= width || n > 3 {
		return false
	}
	v := l[n:]
	return strings.HasPrefix(v, "#") || strings.HasPrefix(v, "```") || strings.HasPrefix(v, "~~~") || !strings.Contains(l, "\t") && hr.MatchString(l)
}
func listItem(s, first string) (string, int) {
	width := len(line(s)) - len(first)
	pad := indent(first)
	if pad > 4 {
		pad = 1
	}
	width += pad
	prev := strings.Repeat("   ", len(first)-len(strings.TrimLeft(first, "\t"))) + strings.TrimLeft(first, "\t")
	var body strings.Builder
	body.WriteString(prev[pad:])
	n := throughLine(s)
	if first == "" && strings.Trim(line(s[n:]), " ") == "" {
		return "", n + throughLine(s[n:])
	}
	blank := false
	for n < len(s) {
		l := line(s[n:])
		empty := strings.TrimSpace(l) == ""
		short := indent(l) < width
		if listBoundary(l, width) || short && bullet.MatchString(l) {
			break
		}
		if short && !empty && (blank || indent(prev) >= 4 && strings.Trim(prev, " ") != "" || listBoundary(prev, width)) {
			break
		}
		prev = l[byteOffset(l, width):]
		body.WriteByte('\n')
		if short && !empty {
			body.WriteString(l)
		} else {
			body.WriteString(prev)
		}
		blank = blank || empty
		n += throughLine(s[n:])
	}
	return body.String(), n
}
