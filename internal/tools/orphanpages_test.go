// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// agentTeamDir is the project layer of this repository. Its Markdown files
// (the register, the run records, the templates and the fragments) link to
// docs pages, so they count as sources of links. The folders that a build
// writes are skipped: agent-team lists them in .agent-team/.gitignore.
const agentTeamDir = ".agent-team"

// pageNeedsLink reports whether the docs page at rel must have a link from
// another file. A README.md page is the index of its folder and needs none.
// Each other page needs one: an ADR from the ADR index, a plan, a research
// note, and the pages of the design.
func pageNeedsLink(rel string) bool {
	return path.Base(rel) != readmeName
}

// unlinkedPages returns the pages of pages that need a link and that no
// other file links to. links maps a file to the paths that it links to, with
// no anchor. A link from a page to itself does not count, and a link with an
// anchor counts as a link to the file.
func unlinkedPages(pages []string, links map[string][]string) []string {
	linked := map[string]bool{}

	for src, dests := range links {
		for _, d := range dests {
			if d != src {
				linked[d] = true
			}
		}
	}

	var out []string

	for _, p := range pages {
		if pageNeedsLink(p) && !linked[p] {
			out = append(out, p)
		}
	}

	return out
}

// docsPages returns the Markdown pages below docs/, relative to the root,
// without the git-ignored reports that markdownFiles skips.
func docsPages(t *testing.T) []string {
	t.Helper()

	var pages []string

	for _, rel := range markdownFiles(t) {
		if strings.HasPrefix(rel, docsDir+"/") {
			pages = append(pages, rel)
		}
	}

	return pages
}

// generatedFolders returns the names of the folders that the text of an
// .agent-team/.gitignore lists as "/<name>/" or "<name>/": the folders of the
// root that a build writes.
func generatedFolders(gitignore string) []string {
	var names []string

	for line := range strings.SplitSeq(gitignore, "\n") {
		line = strings.TrimPrefix(strings.TrimSpace(line), "/")

		if name, folder := strings.CutSuffix(line, "/"); folder && name != "" && !strings.Contains(name, "/") {
			names = append(names, name)
		}
	}

	return names
}

// agentTeamMarkdown returns the Markdown files of the project layer below
// base, relative to base: the folder .agent-team without the folders that its
// .gitignore lists, which a build writes.
func agentTeamMarkdown(t *testing.T, base string) []string {
	t.Helper()

	var files []string

	root := filepath.Join(base, agentTeamDir)
	generated := generatedFolders(readText(t, filepath.Join(root, ".gitignore")))

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && filepath.Dir(p) == root && slices.Contains(generated, d.Name()) {
			return fs.SkipDir
		}

		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			rel, relErr := filepath.Rel(base, p)
			if relErr != nil {
				return fmt.Errorf("relative path of %s: %w", p, relErr)
			}

			files = append(files, filepath.ToSlash(rel))
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", agentTeamDir, err)
	}

	return files
}

// fileLinks returns the paths that the file at rel links to, in the order of
// the lines, outside code spans and fenced code blocks, with no anchor. A link
// to another site is not listed.
func fileLinks(rel string, lines []string) []string {
	prose := proseLines(lines)

	var out []string

	for n := 1; n <= len(lines); n++ {
		for _, target := range linkTargets(prose[n]) {
			if ref := linkDest(rel, target); ref.local {
				out = append(out, ref.dest)
			}
		}
	}

	return out
}

// pageLinks returns the paths that each file of sources links to.
func pageLinks(t *testing.T, sources []string) map[string][]string {
	t.Helper()

	links := map[string][]string{}

	for _, rel := range sources {
		links[rel] = fileLinks(rel, readLines(t, rel))
	}

	return links
}

// checkPagesLinked fails for a docs page that no file links to. The sources
// of links are the files that the docs checks cover (docs/, README.md,
// CLAUDE.md and .claude/rules/) and the Markdown files of .agent-team/.
func checkPagesLinked(t *testing.T) {
	t.Helper()

	pages := docsPages(t)
	sources := slices.Concat(markdownFiles(t), agentTeamMarkdown(t, repoRoot))

	// The docs of this repository have 30 or more pages. A walk that finds
	// none would pass with nothing checked.
	const minPages = 30
	if len(pages) < minPages {
		t.Fatalf("found %d docs pages, want at least %d", len(pages), minPages)
	}

	for _, p := range unlinkedPages(pages, pageLinks(t, sources)) {
		t.Errorf("%s: no file links to this page", p)
	}
}

