// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// denyTerm is a regular expression that no file of the core library may
// match, and a text that it must match. The core serves any project, so it
// names the paths, tools and conventions of this repository nowhere
// (docs/20-config-generator.md, section 7.8). A term matches in any case.
type denyTerm struct {
	pattern string
	example string
}

// allowEntry lets one file of the core library match one deny term. term is
// the pattern of the deny term. reason says why the text is general: an
// example of a concept, or text that only looks like a term of this
// repository.
type allowEntry struct {
	file, term, reason string
}

// Names that the cases repeat.
const (
	// wantTerms is the number of terms of the deny list.
	wantTerms   = 19
	extMarkdown = ".md"
	docFile     = "a.md"
	runNilAway  = "Run NilAway."
	toolReason  = "an example of a tool"
	// Deny patterns that the cases of TestScanGeneral name.
	patMake    = `\bmake\s+(?:check|mdlint|tools|hooks|modcheck|fmt-check|sources-check|vuln|push)\b`
	patNilaway = `\bnilaway\b`
	patGoLib   = `\bthe\s+go\s+standard\s+library\b`
)

// generalDeny returns the deny list. Each term is a path, a tool or a
// convention that only this repository has. A phrase of several words has
// \s+ between them, because a prompt file wraps its lines.
func generalDeny() []denyTerm {
	return []denyTerm{
		{`docs/\d{2}-`, "docs/20-config-generator.md"},
		{`\binternal/`, "internal/resolve"},
		{`\bcmd/agent-team`, "cmd/agent-team"},
		{`\.coverage-[\w-]+\.json`, ".coverage-baseline.json"},
		{`\bscripts/[\w-]+\.sh\b`, "sh scripts/check-commit.sh"},
		{patMake, "run make mdlint"},
		{`\bdeadcode\b`, "deadcode -test"},
		{patNilaway, "NilAway"},
		{`\bgolangci`, "golangci-lint"},
		{lessonRef.String(), "lesson I-2"}, // lessonRef is in lessonrefs_test.go
		{`agent-team-dogfood`, "agent-team-dogfood-env"},
		// The project layer and its trials are not in the core.
		{`\btrial\b`, "a trial rule"},
		{`\.agent-team/`, "see .agent-team/personas"},
		{`\blessons?\b`, "a lesson"},
		// Conventions of this repository that a core rule may give only as an
		// example: "design records (for example ADRs)".
		{patGoLib, "the Go standard library"},
		{`\bthe\s+package\s+map\b`, "the package map"},
		{`\bthe\s+status\s+line\b`, "the status line"},
		{`\bthe\s+adrs\b`, "the ADRs"},
		{`\bno\s+adrs?\b`, "no ADRs"},
	}
}

// generalAllow returns the allow list: the files of the core library that
// may match a deny term. The core names no project text today, so the list is
// empty. An entry is for text that only looks like a term, with the reason.
func generalAllow() []allowEntry { return nil }

// generalScan is the result of scanGeneral.
type generalScan struct {
	// files are the files that the scan read, in the order of the walk.
	files []string
	// compared is the number of pairs of a file and a deny term that the scan
	// compared.
	compared int
	// problems are the texts of the failures: a file that matches a deny term
	// and has no allow entry, an allow entry that matches nothing, an allow
	// entry with no reason, and a scan that read no file.
	problems []string
}

// scanGeneral reads each file of fsys and compares it with each deny term. A
// match that an allow entry covers (the same file and the same term) is not a
// problem. A pattern that does not compile is an error.
func scanGeneral(fsys fs.FS, deny []denyTerm, allow []allowEntry) (generalScan, error) {
	res, err := compileDeny(deny)
	if err != nil {
		return generalScan{}, err
	}
	var scan generalScan
	used := make([]bool, len(allow))
	err = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		scan.files = append(scan.files, name)
		text := string(b)
		for i, re := range res {
			scan.compared++
			if m := re.FindString(text); m != "" {
				if p := matchProblem(name, m, deny[i].pattern, allow, used); p != "" {
					scan.problems = append(scan.problems, p)
				}
			}
		}
		return nil
	})
	if err != nil {
		return generalScan{}, fmt.Errorf("walk: %w", err)
	}
	scan.problems = append(scan.problems, allowProblems(allow, used)...)
	if len(scan.files) == 0 {
		scan.problems = append(scan.problems, "read no file")
	}
	return scan, nil
}

