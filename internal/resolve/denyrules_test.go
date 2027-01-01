// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// otherReviewer is the name of a second reviewer, which the gap cases use: a
// member whose files no deny rule of the first can name (ADR 0035, K1).
const otherReviewer = "reviewer-2"

// userFileDeny returns the deny rules of the core claude persona for the
// files of the user, after its git rules: the Claude Code config and the
// start files of the shell (ADR 0035).
func userFileDeny() []string {
	return []string{
		"Edit(~/.claude/**)", "Edit(~/.claude.json)", "Edit(~/.bashrc)", "Edit(~/.bash_profile)",
		"Edit(~/.profile)", "Edit(~/.zshenv)", "Edit(~/.zprofile)", "Edit(~/.zshrc)",
	}
}

// The deny rules of the core claude persona for the secrets that a member can
// read as its user (ADR 0053).
const (
	denyEnviron = "Read(//proc/**/environ)"
	denyLogin   = "Read(//**/.credentials.json)"
)

// TestCoreDeniesSecretReads checks that a deny rule of each core member names
// the environment of each process and each login file, and no other file next to
// them.
func TestCoreDeniesSecretReads(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	compared := testutil.CountCases(t, 4*7)
	for _, m := range team.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			deny := ruleStrings(t, sub(t, m.Persona, "tools")[keyDeny])
			for path, want := range map[string]int{
				"/proc/self/environ": 1, "/proc/12/environ": 1, "/proc/12/task/13/environ": 1,
				"/home/u/.claude/.credentials.json": 1, "/p/.agent-team/state/t/claude/s/.credentials.json": 1,
				"/proc/self/status": 0, "/home/u/.claude/projects/p/s.jsonl": 0,
			} {
				compared()
				if got := matchingRules(deny, toolRead, path); len(got) != want {
					t.Errorf("%s: %d rules name it: %v, want %d", path, len(got), got, want)
				}
			}
		})
	}
}

// TestProjectDeniesTokenFile checks that no member of the team of this
// repository can read the file with the login token of the members.
func TestProjectDeniesTokenFile(t *testing.T) {
	t.Parallel()
	_, team := buildProjectLayer(t)
	compared := testutil.CountCases(t, 8)
	for _, m := range team.Members {
		compared()
		if !slices.Contains(ruleStrings(t, sub(t, m.Persona, "tools")[keyDeny]), denyTokenFile) {
			t.Errorf("%s has no rule %s", m.Name, denyTokenFile)
		}
	}
}

// denyTokenFile is the deny rule of the project layer of this repository for
// the file with the login token of the members.
const denyTokenFile = "Read(~/.cache/at-oauth-token)" //nolint:gosec // G101: the name of a file, not a value.

// rootRules returns a rule of tool for each path below the work root of team.
func rootRules(team *resolve.Team, tool string, rels ...string) []string {
	out := make([]string, 0, len(rels))
	for _, rel := range rels {
		out = append(out, tool+"(/"+team.WorkRoot+"/"+rel+")")
	}
	return out
}

// addedDeny returns the deny rules that the core persona of the member name
// adds to the deny list of claude, in the order of its file. root is the
// project root and team gives the work root. The lists are written out here
// on purpose, so that a change of a persona file shows as a failing test.
func addedDeny(root string, team *resolve.Team, name string) []string {
	repo := []string{"Edit(/" + root + "/**)"}
	edit := func(rels ...string) []string { return rootRules(team, toolEdit, rels...) }
	// The instruction files above a worktree: CLAUDE.md and, as the plugin
	// that reads AGENTS.md is on, AGENTS.md (ADR 0041).
	above := edit(
		"CLAUDE.md", "CLAUDE.local.md", "*/CLAUDE.md", "*/CLAUDE.local.md",
		"*/worktrees/CLAUDE.md", "*/worktrees/CLAUDE.local.md",
		"AGENTS.md", "*/AGENTS.md", "*/worktrees/AGENTS.md")
	// The instruction files directly in outputs/. Each member denies them.
	outputs := edit("*/outputs/CLAUDE.md", "*/outputs/CLAUDE.local.md", "*/outputs/AGENTS.md")
	// The lead writes the files of briefs/, so it denies only the instruction
	// files there. Each other member denies the whole folder.
	briefs := edit("*/briefs/**")
	// The findings register of the lead, and the archive, which only the cleanup
	// writes.
	kept := edit("*/findings.md", "archive/**")
	switch name {
	case lead:
		return slices.Concat(above,
			edit("*/briefs/**/CLAUDE.md", "*/briefs/**/CLAUDE.local.md", "*/briefs/**/AGENTS.md"), outputs)
	case developer:
		return slices.Concat(repo, above, outputs, briefs, edit(
			"*/outputs/review-*.md", "*/outputs/verdict-*.md", "*/log.md"), kept,
			edit("*/outputs/probes-*/**"))
	case reviewer, architect:
		return slices.Concat(repo, above, outputs, briefs, edit(
			"*/outputs/report-*.md", "*/outputs/verdict-*.md", "*/log.md"), kept,
			edit("*/outputs/probes-*/**"))
	case adversarial:
		return slices.Concat(repo, above, outputs, briefs, edit(
			"*/outputs/report-*.md", "*/outputs/review-*.md", "*/log.md"), kept,
			rootRules(team, toolRead, "*/outputs/review-*.md", "*/log.md", "*/findings.md",
				"archive/*/findings.md", "archive/*/log.md", "archive/*/outputs/review-*.md", "archive/*/review-*.md"))
	}
	return nil
}

