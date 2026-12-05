package wiki

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// DocKind distinguishes document types (pages vs skills).
type DocKind string

const (
	KindPage  DocKind = "pages"
	KindSkill DocKind = "skills"
	KindNote  DocKind = "notes"
)

// Label returns a human-readable singular name ("page", "skill", or "note").
func (k DocKind) Label() string {
	switch k {
	case KindSkill:
		return "skill"
	case KindNote:
		return "note"
	default:
		return "page"
	}
}

type Page struct {
	Slug    string
	Title   string
	Content string
}

type PageLink struct {
	Slug  string
	Title string
}

type SearchResult struct {
	Slug     string
	Title    string
	Excerpt  string   // primary excerpt (first snippet or legacy fallback)
	Snippets []string // all context snippets around matched terms
}

// SkillListEntry is returned by list_skills with extracted tags.
type SkillListEntry struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags"`
}

var (
	nonSlugChar = regexp.MustCompile(`[^\p{L}\p{N}_\-]+`)
	tagsLineRe  = regexp.MustCompile(`(?im)^tags:\s*(.+)$`)
)

func SlugFromTitle(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "Untitled"
	}
	replaced := strings.ReplaceAll(trimmed, " ", "_")
	clean := nonSlugChar.ReplaceAllString(replaced, "")
	if clean == "" {
		return "Untitled"
	}
	return clean
}

func TitleFromSlug(slug string) string {
	if slug == "" {
		return "Untitled"
	}
	return strings.ReplaceAll(slug, "_", " ")
}

func MarkdownFilename(slug string) string {
	return fmt.Sprintf("%s.md", slug)
}

func SlugFromFilename(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// maxSkillDescription caps a skill description in runes.
const maxSkillDescription = 300

// SkillDescription returns the first paragraph of a skill below its top
// heading, joined into one line and cut to maxSkillDescription runes. It is
// empty when that paragraph is a heading or the Tags line.
func SkillDescription(content string) string {
	lines := strings.Split(content, "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "# ") {
		i++
	}
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	var parts []string
	for ; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") || tagsLineRe.MatchString(line) {
			break
		}
		parts = append(parts, line)
	}
	desc := strings.Join(parts, " ")
	if r := []rune(desc); len(r) > maxSkillDescription {
		desc = strings.TrimSpace(string(r[:maxSkillDescription])) + "…"
	}
	return desc
}

// ExtractTags parses a "Tags: foo, bar, baz" line from content and returns
// lowercased, trimmed tags. Returns nil if no tags line is found.
func ExtractTags(content string) []string {
	m := tagsLineRe.FindStringSubmatch(content)
	if m == nil {
		return nil
	}
	parts := strings.Split(m[1], ",")
	var tags []string
	for _, p := range parts {
		t := strings.TrimSpace(strings.ToLower(p))
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}