// compileDeny compiles the deny terms. A term matches in any case.
func compileDeny(deny []denyTerm) ([]*regexp.Regexp, error) {
	res := make([]*regexp.Regexp, len(deny))
	for i, d := range deny {
		re, err := regexp.Compile("(?i)" + d.pattern)
		if err != nil {
			return nil, fmt.Errorf("deny term %q: %w", d.pattern, err)
		}
		res[i] = re
	}
	return res, nil
}

// allowProblems returns a problem for each allow entry with no reason and for
// each entry that no match used.
func allowProblems(allow []allowEntry, used []bool) []string {
	var out []string
	for i, a := range allow {
		if a.reason == "" {
			out = append(out, fmt.Sprintf("allow entry %s %s has no reason", a.file, a.term))
		}
		if !used[i] {
			out = append(out, fmt.Sprintf("allow entry %s %s matches nothing", a.file, a.term))
		}
	}
	return out
}

// matchProblem returns the problem for the text m of the file name that the
// deny term pattern matched, or nothing when an allow entry covers it. It
// marks the entry as used.
func matchProblem(name, m, pattern string, allow []allowEntry, used []bool) string {
	covered := slices.IndexFunc(allow, func(a allowEntry) bool { return a.file == name && a.term == pattern })
	if covered >= 0 {
		used[covered] = true
		return ""
	}
	return fmt.Sprintf("%s names %q (term %s)", name, m, pattern)
}

// TestGeneralDenyTerms checks that each deny term matches its example, in
// any case, and does not match a general text that only looks like it.
func TestGeneralDenyTerms(t *testing.T) {
	t.Parallel()
	deny := generalDeny()
	if len(deny) != wantTerms {
		t.Fatalf("the deny list has %d terms, want %d", len(deny), wantTerms)
	}
	compared := testutil.CountCases(t, wantTerms)
	for _, d := range deny {
		t.Run(d.pattern, func(t *testing.T) {
			t.Parallel()
			defer compared()
			// The example, and the example with a line break for each space.
			for _, text := range []string{d.example, strings.ReplaceAll(d.example, " ", "\n")} {
				scan, err := scanGeneral(fstest.MapFS{docFile: {Data: []byte(text)}}, []denyTerm{d}, nil)
				if err != nil {
					t.Fatal(err)
				}
				if len(scan.problems) != 1 {
					t.Errorf("term %s on %q: problems = %q, want 1", d.pattern, text, scan.problems)
				}
			}
		})
	}
	// A text that looks like a term and is general.
	general := fstest.MapFS{
		docFile: {Data: []byte("the I-O of AI-3, I-x, a trialing run and the lessening of a load; " +
			"read the docs/ folder or docs/readme.md")},
		"b.md": {Data: []byte("an internal and external check; make a check; the tools; .coverage and agent-team")},
		"c.md": {Data: []byte("design records (for example ADRs); the code of a library that the change calls; " +
			"a package of the code; no design record; the adrenaline; the status of the line; the status lines; " +
			"run make test, make lint and make fmt; the scripts folder; a scripts/ folder; a script of the project")},
	}
	scan, err := scanGeneral(general, deny, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.problems) != 0 {
		t.Errorf("general text: problems = %q, want none", scan.problems)
	}
}

