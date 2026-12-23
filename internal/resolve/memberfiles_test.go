// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// taskFile matches the name of a file or folder of a task folder that belongs
// to one member: brief, report, review, verdict, probes and data. A data
// folder has a name after "data-", so that the folder "data/" is none.
var taskFile = regexp.MustCompile(`\b(?:(?:brief|report|review|verdict)` +
	`(?:-(?:<[a-z ]+>|\*|[A-Za-z0-9_]+))*\.md|probes(?:-(?:<[a-z ]+>|[A-Za-z0-9_]+))*/` +
	`|data(?:-(?:<[a-z ]+>|[A-Za-z0-9_]+))+/)`)

// The kinds of task files that belong to one member.
const (
	kindBrief   = "brief"
	kindReport  = "report"
	kindReview  = "review"
	kindVerdict = "verdict"
	kindProbes  = "probes"
	kindData    = "data"
)

// genericBrief is the brief of any member, as the core prompts write it.
const genericBrief = "brief-<member>.md"

// suffixed is a member whose name starts with the name of another member, "a".
const suffixed = "a-2"

// cleanupExample is the generic example of the cleanup step of the git
// workflow. It names the brief of a developer in each prompt.
const cleanupExample = "/<task id>/briefs/brief-developer.md'"

// templateFile matches the path of a task file template, and the name
// task-brief.md, which belongs to the task and to no member.
var templateFile = regexp.MustCompile(`[^\s'"` + "`" + `]*task-templates/[a-z-]+\.md|\btask-brief\.md`)

// taskFiles returns each task file name in text, without the cleanup example,
// the paths of the templates and task-brief.md.
func taskFiles(text string) []string {
	text = templateFile.ReplaceAllString(strings.ReplaceAll(text, cleanupExample, ""), "")
	return taskFile.FindAllString(text, -1)
}

// namesOf returns the task file names of the member called member, by kind.
// A later round of a brief is a file of its own, "brief-<member>-fix-<n>.md".
func namesOf(member string) map[string][]string {
	return map[string][]string{
		kindBrief: {
			"brief-" + member + ".md", "brief-" + member + "-fix-<n>.md", "brief-" + member + "-fix-*.md",
		},
		kindReport:  {"report-" + member + ".md"},
		kindReview:  {"review-" + member + ".md"},
		kindVerdict: {"verdict-<n>-" + member + ".md", "verdict-*-" + member + ".md"},
		kindProbes:  {"probes-" + member + "/"},
		kindData:    {"data-" + member + "/"},
	}
}

// ownKind returns the kind of name when name is a file of the member called
// member, and "" when it is a generic name. It returns false for any other
// name.
func ownKind(name, member string) (string, bool) {
	kind, _, _ := strings.Cut(strings.TrimSuffix(strings.TrimSuffix(name, "/"), ".md"), "-")
	if slices.Contains(namesOf("<member>")[kind], name) {
		return "", true
	}
	return kind, slices.Contains(namesOf(member)[kind], name)
}

// named is what a text names for one member.
type named struct {
	// kinds holds the kinds of the own files of the member, sorted.
	kinds []string
	// foreign holds each task file name that is neither an own name nor a
	// generic name.
	foreign []string
}

// memberFiles returns what text names for the member called member.
func memberFiles(text, member string) named {
	own := map[string]bool{}
	var foreign []string
	for _, name := range taskFiles(text) {
		kind, ok := ownKind(name, member)
		if !ok {
			foreign = append(foreign, name)
		} else if kind != "" {
			own[kind] = true
		}
	}
	return named{kinds: slices.Sorted(maps.Keys(own)), foreign: foreign}
}

