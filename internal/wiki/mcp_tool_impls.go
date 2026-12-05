package wiki

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// toolSectionMap maps tool names to their section for dispatch-time checks.
var toolSectionMap = map[string]MCPSection{
	"list_pages": MCPSectionRead, "get_page": MCPSectionRead, "search_pages": MCPSectionRead,
	"suggest_page_location": MCPSectionRead, "list_images": MCPSectionRead,
	"list_files": MCPSectionRead, "get_file": MCPSectionRead,
	"create_upload_link": MCPSectionEdit, "delete_file": MCPSectionDelete,
	"page_history": MCPSectionRead, "get_page_revision": MCPSectionRead,
	"page_links": MCPSectionRead, "link_graph": MCPSectionRead,
	"create_page": MCPSectionEdit, "edit_page": MCPSectionEdit,
	"delete_page": MCPSectionDelete, "delete_image": MCPSectionDelete,
	"list_skills": MCPSectionSkills, "get_skill": MCPSectionSkills,
	"create_skill": MCPSectionSkills, "edit_skill": MCPSectionSkills,
	"delete_skill": MCPSectionDelete, "search_skills": MCPSectionSkills,
	"list_notes": MCPSectionNotes, "get_note": MCPSectionNotes,
	"create_note": MCPSectionNotes, "edit_note": MCPSectionNotes,
	"archive_note": MCPSectionNotes, "delete_note": MCPSectionDelete,
}

// toolModuleMap maps tools that belong to an optional module to that module.
// Tools not listed are core and always available.
var toolModuleMap = map[string]Module{
	"list_images": ModuleFiles, "list_files": ModuleFiles, "get_file": ModuleFiles,
	"create_upload_link": ModuleFiles, "delete_image": ModuleFiles, "delete_file": ModuleFiles,
	"list_skills": ModuleSkills, "get_skill": ModuleSkills, "create_skill": ModuleSkills,
	"edit_skill": ModuleSkills, "delete_skill": ModuleSkills, "search_skills": ModuleSkills,
	"list_notes": ModuleNotes, "get_note": ModuleNotes, "create_note": ModuleNotes,
	"edit_note": ModuleNotes, "archive_note": ModuleNotes, "delete_note": ModuleNotes,
}

// toolEnabled reports whether a tool's module is enabled.
func (m *MCPHandler) toolEnabled(name string) bool {
	mod, ok := toolModuleMap[name]
	return !ok || m.modules.Has(mod)
}

// ── Tool dispatch ───────────────────────────────────────────────────────

func (m *MCPHandler) callTool(params mcpToolCallParams, author string) mcpCallToolResult {
	if sec, ok := toolSectionMap[params.Name]; ok && !m.sections[sec] {
		return mcpError("tool not available: " + params.Name)
	}
	if !m.toolEnabled(params.Name) {
		return mcpError("tool not available: " + params.Name)
	}
	switch params.Name {
	case "list_pages":
		return m.toolListPages(params.Arguments)
	case "get_page":
		return m.toolGetPage(params.Arguments)
	case "create_page":
		return m.toolCreatePage(params.Arguments, author)
	case "edit_page":
		return m.toolEditPage(params.Arguments, author)
	case "delete_page":
		return m.toolDeletePage(params.Arguments, author)
	case "search_pages":
		return m.toolSearchPages(params.Arguments)
	case "suggest_page_location":
		return m.toolSuggestPageLocation(params.Arguments)
	case "list_images":
		return m.toolListImages()
	case "delete_image":
		return m.toolDeleteImage(params.Arguments, author)
	case "list_files":
		return m.toolListFiles(params.Arguments)
	case "get_file":
		return m.toolGetFile(params.Arguments)
	case "create_upload_link":
		return m.toolCreateUploadLink(params.Arguments, author)
	case "delete_file":
		return m.toolDeleteFile(params.Arguments, author)
	case "page_history":
		return m.toolPageHistory(params.Arguments)
	case "get_page_revision":
		return m.toolGetPageRevision(params.Arguments)
	case "page_links":
		return m.toolPageLinks(params.Arguments)
	case "link_graph":
		return m.toolLinkGraph(params.Arguments)
	case "list_skills":
		return m.toolListSkills()
	case "get_skill":
		return m.toolGetSkill(params.Arguments)
	case "create_skill":
		return m.toolCreateSkill(params.Arguments, author)
	case "edit_skill":
		return m.toolEditSkill(params.Arguments, author)
	case "delete_skill":
		return m.toolDeleteSkill(params.Arguments, author)
	case "search_skills":
		return m.toolSearchSkills(params.Arguments)
	case "list_notes":
		return m.toolListNotes(params.Arguments)
	case "get_note":
		return m.toolGetNote(params.Arguments)
	case "create_note":
		return m.toolCreateNote(params.Arguments, author)
	case "edit_note":
		return m.toolEditNote(params.Arguments, author)
	case "archive_note":
		return m.toolArchiveNote(params.Arguments, author)
	case "delete_note":
		return m.toolDeleteNote(params.Arguments, author)
	default:
		return mcpError("unknown tool: " + params.Name)
	}
}

