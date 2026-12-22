// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// docsDir, decisionsDir, plansDir, backlogDir and researchDir are the docs
// folders, relative to the repository root.
const (
	docsDir      = "docs"
	decisionsDir = "docs/90-decisions"
	plansDir     = "docs/80-development/plans"
	backlogDir   = "docs/80-development/backlog"
	researchDir  = "docs/10-research"
	readmeName   = "README.md"
)

var (
	linkPattern = regexp.MustCompile(
		`\]\(\s*(<[^>]*>|[^()\s]+)(?:\s+(?:"[^"]*"|'[^']*'|\([^)]*\)))?\s*\)`)
	codeSpan       = regexp.MustCompile("`[^`]*`")
	fencePattern   = regexp.MustCompile("^ {0,3}(```+|~~~+)")
	atxHeading     = regexp.MustCompile(`^ {0,3}#{1,6}(?:\s+(.*?))?(?:\s+#+)?\s*$`)
	setextLine     = regexp.MustCompile(`^ {0,3}(?:=+|-+)\s*$`)
	notParagraph   = regexp.MustCompile(`^\s*(?:$|#|>|\||[-*+]\s|\d+[.)]\s|` + "```|~~~)")
	inlineLink     = regexp.MustCompile(`!?\[([^\]]*)\](?:\([^)]*\)|\[[^\]]*\])`)
	htmlTag        = regexp.MustCompile(`<[^>]+>`)
	underscoreEmph = regexp.MustCompile(`(^|\W)_{1,2}([^_]+?)_{1,2}(\W|$)`)
	adrFilePattern = regexp.MustCompile(`^\d{4}-.+\.md$`)
	adrRowPattern  = regexp.MustCompile(`^\| (\d{4}) \|.*?\]\(([^)]+)\)`)
	mapRowPattern  = regexp.MustCompile("^\\| (`[^|]+) \\| (`[^|]+) \\|$")
	backticked     = regexp.MustCompile("`([^`]+)`")
	statusPattern  = regexp.MustCompile(`^> \*\*Status:\*\* `)
)

// reportGlob is the pattern of the reports of plan executions that git ignores.
// It is a line of .gitignore.
const reportGlob = plansDir + "/*-report.md"

// ignoredReport reports whether rel is a report of a plan execution. The docs
// checks skip these files, and no other page.
func ignoredReport(rel string) bool {
	ok, err := path.Match(reportGlob, rel)

	return err == nil && ok
}

// markdownFiles returns the .md files that the docs checks cover: docs/,
// CLAUDE.md, README.md and .claude/rules/, except the reports that git
// ignores. Each path is relative to the root.
func markdownFiles(t *testing.T) []string {
	t.Helper()

	files := []string{"CLAUDE.md", readmeName}

	for _, dir := range []string{docsDir, ".claude/rules"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
				rel, relErr := filepath.Rel(repoRoot, p)
				if relErr != nil {
					return fmt.Errorf("relative path of %s: %w", p, relErr)
				}

				rel = filepath.ToSlash(rel)
				if !ignoredReport(rel) {
					files = append(files, rel)
				}
			}

			return err
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}

	return files
}

// readLines returns the lines of the file at rel, a path relative to the root.
func readLines(t *testing.T, rel string) []string {
	t.Helper()

	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}

	return strings.Split(string(b), "\n")
}

// proseLines returns the lines of a Markdown file that are outside fenced code
// blocks, with each line number. A fence is ``` or ~~~, indented up to three
// spaces. A fence closes with the same character and at least the same length.
func proseLines(lines []string) map[int]string {
	out := make(map[int]string, len(lines))
	fence := ""

	for i, line := range lines {
		m := fencePattern.FindStringSubmatch(line)

		switch {
		case fence == "" && m != nil:
			fence = m[1]
		case fence != "" && m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence):
			fence = ""
		case fence == "":
			out[i+1] = line
		default:
		}
	}

	return out
}

// renderedText returns the text of a heading as GitHub renders it: link and
// image markup gives its text, HTML tags go away, and underscore emphasis
// loses its markers.
func renderedText(heading string) string {
	text := inlineLink.ReplaceAllString(heading, "$1")
	text = htmlTag.ReplaceAllString(text, "")

	return underscoreEmph.ReplaceAllString(text, "$1$2$3")
}

