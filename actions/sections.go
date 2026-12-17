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