// TestGeneralDenyMakeTargets checks the make targets of the "Commands" table of
// CLAUDE.md. A target that only this repository has is a term. A target that
// each project has (test, lint, fmt) is general and is not.
func TestGeneralDenyMakeTargets(t *testing.T) {
	t.Parallel()
	targets := []struct {
		target string
		denied bool
	}{
		{"check", true},
		{"mdlint", true},
		{"tools", true},
		{"hooks", true},
		{"modcheck", true},
		{"fmt-check", true},
		{"sources-check", true},
		{"vuln", true},
		{"push", true},
		{"test", false},
		{"lint", false},
		{"fmt", false},
	}
	compared := testutil.CountCases(t, 12)
	for _, tt := range targets {
		t.Run(tt.target, func(t *testing.T) {
			t.Parallel()
			defer compared()
			scan, err := scanGeneral(fstest.MapFS{docFile: {Data: []byte("Run make " + tt.target + " first.")}},
				[]denyTerm{{patMake, ""}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(scan.problems) == 1; got != tt.denied {
				t.Errorf("make %s: matched = %v, want %v", tt.target, got, tt.denied)
			}
		})
	}
}

// generalCase is a case of TestScanGeneral.
type generalCase struct {
	name      string
	files     map[string]string
	allow     []allowEntry
	wantFiles int
	problems  []string
}

func generalCases() []generalCase {
	const (
		nilaway = patNilaway
		modName = patMake
	)
	return []generalCase{
		{
			name:  "a clean file",
			files: map[string]string{"personas/a.yaml": "prompt: write the code"}, wantFiles: 1,
		},
		{
			name:      "a planted term in a yaml file of a folder",
			files:     map[string]string{"personas/a.yaml": "prompt: run make check first"},
			wantFiles: 1,
			problems:  []string{`personas/a.yaml names "make check" (term ` + modName + `)`},
		},
		{
			name:      "a planted term in a patch file",
			files:     map[string]string{"patches/x/t.patch": "+ # see internal/resolve"},
			wantFiles: 1,
			problems:  []string{`patches/x/t.patch names "internal/" (term \binternal/)`},
		},
		{
			name:      "a tool name in another case",
			files:     map[string]string{fragA: "Run NilAway and nilAWAY."},
			wantFiles: 1,
			problems:  []string{`fragments/a.md names "NilAway" (term ` + nilaway + `)`},
		},
		{
			name:      "a phrase that a line break splits",
			files:     map[string]string{fragA: "Read the Go standard\nlibrary."},
			wantFiles: 1,
			problems:  []string{"fragments/a.md names \"the Go standard\\nlibrary\" (term " + patGoLib + ")"},
		},
		{
			name:  "an allow entry covers its file and its term",
			files: map[string]string{fragA: runNilAway}, wantFiles: 1,
			allow: []allowEntry{{fragA, nilaway, toolReason}},
		},
		{
			name:      "an allow entry for another file does not cover the match",
			files:     map[string]string{fragA: runNilAway, fragB: runNilAway},
			wantFiles: 2,
			allow:     []allowEntry{{fragA, nilaway, toolReason}},
			problems:  []string{`fragments/b.md names "NilAway" (term ` + nilaway + `)`},
		},
		{
			name:      "an allow entry for another term does not cover the match",
			files:     map[string]string{fragA: runNilAway},
			wantFiles: 1,
			allow:     []allowEntry{{fragA, `\bdeadcode\b`, toolReason}},
			problems: []string{
				`fragments/a.md names "NilAway" (term ` + nilaway + `)`,
				`allow entry fragments/a.md \bdeadcode\b matches nothing`,
			},
		},
		{
			name:      "a stale allow entry",
			files:     map[string]string{fragA: "Write the code."},
			wantFiles: 1,
			allow:     []allowEntry{{fragA, nilaway, toolReason}},
			problems:  []string{`allow entry fragments/a.md ` + nilaway + ` matches nothing`},
		},
		{
			name:      "an allow entry with no reason",
			files:     map[string]string{fragA: runNilAway},
			wantFiles: 1,
			allow:     []allowEntry{{fragA, nilaway, ""}},
			problems:  []string{`allow entry fragments/a.md ` + nilaway + ` has no reason`},
		},
		{name: "a scan that read no file", files: map[string]string{}, problems: []string{"read no file"}},
	}
}

// lessonCases returns the cases of TestScanGeneral for the trial mechanism
// of this repository: a lesson ID of each form, and the word lesson.
func lessonCases() []generalCase {
	return []generalCase{
		{
			name:      "a lesson ID in an old form",
			files:     map[string]string{fragA: "Rule " + oldID + " says so."},
			wantFiles: 1,
			problems:  []string{`fragments/a.md names "I-1" (term ` + lessonRef.String() + `)`},
		},
		{
			name:      "a lesson ID in the new form",
			files:     map[string]string{fragA: "Rule " + newID + " says so."},
			wantFiles: 1,
			problems:  []string{`fragments/a.md names "` + newID + `" (term ` + lessonRef.String() + `)`},
		},
		{
			name:      "the word lesson",
			files:     map[string]string{fragA: "Each Lesson has a file."},
			wantFiles: 1,
			problems:  []string{`fragments/a.md names "Lesson" (term \blessons?\b)`},
		},
	}
}

func TestScanGeneral(t *testing.T) {
	t.Parallel()
	cases := slices.Concat(generalCases(), lessonCases())
	compared := testutil.CountCases(t, 14)
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			fsys := fstest.MapFS{}
			for name, content := range tt.files {
				fsys[name] = &fstest.MapFile{Data: []byte(content)}
			}
			deny := generalDeny()
			scan, err := scanGeneral(fsys, deny, tt.allow)
			if err != nil {
				t.Fatal(err)
			}
			if len(scan.files) != tt.wantFiles || scan.compared != tt.wantFiles*len(deny) {
				t.Errorf("read %d files and compared %d pairs, want %d files and %d pairs",
					len(scan.files), scan.compared, tt.wantFiles, tt.wantFiles*len(deny))
			}
			if !slices.Equal(scan.problems, tt.problems) {
				t.Errorf("problems = %q, want %q", scan.problems, tt.problems)
			}
		})
	}
}