// slug returns the GitHub anchor of a heading.
func slug(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			return r
		case r == ' ':
			return '-'
		default:
			return -1
		}
	}, strings.ToLower(strings.TrimSpace(renderedText(heading))))
}

// headings returns the heading texts of a Markdown file: ATX headings,
// indented up to three spaces, and setext headings.
func headings(lines []string) []string {
	prose := proseLines(lines)

	var out []string

	for n := 1; n <= len(lines); n++ {
		line, ok := prose[n]
		if !ok {
			continue
		}

		if m := atxHeading.FindStringSubmatch(line); m != nil {
			out = append(out, m[1])

			continue
		}

		next, nextOK := prose[n+1]
		if nextOK && setextLine.MatchString(next) && !notParagraph.MatchString(line) {
			out = append(out, strings.TrimSpace(line))
			n++
		}
	}

	return out
}

// headingAnchors returns the anchors of the headings of a Markdown file. A
// repeated anchor gets the suffix -1, -2, and so on.
func headingAnchors(lines []string) map[string]bool {
	out := make(map[string]bool)
	seen := make(map[string]int)

	for _, h := range headings(lines) {
		s := slug(h)
		if n := seen[s]; n > 0 {
			out[fmt.Sprintf("%s-%d", s, n)] = true
		} else {
			out[s] = true
		}

		seen[s]++
	}

	return out
}

// anchors returns the heading anchors of the file at rel.
func anchors(t *testing.T, rel string) map[string]bool {
	t.Helper()

	return headingAnchors(readLines(t, rel))
}

// linkTargets returns the destinations of the inline links of a line,
// outside code spans. A <...> destination loses its brackets. A link title
// is not part of the destination.
func linkTargets(line string) []string {
	matches := linkPattern.FindAllStringSubmatch(codeSpan.ReplaceAllString(line, ""), -1)
	out := make([]string, 0, len(matches))

	for _, m := range matches {
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(m[1], "<"), ">"))
	}

	return out
}

// unparsedLinks returns the number of link starts "](" of line, outside code
// spans, that start no link that linkTargets can read, for example a target
// with a space in it.
func unparsedLinks(line string) int {
	prose := codeSpan.ReplaceAllString(line, "")

	return strings.Count(prose, "](") - len(linkPattern.FindAllString(prose, -1))
}

// linkRef is the place that a link points to: a file, relative to the root,
// and an anchor. local is false for an external link.
type linkRef struct {
	dest   string
	anchor string
	local  bool
}

// linkDest returns the place of the link target in the file at rel. A target
// that starts with / is relative to the root.
func linkDest(rel, target string) linkRef {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
		return linkRef{}
	}

	file, anchor, _ := strings.Cut(target, "#")
	ref := linkRef{dest: rel, anchor: anchor, local: true}

	switch {
	case file == "":
	case strings.HasPrefix(file, "/"):
		ref.dest = path.Clean(strings.TrimPrefix(file, "/"))
	default:
		ref.dest = path.Join(path.Dir(rel), file)
	}

	return ref
}

// checkLink returns a problem with the link target in the file at rel, or "".
func checkLink(t *testing.T, rel, target string) string {
	t.Helper()

	ref := linkDest(rel, target)
	if !ref.local {
		return ""
	}

	_, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(ref.dest)))
	if err != nil {
		return "link target does not exist: " + target
	}

	if ref.anchor != "" && strings.HasSuffix(ref.dest, ".md") && !anchors(t, ref.dest)[ref.anchor] {
		return "link anchor does not exist: " + target
	}

	return ""
}

func checkLinksResolve(t *testing.T) {
	t.Helper()

	for _, rel := range markdownFiles(t) {
		for n, line := range proseLines(readLines(t, rel)) {
			for _, target := range linkTargets(line) {
				if problem := checkLink(t, rel, target); problem != "" {
					t.Errorf("%s:%d: %s", rel, n, problem)
				}
			}

			if unparsedLinks(line) > 0 {
				t.Errorf("%s:%d: a link that does not parse", rel, n)
			}
		}
	}
}