// ── Tool implementations ────────────────────────────────────────────────

func (m *MCPHandler) toolListPages(args map[string]any) mcpCallToolResult {
	if fav, _ := mcpArgBool(args, "favorites_only"); fav {
		favs, err := m.store.LoadFavorites()
		if err != nil {
			return mcpError("failed to load favorites: " + err.Error())
		}
		if len(favs) == 0 {
			return mcpText("No favorites set.")
		}
		return mcpJSON(favs)
	}

	limit := 0
	if n, ok := mcpArgNumber(args, "limit"); ok && n > 0 {
		limit = int(n)
	}

	if sort, _ := mcpArgString(args, "sort"); sort == "recent" {
		pages, err := m.store.RecentPagesWithTime(limit)
		if err != nil {
			return mcpError("failed to list recent pages: " + err.Error())
		}
		if len(pages) == 0 {
			return mcpText("No pages yet.")
		}
		return mcpJSON(pages)
	}

	pages, err := m.store.List(KindPage)
	if err != nil {
		return mcpError("failed to list pages: " + err.Error())
	}
	if limit > 0 && len(pages) > limit {
		pages = pages[:limit]
	}
	return mcpJSON(pages)
}

func (m *MCPHandler) toolGetPage(args map[string]any) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	page, err := m.store.Load(KindPage, slug)
	if err != nil {
		return mcpError("page not found: " + slug)
	}

	includeLinks, _ := mcpArgBool(args, "include_links")
	sectionsOnly, _ := mcpArgBool(args, "sections_only")
	_, hasSection := mcpArgString(args, "section")
	if includeLinks && !sectionsOnly && !hasSection {
		var sb strings.Builder
		sb.WriteString(page.Content)
		sb.WriteString("\n\n## Links\n")
		out := ExtractWikiLinks(page.Content)
		if len(out) == 0 {
			sb.WriteString("Outgoing: (none)\n")
		} else {
			fmt.Fprintf(&sb, "Outgoing: %s\n", strings.Join(out, ", "))
		}
		if backlinks, err := m.store.BackLinks(slug); err == nil {
			if len(backlinks) == 0 {
				sb.WriteString("Backlinks: (none — this page is orphaned)\n")
			} else {
				slugs := make([]string, len(backlinks))
				for i, b := range backlinks {
					slugs[i] = b.Slug
				}
				fmt.Fprintf(&sb, "Backlinks: %s\n", strings.Join(slugs, ", "))
			}
		}
		return mcpText(sb.String())
	}

	return getDocResult(page.Content, args)
}

func (m *MCPHandler) toolCreatePage(args map[string]any, author string) mcpCallToolResult {
	title, ok := mcpArgString(args, "title")
	if !ok {
		return mcpError("missing required argument: title")
	}
	content, ok := mcpArgString(args, "content")
	if !ok {
		return mcpError("missing required argument: content")
	}

	if format, _ := mcpArgString(args, "format"); format == "mediawiki" {
		content = ConvertMediaWikiToMarkdown(content)
	}

	slug := SlugFromTitle(title)
	if _, err := m.store.Load(KindPage, slug); err == nil {
		return mcpError("page already exists: " + slug)
	}

	if addsPlainSecure("", content) {
		return mcpError(plainSecureRefusal)
	}
	if err := m.store.Save(KindPage, slug, content); err != nil {
		return mcpError("failed to save page: " + err.Error())
	}
	_ = m.autoCommit.CommitSave(KindPage, slug, author)

	msg := fmt.Sprintf("Created page '%s' (slug: %s)", title, slug)
	if linkFrom, ok := mcpArgString(args, "link_from"); ok && strings.TrimSpace(linkFrom) != "" {
		section, _ := mcpArgString(args, "link_section")
		msg += " " + m.addWikiLink(linkFrom, title, section, author)
	}
	return mcpText(msg + m.pageURLLine(slug))
}

func (m *MCPHandler) toolEditPage(args map[string]any, author string) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	page, err := m.store.Load(KindPage, slug)
	if err != nil {
		return mcpError("page not found: " + slug)
	}

	var finalContent string
	if format, _ := mcpArgString(args, "format"); format == "mediawiki" {
		content, hasContent := mcpArgString(args, "content")
		if !hasContent {
			return mcpError("missing required argument: content (required with format=mediawiki)")
		}
		finalContent = ConvertMediaWikiToMarkdown(content)
	} else {
		c, res := applyEditMode(page.Content, args)
		if res != nil {
			return *res
		}
		finalContent = c
	}

	if addsPlainSecure(page.Content, finalContent) {
		return mcpError(plainSecureRefusal)
	}
	if err := m.store.Save(KindPage, slug, finalContent); err != nil {
		return mcpError("failed to save page: " + err.Error())
	}
	_ = m.autoCommit.CommitSave(KindPage, slug, author)
	return mcpText(fmt.Sprintf("Updated page '%s'", slug) + m.pageURLLine(slug))
}

