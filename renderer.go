// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strconv"
	"strings"
)

func trimCells(row []string, columns int) []string { return row[:min(len(row), columns)] }

func renderHeading(tag, body, id string) string {
	return "<" + tag + ` id="` + id + `">` + body + "</" + tag + ">\n"
}

func renderItem(body string) string { return "<li>" + body + "</li>\n" }

func checkbox(checked bool) string {
	attrs := ""
	if checked {
		attrs = `checked="" `
	}
	return `<input ` + attrs + `disabled="" type="checkbox"> `
}

func (p *parser) renderTable(b block) string {
	align := strings.Split(b.info, "|")
	for i, a := range align {
		a = strings.TrimSpace(a)
		left, right := strings.HasPrefix(a, ":"), strings.HasSuffix(a, ":")
		switch {
		case left && right:
			align[i] = ` align="center"`
		case left:
			align[i] = ` align="left"`
		case right:
			align[i] = ` align="right"`
		default:
			align[i] = ""
		}
	}
	var out strings.Builder
	out.WriteString("<table>\n<thead>\n")
	for i, row := range b.rows {
		row = p.opts.TableRow(row, len(align))
		p.spend(10 * max(len(align)-len(row), 0))
		tag := "td"
		switch i {
		case 0:
			tag = "th"
		case 1:
			out.WriteString("<tbody>")
		}
		out.WriteString("<tr>\n")
		for j := range max(len(align), len(row)) {
			attr, text := "", ""
			if j < len(align) {
				attr = align[j]
			}
			if j < len(row) {
				text = p.inline(row[j], 0)
			}
			out.WriteString("<" + tag + attr + ">" + text + "</" + tag + ">\n")
		}
		out.WriteString("</tr>\n")
		if i == 0 {
			out.WriteString("</thead>\n")
		}
	}
	if len(b.rows) > 1 {
		out.WriteString("</tbody>")
	}
	out.WriteString("</table>\n")
	return out.String()
}

func (p *parser) renderList(b block) string {
	tag, attr := "ul", ""
	if len(b.info) > 1 {
		tag = "ol"
		n, _ := strconv.Atoi(b.info[:len(b.info)-1])
		if n != 1 {
			attr = ` start="` + strconv.Itoa(n) + `"`
		}
	}
	var out strings.Builder
	out.WriteString("<" + tag + attr + ">\n")
	for _, item := range b.children {
		box := ""
		if item.task != 0 {
			box = p.opts.Checkbox(item.task != ' ')
		}
		body := p.render(item.children, b.loose)
		if b.loose && box != "" {
			if len(item.children) > 0 && item.children[0].kind == "text" {
				body = "<p>" + box + "\n" + strings.TrimPrefix(body, "<p>")
			} else {
				body = "<p>" + box + "</p>\n" + body
			}
		} else {
			body = box + body
		}
		out.WriteString(p.opts.ListItem(body))
	}
	return out.String() + "</" + tag + ">\n"
}