func TestTaskFiles(t *testing.T) {
	t.Parallel()
	text := "`review.md`, `verdict-<n>.md`, verdict-*.md, `brief-developer.md`,\n" +
		"`probes-{x}/`, probes-a-2/**, rm '/w/<task id>/briefs/brief-developer.md' and code-review/merge, " +
		"`brief-a-fix-<n>.md`, brief-a-2-fix-*.md, `brief-<member>-fix-<n>.md`, " +
		"`outputs/data-a-2/**`, data-<member>/, data-<name>/, a data-driven word and a/data/b"
	want := []string{
		"review.md", "verdict-<n>.md", "verdict-*.md", "brief-developer.md", "probes-a-2/",
		"brief-a-fix-<n>.md", "brief-a-2-fix-*.md", "brief-<member>-fix-<n>.md",
		"data-a-2/", "data-<member>/", "data-<name>/",
	}
	if got := taskFiles(text); !slices.Equal(got, want) {
		t.Errorf("taskFiles = %q, want %q", got, want)
	}
	// The cleanup example excuses only its own text.
	texts := []string{
		"write `brief-developer.md`", "'/w/<task id>/brief-developer.md'", "/<task id>/report-developer.md'",
		"'/w/<task id>/brief-developer-fix-<n>.md'",
	}
	compared := 0
	for _, s := range texts {
		compared++
		if len(taskFiles(s)) != 1 {
			t.Errorf("taskFiles(%q) = %q, want 1 name", s, taskFiles(s))
		}
	}
	const wantTexts = 4
	if compared != wantTexts {
		t.Errorf("compared %d texts, want %d", compared, wantTexts)
	}
	// The templates excuse only their own paths and task-brief.md.
	if got := taskFiles("`/s/m/task-templates/report.md`, task-brief.md, `report.md`, review-brief.md"); len(got) != 2 {
		t.Errorf("taskFiles of templates = %q, want report.md and review-brief.md", got)
	}
}

func TestOwnKind(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		kind string
		ok   bool
	}{
		{"brief-a-2.md", kindBrief, true},
		{"report-a-2.md", kindReport, true},
		{"review-a-2.md", kindReview, true},
		{"verdict-<n>-a-2.md", kindVerdict, true},
		{"verdict-*-a-2.md", kindVerdict, true},
		{"probes-a-2/", kindProbes, true},
		{"brief-a-2-fix-<n>.md", kindBrief, true},
		{"brief-a-2-fix-*.md", kindBrief, true},
		{genericBrief, "", true},
		{"brief-<member>-fix-<n>.md", "", true},
		{"brief-<member>-fix-*.md", "", true},
		{"brief-a-fix-<n>.md", kindBrief, false},
		{"brief-a-fix-*.md", kindBrief, false},
		{"brief-a-2-fix-1.md", kindBrief, false},
		{"verdict-<n>-<member>.md", "", true},
		{"brief-a.md", kindBrief, false},
		{"report-a.md", kindReport, false},
		{"review.md", kindReview, false},
		{"review-a.md", kindReview, false},
		{"verdict-<n>.md", kindVerdict, false},
		{"verdict-*.md", kindVerdict, false},
		{"probes-a/", kindProbes, false},
		{"data-a-2/", kindData, true},
		{"data-<member>/", "", true},
		{"data-a/", kindData, false},
		{"data-<name>/", kindData, false},
	}
	compared := testutil.CountCases(t, 26)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if kind, ok := ownKind(tt.name, suffixed); kind != tt.kind || ok != tt.ok {
				t.Errorf("ownKind = %q, %t, want %q, %t", kind, ok, tt.kind, tt.ok)
			}
		})
	}
}