// statusExempt reports whether the page at rel needs no status line: an ADR,
// a plan, a research note, a report, an item file of the backlog or a README
// index page.
func statusExempt(rel string) bool {
	return path.Base(rel) == readmeName || strings.HasPrefix(rel, decisionsDir+"/") ||
		strings.HasPrefix(rel, plansDir+"/") || strings.HasPrefix(rel, researchDir+"/") ||
		strings.HasPrefix(rel, backlogDir+"/") || !strings.HasPrefix(rel, docsDir+"/")
}

func checkStatusLines(t *testing.T) {
	t.Helper()

	for _, rel := range markdownFiles(t) {
		if statusExempt(rel) {
			continue
		}

		lines := readLines(t, rel)
		titled := len(lines) >= 3 && strings.HasPrefix(lines[0], "# ") && lines[1] == ""
		if !titled || !statusPattern.MatchString(lines[2]) {
			t.Errorf("%s: no status line below the title", rel)
		}
	}
}

// adrIndex is the ADR index: the file of each row, and a problem for each row
// whose number does not match its file name.
type adrIndex struct {
	rows     map[string]bool
	problems []string
}

// adrRows reads the ADR index from lines.
func adrRows(lines []string) adrIndex {
	idx := adrIndex{rows: make(map[string]bool)}

	for _, line := range lines {
		m := adrRowPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		idx.rows[m[2]] = true
		if !strings.HasPrefix(m[2], m[1]+"-") {
			idx.problems = append(idx.problems, fmt.Sprintf("row %s links to %s", m[1], m[2]))
		}
	}

	return idx
}

func checkADRIndex(t *testing.T) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(repoRoot, decisionsDir))
	if err != nil {
		t.Fatalf("read %s: %v", decisionsDir, err)
	}

	idx := adrRows(readLines(t, decisionsDir+"/"+readmeName))
	indexed := idx.rows

	for _, p := range idx.problems {
		t.Errorf("%s/%s: %s", decisionsDir, readmeName, p)
	}

	for _, e := range entries {
		if adrFilePattern.MatchString(e.Name()) && !indexed[e.Name()] {
			t.Errorf("%s/%s: no row in the ADR index", decisionsDir, e.Name())
		}

		delete(indexed, e.Name())
	}

	for name := range indexed {
		t.Errorf("%s/%s: the ADR index has a row for a file that does not exist", decisionsDir, name)
	}
}

// pkgMap is the package map of CLAUDE.md: the package patterns and the docs
// paths.
type pkgMap struct {
	patterns []string
	docs     []string
}

// packageMap returns the package map of CLAUDE.md.
func packageMap(t *testing.T) pkgMap {
	t.Helper()

	var pm pkgMap

	for _, line := range readLines(t, "CLAUDE.md") {
		m := mapRowPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		for _, p := range backticked.FindAllStringSubmatch(m[1], -1) {
			pm.patterns = append(pm.patterns, p[1])
		}

		for _, d := range backticked.FindAllStringSubmatch(m[2], -1) {
			pm.docs = append(pm.docs, d[1])
		}
	}

	if len(pm.patterns) == 0 {
		t.Fatal("CLAUDE.md has no package map")
	}

	return pm
}

// corePackages returns the directories of the core module that hold Go
// source, relative to the root. The tools module is not part of the core.
func corePackages(t *testing.T) []string {
	t.Helper()

	files, err := goFiles(repoRoot)
	if err != nil {
		t.Fatal(err)
	}

	var pkgs []string

	for _, f := range files {
		rel, err := filepath.Rel(repoRoot, filepath.Dir(f))
		if err != nil {
			t.Fatal(err)
		}

		rel = filepath.ToSlash(rel)
		if rel != "." && !strings.HasPrefix(rel, "internal/tools") && !slices.Contains(pkgs, rel) {
			pkgs = append(pkgs, rel)
		}
	}

	return pkgs
}

// mapped reports whether a package pattern of the package map covers pkg. A
// pattern "x/..." covers the packages below x.
func mapped(patterns []string, pkg string) bool {
	for _, p := range patterns {
		prefix, sub := strings.CutSuffix(p, "/...")
		if p == pkg || sub && strings.HasPrefix(pkg, prefix+"/") {
			return true
		}
	}

	return false
}

