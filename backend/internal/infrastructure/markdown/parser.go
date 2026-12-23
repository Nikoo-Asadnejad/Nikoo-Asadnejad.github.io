// Package markdown parses the repository's cheat-sheet Markdown into plain-text UI blocks.
package markdown

import (
	q "github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/cheatsheet"
	"regexp"
	"strings"
)

type Parser struct{}

var heading = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
var slugChars = regexp.MustCompile(`[^a-z0-9]+`)
var separator = regexp.MustCompile(`^:?-{3,}:?$`)
var htmlBreak = regexp.MustCompile(`(?i)<br\s*/?>`)
var list = regexp.MustCompile(`^[-*]\s+`)

func anchor(s string) string {
	return strings.Trim(slugChars.ReplaceAllString(strings.ReplaceAll(strings.ToLower(s), "&", " and "), "-"), "-")
}
func clean(s string) string {
	return strings.TrimSpace(htmlBreak.ReplaceAllString(strings.TrimSuffix(strings.TrimPrefix(s, "<p>"), "</p>"), " "))
}
func cells(s string) []string {
	var out []string
	var b strings.Builder
	code, escaped := false, false
	for _, r := range strings.Trim(strings.TrimSpace(s), "|") {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			b.WriteRune(r)
			escaped = true
			continue
		}
		if r == '`' {
			code = !code
		}
		if r == '|' && !code {
			out = append(out, clean(b.String()))
			b.Reset()
		} else {
			b.WriteRune(r)
		}
	}
	return append(out, clean(b.String()))
}
func isSeparator(s string) bool {
	if !strings.HasPrefix(strings.TrimSpace(s), "|") {
		return false
	}
	for _, c := range cells(s) {
		if !separator.MatchString(c) {
			return false
		}
	}
	return true
}
func structural(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || heading.MatchString(s) || strings.HasPrefix(s, "```") || strings.HasPrefix(s, "|") || list.MatchString(s) || s == "---" || s == "___"
}
func (Parser) Parse(markdown string) ([]q.Section, int) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	sections := []q.Section{}
	seen := map[string]bool{}
	titleSeen, skip := false, false
	idx := -1
	count := 0
	add := func(b q.Block) {
		if idx >= 0 {
			sections[idx].Blocks = append(sections[idx].Blocks, b)
		}
	}
	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if h := heading.FindStringSubmatch(line); h != nil {
			title := strings.TrimSuffix(clean(h[2]), ":")
			if !titleSeen {
				titleSeen = true
				i++
				continue
			}
			if strings.EqualFold(title, "table of contents") {
				skip = true
				idx = -1
				i++
				continue
			}
			if len(h[1]) <= 2 {
				skip = false
				a := anchor(title)
				if a == "" {
					a = "section"
				}
				base := a
				for k := 2; seen[a]; k++ {
					a = base + "-" + itoa(k)
				}
				seen[a] = true
				sections = append(sections, q.Section{ID: a, Title: title, Blocks: []q.Block{}})
				idx = len(sections) - 1
			} else if !skip {
				add(q.Block{Type: "subheading", Title: title, Level: len(h[1])})
			}
			i++
			continue
		}
		if skip || idx < 0 || line == "" || line == "---" || line == "___" {
			i++
			continue
		}
		if strings.HasPrefix(line, "```") {
			lang := strings.TrimSpace(strings.TrimPrefix(line, "```"))
			i++
			start := i
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				i++
			}
			add(q.Block{Type: "code", Language: lang, Code: strings.Join(lines[start:i], "\n")})
			if i < len(lines) {
				i++
			}
			continue
		}
		if strings.HasPrefix(line, "|") && i+1 < len(lines) && isSeparator(lines[i+1]) {
			headers := cells(line)
			rows := [][]string{}
			i += 2
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				r := cells(lines[i])
				i++
				containsFence := false
				for _, cell := range r {
					if strings.HasPrefix(cell, "```") {
						containsFence = true
						break
					}
				}
				if containsFence {
					continue
				}
				if len(r) == len(headers) {
					rows = append(rows, r)
				} else if len(r) == 1 && len(rows) > 0 && len(headers) == 2 {
					rows[len(rows)-1][1] += " `" + r[0] + "`"
				}
			}
			count += len(rows)
			add(q.Block{Type: "table", Headers: headers, Rows: rows})
			continue
		}
		if list.MatchString(line) {
			items := []string{}
			for i < len(lines) && list.MatchString(strings.TrimSpace(lines[i])) {
				items = append(items, clean(list.ReplaceAllString(strings.TrimSpace(lines[i]), "")))
				i++
			}
			add(q.Block{Type: "list", Items: items})
			continue
		}
		parts := []string{clean(line)}
		i++
		for i < len(lines) && !structural(lines[i]) {
			parts = append(parts, clean(lines[i]))
			i++
		}
		add(q.Block{Type: "paragraph", Text: strings.Join(parts, " ")})
	}
	return sections, count
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