const (
	codeFence = "```"
	docA      = "docs/a.md"
	docB      = "docs/b.md"
	docD      = "docs/d.md"
	docSubF   = "docs/sub/f.md"
)

func TestIgnoredReport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		rel  string
		want bool
	}{
		{"docs/80-development/plans/2026-12-15-x-report.md", true},
		{"docs/80-development/plans/2026-12-15-x-plan.md", false},
		{"docs/10-research/99-probe-report.md", false},
		{"docs/80-development/99-probe-report.md", false},
		{"docs/80-development/plans/sub/x-report.md", false},
	}
	compared := countCases(t, 5)

	for _, tt := range tests {
		t.Run(tt.rel, func(t *testing.T) {
			t.Parallel()
			defer compared()

			if got := ignoredReport(tt.rel); got != tt.want {
				t.Errorf("ignoredReport(%q) = %v, want %v", tt.rel, got, tt.want)
			}
		})
	}
}

// TestIgnoredReportIsInGitignore checks that the pattern that the docs checks
// skip is a pattern that git ignores.
func TestIgnoredReportIsInGitignore(t *testing.T) {
	t.Parallel()

	if !strings.Contains(readText(t, repoRoot+"/.gitignore"), "\n"+reportGlob+"\n") {
		t.Errorf(".gitignore has no line %q", reportGlob)
	}
}

func TestAgentTeamMarkdown(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	files := map[string]string{
		".agent-team/a.md":              "",
		".agent-team/sub/b.md":          "",
		".agent-team/sub/sessions/c.md": "", // only a folder of the root is a build output
		".agent-team/a.yaml":            "",
		".agent-team/sessions/s/x.md":   "",
		".agent-team/state/y.md":        "",
		".agent-team/kept/k.md":         "", // not in the .gitignore, so it counts
		"other/z.md":                    "",
		".agent-team/.gitignore":        "# Written by agent-team.\r\n/sessions/\r\nstate/\r\n",
	}

	for name, text := range files {
		writeFile(t, filepath.Join(base, filepath.FromSlash(name)), text, 0o600)
	}

	want := []string{
		".agent-team/a.md", ".agent-team/sub/b.md", ".agent-team/sub/sessions/c.md", ".agent-team/kept/k.md",
	}
	got := agentTeamMarkdown(t, base)

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("agentTeamMarkdown = %q, want %q", got, want)
	}
}

func TestFileLinks(t *testing.T) {
	t.Parallel()

	lines := []string{
		"# Title",
		"A [page](b.md) and a [section](../c.md#top) and an [anchor](#here) and a [site](https://example.com/x.md).",
		"A code span `[x](skip.md)` does not link.",
		codeFence,
		"[fenced](skip.md)",
		codeFence,
		"A [root link](/docs/d.md).",
	}
	want := []string{docB, "c.md", docA, docD}

	if got := fileLinks(docA, lines); !slices.Equal(got, want) {
		t.Errorf("fileLinks = %q, want %q", got, want)
	}
}

func TestUnlinkedPages(t *testing.T) {
	t.Parallel()

	pages := []string{
		docA, docB, "docs/c.md", docD, "docs/e.md", "docs/sub/README.md", docSubF,
	}
	links := map[string][]string{
		"README.md": {docA},
		docA:        {docA, docB}, // a link to itself does not count
		"CLAUDE.md": {"docs/c.md"},
		docSubF:     {docSubF},
	}
	want := []string{docD, "docs/e.md", docSubF}

	if got := unlinkedPages(pages, links); !slices.Equal(got, want) {
		t.Errorf("unlinkedPages = %q, want %q", got, want)
	}

	// The index page of a folder needs no link, and its exemption excuses
	// no other page of the folder.
	if pageNeedsLink("docs/sub/README.md") || !pageNeedsLink(docSubF) ||
		!pageNeedsLink("docs/sub/README.md.md") || !pageNeedsLink("docs/sub/MYREADME.md") {
		t.Error("pageNeedsLink excuses a page other than a README.md index")
	}

	if got := unlinkedPages(nil, links); got != nil {
		t.Errorf("unlinkedPages of no page = %q, want none", got)
	}
}