// ruleRegexp returns the regular expression for a path pattern of a Claude
// Code rule, which follows the gitignore rules of docs/30-team-workflow.md:
// "*" and "?" stay in one path segment, "**/" matches no folder or some, and
// "**" crosses folders. The pattern has no leading "/": the caller removes
// the anchor.
func ruleRegexp(pattern string) *regexp.Regexp {
	parts := []string{"^"}
	for i := 0; i < len(pattern); i++ {
		switch {
		case strings.HasPrefix(pattern[i:], "**/"):
			parts = append(parts, "(?:.*/)?")
			i += 2
		case strings.HasPrefix(pattern[i:], "**"):
			parts = append(parts, ".*")
			i++
		case pattern[i] == '*':
			parts = append(parts, "[^/]*")
		case pattern[i] == '?':
			parts = append(parts, "[^/]")
		default:
			parts = append(parts, regexp.QuoteMeta(pattern[i:i+1]))
		}
	}
	return regexp.MustCompile(strings.Join(append(parts, "$"), ""))
}

// ruleMatches reports whether the rule "<tool>(<pattern>)" names path for
// tool. An absolute rule starts with "//", and the path starts with "/": the
// rule loses one "/". A rule that starts with "~" or "**" is compared with
// the path as it is.
func ruleMatches(rule, tool, path string) bool {
	pattern, ok := strings.CutPrefix(rule, tool+"(")
	if !ok {
		return false
	}
	pattern = strings.TrimPrefix(strings.TrimSuffix(pattern, ")"), "/")
	return ruleRegexp(pattern).MatchString(path)
}

// matchingRules returns the rules of deny that name path for tool.
func matchingRules(deny []string, tool, path string) []string {
	var out []string
	for _, rule := range deny {
		if ruleMatches(rule, tool, path) {
			out = append(out, rule)
		}
	}
	return out
}

// TestRuleMatches checks the matcher of the tests with the gitignore rules of
// docs/30-team-workflow.md: "*" stays in one segment, "**" crosses folders,
// and a rule of another tool or another path does not match.
func TestRuleMatches(t *testing.T) {
	t.Parallel()
	const (
		logRule    = "Edit(//w/*/log.md)"
		claudeRule = "Edit(//w/**/CLAUDE.md)"
		treeRule   = "Edit(//w/*/worktrees/*/**/*)"
	)
	tests := []struct {
		rule, tool, path string
		want             bool
	}{
		{logRule, toolEdit, "/w/t1/log.md", true},
		{logRule, toolEdit, "/w/t1/sub/log.md", false},
		{logRule, toolRead, "/w/t1/log.md", false},
		{"Edit(//w/*/brief-*.md)", toolEdit, "/w/t1/brief-a.md", true},
		{"Edit(//w/*/brief-*.md)", toolEdit, "/w/t1/brief-a.txt", false},
		{"Edit(//w/*/worktrees/**)", toolEdit, "/w/t1/worktrees/r/a/b.go", true},
		{"Edit(//w/*/worktrees/**)", toolEdit, "/w/t1/other/r/a.go", false},
		{claudeRule, toolEdit, "/w/CLAUDE.md", true},
		{claudeRule, toolEdit, "/w/a/b/CLAUDE.md", true},
		{claudeRule, toolEdit, "/w/a/XCLAUDE.md", false},
		{treeRule, toolEdit, "/w/t1/worktrees/r/a/b.go", true},
		{treeRule, toolEdit, "/w/t1/worktrees/r/b.go", true},
		{treeRule, toolEdit, "/w/t1/worktrees/b.go", false},
		{"Edit(**/.git)", toolEdit, "/a/b/.git", true},
		{"Edit(**/.git)", toolEdit, "/a/b/.gitignore", false},
		{"Edit(~/.claude/**)", toolEdit, "~/.claude/settings.json", true},
		{"Edit(~/.claude.json)", toolEdit, "~/.claudeXjson", false},
	}
	compared := testutil.CountCases(t, 17)
	for _, tt := range tests {
		t.Run(tt.rule+" "+tt.path, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := ruleMatches(tt.rule, tt.tool, tt.path); got != tt.want {
				t.Errorf("ruleMatches(%q, %q, %q) = %v, want %v", tt.rule, tt.tool, tt.path, got, tt.want)
			}
		})
	}
}