// TestMemberFiles checks the text of a prompt as TestMembersNameOwnTaskFiles
// does. It covers the round files of a brief, `brief-<member>-fix-<n>.md`.
func TestMemberFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		member  string
		text    string
		kinds   []string
		foreign []string
	}{
		{
			"own round file", "lead-2", "`brief-lead-2-fix-<n>.md`, brief-lead-2-fix-*.md",
			[]string{kindBrief},
			nil,
		},
		{
			"round file of a longer name", lead, "`brief-lead-2-fix-<n>.md`",
			nil,
			[]string{"brief-lead-2-fix-<n>.md"},
		},
		{
			"round file of a shorter name", "lead-2", "`brief-lead-fix-*.md`",
			nil,
			[]string{"brief-lead-fix-*.md"},
		},
		{
			"fixed name of another member", lead, "`brief-developer-fix-<n>.md`",
			nil,
			[]string{"brief-developer-fix-<n>.md"},
		},
		{
			"generic next to own", lead, "`brief-<member>-fix-<n>.md`, `brief-lead-fix-<n>.md`",
			[]string{kindBrief},
			nil,
		},
		{"generic only", lead, "`brief-<member>-fix-<n>.md`, `brief-<member>-fix-*.md`", nil, nil},
		// A known limit (ADR 0015): a member name can end in "-fix-" and
		// digits. Then one file name is both the first brief of that member and
		// a round file of another member. The test reads it only as the first
		// brief, so do not give a member such a name.
		{
			"clash, read as a round file", developer, "`brief-developer-fix-1.md`",
			nil,
			[]string{"brief-developer-fix-1.md"},
		},
		{
			"clash, read as a first brief", "developer-fix-1", "`brief-developer-fix-1.md`",
			[]string{kindBrief},
			nil,
		},
		{"own data folder", suffixed, "`outputs/data-a-2/`", []string{kindData}, nil},
		{"data folder of a shorter name", suffixed, "`outputs/data-a/`", nil, []string{"data-a/"}},
		{"generic data folder", suffixed, "`outputs/data-<member>/`", nil, nil},
	}
	compared := testutil.CountCases(t, 11)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := memberFiles(tt.text, tt.member)
			if !slices.Equal(got.kinds, tt.kinds) || !slices.Equal(got.foreign, tt.foreign) {
				t.Errorf("memberFiles = %q, %q, want %q, %q", got.kinds, got.foreign, tt.kinds, tt.foreign)
			}
		})
	}
}

// layerDir is the project layer of this repository, from this package.
func layerDir() string {
	return filepath.Join("..", "..", ".agent-team")
}

// layerFiles returns the persona and fragment files of the project layer of
// this repository, by their path below .agent-team.
func layerFiles(t *testing.T) map[string]string {
	t.Helper()
	layer := os.DirFS(layerDir())
	files := map[string]string{}
	for _, pattern := range []string{personaGlob, fragmentGlob} {
		names, err := fs.Glob(layer, pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			b, err := fs.ReadFile(layer, name)
			if err != nil {
				t.Fatal(err)
			}
			files[name] = string(b)
		}
	}
	return files
}

// adversarialTrial is the trial patch of the adversarial reviewer of this
// project.
const adversarialTrial = "personas/adversarial-reviewer-trial.yaml"

// TestBacklogRowsFragmentIncluded checks that the project personas of the
// developer and of both reviewers include the backlog rows fragment of trial
// L-20261216-f0a26a: it tells a member to report a needed row and not to
// write it. The lead rule 21 is the other half of the trial.
func TestBacklogRowsFragmentIncluded(t *testing.T) {
	t.Parallel()
	const fragment = "fragments/backlog-rows.md"
	files := layerFiles(t)
	if files[fragment] == "" {
		t.Fatalf("project layer has no %s", fragment)
	}
	include := `{{include "` + fragment + `"}}`
	personas := []string{
		"personas/developer-done.yaml", "personas/reviewer-trial.yaml", adversarialTrial,
	}
	compared := 0
	for _, p := range personas {
		compared++
		if !strings.Contains(files[p], include) {
			t.Errorf("%s does not include %s", p, fragment)
		}
	}
	if compared != 3 {
		t.Errorf("compared %d personas, want 3", compared)
	}
}

// TestTrialRulesFollowTemplates checks that two trial rules of the project
// layer follow the core templates: the kind of a round comes from the field
// ROUND, and the process notes of a verdict come after the last section of the
// verdict template.
func TestTrialRulesFollowTemplates(t *testing.T) {
	t.Parallel()
	verdict, err := fs.ReadFile(corelib.FS, "task-templates/verdict.md")
	if err != nil {
		t.Fatal(err)
	}
	_, last, found := strings.Cut(string(verdict), "\n## Not checked\n")
	if !found || strings.Contains(last, "\n## ") {
		t.Fatalf("the last section of the verdict template is not Not checked: %q", last)
	}
	files := layerFiles(t)
	rules := map[string]string{
		"personas/lead-trial.yaml": "counts only a round file whose field `ROUND` is a fix round",
		adversarialTrial:           "at the end of the file, after the section `Not checked`.",
	}
	compared := testutil.CountCases(t, 2)
	for file, rule := range rules {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if !strings.Contains(words(files[file]), rule) {
				t.Errorf("%s lacks %q", file, rule)
			}
		})
	}
}