// pageURLLine returns "\nURL: <externalURL>/wiki/<slug>" so the caller can open
// the page, or "" when no external URL is configured.
func (m *MCPHandler) pageURLLine(slug string) string {
	if m.externalURL == "" {
		return ""
	}
	return "\nURL: " + m.externalURL + "/wiki/" + url.PathEscape(slug)
}

func (m *MCPHandler) addWikiLink(parentRef, childTitle, section, author string) string {
	return addWikiLink(m.store, m.autoCommit, parentRef, childTitle, section, author)
}

// addWikiLink adds a [[childTitle]] link to the parent page identified by
// parentRef (slug or title). It returns a human-readable note describing the
// outcome; it never fails the caller — a missing parent is reported, not fatal.
func addWikiLink(store *PageStore, autoCommit *GitAutoCommitter, parentRef, childTitle, section, author string) string {
	parentSlug := parentRef
	parent, err := store.Load(KindPage, parentSlug)
	if err != nil {
		parentSlug = SlugFromTitle(parentRef)
		parent, err = store.Load(KindPage, parentSlug)
	}
	if err != nil {
		return fmt.Sprintf("(note: link_from page '%s' not found — no link added; the page is not yet discoverable)", parentRef)
	}

	linkLine := fmt.Sprintf("- [[%s]]", childTitle)
	if strings.Contains(parent.Content, "[["+childTitle+"]]") {
		return fmt.Sprintf("(already linked from '%s')", parentSlug)
	}

	var updated string
	if strings.TrimSpace(section) != "" {
		body, err := GetSection(parent.Content, section)
		if err != nil {
			return fmt.Sprintf("(note: section '%s' not found in '%s' — no link added)", section, parentSlug)
		}
		// GetSection includes the heading line; ReplaceSection re-adds it, so
		// drop the first line before appending the new link.
		if nl := strings.IndexByte(body, '\n'); nl >= 0 {
			body = body[nl+1:]
		} else {
			body = ""
		}
		newBody := strings.TrimRight(body, "\n") + "\n" + linkLine
		updated, err = ReplaceSection(parent.Content, section, newBody)
		if err != nil {
			return fmt.Sprintf("(note: could not update section '%s' in '%s': %s)", section, parentSlug, err.Error())
		}
	} else {
		sep := "\n\n"
		if strings.HasSuffix(parent.Content, "\n") {
			sep = "\n"
		}
		updated = parent.Content + sep + linkLine + "\n"
	}

	if err := store.Save(KindPage, parentSlug, updated); err != nil {
		return fmt.Sprintf("(note: failed to add link from '%s': %s)", parentSlug, err.Error())
	}
	_ = autoCommit.CommitSave(KindPage, parentSlug, author)
	return fmt.Sprintf("Linked from '%s'.", parentSlug)
}

func (m *MCPHandler) toolDeletePage(args map[string]any, author string) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}

	if _, err := m.store.Load(KindPage, slug); err != nil {
		return mcpError("page not found: " + slug)
	}

	if err := m.store.Delete(KindPage, slug); err != nil {
		return mcpError("failed to delete page: " + err.Error())
	}
	_ = m.autoCommit.CommitDelete(KindPage, slug, author)
	return mcpText(fmt.Sprintf("Deleted page '%s'", slug))
}

func (m *MCPHandler) toolSearchPages(args map[string]any) mcpCallToolResult {
	queries, ok := mcpArgStringArray(args, "query")
	if !ok {
		return mcpError("missing required argument: query")
	}
	limit := 10
	if n, ok := mcpArgNumber(args, "limit"); ok && n > 0 {
		limit = int(n)
	}

	// Build link counts once so results can flag hub pages.
	var counts map[string][2]int
	if graph, err := m.store.LinkGraph(); err == nil {
		indeg := computeIndegree(graph)
		counts = make(map[string][2]int, len(graph))
		for slug, links := range graph {
			counts[slug] = [2]int{len(links), indeg[slug]}
		}
	}

	text, found := m.runMultiSearch(KindPage, queries, counts, limit, nil)
	if !found {
		return mcpText("No results found for: " + strings.Join(queries, ", "))
	}
	return mcpText(text)
}

func (m *MCPHandler) toolListImages() mcpCallToolResult {
	images, err := m.store.ListImages()
	if err != nil {
		return mcpError("failed to list images: " + err.Error())
	}
	if len(images) == 0 {
		return mcpText("No images uploaded.")
	}
	return mcpJSON(images)
}

