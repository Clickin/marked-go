// Port of marked v4.3.0 (MIT). See LICENSE.

package marked

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	headingPunctuation = regexp.MustCompile(`[\x{2000}-\x{206f}\x{2e00}-\x{2e7f}\\'!"#$%&()*+,./:;<=>?@\[\]^\x60{|}~]`)
	headingSpace       = regexp.MustCompile(`[\s\p{Z}\x{feff}]`)
	headingWrapper     = regexp.MustCompile(`</?(?:strong|em|code|del|a)>|<a href="[^"]*"(?: title="[^"]*")?>|<br>`)
	headingTag         = regexp.MustCompile(`(?i)<[!/a-z].*?>`)
	headingImage       = regexp.MustCompile(`<img src="[^"]*" alt="([^"]*)"(?: title="[^"]*")?>`)
	headingEntity      = regexp.MustCompile(`(?i)&(?:#\d+|#x[0-9a-f]+|\w+);?`)
)

func serialize(cleaned string) string { return headingSpace.ReplaceAllString(cleaned, "-") }

func (p *parser) slug(body string) string {
	raw := headingImage.ReplaceAllString(body, "$1")
	raw = headingWrapper.ReplaceAllString(raw, "")
	raw = headingEntity.ReplaceAllStringFunc(raw, func(v string) string {
		name := strings.TrimSuffix(strings.ToLower(v[1:]), ";")
		if name == "colon" {
			return ":"
		}
		if name[0] != '#' {
			return ""
		}
		base := 10
		num := name[1:]
		if strings.HasPrefix(num, "x") {
			base = 16
			num = num[1:]
		}
		r, _ := strconv.ParseUint(num, base, 32)
		return string(rune(r))
	})
	raw = headingTag.ReplaceAllString(strings.ToLower(strings.TrimSpace(raw)), "")
	base := p.opts.Slug(headingPunctuation.ReplaceAllString(raw, ""))
	id := base
	for p.seen[id] > 0 {
		id = base + "-" + strconv.Itoa(p.seen[base])
		p.seen[base]++
	}
	p.seen[id] = 1
	return id
}
