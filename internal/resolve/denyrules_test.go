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

// addedDeny returns the deny rules that the core persona of the member name
// adds to the deny list of claude, in the order of its file. root is the
// project root and team gives the work root. The lists are written out here
// on purpose, so that a change of a persona file shows as a failing test.
func addedDeny(root string, team *resolve.Team, name string) []string {
	rule := func(tool string, rels ...string) []string {
		out := make([]string, 0, len(rels))
		for _, rel := range rels {
			out = append(out, tool+"(/"+team.WorkRoot+"/"+rel+")")
		}
		return out
	}
	repo := []string{"Edit(/" + root + "/**)"}
	edit := func(rels ...string) []string { return rule(toolEdit, rels...) }
	// The instruction files above a worktree: CLAUDE.md and, as the plugin
	// that reads AGENTS.md is on, AGENTS.md (ADR 0041).
	above := edit(
		"CLAUDE.md", "CLAUDE.local.md", "*/CLAUDE.md", "*/CLAUDE.local.md",
		"*/worktrees/CLAUDE.md", "*/worktrees/CLAUDE.local.md",
		"AGENTS.md", "*/AGENTS.md", "*/worktrees/AGENTS.md")
	switch name {
	case lead:
		return above
	case developer:
		return slices.Concat(repo, above, edit(
			"*/brief-*.md", "*/review-*.md", "*/verdict-*.md", "*/log.md", "*/probes-*/**"))
	case reviewer:
		return slices.Concat(repo, above, edit(
			"*/brief-*.md", "*/report-*.md", "*/verdict-*.md", "*/log.md", "*/probes-*/**"))
	case adversarial:
		return slices.Concat(repo, above, edit(
			"*/brief-*.md", "*/report-*.md", "*/review-*.md", "*/log.md"),
			rule(toolRead, "*/review-*.md", "*/log.md"))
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
// can name (ADR 0035, K1, and ADR 0041). The gap paths match no rule, and the test fails
// when a rule starts to name one, so that the ADR tables and the test change
// together. count is the number of paths of the three lists.
type pathCase struct {
	member               string
	denied, allowed, gap []ruledPath
	count                int
}

// pathCases returns the path cases of each core member for the project root
// repo and the work root work, both with a trailing "/". The paths are in a
// task folder t1 with a worktree of the repo agent-team.
func pathCases(repo, work string) []pathCase {
	task := work + "t1/"
	tree := task + "worktrees/agent-team/"
	edit := func(list ...string) []ruledPath { return paths(toolEdit, list...) }
	read := func(list ...string) []ruledPath { return paths(toolRead, list...) }
	userFiles := edit("~/.claude/settings.json", "~/.claude.json", "~/.bashrc", "~/.bash_profile", "~/.profile",
		"~/.zshenv", "~/.zprofile", "~/.zshrc", "~/.gitconfig", "~/.config/git/config", repo+".git/config")
	probe := task + "probes-adversarial-reviewer/"
	verdict := task + "verdict-1-adversarial-reviewer.md"
	return []pathCase{
		{
			member: lead,
			denied: slices.Concat(userFiles, edit(
				task+"CLAUDE.md", task+"CLAUDE.local.md", work+"CLAUDE.md",
				task+"worktrees/CLAUDE.md", task+"worktrees/CLAUDE.local.md",
				work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md")),
			// The lead has no main checkout deny: it copies the index from
			// there (ADR 0035, owner decision G2b-31).
			allowed: slices.Concat(edit(
				repo+"internal/x.go", repo+".codegraph/codegraph.db", task+"brief-developer.md", task+"log.md",
				task+"findings.md", tree+"main.go", tree+"CLAUDE.md", tree+"AGENTS.md", probe+"a.sh"),
				read(task+"log.md", tree+"main.go")),
			gap:   edit(task+"sub/CLAUDE.md", task+"sub/AGENTS.md", task+".claude/AGENTS.md"),
			count: 33,
		},
		{
			member: developer,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", work+"CLAUDE.md", work+"CLAUDE.local.md", task+"CLAUDE.md",
				task+"CLAUDE.local.md", task+"worktrees/CLAUDE.md", task+"worktrees/CLAUDE.local.md",
				task+"brief-developer.md", task+"review-reviewer.md", verdict, task+"log.md", probe+"a.sh",
				tree+".git", work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md")),
			allowed: slices.Concat(edit(
				task+"report-developer.md", tree+"main.go", tree+"CLAUDE.md", tree+"CLAUDE.local.md", tree+"AGENTS.md",
				tree+"docs/a/CLAUDE.md", tree+".claude/rules/x.md"), read(task+"review-reviewer.md", tree+"main.go")),
			gap: edit(task+"report-lead.md", task+"report-reviewer.md", task+"sub/CLAUDE.md",
				task+"sub/AGENTS.md"),
			count: 40,
		},
		{
			member: reviewer,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", task+"CLAUDE.md", work+"CLAUDE.local.md", task+"worktrees/CLAUDE.md",
				task+"brief-reviewer.md", task+"report-developer.md", verdict, task+"log.md", probe+"a.sh",
				work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md")),
			allowed: slices.Concat(edit(task+"review-reviewer.md", tree+"main.go", tree+"CLAUDE.md", tree+"AGENTS.md"),
				read(task+"log.md", task+"report-developer.md", tree+"main.go")),
			gap:   edit(task+"review-"+otherReviewer+".md", task+"sub/CLAUDE.local.md", task+"sub/AGENTS.md"),
			count: 33,
		},
		{
			member: adversarial,
			denied: slices.Concat(userFiles, edit(
				repo+"internal/x.go", task+"CLAUDE.md", task+"worktrees/CLAUDE.local.md",
				task+"brief-adversarial-reviewer.md", task+"report-developer.md", task+"review-reviewer.md",
				task+"log.md", work+"AGENTS.md", task+"AGENTS.md", task+"worktrees/AGENTS.md"),
				read(task+"review-reviewer.md", task+"log.md")),
			allowed: slices.Concat(edit(
				verdict, probe+"a/b.sh", tree+"main.go", tree+"CLAUDE.md", tree+"AGENTS.md"), read(
				task+"brief-adversarial-reviewer.md", task+"report-developer.md", verdict, tree+"main.go",
				repo+"internal/x.go")),
			gap: slices.Concat(edit(task+"verdict-1-"+otherReviewer+".md", task+"probes-"+otherReviewer+"/a.sh",
				probe+"copy/CLAUDE.md", task+"sub/AGENTS.md"), read(task+"verdict-0-"+otherReviewer+".md")),
			count: 38,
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
	team := build(t, f, defaultTeam, withAdversarial)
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
	team := build(t, f, defaultTeam, withAdversarial)
	task := team.WorkRoot + "/t1/"
	tree := task + "worktrees/agent-team/"
	commandOutput := []string{
		tree + "main.go", tree + ".codegraph/codegraph.db", tree + "bin/tool", tree + "coverage.out",
		tree + ".coverage-baseline.json", tree + "docs/a.md", tree + "a/.hidden/b/c/d.go",
	}
	checkedOut := []string{tree + "CLAUDE.md", tree + "CLAUDE.local.md", tree + "AGENTS.md"}
	probeCopy := []string{task + "probes-adversarial-reviewer/copy/CLAUDE.md"}
	probes := []string{task + "probes-adversarial-reviewer/a.sh", task + "probes-adversarial-reviewer/out/b.txt"}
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
		"Bash(git add:*)", "Bash(git commit:*)", "Bash(make test)", "Bash(make index)",
		"Bash(go run ./cmd/agent-team validate:*)", "Bash(go run ./cmd/agent-team explain:*)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("process-steward allow = %v, want %v", got, want)
	}
}

// TestProjectLayerDenyRules checks the deny rules that this repository adds
// in its project layer (ADR 0035): the findings.md read deny of the
// adversarial reviewer, which is a trial file of this project and so never in
// the core, and the rules of the project persona process-steward. The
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
		"Edit(/{{team.work_dir}}/archive/**)", "Edit(/{{repo.path}}/**)",
		"Edit(/{{team.work_dir}}/CLAUDE.md)", "Edit(/{{team.work_dir}}/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/*/CLAUDE.md)", "Edit(/{{team.work_dir}}/*/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.md)", "Edit(/{{team.work_dir}}/*/worktrees/CLAUDE.local.md)",
		"Edit(/{{team.work_dir}}/AGENTS.md)", "Edit(/{{team.work_dir}}/*/AGENTS.md)",
		"Edit(/{{team.work_dir}}/*/worktrees/AGENTS.md)",
		"Edit(/{{team.work_dir}}/*/brief-*.md)", "Edit(/{{team.work_dir}}/*/review-*.md)",
		"Edit(/{{team.work_dir}}/*/verdict-*.md)", "Edit(/{{team.work_dir}}/*/log.md)",
		"Edit(/{{team.work_dir}}/*/probes-*/**)",
	}
	other := map[string][]string{
		"personas/process-steward.yaml": wantSteward,
		adversarialTrial:                {"Read(/{{team.work_dir}}/*/findings.md)"},
		"personas/claude.yaml":          {"Skill(simplify)", "Bash(go clean*)"},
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
		task + "report-process-steward.md", task + "worktrees/proj/.agent-team/feedback/lessons/I-1.md",
		task + "worktrees/proj/docs/80-development/40-backlog.md", task + "worktrees/proj/CLAUDE.md",
		task + "worktrees/proj/AGENTS.md",
		// The item files, the two folders of the lessons that left the live folder, and the lesson index.
		task + "worktrees/proj/docs/80-development/backlog/B-001.md",
		task + "worktrees/proj/.agent-team/feedback/lessons/done/I-1.md",
		task + "worktrees/proj/.agent-team/feedback/lessons/retired/I-1.md",
		task + "worktrees/proj/.agent-team/feedback/lessons-index.md",
	}
	denied := []string{
		repo + "/x.go", work + "/archive/t1/log.md", task + "brief-process-steward.md", task + "log.md",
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
	if n != 19 {
		t.Errorf("compared %d paths, want 19", n)
	}
}