func (m *MCPHandler) toolDeleteImage(args map[string]any, author string) mcpCallToolResult {
	filename, ok := mcpArgString(args, "filename")
	if !ok {
		return mcpError("missing required argument: filename")
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, "..") {
		return mcpError("invalid filename")
	}

	imgPath := m.store.ImagePath(filename)
	if err := os.Remove(imgPath); err != nil {
		return mcpError("image not found: " + filename)
	}
	_ = m.autoCommit.CommitImageDelete(filename, author)
	return mcpText(fmt.Sprintf("Deleted image '%s'", filename))
}

func (m *MCPHandler) toolPageHistory(args map[string]any) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	count := 20
	if n, ok := mcpArgNumber(args, "count"); ok && n > 0 {
		count = int(n)
	}

	entries, err := m.autoCommit.DocHistory(KindPage, slug, count)
	if err != nil {
		return mcpError("failed to get history: " + err.Error())
	}
	if len(entries) == 0 {
		return mcpText("No history available for: " + slug)
	}
	return mcpJSON(entries)
}

func (m *MCPHandler) toolGetPageRevision(args map[string]any) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	hash, ok := mcpArgString(args, "hash")
	if !ok {
		return mcpError("missing required argument: hash")
	}

	content, err := m.autoCommit.DocContentAtRevision(KindPage, slug, hash)
	if err != nil {
		return mcpError("failed to get revision: " + err.Error())
	}
	return mcpText(content)
}

func (m *MCPHandler) toolPageLinks(args map[string]any) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	direction, _ := mcpArgString(args, "direction")
	if direction == "" {
		direction = "both"
	}

	result := map[string]any{}
	if direction == "out" || direction == "both" {
		page, err := m.store.Load(KindPage, slug)
		if err != nil {
			return mcpError("page not found: " + slug)
		}
		out := ExtractWikiLinks(page.Content)
		if out == nil {
			out = []string{}
		}
		result["outgoing"] = out
	}
	if direction == "in" || direction == "both" {
		backlinks, err := m.store.BackLinks(slug)
		if err != nil {
			return mcpError("failed to compute backlinks: " + err.Error())
		}
		slugs := make([]string, len(backlinks))
		for i, b := range backlinks {
			slugs[i] = b.Slug
		}
		result["backlinks"] = slugs
		if len(slugs) == 0 {
			result["note"] = "no backlinks — this page is orphaned; consider linking it from a parent page"
		}
	}
	if len(result) == 0 {
		return mcpError("invalid direction: must be 'out', 'in', or 'both'")
	}
	return mcpJSON(result)
}

func (m *MCPHandler) toolSuggestPageLocation(args map[string]any) mcpCallToolResult {
	title, ok := mcpArgString(args, "title")
	if !ok {
		return mcpError("missing required argument: title")
	}
	keywords, _ := mcpArgStringArray(args, "keywords")
	limit := 5
	if n, ok := mcpArgNumber(args, "limit"); ok && n > 0 {
		limit = int(n)
	}

	suggestions, err := m.store.SuggestParents(title, keywords, limit)
	if err != nil {
		return mcpError("failed to suggest locations: " + err.Error())
	}
	if len(suggestions) == 0 {
		return mcpText("No existing pages to link from yet — create the page and link it from Home. " +
			"Pass link_from='Home' to create_page.")
	}
	return mcpJSON(suggestions)
}

func (m *MCPHandler) toolLinkGraph(args map[string]any) mcpCallToolResult {
	graph, err := m.store.LinkGraph()
	if err != nil {
		return mcpError("failed to build link graph: " + err.Error())
	}

	if orphans, _ := mcpArgBool(args, "orphans_only"); orphans {
		slugs := orphanSlugs(graph)
		if len(slugs) == 0 {
			return mcpText("No orphaned pages — every page has at least one backlink.")
		}
		return mcpJSON(slugs)
	}

	if slug, ok := mcpArgString(args, "slug"); ok && slug != "" {
		if _, exists := graph[slug]; !exists {
			return mcpError("page not found in link graph: " + slug)
		}
		depth := 1
		if n, ok := mcpArgNumber(args, "depth"); ok && n > 0 {
			depth = int(n)
		}
		return mcpJSON(neighborhood(graph, slug, depth))
	}

	if format, _ := mcpArgString(args, "format"); format == "tree" {
		roots := m.treeRoots(graph)
		return mcpText(renderLinkTree(graph, roots))
	}

	return mcpJSON(graph)
}

// treeRoots picks sensible starting points for the link tree: favorite pages
// that exist, else "Home", else all pages that have no backlinks.
func (m *MCPHandler) treeRoots(graph map[string][]string) []string {
	var roots []string
	if favs, err := m.store.LoadFavorites(); err == nil {
		for _, f := range favs {
			if _, ok := graph[f.Slug]; ok {
				roots = append(roots, f.Slug)
			}
		}
	}
	if len(roots) == 0 {
		if _, ok := graph["Home"]; ok {
			roots = append(roots, "Home")
		}
	}
	if len(roots) == 0 {
		roots = orphanSlugs(graph)
	}
	return roots
}

// ── Multi-query search helper ──────────────────────────────────────────

