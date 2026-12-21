// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strconv"
	"strings"
)

// Options configures the GFM parser. Nil callbacks use the stock renderer.
type Options struct {
	// Breaks renders single newlines as HTML line breaks.
	Breaks bool
	// EscapeRawText escapes text even inside pre, code, kbd and script.
	EscapeRawText bool
	// HTML renders a raw HTML block or inline tag.
	HTML func(raw string) string
	// Heading renders a heading given its tag name, HTML body and unique ID.
	Heading func(tag, body, slug string) string
	// Slug builds an ID after tag and punctuation removal, before deduplication.
	Slug func(cleaned string) string
	// ListItem renders one list item from its HTML body.
	ListItem func(body string) string
	// Checkbox renders the checkbox prefix of a task list item.
	Checkbox func(checked bool) string
	// TableRow adjusts cell sources before padding and inline rendering.
	TableRow func(cells []string, columns int) []string
	// OnTask receives each task's zero-based source line in lexer order.
	OnTask func(row int)
}

type parser struct {
	opts          Options
	refs          map[string]destination
	seen          map[string]int
	budget        int
	inLink, inRaw bool
	visit         func(string, int, string, string)
}

// Parse returns unsanitized HTML. It panics on nesting or expansion limits.
func Parse(source string, opts Options) string {
	if opts.HTML == nil {
		opts.HTML = func(raw string) string { return raw }
	}
	if opts.Heading == nil {
		opts.Heading = renderHeading
	}
	if opts.Slug == nil {
		opts.Slug = serialize
	}
	if opts.ListItem == nil {
		opts.ListItem = renderItem
	}
	if opts.Checkbox == nil {
		opts.Checkbox = checkbox
	}
	if opts.TableRow == nil {
		opts.TableRow = trimCells
	}
	p := parser{opts: opts, refs: make(map[string]destination), seen: make(map[string]int)}
	return p.render(p.blocks(normalize(source), true, 0, 0), true)
}

func (p *parser) render(tokens []block, top bool) string {
	var out strings.Builder
	for _, b := range tokens {
		switch b.kind {
		case "text", "paragraph":
			body := p.inline(b.text, 0)
			if top || b.kind == "paragraph" {
				body = "<p>" + body + "</p>\n"
			}
			out.WriteString(body)
		case "hr":
			out.WriteString("<hr>\n")
		case "code", "indent":
			attr := ""
			if fields := strings.Fields(b.info); len(fields) > 0 {
				attr = ` class="language-` + escape(fields[0]) + `"`
			}
			out.WriteString("<pre><code" + attr + ">" + Escape(strings.TrimSuffix(b.text, "\n")) + "\n</code></pre>\n")
		case "html":
			out.WriteString(p.opts.HTML(b.text))
		case "quote":
			out.WriteString("<blockquote>\n" + p.render(b.children, true) + "</blockquote>\n")
		case "heading":
			body := p.inline(b.text, 0)
			out.WriteString(p.opts.Heading("h"+strconv.Itoa(len(b.info)), body, p.slug(body)))
		case "list":
			out.WriteString(p.renderList(b))
		case "table":
			out.WriteString(p.renderTable(b))
		}
	}
	return out.String()
}
