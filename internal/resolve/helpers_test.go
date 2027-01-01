// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/resolve"
	corelib "github.com/graphyard/agent-team/library"
)

// extCommit is the commit that the fixture library ext pretends to be at.
const extCommit = "0123456789abcdef0123456789abcdef01234567"

const baseText = "You are %s on team %s. You start in %s."

// fragment returns the text of a core fragment without its trailing newlines.
// For a path "<file>#<role>", it returns that role section of a core protocol,
// with the limits of the file filled in.
func fragment(t *testing.T, path string) string {
	t.Helper()
	file, role, section := strings.Cut(path, "#")
	b, err := fs.ReadFile(corelib.FS, file)
	if err != nil {
		t.Fatal(err)
	}
	if !section {
		return strings.TrimRight(string(b), "\n")
	}
	protocol, err := resolve.ReadProtocol(string(b), file)
	if err != nil {
		t.Fatal(err)
	}
	text := protocol.Texts[role]
	if text == "" {
		t.Fatalf("%s has no section %s", file, role)
	}
	for name, n := range protocol.Limits {
		text = strings.ReplaceAll(text, "{{limit."+name+"}}", strconv.Itoa(n))
	}
	return strings.TrimRight(text, "\n")
}

// corePersona is the parent, the prompt and the tool lists of a persona
// file, as written.
type corePersona struct {
	Extends        string         `yaml:"extends"`
	Patches        string         `yaml:"patches"`
	PermissionMode string         `yaml:"permission_mode"`
	Prompt         string         `yaml:"prompt"`
	Tools          map[string]any `yaml:"tools"`
}

// readPersona returns the core persona file path.
func readPersona(t *testing.T, path string) corePersona {
	t.Helper()
	b, err := fs.ReadFile(corelib.FS, path)
	if err != nil {
		t.Fatal(err)
	}
	return parsePersona(t, b)
}