// ruledPath is a tool and the path that it reads or writes.
type ruledPath struct{ tool, path string }

// paths returns the paths as ruledPath values for tool.
func paths(tool string, list ...string) []ruledPath {
	out := make([]ruledPath, 0, len(list))
	for _, p := range list {
		out = append(out, ruledPath{tool, p})
	}
	return out
}

// pathCase holds, for one core member, the paths that its deny list must
// name, the paths that it must not name, and the gap paths that no pattern
// can name (ADR 0035, K1, and ADR 0041). The gap paths match no rule, and the
// test fails when a rule starts to name one, so that the ADR tables and the test
// change together. count is the number of paths of the three lists.
// A copy of a repository below a data or probe folder can hold an instruction
// file, so no rule of the instruction files names one there.
type pathCase struct {
	member               string
	denied, allowed, gap []ruledPath
	count                int
}

// userPaths returns the edits of the files of the user that each member
// denies: the Claude Code config, the start files of the shell and the git
// config.
func userPaths(repo string) []ruledPath {
	return paths(toolEdit, "~/.claude/settings.json", "~/.claude.json", "~/.bashrc", "~/.bash_profile",
		"~/.profile", "~/.zshenv", "~/.zprofile", "~/.zshrc", "~/.gitconfig", "~/.config/git/config",
		repo+".git/config")
}

