// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"strings"
	"unicode/utf16"
)

// Escape encodes HTML special characters, including existing entities.
func Escape(s string) string { return encoder.Replace(s) }
func escape(s string) string {
	if !strings.Contains(s, "&") {
		return Escape(s)
	}
	var out strings.Builder
	start := 0
	for _, m := range entities.FindAllStringIndex(s, -1) {
		out.WriteString(Escape(s[start:m[0]]))
		out.WriteString(s[m[0]:m[1]])
		start = m[1]
	}
	out.WriteString(Escape(s[start:]))
	return out.String()
}
func unescape(s string) string { return escapes.ReplaceAllString(s, "$1") }
func escaped(s string, i int) bool {
	n := 0
	for i > 0 && s[i-1] == '\\' {
		n++
		i--
	}
	return n%2 != 0
}
func run(s string) int {
	i := 1
	for i < len(s) && s[i] == s[0] {
		i++
	}
	return i
}
func line(s string) string     { a, _, _ := strings.Cut(s, "\n"); return a }
func throughLine(s string) int { return min(len(s), len(line(s))+1) }
func throughBreaks(s string, n int) int {
	for n < len(s) && s[n] == '\n' {
		n++
	}
	return n
}
func indent(s string) int { return len(s) - len(strings.TrimLeft(s, " ")) }

func indexFold(s, target string) int {
	for i := 0; i+len(target) <= len(s); i++ {
		if s[i] == '<' && strings.EqualFold(s[i:i+len(target)], target) {
			return i
		}
	}
	return -1
}
func commentStart(s string) bool {
	return strings.HasPrefix(s, "<!--") && !strings.HasPrefix(s, "<!-->") && !strings.HasPrefix(s, "<!--->")
}

func cells(s string) []string {
	var row []string
	start := 0
	for i, c := range s {
		if c == '|' && !escaped(s, i) {
			row = append(row, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	row = append(row, strings.TrimSpace(s[start:]))
	if row[0] == "" {
		row = row[1:]
	}
	if len(row) > 0 && row[len(row)-1] == "" {
		row = row[:len(row)-1]
	}
	for i, v := range row {
		row[i] = strings.ReplaceAll(v, `\|`, "|")
	}
	return row
}

// Marked slices JavaScript strings by UTF-16 code units, not UTF-8 bytes.
func byteOffset(s string, units int) int {
	for i, r := range s {
		units -= utf16.RuneLen(r)
		if units < 0 {
			return i
		}
	}
	return len(s)
}

func unbalanced(s string) int {
	level := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '(':
			level++
		case ')':
			if level == 0 {
				return i
			}
			level--
		}
	}
	return -1
}

// encodeURI, preserving existing percent escapes as marked.cleanUrl does.
func uri(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(";/?:@&=+$,-_.!~*'()#%", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}