func TestScanGeneralBadPattern(t *testing.T) {
	t.Parallel()
	_, err := scanGeneral(fstest.MapFS{docFile: {Data: []byte("x")}}, []denyTerm{{pattern: "("}}, nil)
	if err == nil {
		t.Error("a deny term that does not compile returned no error")
	}
}

// TestCoreLibraryIsGeneral checks that no file that the core library ships
// names a path, a tool or a convention of this repository. It reads each kind
// of file of the embedded library: YAML, Markdown and the patch of
// TokenEconomizer. The project layer (.agent-team/) is not scanned.
func TestCoreLibraryIsGeneral(t *testing.T) {
	t.Parallel()
	deny := generalDeny()
	scan, err := scanGeneral(corelib.FS, deny, generalAllow())
	if err != nil {
		t.Fatal(err)
	}
	// library.yaml, 6 personas, 1 team and 4 capabilities; 15 fragments, 5
	// protocols and 10 task file templates; the patch of TokenEconomizer.
	checkScanned(t, scan, deny, map[string]int{".yaml": 12, extMarkdown: 30, ".patch": 1})
}

// checkScanned fails t for each problem of scan. It checks that scan read the
// number of files of each extension that wantKinds gives, and compared each
// file with each term of deny.
func checkScanned(t *testing.T, scan generalScan, deny []denyTerm, wantKinds map[string]int) {
	t.Helper()
	for _, p := range scan.problems {
		t.Error(p)
	}
	kinds := map[string]int{}
	for _, f := range scan.files {
		kinds[path.Ext(f)]++
	}
	if !maps.Equal(kinds, wantKinds) {
		t.Errorf("read files by kind %v, want %v", kinds, wantKinds)
	}
	if want := len(scan.files) * len(deny); scan.compared != want || len(deny) != wantTerms {
		t.Errorf("compared %d pairs of %d terms and %d files, want %d pairs of %d terms",
			scan.compared, len(deny), len(scan.files), want, wantTerms)
	}
}