// pathCases returns the path cases of each core member for the project root
// repo and the work root work, both with a trailing "/". The paths are in a
// task folder t1 with a worktree of the repo agent-team.
func pathCases(repo, work string) []pathCase {
	task := work + "t1/"
	tree := task + "worktrees/agent-team/"
	briefs := task + "briefs/"
	out := task + "outputs/"
	edit := func(list ...string) []ruledPath { return paths(toolEdit, list...) }
	read := func(list ...string) []ruledPath { return paths(toolRead, list...) }
	userFiles, brief, review := userPaths(repo), briefs+"brief-developer.md", out+"review-reviewer.md"
	verdict, report := out+"verdict-1-adversarial-reviewer.md", out+"report-developer.md"
	outInstructions := edit(out+"CLAUDE.md", out+"CLAUDE.local.md", out+"AGENTS.md")
	probe, archive := out+"probes-adversarial-reviewer/", work+"archive/t1/"
	// The findings register with its copy in the archive, and a file of the repository.
	register, repoFindings := []string{task + "findings.md", archive + "findings.md"}, tree+"findings.md"
	notLead := slices.Concat(outInstructions, edit(register...), edit(archive+"outputs/data-developer/a.sh"))
	data := func(name string) string { return out + "data-" + name + "/a.sh" }
	copied := func(name string) string { return out + "data-" + name + "/copy/CLAUDE.md" }
	return []pathCase{
		{
			member: lead,
			denied: slices.Concat(userFiles, edit(
				task+"CLAUDE.md", task+"CLAUDE.local.md", work+"CLAUDE.md",
				task+"worktrees/CLAUDE.md", task+"worktrees/CLAUDE.local.md",
				work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md",
				briefs+"CLAUDE.md", briefs+"sub/CLAUDE.local.md", briefs+"AGENTS.md"), outInstructions),
			// The lead has no main checkout deny: it copies the index from
			// there (ADR 0035, owner decision G2b-31).
			allowed: slices.Concat(edit(
				repo+"internal/x.go", repo+".codegraph/codegraph.db", brief, task+"log.md",
				tree+"main.go", tree+"CLAUDE.md", tree+"AGENTS.md", probe+"a.sh",
				data(lead), copied(lead), probe+"copy/CLAUDE.md"), edit(register...),
				read(task+"log.md", tree+"main.go")),
			gap:   edit(task+"sub/CLAUDE.md", task+"sub/AGENTS.md", task+".claude/AGENTS.md", data(developer), report),
			count: 45,
		},
		{
			member: developer,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", work+"CLAUDE.md", work+"CLAUDE.local.md", task+"CLAUDE.md",
				task+"CLAUDE.local.md", task+"worktrees/CLAUDE.md", task+"worktrees/CLAUDE.local.md",
				brief, briefs+"CLAUDE.md", review, verdict, task+"log.md", probe+"a.sh",
				tree+".git", work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md"), notLead),
			allowed: slices.Concat(edit(
				report, data(developer), tree+"main.go", tree+"CLAUDE.md", tree+"CLAUDE.local.md", tree+"AGENTS.md",
				tree+"docs/a/CLAUDE.md", tree+".claude/rules/x.md", copied(developer), repoFindings),
				read(review, tree+"main.go")),
			gap: edit(out+"report-lead.md", out+"report-reviewer.md", task+"sub/CLAUDE.md",
				task+"sub/AGENTS.md", data(reviewer)),
			count: 51,
		},
		{
			member: reviewer,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", task+"CLAUDE.md", work+"CLAUDE.local.md", task+"worktrees/CLAUDE.md",
				briefs+"brief-reviewer.md", report, verdict, task+"log.md", probe+"a.sh",
				work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md"), notLead),
			allowed: slices.Concat(edit(review, data(reviewer), copied(reviewer), tree+"main.go", tree+"CLAUDE.md",
				tree+"AGENTS.md", repoFindings), read(task+"log.md", report, tree+"main.go"), read(register...)),
			gap: edit(out+"review-"+otherReviewer+".md", task+"sub/CLAUDE.local.md", task+"sub/AGENTS.md",
				data(developer)),
			count: 45,
		},
		{
			member: adversarial,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", task+"CLAUDE.md", task+"worktrees/CLAUDE.local.md", report, review, task+"log.md",
				briefs+"brief-adversarial-reviewer.md", work+"AGENTS.md", task+"AGENTS.md",
				task+"worktrees/AGENTS.md"), notLead,
				read(review, task+"log.md", archive+"log.md", archive+"outputs/review-reviewer.md",
					archive+"review-reviewer.md"), read(register...)),
			allowed: slices.Concat(edit(
				verdict, probe+"a/b.sh", probe+"copy/CLAUDE.md", tree+"main.go", tree+"CLAUDE.md", tree+"AGENTS.md",
				repoFindings), read(repoFindings, briefs+"brief-adversarial-reviewer.md", report, verdict,
				tree+"main.go", repo+"internal/x.go")),
			// The adversarial reviewer can read a data folder of a reviewer: no
			// rule names it, and its brief says that it may not (plan 2.5).
			gap: slices.Concat(edit(out+"verdict-1-"+otherReviewer+".md", out+"probes-"+otherReviewer+"/a.sh",
				task+"sub/AGENTS.md", data(developer)),
				read(out+"verdict-0-"+otherReviewer+".md", data(reviewer))),
			count: 53,
		},
	}
}

// TestDenyRulesMatchPaths checks the deny list of each core member in the
// built output against paths: each path that the member must not write or
// read matches a deny rule, and each path that it must write matches none.
// The gap paths are the boundaries that no pattern can name (see [pathCase]).
func TestDenyRulesMatchPaths(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, defaultTeam, "")
	cases := pathCases(f.root+"/", team.WorkRoot+"/")
	compared := testutil.CountCases(t, 4)
	for _, tt := range cases {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := member(t, team, tt.member)
			deny := effective(t, sub(t, m.Persona, "tools")[keyDeny], m.Deny)
			n := 0
			check := func(kind string, list []ruledPath, wantRule bool) {
				for _, p := range list {
					n++
					got := matchingRules(deny, p.tool, p.path)
					if (len(got) > 0) != wantRule {
						t.Errorf("%s: %s %s %s: matching deny rules %v", tt.member, kind, p.tool, p.path, got)
					}
				}
			}
			check("denied", tt.denied, true)
			check("allowed", tt.allowed, false)
			check("gap", tt.gap, false)
			if n != tt.count {
				t.Errorf("%s: compared %d paths, want %d", tt.member, n, tt.count)
			}
		})
	}
}