// matchMarkerRe finds a search term wrapped in the <<…>> markers that the
// full-text index puts around matches for the web UI to highlight.
var matchMarkerRe = regexp.MustCompile(`<<([^<>\n]*)>>`)

// stripMatchMarkers removes the highlight markers from a snippet: in MCP
// output they only cost tokens. Only a pair around one term is removed, so a
// lone << in the text (a heredoc, a shift) stays.
func stripMatchMarkers(s string) string {
	return matchMarkerRe.ReplaceAllString(s, "$1")
}

// runMultiSearch runs each query and formats a combined, de-duplicated result
// list (a page matched by several queries appears once). When counts is
// non-nil, each result is annotated with its [out, in] link counts. limit
// caps the total number of results (0 = unlimited). Slugs in exclude are left
// out.
func (m *MCPHandler) runMultiSearch(kind DocKind, queries []string, counts map[string][2]int, limit int, exclude map[string]bool) (string, bool) {
	var sb strings.Builder
	seen := map[string]bool{}
	for slug := range exclude {
		seen[slug] = true
	}
	total := 0
	found := false
	for _, q := range queries {
		results, err := m.store.Search(kind, q)
		if err != nil || len(results) == 0 {
			continue
		}
		wroteHeader := false
		for _, r := range results {
			if seen[r.Slug] {
				continue
			}
			if limit > 0 && total >= limit {
				break
			}
			seen[r.Slug] = true
			total++
			found = true
			if len(queries) > 1 && !wroteHeader {
				fmt.Fprintf(&sb, "### Results for: %s\n\n", q)
				wroteHeader = true
			}
			fmt.Fprintf(&sb, "## %s\n**Slug:** %s\n", r.Title, r.Slug)
			if c, ok := counts[r.Slug]; ok {
				fmt.Fprintf(&sb, "**Links:** %d outgoing, %d backlinks\n", c[0], c[1])
			}
			if len(r.Snippets) > 0 {
				for _, snip := range r.Snippets {
					fmt.Fprintf(&sb, "> %s\n", stripMatchMarkers(snip))
				}
			} else if r.Excerpt != "" {
				fmt.Fprintf(&sb, "> %s\n", stripMatchMarkers(r.Excerpt))
			}
			sb.WriteString("\n")
		}
	}
	return sb.String(), found
}

// ── Skill tool implementations ─────────────────────────────────────────

func (m *MCPHandler) toolListSkills() mcpCallToolResult {
	skills, err := m.store.ListSkillEntries()
	if err != nil {
		return mcpError("failed to list skills: " + err.Error())
	}
	if len(skills) == 0 {
		return mcpText("No skills created yet.")
	}
	return mcpJSON(skills)
}

func (m *MCPHandler) toolGetSkill(args map[string]any) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	skill, err := m.store.Load(KindSkill, slug)
	if err != nil {
		return mcpError(m.skillNotFound(slug))
	}
	return getDocResult(skill.Content, args)
}

func (m *MCPHandler) toolCreateSkill(args map[string]any, author string) mcpCallToolResult {
	title, ok := mcpArgString(args, "title")
	if !ok {
		return mcpError("missing required argument: title")
	}
	content, ok := mcpArgString(args, "content")
	if !ok {
		return mcpError("missing required argument: content")
	}

	slug := SlugFromTitle(title)
	if _, err := m.store.Load(KindSkill, slug); err == nil {
		return mcpError("skill already exists: " + slug)
	}

	if addsPlainSecure("", content) {
		return mcpError(plainSecureRefusal)
	}
	if err := m.store.Save(KindSkill, slug, content); err != nil {
		return mcpError("failed to save skill: " + err.Error())
	}
	_ = m.autoCommit.CommitSave(KindSkill, slug, author)
	return mcpText(fmt.Sprintf("Created skill '%s' (slug: %s)", title, slug))
}

func (m *MCPHandler) toolEditSkill(args map[string]any, author string) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}
	skill, err := m.store.Load(KindSkill, slug)
	if err != nil {
		return mcpError("skill not found: " + slug)
	}
	finalContent, res := applyEditMode(skill.Content, args)
	if res != nil {
		return *res
	}
	if addsPlainSecure(skill.Content, finalContent) {
		return mcpError(plainSecureRefusal)
	}
	if err := m.store.Save(KindSkill, slug, finalContent); err != nil {
		return mcpError("failed to save skill: " + err.Error())
	}
	_ = m.autoCommit.CommitSave(KindSkill, slug, author)
	return mcpText(fmt.Sprintf("Updated skill '%s'", slug))
}

func (m *MCPHandler) toolDeleteSkill(args map[string]any, author string) mcpCallToolResult {
	slug, ok := mcpArgString(args, "slug")
	if !ok {
		return mcpError("missing required argument: slug")
	}

	if _, err := m.store.Load(KindSkill, slug); err != nil {
		return mcpError("skill not found: " + slug)
	}

	if err := m.store.Delete(KindSkill, slug); err != nil {
		return mcpError("failed to delete skill: " + err.Error())
	}
	_ = m.autoCommit.CommitDelete(KindSkill, slug, author)
	return mcpText(fmt.Sprintf("Deleted skill '%s'", slug))
}