// personaFiles returns each persona file of the core library and of files,
// the project layer, by its reference with the ".yaml" extension.
func personaFiles(t *testing.T, files map[string]string) map[string][]byte {
	t.Helper()
	all := map[string][]byte{}
	for name, content := range files {
		if strings.HasPrefix(name, "personas/") {
			all["project:"+name] = []byte(content)
		}
	}
	names, err := fs.Glob(corelib.FS, personaGlob)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		all["core:"+name], err = fs.ReadFile(corelib.FS, name)
		if err != nil {
			t.Fatal(err)
		}
	}
	return all
}

// personaRefs returns the reference of each persona of the core library and
// of files that a member can name: each persona file that patches no persona,
// other than the core base persona, which has no provider. Its text is part
// of each other persona.
func personaRefs(t *testing.T, files map[string]string) []string {
	t.Helper()
	all := personaFiles(t, files)
	var refs []string
	for _, ref := range slices.Sorted(maps.Keys(all)) {
		if ref == "core:"+basePersona {
			continue
		}
		var doc struct {
			Patches string `yaml:"patches"`
		}
		err := yaml.Unmarshal(all[ref], &doc)
		if err != nil {
			t.Fatal(err)
		}
		if doc.Patches == "" {
			refs = append(refs, strings.TrimSuffix(ref, ".yaml"))
		}
	}
	return refs
}

// wantMembers is the number of members of the team of twoMembersEach.
const wantMembers = 12

// twoMembersEach builds a team with two members for each persona of
// personaRefs: one named as the persona and one with the suffix -2.
func twoMembersEach(t *testing.T) *resolve.Team {
	t.Helper()
	files := layerFiles(t)
	teamLines := []string{"name: t", "members:"}
	for _, ref := range personaRefs(t, files) {
		persona := path.Base(ref)
		for _, name := range []string{persona, persona + "-2"} {
			teamLines = append(teamLines, "  "+name+": {persona: "+ref+"}")
		}
	}
	files[teamTFile] = strings.Join(teamLines, "\n") + "\n"
	return build(t, newFixture(t, files), teamT, "")
}

// TestMembersNameOwnTaskFiles gives each persona two members and checks that
// the prompt and the allow rules of each member name only the task files of
// that member, and that they name each kind that the persona writes or reads.
func TestMembersNameOwnTaskFiles(t *testing.T) {
	t.Parallel()
	// The kinds of own files that each persona names.
	kinds := map[string][]string{
		"claude":               nil,
		"lead":                 {kindData},
		"developer":            {kindData, kindReport},
		"reviewer":             {kindData, kindReview},
		"adversarial-reviewer": {kindProbes, kindVerdict},
		"process-steward":      {kindBrief, kindData, kindReport},
	}
	team := twoMembersEach(t)

	personas := map[string]bool{}
	compared := 0
	for _, m := range team.Members {
		persona := strings.TrimSuffix(m.Name, "-2")
		personas[persona] = true
		compared++
		rules := effective(t, sub(t, m.Persona, "tools")[keyAllow], m.Allow)
		got := memberFiles(m.Prompt+strings.Join(rules, "\n"), m.Name)
		for _, name := range got.foreign {
			t.Errorf("member %s names %s", m.Name, name)
		}
		want, known := kinds[persona]
		if !known {
			t.Errorf("persona %s has no expected kinds", persona)
		}
		if !slices.Equal(got.kinds, want) {
			t.Errorf("member %s names own files of the kinds %q, want %q", m.Name, got.kinds, want)
		}
	}
	const wantPersonas = 6
	if len(personas) != wantPersonas || compared != wantMembers {
		t.Errorf("compared %d personas and %d members, want %d and %d",
			len(personas), compared, wantPersonas, wantMembers)
	}
}

// codeSpan matches the text of a Markdown code span, or of one line of a
// fenced code block.
var codeSpan = regexp.MustCompile("(?m)`([^`\n]+)`|^```[^\n]*\n((?:[^`\n][^\n]*\n)+)```")