// TestNoDenyRuleNamesAWorktreeFile checks the rule of ADR 0035 (owner decision
// G2b-6): no deny rule of the lead, the reviewer or the adversarial reviewer
// names a path that the workflow of the member writes with a command. A deny
// rule can stop such a command, and which command it stops cannot be
// predicted (probe round 2). The paths are the ones that the probes wrote:
// the code search index that the lead copies into a worktree, the build output
// of `make tools` and `make test`, the `CLAUDE.md` and `AGENTS.md` that `git
// worktree add` checks out, and the files of a probe folder that the lead
// deletes. The
// copy of a worktree or a repo in a probe folder holds such a `CLAUDE.md` too.
func TestNoDenyRuleNamesAWorktreeFile(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, defaultTeam, "")
	task := team.WorkRoot + "/t1/"
	tree := task + "worktrees/agent-team/"
	commandOutput := []string{
		tree + "main.go", tree + ".codegraph/codegraph.db", tree + "bin/tool", tree + "coverage.out",
		tree + ".coverage-baseline.json", tree + "docs/a.md", tree + "a/.hidden/b/c/d.go",
	}
	checkedOut := []string{tree + "CLAUDE.md", tree + "CLAUDE.local.md", tree + "AGENTS.md"}
	probeCopy := []string{task + "outputs/probes-adversarial-reviewer/copy/CLAUDE.md"}
	probes := []string{
		task + "outputs/probes-adversarial-reviewer/a.sh", task + "outputs/probes-adversarial-reviewer/out/b.txt",
	}
	// The reviewer denies each probe folder, so it has no probe paths here.
	tests := []struct {
		member string
		paths  []string
		count  int
	}{
		{lead, slices.Concat(commandOutput, checkedOut, probeCopy, probes), 13},
		{reviewer, slices.Concat(commandOutput, checkedOut), 10},
		{adversarial, slices.Concat(commandOutput, checkedOut, probeCopy), 11},
	}
	compared := testutil.CountCases(t, 3)
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := member(t, team, tt.member)
			deny := effective(t, sub(t, m.Persona, "tools")[keyDeny], m.Deny)
			n := 0
			for _, path := range tt.paths {
				n++
				if got := matchingRules(deny, toolEdit, path); len(got) > 0 {
					t.Errorf("%s: %s: matching deny rules %v", tt.member, path, got)
				}
			}
			if n != tt.count {
				t.Errorf("%s: compared %d paths, want %d", tt.member, n, tt.count)
			}
		})
	}
}

// TestProjectStewardAllowRules checks the allow rules that the project persona
// process-steward adds: the commands that its steps run. The steward runs
// make index to write the lesson index and the backlog index again.
func TestProjectStewardAllowRules(t *testing.T) {
	t.Parallel()

	files := layerFiles(t)
	got := written(t, parsePersona(t, []byte(files["personas/process-steward.yaml"])).Tools[keyAllow])
	want := []string{
		"Edit(/{{team.work_dir}}/*/outputs/data-{{persona.name}}/**/*)",
		"Edit(/{{team.work_dir}}/*/outputs/report-{{persona.name}}.md)",
		"Bash(git add:*)", "Bash(git commit:*)", "Bash(make test)", "Bash(make index)",
		"Bash(go run ./cmd/agent-team validate:*)", "Bash(go run ./cmd/agent-team explain:*)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("process-steward allow = %v, want %v", got, want)
	}
}

// TestOnlyTheArchitectWritesADesign checks that each member of the team of this
// repository other than the architect denies the edit of a design file.
func TestOnlyTheArchitectWritesADesign(t *testing.T) {
	t.Parallel()
	_, team := buildProjectLayer(t)
	design := team.WorkRoot + "/t1/outputs/design-" + architect + ".md"
	compared := testutil.CountCases(t, 8)
	for _, m := range team.Members {
		t.Run(m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			deny := effective(t, sub(t, m.Persona, "tools")[keyDeny], m.Deny)
			denied := len(matchingRules(deny, toolEdit, design)) > 0
			if want := m.Name != architect; denied != want {
				t.Errorf("denies the edit of a design: %v, want %v", denied, want)
			}
		})
	}
}

