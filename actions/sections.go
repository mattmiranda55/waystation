package actions

import (
	"fmt"
	"regexp"
	"strings"
)

// sectionTag matches {{#matches}}, {{/matches}}, {{#default}} and {{/default}}, with the line break after the tag.
var sectionTag = regexp.MustCompile(`\{\{\s*([#/])(matches|default)\s*\}\}(?:\r?\n)?`)

// HasSections reports whether the source marks any blocks for a drip email's condition.
func HasSections(source string) bool {
	return sectionTag.MatchString(source)
}

// SectionProblem explains section tags that don't pair up, or returns "". Sections can't nest.
func SectionProblem(source string) string {
	open := ""
	for _, match := range sectionTag.FindAllStringSubmatch(source, -1) {
		opening, name := match[1] == "#", match[2]
		switch {
		case opening && open != "":
			return fmt.Sprintf("Close {{#%s}} before starting {{#%s}}.", open, name)
		case opening:
			open = name
		case open != name:
			return fmt.Sprintf("{{/%s}} has no {{#%s}} before it.", name, name)
		default:
			open = ""
		}
	}
	if open != "" {
		return fmt.Sprintf("Close {{#%s}} with {{/%s}}.", open, open)
	}

	return ""
}

var (
	htmlTag     = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9-]*)\b[^>]*?(/?)>`)
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	voidTags    = map[string]bool{
		"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true,
		"link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true,
	}
	// HTML lets these leave out their closing tag.
	optionalEnd = map[string]bool{
		"p": true, "li": true, "dt": true, "dd": true, "option": true, "tr": true, "td": true, "th": true,
		"thead": true, "tbody": true, "tfoot": true, "colgroup": true,
	}
)

// SectionHTMLProblem explains a section whose HTML elements don't all open and close inside it, or returns "".
// Dropping such a section would cut through the email's layout. Call it once SectionProblem finds nothing.
func SectionHTMLProblem(html string) string {
	tags := sectionTag.FindAllStringSubmatchIndex(html, -1)
	for i := 0; i+1 < len(tags); i += 2 {
		start, end := tags[i], tags[i+1]
		if !wholeHTML(html[start[1]:end[0]]) {
			name := html[start[4]:start[5]]
			line := strings.Count(html[:start[0]], "\n") + 1
			return fmt.Sprintf("The {{#%s}} section on line %d cuts through the HTML. Move {{#%s}} and {{/%s}} so they wrap whole elements, such as a full table row.", name, line, name, name)
		}
	}

	return ""
}

func wholeHTML(fragment string) bool {
	open := []string{}
	for _, tag := range htmlTag.FindAllStringSubmatch(htmlComment.ReplaceAllString(fragment, ""), -1) {
		closing, name, selfClosing := tag[1] == "/", strings.ToLower(tag[2]), tag[3] == "/"
		switch {
		case voidTags[name] || selfClosing:
		case !closing:
			open = append(open, name)
		default:
			for len(open) > 0 && open[len(open)-1] != name && optionalEnd[open[len(open)-1]] {
				open = open[:len(open)-1]
			}
			if len(open) == 0 || open[len(open)-1] != name {
				return false
			}
			open = open[:len(open)-1]
		}
	}
	// An open table part means the section starts a row or cell that something outside it ends.
	for _, name := range open {
		if !optionalEnd[name] || strings.HasPrefix(name, "t") || name == "colgroup" {
			return false
		}
	}

	return true
}

// Sections keeps the {{#matches}} blocks for contacts who match and the {{#default}} blocks for everyone else, and drops the tags.
func Sections(source string, matched bool) string {
	var out strings.Builder
	keep, last := true, 0
	for _, at := range sectionTag.FindAllStringSubmatchIndex(source, -1) {
		if keep {
			out.WriteString(source[last:at[0]])
		}
		keep = source[at[2]:at[3]] == "/" || (source[at[4]:at[5]] == "matches") == matched
		last = at[1]
	}
	if keep {
		out.WriteString(source[last:])
	}

	return out.String()
}