// maxSkillSuggestions caps the slugs offered when get_skill misses.
const maxSkillSuggestions = 3

// skillNotFound explains a get_skill miss and offers the closest slugs, found
// by searching for the words of the slug that was asked for.
func (m *MCPHandler) skillNotFound(slug string) string {
	msg := "skill not found: " + slug + "."
	results, err := m.store.Search(KindSkill, TitleFromSlug(slug))
	if err != nil || len(results) == 0 {
		return msg + " Use search_skills to find the slug."
	}
	var slugs []string
	for _, r := range results {
		if len(slugs) == maxSkillSuggestions {
			break
		}
		slugs = append(slugs, r.Slug)
	}
	return msg + " Closest skills: " + strings.Join(slugs, ", ") + ". Call get_skill with one of these slugs."
}

// skillSnippetsHint heads a multi-match search_skills result, which shows
// only snippets, so the caller knows how to read a whole skill.
const skillSnippetsHint = "Several skills match; these are snippets only. Call get_skill with a slug below to read the full skill.\n\n"

// otherSkillsHint introduces the snippets listed after a skill returned in
// full because its title matched the query.
const otherSkillsHint = "Other matching skills, snippets only. Call get_skill with a slug to read one in full.\n\n"

func (m *MCPHandler) toolSearchSkills(args map[string]any) mcpCallToolResult {
	queries, ok := mcpArgStringArray(args, "query")
	if !ok {
		return mcpError("missing required argument: query")
	}
	limit := 10
	if n, ok := mcpArgNumber(args, "limit"); ok && n > 0 {
		limit = int(n)
	}

	// Collect full-text matches per query. Semantic matches are left out
	// here: they nearly always add candidates, which would hide a precise
	// single match.
	seen := map[string]struct{}{}
	var uniqueSlugs []string
	perQuery := make([][]string, len(queries))
	for i, q := range queries {
		results, err := m.store.SearchFullText(KindSkill, q)
		if err != nil {
			continue
		}
		for _, r := range results {
			perQuery[i] = append(perQuery[i], r.Slug)
			if _, dup := seen[r.Slug]; !dup {
				seen[r.Slug] = struct{}{}
				uniqueSlugs = append(uniqueSlugs, r.Slug)
			}
		}
	}

	// Single match — return the full skill content.
	if len(uniqueSlugs) == 1 {
		text, err := m.fullSkillText(uniqueSlugs[0])
		if err != nil {
			return mcpError("failed to load skill: " + err.Error())
		}
		return mcpText(text)
	}

	// A query whose words all appear in the title of exactly one matching
	// skill names that skill: return it in full, ahead of the snippets.
	var full []string
	fullSet := map[string]bool{}
	for i, q := range queries {
		terms := splitSearchTerms(q)
		var hits []string
		for _, slug := range perQuery[i] {
			if titleHasAllTerms(TitleFromSlug(slug), terms) {
				hits = append(hits, slug)
			}
		}
		if len(hits) == 1 && !fullSet[hits[0]] {
			fullSet[hits[0]] = true
			full = append(full, hits[0])
		}
	}

	var sb strings.Builder
	for _, slug := range full {
		text, err := m.fullSkillText(slug)
		if err != nil {
			return mcpError("failed to load skill: " + err.Error())
		}
		sb.WriteString(text)
		sb.WriteString("\n\n")
	}

	text, found := m.runMultiSearch(KindSkill, queries, nil, limit, fullSet)
	switch {
	case len(full) == 0 && !found:
		return mcpText("No skills found for: " + strings.Join(queries, ", "))
	case len(full) == 0:
		return mcpText(skillSnippetsHint + text)
	case found:
		sb.WriteString("---\n\n" + otherSkillsHint + text)
	}
	return mcpText(strings.TrimRight(sb.String(), "\n"))
}

// fullSkillText returns a skill's content headed by its slug, so the caller
// can pass the slug on to get_skill or edit_skill.
func (m *MCPHandler) fullSkillText(slug string) (string, error) {
	skill, err := m.store.Load(KindSkill, slug)
	if err != nil {
		return "", err
	}
	return "**Slug:** " + slug + "\n\n" + skill.Content, nil
}