// parsePersona returns the persona file with content b.
func parsePersona(t *testing.T, b []byte) corePersona {
	t.Helper()
	var p corePersona
	err := yaml.Unmarshal(b, &p)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// personaText returns the prompt text of the core persona file path, as
// written, without the trailing newlines.
func personaText(t *testing.T, path string) string {
	t.Helper()
	return strings.TrimRight(readPersona(t, path).Prompt, "\n")
}

// withFragments returns text with each {{include "path"}} replaced by the core
// fragment or role section path, without its trailing newlines, and with the
// includes of that text replaced too.
func withFragments(t *testing.T, text string) string {
	t.Helper()
	matches, err := resolve.IncludeMatches(text, "text")
	if err != nil {
		t.Fatal(err)
	}
	parts, last := make([]string, 0, 2*len(matches)+1), 0
	for _, m := range matches {
		parts = append(parts, text[last:m.Start], withFragments(t, fragment(t, m.Path)))
		last = m.End
	}
	return strings.Join(append(parts, text[last:]), "")
}

// asMember returns text with each {{persona.name}} replaced by name.
func asMember(text, name string) string {
	return strings.ReplaceAll(text, "{{persona.name}}", name)
}

// claudeOf returns the prompt text of the core claude persona for the member
// name of team in the fixture f: the base text, the operating rules, the
// work folder text, the git workflow and the code search text of the core
// base persona, then the text of the claude persona, with the work root
// filled in and without the trailing newline, and with each include expanded.
func claudeOf(t *testing.T, f fixture, name, team string) string {
	t.Helper()
	text := fmt.Sprintf(baseText, name, team, f.root) + "\n\n" + fragment(t, rulesFragment) +
		"\n\n" + fragment(t, workFragment) + "\n\n" + fragment(t, gitFragment) +
		"\n\n" + fragment(t, searchFragment) + "\n\n" + personaText(t, claudePersona)
	return withWorkRoot(f, team, withFragments(t, text))
}

// withWorkRoot returns text with each {{team.work_dir}} replaced by the work
// root of team in the fixture f, each {{repo.path}} by the project root, and
// each {{team.task_templates_dir}} by the folder of the template copies.
func withWorkRoot(f fixture, team, text string) string {
	text = strings.ReplaceAll(text, "{{repo.path}}", f.root)
	text = strings.ReplaceAll(text, "{{team.task_templates_dir}}", strings.TrimSuffix(templatesDir, "/"))
	return strings.ReplaceAll(text, "{{team.work_dir}}", resolve.WorkRoot(f.env.DataDir, f.root, team))
}

// Names that the tests repeat.
const (
	adversarial        = "adversarial-reviewer"
	effortHigh         = "high"
	effortMedium       = "medium"
	lead               = "lead"
	reviewer           = "reviewer"
	stewardName        = "process-steward"
	libCore            = "core"
	libExt             = "ext"
	libProject         = "project"
	teamT              = "project:teams/t"
	teamTFile          = "teams/t.yaml"
	teamPatchFile      = "teams/p.yaml"
	patchFile          = "personas/p.yaml"
	patchRef           = "project:personas/p.yaml"
	extraFragment      = "fragments/extra.md"
	briefProtocol      = "protocols/brief-report.md"
	reviewProtocol     = "protocols/review-round.md"
	verdictProtocol    = "protocols/merge-verdict.md"
	designProtocol     = "protocols/task-design.md"
	rulesFragment      = "fragments/operating-rules.md"
	codingFragment     = "fragments/claude-coding.md"
	doneFragment       = "fragments/definition-of-done.md"
	redRunFragment     = "fragments/red-run.md"
	skillsFragment     = "fragments/skills.md"
	exceptionProtocol  = "protocols/red-run-exception.md"
	qualityFragment    = "fragments/design-quality.md"
	searchFragment     = "fragments/codegraph.md"
	workFragment       = "fragments/work-folder.md"
	gitFragment        = "fragments/git-workflow.md"
	mutantsFragment    = "fragments/mutants.md"
	noChangeFragment   = "fragments/no-worktree-change.md"
	cleanupFragment    = "fragments/task-cleanup.md"
	findingsFragment   = "fragments/own-findings-first.md"
	leadPersona        = "personas/lead.yaml"
	reviewPersona      = "personas/reviewer.yaml"
	adversarialPersona = "personas/adversarial-reviewer.yaml"
	devPersona         = "personas/developer.yaml"
	developer          = "developer"
	toolRead           = "Read"
	toolAgent          = "Agent"
	toolGrep           = "Grep"
	toolGlob           = "Glob"
	toolEdit           = "Edit"
	toolWrite          = "Write"
	toolSearch         = "WebSearch"
	toolSimpleEnglish  = "Skill(plain-english:simple-english)"
	toolSimplify       = "Skill(simplify)"
	denyGitPath        = "Edit(**/.git)"
	denyGitFiles       = "Edit(**/.git/**)"
	denyUserGit        = "Edit(~/.gitconfig)"
	denyUserGitDir     = "Edit(~/.config/git/**)"
	allowCleanup       = "Bash(agent-team task cleanup:*)"
	denyCleanup        = "Bash(agent-team task cleanup*)"
	denyGitOutput      = "Bash(git * --output*)"
	keyAllow           = "allow"
	keyDeny            = "deny"
	reviewFile         = "review-{{persona.name}}.md"
	pairTeam           = "ext:teams/pair"
	defaultTeam        = "core:teams/default"
	changed            = "changed"
	soloPersona        = "personas/x.yaml"
	basePersona        = "personas/base.yaml"
	architectPersona   = "personas/architect.yaml"
	claudePersona      = "personas/claude.yaml"
	claudeRef          = "core:personas/claude"
	soloTeamBody       = "name: t\nmembers:\n  solo: {persona: x}\n"
)

// fixture is a project with the core library, the fixture library ext and
// the project files that a test gives.
type fixture struct {
	env  *resolve.Env
	root string // project root
	dir  string // project folder .agent-team
}

// newFixture writes files (path below .agent-team to content) into a new
// project and returns its environment.
func newFixture(t *testing.T, files map[string]string) fixture {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, project.DirName)
	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		writeFile(t, filepath.Join(dir, name), content)
	}
	core, err := library.Core(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ext, err := library.Load(filepath.Join("testdata", libExt))
	if err != nil {
		t.Fatal(err)
	}
	ext.Commit = extCommit
	set, err := library.NewSet(core, ext, &library.Library{Name: libProject, Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	p := &project.Project{Root: root, Dir: dir, Libraries: []project.LibSpec{{Name: libExt}}}
	env := resolve.NewEnv(p, &project.Lock{}, set)
	env.DataDir = tempDataDir(t)
	env.Sources = testSources()
	return fixture{env: env, root: root, dir: dir}
}

// testSources are the folders of the core sources; resolution does not read
// them.
func testSources() map[string]string {
	return map[string]string{ //nolint:gosec // G101: source names and paths, not credentials
		"plain-english": "/cache/sources/plain-english", "tokeneconomizer": "/cache/sources/tokeneconomizer",
		"codegraph": "/cache/releases/codegraph", "superpowers": "/cache/sources/superpowers",
	}
}

// includeText returns a YAML flow scalar for a prompt that includes path.
func includeText(path string) string {
	return `"{{include \"` + path + `\"}}"`
}

// session writes a session file into a new folder and returns its path.
// An empty content means no session file.
func session(t *testing.T, content string) string {
	t.Helper()
	if content == "" {
		return ""
	}
	path := filepath.Join(t.TempDir(), "session.yaml")
	writeFile(t, path, content)
	return path
}

// with returns a session file body that gives the member lead the with:
// layer body.
func with(body string) string {
	return "members:\n  lead:\n    with: " + body + "\n"
}

// loneLead is with for a default team of the lead only. A lead with a replaced
// prompt takes no role of a protocol, so the other members, which need one, leave
// the team.
func loneLead(body string) string {
	return with(body) + "  adversarial-reviewer: null\n  developer: null\n  reviewer: null\n"
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// vars are the session variables that the tests use.
func vars() resolve.Vars {
	return resolve.Vars{SessionID: "s1", SessionDir: "/sessions/s1"}
}

// member returns the member called name, or fails t.
func member(t *testing.T, team *resolve.Team, name string) *resolve.Member {
	t.Helper()
	for _, m := range team.Members {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no member %s in team %s", name, team.Ref)
	return nil
}

// sub returns m[key] as a map, or fails t.
func sub(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	v, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("%s = %v, want a map", key, m[key])
	}
	return v
}

// model returns a model map.
func model(name, effort string) map[string]any {
	return map[string]any{"name": name, "effort": effort}
}

// build resolves ref with the session content and fails t on an error.
func build(t *testing.T, f fixture, ref, sessionContent string) *resolve.Team {
	t.Helper()
	team, err := f.env.Team(ref, session(t, sessionContent), vars())
	if err != nil {
		t.Fatal(err)
	}
	return team
}

// roleNeed is the text of the error of a need that no member meets, when a
// file of the core declares the need.
func roleNeed(member, protocol, role, needed string) string {
	return "member " + member + ": protocol " + protocol + ": role " + role + " needs a member with the role " +
		needed + ", and the team has none; the need is in core:protocols/" + protocol + ".md"
}

// checkErr fails t unless err contains want, or is nil when want is empty.
func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

// tempDataDir returns a new data folder, which keeps the work root off the
// real one.
func tempDataDir(tb testing.TB) string {
	tb.Helper()
	return filepath.Join(tb.TempDir(), "agent-team")
}