// askingGit matches a git command in a form that Claude Code does not run
// without a question: an option that names another repository or sets a
// configuration value, or git joined to a cd.
var askingGit = regexp.MustCompile(
	`\bgit(?:\s+-[-\w]+(?:=\S+)?)*?\s+(?:-C|-c|--git-dir|--work-tree)\b|\b(?:cd|pushd)\b.*(?:&&|;|\|\|).*\bgit\b`)

// otherRepoGit is the one code span of the git workflow fragment that asks
// the user on purpose: the lead runs git with -C in a repository other than
// the home repository (ADR 0013).
const otherRepoGit = "git -C '<folder>'"

// askingGitSpans returns each code span of text with a git command that
// matches askingGit, other than otherRepoGit.
func askingGitSpans(text string) []string {
	var spans []string
	for _, m := range codeSpan.FindAllStringSubmatch(text, -1) {
		lines := []string{m[1]}
		if m[2] != "" {
			lines = strings.Split(strings.TrimSuffix(m[2], "\n"), "\n")
		}
		for _, line := range lines {
			if line != otherRepoGit && askingGit.MatchString(line) {
				spans = append(spans, line)
			}
		}
	}
	return spans
}

// otherRepoRules returns the number of otherRepoGit code spans in text.
func otherRepoRules(text string) int {
	return strings.Count(text, "`"+otherRepoGit+"`")
}

func TestAskingGitSpans(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text    string
		want    []string
		excused int
	}{
		{"run `git -C '<w>' status`", []string{"git -C '<w>' status"}, 0},
		{"run `git --no-pager -C x log`", []string{"git --no-pager -C x log"}, 0},
		{"run `git -P -C x log`", []string{"git -P -C x log"}, 0},
		{"run `pushd x && git log`", []string{"pushd x && git log"}, 0},
		{"run `git --exec-path=/x -C y log`", []string{"git --exec-path=/x -C y log"}, 0},
		{"run:\n\n```sh\ngit -C y log\n```\n", []string{"git -C y log"}, 0},
		{"write `git -C '<folder>'` in place of `git`", nil, 1},
		{"`git -C '<folder>'` and `git -C '<folder>' status`", []string{"git -C '<folder>' status"}, 1},
		{"run `git -c core.fsmonitor=x status`", []string{"git -c core.fsmonitor=x status"}, 0},
		{"run `git --git-dir=x log`", []string{"git --git-dir=x log"}, 0},
		{"run `git --work-tree x status`", []string{"git --work-tree x status"}, 0},
		{"run `cd '<w>' && git status`", []string{"cd '<w>' && git status"}, 0},
		{"run `cd x; git log`", []string{"cd x; git log"}, 0},
		{"run `git status`, then `cd '<w>'`", nil, 0},
		{"Git with the `-C` option asks, and so does `cd` with `&&`.", nil, 0},
		{"run `git log --oneline a..b`", nil, 0},
		{"git -C outside a code span", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			t.Parallel()
			got, excused := askingGitSpans(tt.text), otherRepoRules(tt.text)
			if !slices.Equal(got, tt.want) || excused != tt.excused {
				t.Errorf("askingGitSpans(%q) = %q, %d, want %q, %d", tt.text, got, excused, tt.want, tt.excused)
			}
		})
	}
}

// TestMembersRunPlainGit checks that no member prompt tells the member to run
// git in a form that asks the user, other than the one rule for a repository
// other than the home repository. Claude Code runs the read-only git commands
// without a question only in their plain form, in the current folder.
func TestMembersRunPlainGit(t *testing.T) {
	t.Parallel()
	team := twoMembersEach(t)
	for _, m := range team.Members {
		for _, span := range askingGitSpans(m.Prompt) {
			t.Errorf("member %s: prompt runs `%s`", m.Name, span)
		}
		if excused := otherRepoRules(m.Prompt); excused != 1 {
			t.Errorf("member %s: prompt has %d rules for another repository, want 1", m.Name, excused)
		}
	}
	if len(team.Members) != wantMembers {
		t.Errorf("compared %d members, want %d", len(team.Members), wantMembers)
	}
}