func checkPackageMap(t *testing.T) {
	t.Helper()

	pm := packageMap(t)

	for _, pkg := range corePackages(t) {
		if !mapped(pm.patterns, pkg) {
			t.Errorf("CLAUDE.md: package %s is not in the package map", pkg)
		}
	}

	for _, d := range pm.docs {
		_, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(d)))
		if err != nil {
			t.Errorf("CLAUDE.md: the package map names %s, which does not exist", d)
		}
	}
}

// TestDocsConsistency checks the docs: links and anchors, status lines, the
// ADR index and the package map.
func TestDocsConsistency(t *testing.T) {
	t.Parallel()

	checks := []struct {
		name  string
		check func(*testing.T)
	}{
		{name: "links resolve", check: checkLinksResolve},
		{name: "status lines", check: checkStatusLines},
		{name: "ADR index", check: checkADRIndex},
		{name: "package map", check: checkPackageMap},
		{name: "pages linked", check: checkPagesLinked},
	}

	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.check(t)
		})
	}
}

func TestDocsParsing(t *testing.T) {
	t.Parallel()

	doc := []string{
		"# Title", "~~~", "# not a heading", "~~~", "````", codeFence, "# also not", "````",
		"Setext one", "==========", "Setext two", "---", "- list item", "---",
		"   ## Indented", "    # code block", "## Title", "| a | b |", "|---|---|",
	}
	wantAnchors := []string{"title", "setext-one", "setext-two", "indented", "title-1"}
	gotAnchors := headingAnchors(doc)

	for _, a := range wantAnchors {
		if !gotAnchors[a] {
			t.Errorf("headingAnchors() has no %q: %v", a, gotAnchors)
		}
	}

	if len(gotAnchors) != len(wantAnchors) {
		t.Errorf("headingAnchors() = %v, want %v", gotAnchors, wantAnchors)
	}

	wantRef := linkRef{dest: "docs/x.md", anchor: "top", local: true}
	if ref := linkDest("docs/a/b.md", "/docs/x.md#top"); ref != wantRef {
		t.Errorf("linkDest(root-relative) = %+v", ref)
	}

	idx := adrRows([]string{
		"| 0001 | A [b](x.md) title | [0001-a.md](0001-a.md) | Accepted |",
		"| 0002 | B | [0003-b.md](0003-b.md) | Accepted |",
	})
	if !idx.rows["x.md"] || idx.rows["0001-a.md"] || !idx.rows["0003-b.md"] || len(idx.problems) != 2 {
		t.Errorf("adrRows() = %+v, want the first link of each row and two problems", idx)
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()

	slugs := map[string]string{
		"Run and runner settings":        "run-and-runner-settings",
		"[Lock](05-lock.md) rules":       "lock-rules",
		"_Emphasis_ and snake_case_name": "emphasis-and-snake_case_name",
		"`code` here, (and) more":        "code-here-and-more",
		"<em>Tagged</em> text":           "tagged-text",
	}
	for in, want := range slugs {
		t.Run(in, func(t *testing.T) {
			t.Parallel()

			if got := slug(in); got != want {
				t.Errorf("slug(%q) = %q, want %q", in, got, want)
			}
		})
	}
}

func TestLinkTargets(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		in   string
		want []string
	}{
		{"title and angle brackets", `see [a](b.md "Title") and [c](<d e.md>)`, []string{"b.md", "d e.md"}},
		{"code span", "code `[x](y.md)` is not a link", nil},
		{"anchor", "[r](/docs/x.md#top)", []string{"/docs/x.md#top"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := linkTargets(tc.in); !slices.Equal(got, tc.want) {
				t.Errorf("linkTargets(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestUnparsedLinks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		in   string
		want int
	}{
		{"two links", "[a](b.md) and [c](d.md#e)", 0},
		{"code span", "code `[x](y z)` is not a link", 0},
		{"a dot in the text", "see [ADR](. Text. More../x.md)) then", 1},
		{"an open link", `[a](<d e.md>) and [b](c.md "Title") [x](y`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := unparsedLinks(tc.in); got != tc.want {
				t.Errorf("unparsedLinks(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
