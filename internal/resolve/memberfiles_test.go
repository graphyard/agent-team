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

	corelib "github.com/graphyard/agent-team/library"
)

// taskFile matches the name of a file or folder of a task folder that belongs
// to one member: brief, report, review, verdict and probes.
var taskFile = regexp.MustCompile(`\b(?:(?:brief|report|review|verdict)` +
	`(?:-(?:<[a-z ]+>|\*|[A-Za-z0-9_]+))*\.md|probes(?:-(?:<[a-z ]+>|[A-Za-z0-9_]+))*/)`)

// The kinds of task files that belong to one member.
const (
	kindBrief   = "brief"
	kindReport  = "report"
	kindReview  = "review"
	kindVerdict = "verdict"
	kindProbes  = "probes"
)

// genericBrief is the brief of any member, as the core prompts write it.
const genericBrief = "brief-<member>.md"

// cleanupExample is the generic example of the cleanup step of the git
// workflow. It names the brief of a developer in each prompt.
const cleanupExample = "/<task id>/brief-developer.md'"

// taskFiles returns each task file name in text, without the cleanup example.
func taskFiles(text string) []string {
	return taskFile.FindAllString(strings.ReplaceAll(text, cleanupExample, ""), -1)
}

// namesOf returns the task file names of the member called member, by kind.
func namesOf(member string) map[string][]string {
	return map[string][]string{
		kindBrief:   {"brief-" + member + ".md"},
		kindReport:  {"report-" + member + ".md"},
		kindReview:  {"review-" + member + ".md"},
		kindVerdict: {"verdict-<n>-" + member + ".md", "verdict-*-" + member + ".md"},
		kindProbes:  {"probes-" + member + "/"},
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

func TestTaskFiles(t *testing.T) {
	t.Parallel()
	text := "`review.md`, `verdict-<n>.md`, verdict-*.md, `brief-developer.md`,\n" +
		"`probes-{x}/`, probes-a-2/**, rm '/w/<task id>/brief-developer.md' and code-review/merge"
	want := []string{"review.md", "verdict-<n>.md", "verdict-*.md", "brief-developer.md", "probes-a-2/"}
	if got := taskFiles(text); !slices.Equal(got, want) {
		t.Errorf("taskFiles = %q, want %q", got, want)
	}
	// The cleanup example excuses only its own text.
	for _, s := range []string{
		"write `brief-developer.md`", "'/w/<task id>/brief-reviewer.md'", "/<task id>/report-developer.md'",
	} {
		if len(taskFiles(s)) != 1 {
			t.Errorf("taskFiles(%q) = %q, want 1 name", s, taskFiles(s))
		}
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
		{genericBrief, "", true},
		{"verdict-<n>-<member>.md", "", true},
		{"brief-a.md", kindBrief, false},
		{"report-a.md", kindReport, false},
		{"review.md", kindReview, false},
		{"review-a.md", kindReview, false},
		{"verdict-<n>.md", kindVerdict, false},
		{"verdict-*.md", kindVerdict, false},
		{"probes-a/", kindProbes, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if kind, ok := ownKind(tt.name, "a-2"); kind != tt.kind || ok != tt.ok {
				t.Errorf("ownKind = %q, %t, want %q, %t", kind, ok, tt.kind, tt.ok)
			}
		})
	}
}

// layerFiles returns the persona and fragment files of the project layer of
// this repository, by their path below .agent-team.
func layerFiles(t *testing.T) map[string]string {
	t.Helper()
	layer := os.DirFS(filepath.Join("..", "..", ".agent-team"))
	files := map[string]string{}
	for _, pattern := range []string{"personas/*.yaml", "fragments/*.md"} {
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

// personaRefs returns the reference of each persona of the core library and
// of files that a member can name: each persona file that patches no persona,
// other than the core base persona, which has no provider. Its text is part
// of each other persona.
func personaRefs(t *testing.T, files map[string]string) []string {
	t.Helper()
	all := map[string][]byte{}
	for name, content := range files {
		all["project:"+name] = []byte(content)
	}
	names, err := fs.Glob(corelib.FS, "personas/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		all["core:"+name], err = fs.ReadFile(corelib.FS, name)
		if err != nil {
			t.Fatal(err)
		}
	}
	var refs []string
	for _, ref := range slices.Sorted(maps.Keys(all)) {
		if !strings.HasSuffix(ref, ".yaml") || ref == "core:"+basePersona {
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

// TestMembersNameOwnTaskFiles gives each persona two members and checks that
// the prompt and the allow rules of each member name only the task files of
// that member, and that they name each kind that the persona writes or reads.
func TestMembersNameOwnTaskFiles(t *testing.T) {
	t.Parallel()
	// The kinds of own files that each persona names.
	kinds := map[string][]string{
		"claude":               nil,
		"lead":                 nil,
		"developer":            {kindReport},
		"reviewer":             {kindReview},
		"adversarial-reviewer": {kindProbes, kindVerdict},
		"process-steward":      {kindBrief, kindReport},
	}
	files := layerFiles(t)
	members := map[string]string{} // member name to persona name
	teamLines := []string{"name: t", "members:"}
	for _, ref := range personaRefs(t, files) {
		persona := path.Base(ref)
		for _, name := range []string{persona, persona + "-2"} {
			members[name] = persona
			teamLines = append(teamLines, "  "+name+": {persona: "+ref+"}")
		}
	}
	files[teamTFile] = strings.Join(teamLines, "\n") + "\n"
	team := build(t, newFixture(t, files), teamT, "")

	personas := map[string]bool{}
	compared := 0
	for _, m := range team.Members {
		persona := members[m.Name]
		personas[persona] = true
		compared++
		rules := effective(t, sub(t, m.Persona, "tools")[keyAllow], m.Allow)
		text := m.Prompt + strings.Join(rules, "\n")
		got := map[string]bool{}
		for _, name := range taskFiles(text) {
			kind, ok := ownKind(name, m.Name)
			if !ok {
				t.Errorf("member %s names %s", m.Name, name)
			} else if kind != "" {
				got[kind] = true
			}
		}
		want, known := kinds[persona]
		if !known {
			t.Errorf("persona %s has no expected kinds", persona)
		}
		if gotKinds := slices.Sorted(maps.Keys(got)); !slices.Equal(gotKinds, want) {
			t.Errorf("member %s names own files of the kinds %q, want %q", m.Name, gotKinds, want)
		}
	}
	const wantPersonas, wantMembers = 6, 12
	if len(personas) != wantPersonas || compared != wantMembers {
		t.Errorf("compared %d personas and %d members, want %d and %d",
			len(personas), compared, wantPersonas, wantMembers)
	}
}