// titleHasAllTerms reports whether every search term is a prefix of some word
// of title, the same prefix rule the search itself uses.
func titleHasAllTerms(title string, terms []string) bool {
	if len(terms) == 0 {
		return false
	}
	words := splitSearchTerms(title)
	for _, term := range terms {
		ok := false
		for _, w := range words {
			if strings.HasPrefix(w, term) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// ── Note tool implementations ──────────────────────────────────────────

func (m *MCPHandler) toolListNotes(args map[string]any) mcpCallToolResult {
	includeArchived, _ := mcpArgBool(args, "include_archived")
	limit := 0
	if n, ok := mcpArgNumber(args, "limit"); ok && n > 0 {
		limit = int(n)
	}

	var notes []NoteEntry
	if queries, ok := mcpArgStringArray(args, "query"); ok {
		seen := map[string]bool{}
		for _, q := range queries {
			results, err := m.store.SearchNotes(q, includeArchived)
			if err != nil {
				continue
			}
			for _, n := range results {
				if !seen[n.ID] {
					seen[n.ID] = true
					notes = append(notes, n)
				}
			}
		}
	} else {
		active, err := m.store.ListNotes(false)
		if err != nil {
			return mcpError("failed to list notes: " + err.Error())
		}
		notes = active
		if includeArchived {
			arch, err := m.store.ListNotes(true)
			if err != nil {
				return mcpError("failed to list archived notes: " + err.Error())
			}
			notes = append(notes, arch...)
		}
	}

	if len(notes) == 0 {
		return mcpText("No notes found.")
	}
	if limit > 0 && len(notes) > limit {
		notes = notes[:limit]
	}
	// List responses omit the (short) body; use get_note for full content.
	for i := range notes {
		notes[i].Content = ""
	}
	return mcpJSON(notes)
}

func (m *MCPHandler) toolGetNote(args map[string]any) mcpCallToolResult {
	id, ok := mcpArgString(args, "id")
	if !ok {
		return mcpError("missing required argument: id")
	}
	note, err := m.store.LoadNote(id)
	if err != nil {
		return mcpError("note not found: " + id)
	}
	return mcpJSON(note)
}

func (m *MCPHandler) toolCreateNote(args map[string]any, author string) mcpCallToolResult {
	content, ok := mcpArgString(args, "content")
	if !ok {
		return mcpError("missing required argument: content")
	}
	if strings.TrimSpace(content) == "" {
		return mcpError("note content must not be empty")
	}
	id, err := m.store.CreateNote(content)
	if err != nil {
		return mcpError("failed to create note: " + err.Error())
	}
	_ = m.autoCommit.CommitNoteSave(id, false, author)
	return mcpText(fmt.Sprintf("Created note '%s' (id: %s)", NoteTitle(content), id))
}

func (m *MCPHandler) toolEditNote(args map[string]any, author string) mcpCallToolResult {
	id, ok := mcpArgString(args, "id")
	if !ok {
		return mcpError("missing required argument: id")
	}
	note, err := m.store.LoadNote(id)
	if err != nil {
		return mcpError("note not found: " + id)
	}
	finalContent, res := applyEditMode(note.Content, args)
	if res != nil {
		return *res
	}
	if err := m.store.SaveNote(id, finalContent); err != nil {
		return mcpError("failed to save note: " + err.Error())
	}
	_ = m.autoCommit.CommitNoteSave(id, note.Archived, author)
	return mcpText(fmt.Sprintf("Updated note '%s'", id))
}

func (m *MCPHandler) toolArchiveNote(args map[string]any, author string) mcpCallToolResult {
	id, ok := mcpArgString(args, "id")
	if !ok {
		return mcpError("missing required argument: id")
	}
	note, err := m.store.LoadNote(id)
	if err != nil {
		return mcpError("note not found: " + id)
	}
	if restore, _ := mcpArgBool(args, "restore"); restore {
		if !note.Archived {
			return mcpText(fmt.Sprintf("Note '%s' is already on the board", id))
		}
		if err := m.store.RestoreNote(id); err != nil {
			return mcpError("failed to restore note: " + err.Error())
		}
		_ = m.autoCommit.CommitNoteMove(id, false, author)
		return mcpText(fmt.Sprintf("Restored note '%s' to the board", id))
	}
	if note.Archived {
		return mcpText(fmt.Sprintf("Note '%s' is already archived", id))
	}
	if err := m.store.ArchiveNote(id); err != nil {
		return mcpError("failed to archive note: " + err.Error())
	}
	_ = m.autoCommit.CommitNoteMove(id, true, author)
	return mcpText(fmt.Sprintf("Archived note '%s'", id))
}

func (m *MCPHandler) toolDeleteNote(args map[string]any, author string) mcpCallToolResult {
	id, ok := mcpArgString(args, "id")
	if !ok {
		return mcpError("missing required argument: id")
	}
	note, err := m.store.LoadNote(id)
	if err != nil {
		return mcpError("note not found: " + id)
	}
	if err := m.store.DeleteNote(id); err != nil {
		return mcpError("failed to delete note: " + err.Error())
	}
	_ = m.autoCommit.CommitNoteDelete(id, note.Archived, author)
	return mcpText(fmt.Sprintf("Deleted note '%s'", id))
}

// ── Helpers ─────────────────────────────────────────────────────────────

// applyEditMode resolves the edit mode from args and returns the new content.
// If the returned *mcpCallToolResult is non-nil, it is an error to return.
func applyEditMode(current string, args map[string]any) (string, *mcpCallToolResult) {
	oldText, hasOldText := mcpArgString(args, "old_text")
	newText, hasNewText := mcpArgString(args, "new_text")
	sectionName, hasSection := mcpArgString(args, "section")
	appendMode, _ := mcpArgBool(args, "append")
	content, hasContent := mcpArgString(args, "content")

	switch {
	case hasOldText || hasNewText:
		// Search-and-replace mode.
		if !hasOldText || !hasNewText {
			e := mcpError("both 'old_text' and 'new_text' must be provided together")
			return "", &e
		}
		if oldText == "" {
			e := mcpError("'old_text' must not be empty")
			return "", &e
		}
		count := strings.Count(current, oldText)
		if count == 0 {
			e := mcpError("old_text not found in page content")
			return "", &e
		}
		if count > 1 {
			e := mcpError(fmt.Sprintf("old_text matches %d locations — must be unique. Include more surrounding context to disambiguate.", count))
			return "", &e
		}
		return strings.Replace(current, oldText, newText, 1), nil

	case hasSection:
		if !hasContent {
			e := mcpError("'content' is required when using 'section'")
			return "", &e
		}
		result, err := ReplaceSection(current, sectionName, content)
		if err != nil {
			e := mcpError(err.Error())
			return "", &e
		}
		return result, nil

	case appendMode:
		if !hasContent {
			e := mcpError("'content' is required when using 'append'")
			return "", &e
		}
		sep := "\n\n"
		if strings.HasSuffix(current, "\n") {
			sep = "\n"
		}
		return current + sep + content, nil

	default:
		// Full replace (backward compatible).
		if !hasContent {
			e := mcpError("missing required argument: content (or use old_text/new_text, section, or append mode)")
			return "", &e
		}
		return content, nil
	}
}

// getDocResult handles the optional section/sections_only parameters for
// get_page and get_skill, returning the appropriate subset of content.
func getDocResult(content string, args map[string]any) mcpCallToolResult {
	sectionsOnly, _ := mcpArgBool(args, "sections_only")
	sectionName, hasSection := mcpArgString(args, "section")

	if sectionsOnly && hasSection {
		return mcpError("cannot use both 'section' and 'sections_only'")
	}
	if sectionsOnly {
		headings := ListSectionHeadings(content)
		if len(headings) == 0 {
			return mcpText("Page has no sections (no headings found).")
		}
		return mcpJSON(headings)
	}
	if hasSection {
		body, err := GetSection(content, sectionName)
		if err != nil {
			return mcpError(err.Error())
		}
		return mcpText(body)
	}
	return mcpText(content)
}

func mcpArgBool(args map[string]any, key string) (bool, bool) {
	v, ok := args[key]
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

func mcpArgString(args map[string]any, key string) (string, bool) {
	v, ok := args[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func mcpArgNumber(args map[string]any, key string) (float64, bool) {
	v, ok := args[key]
	if !ok {
		return 0, false
	}
	n, ok := v.(float64)
	return n, ok
}

func mcpText(text string) mcpCallToolResult {
	return mcpCallToolResult{
		Content: []mcpContent{{Type: "text", Text: text}},
	}
}

func mcpJSON(v any) mcpCallToolResult {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcpError("failed to marshal result: " + err.Error())
	}
	return mcpCallToolResult{
		Content: []mcpContent{{Type: "text", Text: string(data)}},
	}
}

// plainSecureRefusal is the error for a write that would store a secret as
// plaintext.
const plainSecureRefusal = "content has a {{secure:...}} block, which only the web editor can encrypt; " +
	"saved from here the secret would be stored as plaintext. Leave the secret out and ask the user to add it " +
	"in the web editor. To show the syntax as literal text, escape it: \\{{secure:...}}"

func mcpError(msg string) mcpCallToolResult {
	return mcpCallToolResult{
		Content: []mcpContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

// mcpSchema builds a tool input schema. Schemas carry no $schema field and so
// default to JSON Schema 2020-12, the dialect MCP requires implementations to
// support. Parameterless tools get the spec's recommended
// {"type":"object","additionalProperties":false} form, which accepts only an
// empty object rather than silently swallowing arguments.
func mcpSchema(typ string, properties map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": typ}
	if properties != nil {
		schema["properties"] = properties
	} else {
		schema["additionalProperties"] = false
	}
	if required != nil {
		schema["required"] = required
	}
	return schema
}

func mcpPropString(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func mcpPropStringArray(desc string) map[string]any {
	return map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "string"},
		"description": desc,
	}
}

func mcpArgStringArray(args map[string]any, key string) ([]string, bool) {
	v, ok := args[key]
	if !ok {
		return nil, false
	}
	// Handle single string (backward compat)
	if s, ok := v.(string); ok {
		return []string{s}, true
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	strs := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			strs = append(strs, s)
		}
	}
	if len(strs) == 0 {
		return nil, false
	}
	return strs, true
}