// TestProjectLayerDenyRules checks the deny rules that this repository adds
// in its project layer (ADR 0035): the rules of the project persona
// process-steward. The core has the rules for findings.md (ADR 0049). The
// project patch of claude no longer sets the permission mode.
func TestProjectLayerDenyRules(t *testing.T) {
	t.Parallel()
	files := layerFiles(t)
	const work, repo = "/w/team", "/r/proj"
	deny := func(file string) []string {
		return written(t, parsePersona(t, []byte(files[file])).Tools[keyDeny])
	}
	steward := deny("personas/process-steward.yaml")
	wantSteward := []string{
		"Edit(/{{team.work_dir}}/*/outputs/design-*.md)",
		"Edit(/{{team.work_dir}}/archive/**)", "Edit(/{{repo.path}}/**)",
		"Edit(/{{team.work_dir}}/CLAUDE.md)", "Edit(/{{team.work_dir}}/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/*/CLAUDE.md)", "Edit(/{{team.work_dir}}/*/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)", "Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/AGENTS.md)", "Edit(/{{team.work_dir}}/*/AGENTS.md)",
		"Edit(/{{team.work_dir}}/*/worktrees/AGENTS.md)",
		"Edit(/{{team.work_dir}}/*/outputs/CLAUDE.md)", "Edit(/{{team.work_dir}}/*/outputs/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/*/outputs/AGENTS.md)", "Edit(/{{team.work_dir}}/*/briefs/**)",
		"Edit(/{{team.work_dir}}/*/outputs/review-*.md)", "Edit(/{{team.work_dir}}/*/outputs/verdict-*.md)",
		"Edit(/{{team.work_dir}}/*/log.md)", "Edit(/{{team.work_dir}}/*/findings.md)",
		"Edit(/{{team.work_dir}}/*/outputs/probes-*/**)",
	}
	other := map[string][]string{
		"personas/process-steward.yaml": wantSteward,
		adversarialTrial:                {"Edit(/{{team.work_dir}}/*/outputs/design-*.md)"},
		"personas/claude.yaml":          {"Skill(simplify)", "Bash(go clean*)", denyTokenFile},
	}
	for file, want := range other {
		if got := deny(file); !slices.Equal(got, want) {
			t.Errorf("%s: deny = %v, want %v", file, got, want)
		}
	}
	if mode := parsePersona(t, []byte(files["personas/claude.yaml"])).PermissionMode; mode != "" {
		t.Errorf("project claude patch sets permission_mode %v: the core persona sets it", mode)
	}
	fill := strings.NewReplacer("{{team.work_dir}}", work, "{{repo.path}}", repo)
	rules := make([]string, 0, len(steward))
	for _, r := range steward {
		rules = append(rules, fill.Replace(r))
	}
	// The steward writes its report, and the files of its worktree.
	task := work + "/t1-process/"
	allowed := []string{
		task + "outputs/report-process-steward.md", task + "outputs/data-process-steward/a.py",
		task + "worktrees/proj/.agent-team/feedback/lessons/I-1.md",
		task + "worktrees/proj/docs/80-development/40-backlog.md", task + "worktrees/proj/CLAUDE.md",
		task + "worktrees/proj/AGENTS.md",
		// The item files, the two folders of the lessons that left the live folder, and the lesson index.
		task + "worktrees/proj/docs/80-development/backlog/B-001.md",
		task + "worktrees/proj/.agent-team/feedback/lessons/done/I-1.md",
		task + "worktrees/proj/.agent-team/feedback/lessons/retired/I-1.md",
		task + "worktrees/proj/.agent-team/feedback/lessons-index.md",
	}
	denied := []string{
		repo + "/x.go", work + "/archive/t1/outputs/report-developer.md", task + "briefs/brief-process-steward.md",
		task + "log.md", task + "findings.md",
		task + "outputs/review-reviewer.md", task + "outputs/verdict-1-adversarial-reviewer.md",
		task + "outputs/probes-adversarial-reviewer/a.sh", task + "outputs/AGENTS.md",
		work + "/CLAUDE.md", task + "CLAUDE.local.md", task + "worktrees/CLAUDE.md",
		work + "/AGENTS.md", task + "AGENTS.md", task + "worktrees/AGENTS.md",
	}
	n := 0
	for _, p := range allowed {
		n++
		if got := matchingRules(rules, toolEdit, p); len(got) > 0 {
			t.Errorf("process-steward must write %s, but %v deny it", p, got)
		}
	}
	for _, p := range denied {
		n++
		if len(matchingRules(rules, toolEdit, p)) == 0 {
			t.Errorf("no process-steward deny rule names %s", p)
		}
	}
	if n != 25 {
		t.Errorf("compared %d paths, want 25", n)
	}
}
