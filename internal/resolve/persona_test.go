// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

func TestExtendsChainBaseFirst(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, "core:teams/default", "")
	tests := []struct {
		member, ref string
		model       map[string]any
		tools       map[string]any
		prompt      string
	}{
		{
			lead, "core:personas/lead", model("opus", effortMedium),
			workTools(f.root, team),
			claudeOf(t, f, lead, "default") + "\n\n" +
				asMember(withWorkRoot(f, "default", withFragments(t, personaText(t, leadPersona))), lead) + "\n",
		},
		{
			developer, "core:personas/developer", model("sonnet", effortMedium),
			map[string]any{
				keyAllow: anys(slices.Concat(claudeAllow(), []string{toolSimplify}, devRules(team))...),
				keyDeny:  anys(append(rulesBut(claudeDeny(), toolAgent), addedDeny(f.root, team, developer)...)...),
			},
			claudeOf(t, f, developer, "default") + "\n\n" +
				withFragments(t, personaText(t, devPersona)) + "\n",
		},
		{
			reviewer, "core:personas/reviewer", model("opus", "high"),
			map[string]any{
				keyAllow: anys(append(claudeAllow(), reviewRules(team)...)...),
				keyDeny:  anys(append(claudeDeny(), addedDeny(f.root, team, reviewer)...)...),
			},
			claudeOf(t, f, reviewer, "default") + "\n\n" +
				asMember(withFragments(t, personaText(t, reviewPersona)), reviewer) + "\n",
		},
		{
			adversarial, "core:personas/adversarial-reviewer", model("opus", "high"),
			map[string]any{
				keyAllow: anys(append(claudeAllow(), verdictRules(team)...)...),
				keyDeny:  anys(append(claudeDeny(), addedDeny(f.root, team, adversarial)...)...),
			},
			claudeOf(t, f, adversarial, "default") + "\n\n" +
				asMember(withFragments(t, personaText(t, adversarialPersona)), adversarial) + "\n",
		},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			m := member(t, team, tt.member)
			if m.PersonaRef != tt.ref {
				t.Errorf("PersonaRef = %q, want %q", m.PersonaRef, tt.ref)
			}
			if !reflect.DeepEqual(m.Persona["model"], tt.model) {
				t.Errorf("model = %v, want %v", m.Persona["model"], tt.model)
			}
			if got := sub(t, m.Persona, "tools"); !reflect.DeepEqual(got, tt.tools) {
				t.Errorf("tools = %v, want %v", got, tt.tools)
			}
			if personaPrompt(t, m) != tt.prompt {
				t.Errorf("Prompt = %q, want %q", personaPrompt(t, m), tt.prompt)
			}
			if m.Workdir != f.root {
				t.Errorf("Workdir = %q, want %q", m.Workdir, f.root)
			}
			if got := m.Sources[0].Path; got != basePersona {
				t.Errorf("first source = %q, want the base persona", got)
			}
			compared()
		})
	}
}

// workRules returns the Edit rules of the core lead for the work root of
// team: the Markdown files at the top of each task folder and in its briefs/,
// and the data folder of the lead.
func workRules(team *resolve.Team) []string {
	return rootRules(team, toolEdit, "*/*.md", "*/briefs/*.md", "*/outputs/data-"+lead+"/**/*")
}

// commandRules returns the rules of the core lead for the commands of
// agent-team.
func commandRules() []string { return []string{allowTaskCheck, allowCleanup, allowStatus} }

// rulesBut returns the rules other than rule.
func rulesBut(rules []string, rule string) []string {
	return slices.DeleteFunc(rules, func(r string) bool { return r == rule })
}

// devRules returns the edit rules of the core developer for the work root
// of team: its data folder and its report in each task folder, and each file
// in a worktree.
func devRules(team *resolve.Team) []string {
	return rootRules(team, toolEdit,
		"*/outputs/data-"+developer+"/**/*", "*/outputs/report-"+developer+".md", "*/worktrees/*/**/*")
}

// reviewRules returns the edit rules of the core reviewer for the work root
// of team: its data folder and its review file in each task folder.
func reviewRules(team *resolve.Team) []string {
	return rootRules(team, toolEdit, "*/outputs/data-"+reviewer+"/**/*", "*/outputs/"+asMember(reviewFile, reviewer))
}

// architectRules returns the edit rules of the core architect for the work root
// of team: its data folder, its design file and its review file in each task
// folder.
func architectRules(team *resolve.Team) []string {
	return rootRules(team, toolEdit, "*/outputs/data-"+architect+"/**/*",
		"*/outputs/design-"+architect+".md", "*/outputs/"+asMember(reviewFile, architect))
}

// verdictRules returns the allow rules that the core adversarial reviewer
// adds for the work root of team: its verdict files and its probes folder.
func verdictRules(team *resolve.Team) []string {
	return rootRules(team, toolEdit,
		"*/outputs/verdict-*-"+adversarial+".md", "*/outputs/probes-"+adversarial+"/**/*")
}

// workTools returns the tools value of the core lead persona: the lists of
// the core claude persona plus [workRules] and the deny rules of
// [addedDeny]. root is the project root.
func workTools(root string, team *resolve.Team) map[string]any {
	return map[string]any{
		keyAllow: anys(slices.Concat(claudeAllow(), workRules(team), commandRules())...),
		keyDeny:  anys(append(rulesBut(claudeDeny(), denyCleanup), addedDeny(root, team, lead)...)...),
	}
}

// claudeAllow returns the allow rules of the core claude persona, in the
// order of its file.
func claudeAllow() []string {
	return append([]string{toolRead, toolGrep, toolGlob, toolSimpleEnglish}, readGit()...)
}

// claudeDeny returns the deny rules of the core claude persona, in the order
// of its file: Agent first.
func claudeDeny() []string {
	return slices.Concat(
		[]string{toolAgent, denyCleanup, denyGitOutput, denyGitPath, denyGitFiles, denyUserGit, denyUserGitDir},
		userFileDeny(), []string{denyEnviron, denyLogin})
}

// readGit returns the read-only git rules that each core member allows, in
// the order of the persona files.
func readGit() []string {
	return []string{
		"Bash(git status:*)", "Bash(git log:*)", "Bash(git diff:*)", "Bash(git show:*)",
		"Bash(git rev-parse:*)", "Bash(git worktree list:*)",
	}
}

// anys returns rules as a list of the persona format.
func anys(rules ...string) []any {
	out := make([]any, 0, len(rules))
	for _, r := range rules {
		out = append(out, r)
	}
	return out
}

func TestCorePersonaTools(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, defaultTeam, "")
	if !strings.HasPrefix(workRules(team)[0], "Edit(//") {
		t.Fatalf("rule %q does not start with Edit(//", workRules(team)[0])
	}
	const explore = "mcp__codegraph__codegraph_explore"
	// Each core member reads git without a question and cannot write a
	// file with git --output. The persona lists do not name SendMessage and
	// ListAgents: claude.Map sets them.
	allowed := func(rules ...string) []string {
		out := slices.Concat(claudeAllow(), []string{explore}, rules)
		slices.Sort(out)
		return out
	}
	denied := func(rules ...string) []string {
		out := append(claudeDeny(), rules...)
		slices.Sort(out)
		return out
	}
	solo := build(t, newFixture(t, map[string]string{
		soloPersona: "extends: core:personas/claude\n", teamTFile: soloTeamBody,
	}), teamT, "")
	withArchitect := newFixture(t, architectFiles(t))
	designed, designedRoot := build(t, withArchitect, defaultTeam, ""), withArchitect.root
	tests := []struct {
		member      string
		team        *resolve.Team
		allow, deny []string
	}{
		{
			lead, team, allowed(slices.Concat(skillRules(), workRules(team), commandRules())...),
			rulesBut(denied(addedDeny(f.root, team, lead)...), denyCleanup),
		},
		{reviewer, team, allowed(reviewRules(team)...), denied(addedDeny(f.root, team, reviewer)...)},
		{adversarial, team, allowed(verdictRules(team)...), denied(addedDeny(f.root, team, adversarial)...)},
		{
			developer, team, allowed(slices.Concat(devRules(team), skillRules(), []string{toolSimplify})...),
			rulesBut(denied(addedDeny(f.root, team, developer)...), toolAgent),
		},
		{"solo", solo, allowed(), denied()},
		{
			architect, designed, allowed(architectRules(designed)...),
			denied(addedDeny(designedRoot, designed, architect)...),
		},
	}
	compared := testutil.CountCases(t, 6)
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			m := member(t, tt.team, tt.member)
			tools := sub(t, m.Persona, "tools")
			if got := effective(t, tools[keyAllow], m.Allow); !slices.Equal(got, tt.allow) {
				t.Errorf("allow = %v, want %v", got, tt.allow)
			}
			if got := effective(t, tools[keyDeny], m.Deny); !slices.Equal(got, tt.deny) {
				t.Errorf("deny = %v, want %v", got, tt.deny)
			}
			compared()
		})
	}
}

// effective returns the sorted union of the persona rules list and the
// capability rules caps, as the Claude settings get them.
func effective(t *testing.T, list any, caps []string) []string {
	t.Helper()
	out := append(ruleStrings(t, list), caps...)
	slices.Sort(out)
	return slices.Compact(out)
}

func TestBaseAddDirs(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, defaultTeam, "")
	if team.WorkRoot == "" {
		t.Fatal("WorkRoot is empty")
	}
	for _, name := range coreMembers() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := member(t, team, name).Persona["add_dirs"]
			if !reflect.DeepEqual(got, []any{team.WorkRoot}) {
				t.Errorf("add_dirs = %v, want [%s]", got, team.WorkRoot)
			}
		})
	}
}

// steps returns the numbers of the numbered list items of text, in order.
func steps(text string) []string {
	var out []string
	for line := range strings.Lines(text) {
		n, _, ok := strings.Cut(line, ". ")
		if ok && n != "" && strings.Trim(n, "0123456789") == "" {
			out = append(out, n)
		}
	}
	return out
}

// gitWorkflowPhrases returns the phrases that the git workflow fragment
// must contain.
func gitWorkflowPhrases() []string {
	return []string{
		"task/<task id>", "The lead creates one worktree", "One member at a time", claudeMD, ".claude/rules/",
		"Do not use `git stash`", "WIP commit", "--no-verify", "secrets", "amend", "fast-forward",
		"merge commit", "conflict", "never push", "order", "log.md", "force-push", "`-2`", "--no-track",
		"Members do not create or remove worktrees",
		"the reviewer runs `git fetch`, then\n`git diff <remote>/<default branch>...task/<task id>`",
		"A member that is not on the `developer` persona commits only",
		"rebase onto `<remote>/<default branch>`",
		"In the main checkout, the lead only runs git, to fetch, to add worktrees\n" +
			"  and to check and land a task, and the commands of `agent-team`.",
		"runs `cd '<main checkout>'` again when it is done there",
		"run each command of the task in its\n  worktree", "In the main checkout, run `git fetch`.",
		"Run `git worktree add --no-track -b task/<task id> '<task folder>/worktrees/<repo name>'",
		"Each member runs git in the folder where its shell is, without `-C`",
		"run `cd '<folder>'` as a tool call of its\n  own",
		"The lead starts in the main checkout of the home repository",
		"All worktrees of a repository share its\n  branches",
		"Commit only after the checks", "quote their output in your report",
		"A brief does not set commit trailers or attribution lines",
		"follows the rules of the repository for them",
		"These iron git rules hold whatever the rules of a repository\nsay", "Nobody force-pushes.",
		"Nobody runs `git stash`", "A member other than the lead never pushes",
		"The lead pushes only to land a task, and only when the user asks",
		"opens a pull request\nonly when the user asks",
		"Run `git push <remote> task/<task id>:<default branch>`",
		"If the push is refused, stop and ask the user", "Never force the push",
		"The lead never switches branches, merges or fast-forwards in the main\n  checkout",
		"is the request of the user to commit there", "It is not a request",
		"also when a rule of the repository puts worktrees in another",
		"In a repository other than the home repository, the lead does not `cd`",
		"check of the lead after a `cd '<worktree>'` is\n  `git rev-parse --show-toplevel`",
		"If it does not print the path of the\n  worktree, stop and ask the user",
		"`git -C '<folder>'` in place of `git`",
		"only after the landing\n  check. In each repository",
		"reviewer does not commit",
		"The rules of the home project load for each member", "follow its rules too",
		"the rules of the repository that you",
	}
}

// TestCleanupOrder checks the order of the cleanup in the prompt of the lead: the
// plan comes before the flag --apply, and a stopped task needs a question first.
func TestCleanupOrder(t *testing.T) {
	t.Parallel()
	prompt := personaText(t, leadPersona)
	_, after, found := strings.Cut(prompt, includeOf("protocols/red-run-exception.md#lead"))
	if !found || !strings.HasPrefix(strings.TrimSpace(after), includeOf(cleanupFragment)) {
		t.Errorf("the lead does not include %s after its protocols", cleanupFragment)
	}
	const task = "'{{team.work_dir}}/<task id>'"
	checkInOrder(t, words(fragment(t, cleanupFragment)), 17, []string{
		"Cleanup is a step of each task, not a later job. It is only for you: no other member cleans up.",
		"after each repository of the task landed, or when the user stops the task.",
		"1. Make sure that each member stopped its work on the task. Write your last entry in `log.md`. " +
			"After this step, nobody writes in the task folder.",
		"2. In the main checkout of the home project, run `agent-team task cleanup " + task + "`.",
		"it removes nothing.",
		"3. Read the plan. If it names a path, a worktree or a branch that is not of this task, " +
			"stop and ask the user.",
		"4. After a landing that the user approved, run the command again with the flag: " +
			"`agent-team task cleanup --apply " + task + "`. Do not ask again.",
		"For a task that the user stopped, and for an old task folder, show the plan to the user and ask " +
			"before you run it.",
		"5. Make sure that the output ends with `cleanup done` or `nothing to do`. " +
			"Tell the user where the archive is.",
		"The command copies each file of the task folder, except the worktrees, to " +
			"`{{team.work_dir}}/archive/<task id>/`.",
		"If the command refuses, stops or is missing, tell the user, with its output and what it says to do.",
		"Do not clean up by hand, and do not move, change or unlock a thing to get past a refusal, " +
			"unless the user says so.",
		"After a stop, the same command goes on where it stopped.",
		"Use the flag `--keep-branch` only when the user said to keep the branch of a task that did not land.",
		"At the start of each new task, look for old tasks: 1. List the task folders in " +
			"`{{team.work_dir}}`. Skip `archive/`.",
		"2. In the main checkout of each repository of the new task, run `git worktree list`.",
		"3. Report each task folder or worktree that has no open task. 4. Clean it up only when the user says so.",
	})
}

// TestOnlyTheLeadCleansUp checks each member of the core team and of the team of
// this project: only the lead has the cleanup step and may run the command. A
// member could else remove a worktree in which someone works.
func TestOnlyTheLeadCleansUp(t *testing.T) {
	t.Parallel()
	_, project := buildProjectLayer(t)
	core := build(t, newFixture(t, nil), defaultTeam, "")
	members := slices.Concat(core.Members, project.Members)
	compared := testutil.CountCases(t, 4+8)
	for _, m := range members {
		t.Run(m.PersonaRef+"/"+m.Name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want := 0
			if m.Name == lead {
				want = 1
			}
			for _, text := range []string{"\n## Cleanup\n", "`agent-team task cleanup --apply '"} {
				if got := strings.Count(m.Prompt, text); got != want {
					t.Errorf("the prompt has %q %d times, want %d", text, got, want)
				}
			}
			tools := sub(t, m.Persona, "tools")
			mayRun := slices.Contains(effective(t, tools[keyAllow], m.Allow), allowCleanup)
			mayNot := slices.Contains(effective(t, tools[keyDeny], m.Deny), denyCleanup)
			if mayRun != (want == 1) || mayNot != (want == 0) {
				t.Errorf("the allow rule is there: %t, and the deny rule: %t", mayRun, mayNot)
			}
		})
	}
}

// TestNoRecursiveDelete checks that no file of the core library and no persona or
// fragment of the project layer tells a member to run find with -delete on a
// folder. A rule that forbids it names the command with no folder.
func TestNoRecursiveDelete(t *testing.T) {
	t.Parallel()
	deny := []denyTerm{{"find\\s[^`]+\\s-delete", "find . -type f -delete"}}
	layer := fstest.MapFS{}
	for name, text := range layerFiles(t) {
		layer[name] = &fstest.MapFile{Data: []byte(text)}
	}
	for name, files := range map[string]fs.FS{libCore: corelib.FS, libProject: layer} {
		scan, err := scanGeneral(files, deny, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(scan.problems) > 0 {
			t.Errorf("%s: %v", name, scan.problems)
		}
	}
}

// leadPhrases returns the phrases that the lead prompt must contain.
func leadPhrases() []string {
	return []string{
		"Do not write code", genericBrief, "`developer`", "`reviewer`",
		"`review-<member>.md`", "only when the user asks", "Clean up",
		"tell it to commit its work on `task/<task id>`",
		"`task/<task id>:<default branch>`", "Do not merge or fast-forward in the main checkout",
		"Write literal paths in commands, not shell variables",
		"This rule is about\nthe `Edit` and `Write` tools and changes to code.",
		"The git and code search steps of the workflow are\nallowed",
		"Hand each brief to its member, for example `developer` or `reviewer`,\nas the section Hand-offs says.",
	}
}

// TestRuleFragments checks that each text that states a shared rule includes
// the fragment of the rule.
func TestRuleFragments(t *testing.T) {
	t.Parallel()

	cases := []struct{ name, text, fragment string }{
		{"definition of done", fragment(t, doneFragment), mutantsFragment},
		{"tests of the adversarial reviewer", personaText(t, adversarialPersona), mutantsFragment},
		{"worktree of the adversarial reviewer", personaText(t, adversarialPersona), noChangeFragment},
		{"worktree of the reviewer", personaText(t, reviewPersona), noChangeFragment},
		{"findings of the adversarial reviewer", fragment(t, verdictProtocol), findingsFragment},
		{"findings of the reviewer", fragment(t, reviewProtocol), findingsFragment},
	}
	compared := testutil.CountCases(t, 6)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			if !strings.Contains(tc.text, includeOf(tc.fragment)) {
				t.Errorf("the text does not include %s", tc.fragment)
			}
		})
	}
}

// promptCase is a text of the core library: the steps that it numbers, the
// phrases that it must hold and those that it must not hold.
type promptCase struct {
	name, text string
	steps      []string // numbered steps, or nil for no check
	contains   []string
	absent     []string
}

// destructivePromptCase returns the case of rule 1 of the operating rules.
func destructivePromptCase(t *testing.T) promptCase {
	t.Helper()
	return promptCase{
		"destructive commands", words(fragment(t, rulesFragment)), nil,
		[]string{
			"1. **No destructive command on a path that can be wrong.** A variable or a `$(...)` " +
				"that can be empty or unset never decides what `rm`, `find -delete`, `mv`, `cp`,",
			"Write the path out.",
			"set it in the same command. Put each variable part in quotes with `:?`, and `--` before the path: " +
				"`rm -r -- \"${D:?}\"/*`, and `cd \"${D:?}\"` before a delete.",
			"The path must also be in a place that you know:",
			"Never delete a root, a home, a temporary folder itself or the top of a repository.",
			"Anything else: ask.",
		},
		[]string{rmRF},
	}
}

// folderPromptCases returns the cases of the texts that name the folders of a
// task folder.
func folderPromptCases(t *testing.T) []promptCase {
	t.Helper()
	return []promptCase{
		{
			"work folder layout", words(withFragments(t, fragment(t, workFragment))), nil,
			[]string{
				"briefs/ brief-<member>.md", "outputs/ report-<member>.md",
				"findings.md # the lead: each finding of the task with its state, from the first finding on",
				"data-<member>/ # each other member: its scripts, data and long material",
				"probes-<member>/ # the adversarial reviewer: its probe scripts, their output and long material",
				"The lead makes `briefs/` and `outputs/` when it makes the task folder.",
				"`agent-team task check` and a field of a brief name a task file without its folder: " +
					"the folder follows from the name.",
				"To use a probe script of another member, read it. Copy it into your own folder in `outputs/` " +
					"or into a scratch folder outside the work folder, and run the copy. " +
					"Never write in the folder of another member. Your own folder also holds your long material. " +
					"A clone of a repository goes in a scratch folder outside the work folder only, " +
					"not in a folder of the task.",
				"A run of the team keeps its `status.md` and its `log.md` in a folder of its own in the " +
					"work folder, for example `<date>-run-<name>/`. That folder is not a task folder. " +
					"The folder `archive/` is not a task folder either. " +
					"It keeps a copy of each file of a finished task, without its worktrees.",
			},
			nil,
		},
		{
			"lead folders", words(personaText(t, leadPersona)), nil,
			[]string{
				"In the work folder, edit only the Markdown files at the top of a task folder and in its " +
					"`briefs/`, and the files of your `outputs/data-{{persona.name}}/`, " +
					"not the files in `worktrees/`. If the code must change,",
				"5. Clean up the task (see \"Cleanup\").",
				"the task folder with its `briefs/` and `outputs/`, and the worktrees",
			},
			nil,
		},
		{
			"long material", words(fragment(t, rulesFragment)), nil,
			[]string{
				"Put long material in your own folder under `outputs/` in the task folder, " +
					"and give the path of the file.",
			},
			nil,
		},
		{
			"change brief", words(fragment(t, "task-templates/change-brief.md")), nil,
			[]string{"FILE TO WRITE: <the name of the output file of the member, without its folder>"},
			nil,
		},
		{
			"review brief", words(fragment(t, "task-templates/review-brief.md")), nil,
			[]string{
				"FILE TO WRITE: <the name of the output file of the member, without its folder>",
				"READ FIRST: <the files to read before the member writes its own findings: no report, " +
					"no other review, no verdict and not findings.md>",
			},
			nil,
		},
		{
			"verdict brief", words(fragment(t, "task-templates/verdict-brief.md")), nil,
			[]string{
				"MAY NOT READ: <the review files, findings.md, log.md, status.md, the notes of the lead, " +
					"each earlier verdict and each data folder of a reviewer in outputs/>",
				"READ FIRST: <the files to read before the member writes its own findings: no report>",
			},
			nil,
		},
		{
			"review template", words(fragment(t, "task-templates/review.md")), nil,
			[]string{findingForm},
			nil,
		},
		{
			"verdict template", words(fragment(t, "task-templates/verdict.md")), nil,
			[]string{findingForm},
			nil,
		},
	}
}

// findingForm starts the line of the section Findings in the template of a
// review and of a verdict.
const findingForm = "Write each finding with its ID, its rank (P0, P1 or P2), its "

func TestCorePromptText(t *testing.T) {
	t.Parallel()
	tests := []promptCase{
		{
			"coding workflow", fragment(t, codingFragment),
			[]string{"1", "2", "3", "4", "5"},
			[]string{"/simplify"},
			[]string{"Commit", "push", "rebase"},
		},
		{
			// The steps of a task, of its cleanup, and of the look for old tasks.
			"lead", withFragments(t, personaText(t, leadPersona)),
			[]string{"1", "2", "3", "4", "5", "1", "2", "3", "4", "5", "1", "2", "3", "4"},
			leadPhrases(),
			[]string{"The user gives it to that member", "Give each brief to its member"},
		},
		{
			"reviewer", withFragments(t, personaText(t, reviewPersona)), nil,
			[]string{reviewFile, "Do not change"},
			nil,
		},
		{
			"work folder", withFragments(t, fragment(t, workFragment)), nil,
			[]string{
				"{{team.work_dir}}", genericBrief, "report-<member>.md", "review-<member>.md",
				"log.md", "<repo name>/", "rules 2 and 9",
				"If you are not the lead", "A reviewer writes `review-<member>.md`",
				"No member writes a `CLAUDE.md`, `CLAUDE.local.md` or `AGENTS.md` in\n" +
					"the work folder outside `worktrees/`",
				"A `CLAUDE.md` or `AGENTS.md` of a repository in a worktree is part of\nthe code",
				"The main checkout of the home project is\n`{{repo.path}}`",
			},
			nil,
		},
		{
			"git workflow", fragment(t, gitFragment), nil,
			gitWorkflowPhrases(),
			[]string{
				"<default>...", "stop the process first", "brief-*.md", "(rule 8)", "force-pushes unless",
				"You start in the main checkout", "unless the user asks.\n", "Run `ls '",
				"The lead merges", "Bring work in with a fast-forward", "and to land the work",
				"git -C <", "cd <", "git -C '<w", "git -C '<m", "git branch", "git worktree remove", "Cleanup",
			},
		},
		{
			"code search", fragment(t, searchFragment), nil,
			[]string{
				"projectPath", "`cp -R '<main checkout>/.codegraph' '<worktree>/.codegraph'`",
				"`codegraph sync '<worktree>'`", "lock", "Read", "Grep",
				"skip steps 2 to 4", "Never stop a process that you did not start", "codegraph serve",
			},
			[]string{"stop here", "sync <"},
		},
	}
	compared := testutil.CountCases(t, 15)
	for _, tt := range append(append(tests, destructivePromptCase(t)), folderPromptCases(t)...) {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			compared()
			if tt.steps != nil && !slices.Equal(steps(tt.text), tt.steps) {
				t.Errorf("steps = %v, want %v", steps(tt.text), tt.steps)
			}
			for _, w := range tt.contains {
				if !strings.Contains(tt.text, w) {
					t.Errorf("text has no %q", w)
				}
			}
			for _, w := range tt.absent {
				if strings.Contains(tt.text, w) {
					t.Errorf("text has %q", w)
				}
			}
		})
	}
}

// TestCorePromptsForbidOnly makes sure that each core prompt names a
// dangerous command only in a line that forbids it.
func TestCorePromptsForbidOnly(t *testing.T) {
	t.Parallel()
	texts := map[string]string{
		codingFragment: fragment(t, codingFragment), gitFragment: fragment(t, gitFragment),
		searchFragment: fragment(t, searchFragment),
		workFragment:   withFragments(t, fragment(t, workFragment)),
		leadPersona:    withFragments(t, personaText(t, leadPersona)),
		reviewPersona:  withFragments(t, personaText(t, reviewPersona)),
	}
	danger := []string{rmRF, "git stash", "codegraph init", "codegraph unlock", "git branch -D", "--force"}
	found := 0
	for name, text := range texts {
		for line := range strings.Lines(text) {
			for _, d := range danger {
				if !strings.Contains(line, d) {
					continue
				}
				found++
				if !forbids(line, d) {
					t.Errorf("%s: %q names %q but does not forbid it", name, strings.TrimSpace(line), d)
				}
			}
		}
	}
	if found == 0 {
		t.Error("no line names a dangerous command; the check compared nothing")
	}
}

// rmRF is the recursive delete that the core prompts only forbid.
const rmRF = "rm -rf"

// forbids reports whether line forbids the command cmd: a word that forbids
// comes before the first cmd in line.
func forbids(line, cmd string) bool {
	before, _, ok := strings.Cut(line, cmd)
	if !ok {
		return false
	}
	l := strings.ToLower(before)
	return strings.Contains(l, "not ") || strings.Contains(l, "never") || strings.Contains(l, "nobody")
}

func TestForbids(t *testing.T) {
	t.Parallel()
	tests := []struct {
		line, cmd string
		want      bool
	}{
		{"Run `rm -rf` on the folder.", rmRF, false},
		{"Run `rm -rf x`, not `rm -f`.", rmRF, false},
		{"Never write `rm -rf`.", rmRF, true},
		{"Do not use `git stash`.", "git stash", true},
		{"Nobody runs `codegraph init`.", "codegraph init", true},
		{"Do not use `git stash`.", rmRF, false},
	}
	for _, tt := range tests {
		t.Run(tt.line+" "+tt.cmd, func(t *testing.T) {
			t.Parallel()
			if got := forbids(tt.line, tt.cmd); got != tt.want {
				t.Errorf("forbids(%q) = %v, want %v", tt.line, got, tt.want)
			}
		})
	}
}

// TestOwnAddDirsReplaceWorkRoot pins the list rule for add_dirs: a persona
// that sets its own list replaces the list of base and loses the work root.
func TestOwnAddDirsReplaceWorkRoot(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: core:personas/developer\nadd_dirs: [/x]\n",
		teamTFile:   soloTeamBody + "  lead: {persona: \"core:personas/lead\"}\n",
	})
	team := build(t, f, teamT, "")
	if got := member(t, team, "solo").Persona["add_dirs"]; !reflect.DeepEqual(got, []any{"/x"}) {
		t.Errorf("add_dirs = %v, want [/x] without the work root %s", got, team.WorkRoot)
	}
}

func TestExtendsCycle(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	_, err := f.env.Team("ext:teams/cycle", "", vars())
	checkErr(t, err, "member x: extends cycle: a -> b -> a")
	if !errors.Is(err, resolve.ErrExtendsCycle) {
		t.Error("err does not match ErrExtendsCycle")
	}
	ce, ok := errors.AsType[*resolve.CycleError](err)
	if !ok || !reflect.DeepEqual(ce.Chain, []string{"a", "b", "a"}) {
		t.Errorf("CycleError = %+v, want chain a b a", ce)
	}
}

func TestProjectPatchAppliesInsideChain(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"personas/zz-claude.yaml": "patches: " + claudeRef + "\nbudget_usd: 3\nmodel: {effort: low}\n",
	})
	team := build(t, f, "core:teams/default", "")
	tests := []struct {
		member string
		effort string
	}{
		{lead, effortMedium},   // lead sets effort above the patched base
		{reviewer, effortHigh}, // reviewer sets effort above the patched base
		{developer, "low"},     // developer takes the patched base value
		{adversarial, effortHigh},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := member(t, team, tt.member)
			if m.Persona["budget_usd"] != 3 {
				t.Errorf("budget_usd = %v, want 3 from the patch", m.Persona["budget_usd"])
			}
			if got := sub(t, m.Persona, "model")["effort"]; got != tt.effort {
				t.Errorf("effort = %v, want %s", got, tt.effort)
			}
		})
	}
}

func TestProjectPersonaWithoutPatches(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nmodel: {name: haiku}\n",
		teamTFile:   soloTeamBody,
	})
	team := build(t, f, teamT, "")
	m := member(t, team, "solo")
	if m.PersonaRef != "project:personas/x" {
		t.Errorf("PersonaRef = %q", m.PersonaRef)
	}
	if got := m.Persona["model"]; !reflect.DeepEqual(got, model("haiku", effortMedium)) {
		t.Errorf("model = %v", got)
	}
	if team.Name != "t" || team.Ref != teamT {
		t.Errorf("team = %s %s", team.Name, team.Ref)
	}
}

func TestPromptLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile: "patches: core:personas/lead\nprompt: PATCH\n",
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n" +
			"    with: {prompt: WITH}\n",
	})
	team := build(t, f, teamT, with("{prompt: SESSION}"))
	want := claudeOf(t, f, lead, "t") + "\n\n" +
		asMember(withWorkRoot(f, "t", withFragments(t, personaText(t, leadPersona))), lead) +
		"\n\nPATCH\n\nWITH\n\nSESSION\n"
	if got := personaPrompt(t, member(t, team, lead)); got != want {
		t.Errorf("Prompt = %q, want %q", got, want)
	}
	lower := claudeOf(t, f, lead, "default") + "\n\n" +
		asMember(withWorkRoot(f, "default", withFragments(t, personaText(t, leadPersona))), lead) + "\n\nPATCH"
	tests := []struct {
		name, session, want string
	}{
		{"replace", loneLead("{prompt_mode: replace, prompt: ONLY}"), "ONLY\n"},
		{"append", with("{prompt: MORE}"), lower + "\n\nMORE\n"},
		{"replace with empty", loneLead("{prompt_mode: replace, prompt: \"\"}"), ""},
		{"empty adds nothing", with("{prompt: \"\"}"), lower + "\n"},
		{"null removes", loneLead("{prompt: null}"), ""},
		{"crlf lower", loneLead("{prompt_mode: replace, prompt: \"A\\r\\n\"}"), "A\n"},
		{"block text", with("{prompt: \"MORE\\n\\n\\n\"}"), lower + "\n\nMORE\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := personaPrompt(t, member(t, build(t, f, "", tt.session), lead)); got != tt.want {
				t.Errorf("Prompt = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPromptListRejected(t *testing.T) {
	t.Parallel()
	const list = "prompt: [{text: X}]"
	msg := func(file string) string {
		return file + ": prompt is a list; write one text, for example:\n" +
			"prompt: |\n  {{include \"fragments/base.md\"}}"
	}
	f := newFixture(t, map[string]string{teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n"})
	patched := newFixture(t, map[string]string{patchFile: "patches: core:personas/lead\n" + list + "\n"})
	teamWith := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n    with: {" + list + "}\n",
	})
	sf := session(t, with("{"+list+"}"))
	extFile := "ext:personas/oldlist.yaml"
	extSF := session(t, "members:\n  old: {persona: \"ext:personas/oldlist\"}\n")
	extMsg := extFile + ": prompt is a list; library ext uses the old list form." +
		" Run update to move it to a newer version, or ask its owner to convert it"
	tests := []struct {
		name string
		f    fixture
		ref  string
		sf   string
		file string
		lib  string
	}{
		{"project patch", patched, "", "", patchRef, ""},
		{"team with", teamWith, teamT, "", "project:" + teamTFile, ""},
		{"session with", f, teamT, sf, sf, ""},
		{"extension library", f, "", extSF, extFile, libExt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := tt.f.env.Team(tt.ref, tt.sf, vars())
			if !errors.Is(err, resolve.ErrPromptList) {
				t.Fatalf("err = %v, want ErrPromptList", err)
			}
			pe, ok := errors.AsType[*resolve.PromptListError](err)
			if !ok || pe.File != tt.file || pe.Library != tt.lib {
				t.Fatalf("PromptListError = %+v, want file %q, library %q", pe, tt.file, tt.lib)
			}
			want := msg(tt.file)
			if tt.lib != "" {
				want = extMsg
			}
			if got := pe.Error(); got != want {
				t.Errorf("message = %q, want %q", got, want)
			}
			checkErr(t, err, want)
		})
	}
}

func TestPromptVariablesInFragment(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: |\n  Before {{include \"project:fragments/v.md\"}} after.\n",
		"fragments/v.md": "repo {{repo.path}} and {{ persona.name }}\n\n",
		teamTFile:        soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	if want := "Before repo " + f.root + " and solo after.\n"; personaPrompt(t, m) != want {
		t.Errorf("Prompt = %q, want %q", personaPrompt(t, m), want)
	}
	t.Run("value that looks like an include", func(t *testing.T) {
		t.Parallel()
		weird := newFixture(t, map[string]string{
			soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\nprompt: \"Root: {{repo.path}}\"\n",
			teamTFile:   soloTeamBody,
		})
		const name = `a{{include "x.md"}}b`
		weird.env.Project.Root = filepath.Join(weird.root, name)
		got := personaPrompt(t, member(t, build(t, weird, teamT, ""), "solo"))
		if want := "Root: " + weird.env.Project.Root + "\n"; got != want {
			t.Errorf("Prompt = %q, want %q", got, want)
		}
	})
}

func TestPromptSources(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: |\n  {{include \"project:fragments/a.md\"}}\n",
		fragA:     "A {{include \"./b.md\"}}\n",
		fragB:     "B\n",
		teamTFile: soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	if want := "A B\n"; personaPrompt(t, m) != want {
		t.Errorf("Prompt = %q, want %q", personaPrompt(t, m), want)
	}
	n := map[string]int{}
	for _, s := range m.Sources {
		n[s.Path]++
	}
	for _, p := range []string{"fragments/a.md", "fragments/b.md"} {
		if n[p] != 1 {
			t.Errorf("source %s appears %d times, want 1", p, n[p])
		}
	}
}

// A repeated include in one layer is a build error. Two layers can include
// the same fragment: each layer adds its text once.
func TestPromptRepeatedInclude(t *testing.T) {
	t.Parallel()
	frag := includeOf("project:" + fragA)
	tests := []struct {
		name, prompt, want string
		wantErr            bool
	}{
		{"one layer", frag + frag, "", true},
		{"two layers", "Child " + frag, "Rule.\n\nChild Rule.\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{
				"personas/parent.yaml": "extends: " + claudeRef + "\nprompt_mode: replace\n" +
					"prompt: " + includeText("project:"+fragA) + "\n",
				soloPersona: "extends: parent\nprompt: '" + tt.prompt + "'\n",
				fragA:       "Rule.\n",
				teamTFile:   soloTeamBody,
			})
			team, err := f.env.Team(teamT, "", vars())
			if tt.wantErr {
				if !errors.Is(err, resolve.ErrIncludeRepeat) {
					t.Fatalf("err = %v, want ErrIncludeRepeat", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := personaPrompt(t, member(t, team, "solo")); got != tt.want {
				t.Errorf("Prompt = %q, want %q", got, tt.want)
			}
		})
	}
}

// An include expands only in prompt: in env it stays as text. The merged
// prompt of the persona has no trailing newline; the member prompt ends
// with one.
func TestIncludeOnlyInPrompt(t *testing.T) {
	t.Parallel()
	inc := includeText("project:" + fragA)
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\n" +
			"prompt: " + inc + "\nenv: {NOTE: " + inc + "}\n",
		fragA:     "A\n\n",
		teamTFile: soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	env, ok := m.Persona["env"].(map[string]any)
	if got, want := env["NOTE"], `{{include "project:fragments/a.md"}}`; !ok || got != want {
		t.Errorf("env NOTE = %v, want %q", got, want)
	}
	if got := m.Persona["prompt"]; got != "A" {
		t.Errorf("Persona prompt = %q, want %q", got, "A")
	}
	if personaPrompt(t, m) != "A\n" {
		t.Errorf("Prompt = %q, want %q", personaPrompt(t, m), "A\n")
	}
}

func TestNullRemovesKey(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		patchFile: "patches: core:personas/base\nbudget_usd: 5\n",
	})
	team := build(t, f, "", with("{budget_usd: null}"))
	tests := []struct {
		member string
		want   any
	}{
		{lead, nil},
		{reviewer, 5},
	}
	for _, tt := range tests {
		t.Run(tt.member, func(t *testing.T) {
			t.Parallel()
			got, ok := member(t, team, tt.member).Persona["budget_usd"]
			if tt.want == nil && ok {
				t.Errorf("budget_usd = %v, want no key", got)
			}
			if tt.want != nil && got != tt.want {
				t.Errorf("budget_usd = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMemberWithAndSessionOverride(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  lead:\n    persona: core:personas/lead\n" +
			"    with: {model: {name: sonnet}}\n",
		// The base gets low, so that medium can come only from the lead persona.
		"personas/zz-claude.yaml": "patches: " + claudeRef + "\nmodel: {effort: low}\n",
	})
	tests := []struct {
		name, session string
		want          map[string]any
	}{
		{"with", "", model("sonnet", effortMedium)},
		{"session", with("{model: {name: haiku}}"), model("haiku", effortMedium)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := member(t, build(t, f, teamT, tt.session), lead).Persona["model"]
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("model = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVariables(t *testing.T) {
	t.Parallel()
	const all = "{{session.id}}|{{ session.dir }}|{{team.name}}|{{persona.name}}|" +
		"{{repo.path}}|{{machine}}|{{member.workdir}}"
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nworkdir: \"{{repo.path}}/sub\"\n" +
			"env: {ALL: \"" + all + "\"}\n" +
			"prompt_mode: replace\nprompt: |\n  " + all + "\n\n  {{include \"project:fragments/v.md\"}}\n",
		"fragments/v.md": "fragment " + all + "\n\n\n",
		teamTFile:        soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	want := "s1|/sessions/s1|t|solo|" + f.root + "|local|" + f.root + "/sub"
	tests := []struct {
		name string
		got  any
		want string
	}{
		{"env", sub(t, m.Persona, "env")["ALL"], want},
		{"workdir", m.Persona["workdir"], f.root + "/sub"},
		{"Workdir", m.Workdir, f.root + "/sub"},
		{"prompt", personaPrompt(t, m), want + "\n\nfragment " + want + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestUnknownVariable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		session string
		want    string
	}{
		{"text", nil, with("{env: {A: \"{{nope}}\"}}"), "unknown variable {{nope}}"},
		{
			"fragment",
			map[string]string{"fragments/f.md": "{{ also.nope }}\n"},
			with("{prompt: \"{{include \\\"project:fragments/f.md\\\"}}\"}"), "unknown variable {{also.nope}}",
		},
		{
			"workdir uses member.workdir", nil,
			with("{workdir: \"{{member.workdir}}/x\"}"), "unknown variable {{member.workdir}}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, "member lead: ")
			checkErr(t, err, tt.want)
			if !errors.Is(err, resolve.ErrUnknownVariable) {
				t.Error("err does not match ErrUnknownVariable")
			}
			if _, ok := errors.AsType[*resolve.UnknownVariableError](err); !ok {
				t.Error("err is not an *UnknownVariableError")
			}
		})
	}
}

func TestLiteralBracesKept(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	team := build(t, f, "", loneLead("{prompt_mode: replace, prompt: \"{{ .Foo }} {{Bar}}\"}"))
	if got := personaPrompt(t, member(t, team, lead)); got != "{{ .Foo }} {{Bar}}\n" {
		t.Errorf("Prompt = %q", got)
	}
}

func TestRender(t *testing.T) {
	t.Parallel()
	v := map[string]string{"a.b": "X", "c": "Y"}
	tests := []struct {
		name, in, want, err string
		vars                map[string]string
	}{
		{"empty", "", "", "", v},
		{"words", "no variables", "no variables", "", v},
		{"two", "{{a.b}}-{{ c }}", "X-Y", "", v},
		{"go template", "{{ .Foo }}", "{{ .Foo }}", "", v},
		{"upper case", "{{A}}", "{{A}}", "", v},
		{"unknown", "{{ d }}", "", "unknown variable {{d}}", v},
		{"nil vars", "{{x}}", "", "unknown variable {{x}}", nil},
		{"source hyphen", "{{source.x-y}}", "Z", "", map[string]string{"source.x-y": "Z"}},
		{"unknown source hyphen", "{{ source.a-b }}", "", "unknown variable {{source.a-b}}", v},
		{"text hyphen", "Use {{issue-number}} here.", "Use {{issue-number}} here.", "", v},
		{"dotted hyphen", "{{x-y.z}}", "{{x-y.z}}", "", map[string]string{"x-y.z": "Z"}},
		{"hyphen after dot", "{{a.b-c}}", "{{a.b-c}}", "", map[string]string{"a.b-c": "Z"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := resolve.Render(tt.in, tt.vars)
			checkErr(t, err, tt.err)
			if tt.err != "" && !errors.Is(err, resolve.ErrUnknownVariable) {
				t.Errorf("err = %v, want ErrUnknownVariable", err)
			}
			if got != tt.want {
				t.Errorf("Render = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnknownKeyInPersonaFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		files   map[string]string
		session string
		want    string
	}{
		{"library", nil, "members:\n  bad: {persona: \"ext:personas/bad\"}\n", "ext:personas/bad.yaml"},
		{
			libProject,
			map[string]string{"personas/odd.yaml": "extends: " + claudeRef + "\nshade: blue\n"},
			"members:\n  odd: {persona: odd}\n", "project:personas/odd.yaml",
		},
		{
			"patch",
			map[string]string{patchFile: "patches: core:personas/base\nshade: blue\n"},
			"", patchRef,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.files)
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, tt.want)
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}

func TestUnknownTool(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, allow, err string
	}{
		{"misspelled", "[Bsh]", "member lead: unknown tool Bsh"},
		{"pattern", "[\"Bash(git:*)\", \"Read(./src/**)\"]", ""},
		{"bad pattern", "[\"Bsh(git:*)\"]", "unknown tool Bsh(git:*)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, with("{tools: {allow: "+tt.allow+"}}")), vars())
			checkErr(t, err, tt.err)
			if tt.err != "" && !errors.Is(err, resolve.ErrUnknownTool) {
				t.Error("err does not match ErrUnknownTool")
			}
		})
	}
}

func TestCheckTools(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		rules   []string
		servers []string
		err     string
	}{
		{"none", nil, nil, ""},
		{"known", []string{toolRead, "Bash(git:*)", toolAgent}, nil, ""},
		{"unknown", []string{toolRead, "Bsh"}, nil, "unknown tool Bsh"},
		{"mcp undeclared", []string{"mcp__x__y"}, nil, "tool mcp__x__y: MCP server x is not declared"},
		{"mcp declared", []string{"mcp__x__y", "mcp__x__z(a)"}, []string{"x"}, ""},
		{"mcp malformed", []string{"mcp__x"}, []string{"x"}, "unknown tool mcp__x"},
		{"empty", []string{""}, nil, "unknown tool "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := resolve.CheckTools(tt.rules, tt.servers)
			checkErr(t, err, tt.err)
			if tt.err == "" {
				return
			}
			if _, ok := errors.AsType[*resolve.ToolError](err); !ok || !errors.Is(err, resolve.ErrUnknownTool) {
				t.Error("err is not a *ToolError that matches ErrUnknownTool")
			}
		})
	}
}

func TestKnownTools(t *testing.T) {
	t.Parallel()
	got := resolve.KnownTools()
	brief := []string{
		toolAgent, "Bash", toolEdit, "Glob", "Grep", "NotebookEdit", toolRead,
		"Skill", "TodoWrite", "WebFetch", toolSearch, toolWrite,
		"McpTaskCheck", "PushNotification", "RemoteTrigger", "SavePlugin",
	}
	compared := 0
	for _, want := range brief {
		compared++
		if !slices.Contains(got, want) {
			t.Errorf("KnownTools lacks %s", want)
		}
	}
	if compared != 16 {
		t.Errorf("compared %d names, want 16", compared)
	}
	if !slices.IsSorted(got) {
		t.Errorf("KnownTools is not sorted: %v", got)
	}
	got[0] = changed
	if resolve.KnownTools()[0] == changed {
		t.Error("KnownTools returns shared data")
	}
}

func TestMCPToolNeedsDeclaredServer(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, with, err string
		servers         map[string]resolve.MCPServer
	}{
		{"undeclared", "{tools: {allow: [mcp__x__y]}}", "MCP server x is not declared", nil},
		{
			"declared", "{tools: {allow: [mcp__x__y]}, capabilities: [review], " + noCodegraph + "}", "",
			map[string]resolve.MCPServer{"x": {Command: "x"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := f.env.Team("", session(t, with(tt.with)), vars())
			checkErr(t, err, tt.err)
			if err != nil {
				return
			}
			if got := member(t, team, lead).MCPServers; !reflect.DeepEqual(got, tt.servers) {
				t.Errorf("MCPServers = %v, want %v", got, tt.servers)
			}
		})
	}
}

func TestCapabilityWithoutClaudeMapping(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	_, err := f.env.Team("", session(t, with("{capabilities: [nomap]}")), vars())
	checkErr(t, err, "member lead: capability nomap has no mapping for provider claude")
	if !errors.Is(err, resolve.ErrNoMapping) {
		t.Error("err does not match ErrNoMapping")
	}
	me, ok := errors.AsType[*resolve.MappingError](err)
	if !ok || me.Capability != "nomap" || me.Provider != "claude" {
		t.Errorf("MappingError = %+v", me)
	}
}

func TestCapabilityLookupOrder(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		"capabilities/shared.yaml":   "claude: {plugins: [plugins/shared]}\n",
		"plugins/shared/plugin.json": "{}\n",
	})
	ext := extDir(t)
	tests := []struct {
		name, caps, err string
		plugins         []resolve.Plugin
	}{
		{"project wins", "[shared]", "", []resolve.Plugin{{libProject, "plugins/shared", f.dir + "/plugins/shared"}}},
		{"qualified", "[\"ext:shared\"]", "", []resolve.Plugin{{libExt, "plugins/shared", ext + "/plugins/shared"}}},
		{"extension", "[review]", "", []resolve.Plugin{{libExt, "plugins/review", ext + "/plugins/review"}}},
		{"repeated", "[review, review]", "", []resolve.Plugin{{libExt, "plugins/review", ext + "/plugins/review"}}},
		{"missing", "[absent]", "capability absent not found", nil},
		{"bad name", "[\"../x\"]", "capability ../x", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			team, err := f.env.Team("", session(t, with("{capabilities: "+tt.caps+"}")), vars())
			checkErr(t, err, tt.err)
			if err != nil {
				return
			}
			// The plugins of the core tools come after those of the persona.
			want := slices.Clone(tt.plugins)
			for _, name := range []string{"plain-english", "tokeneconomizer"} {
				want = append(want, resolve.Plugin{Library: pluginSource, Path: name, Abs: f.env.Sources[name]})
			}
			if got := member(t, team, lead).Plugins; !reflect.DeepEqual(got, want) {
				t.Errorf("Plugins = %v, want %v", got, want)
			}
		})
	}
}

func TestMissingPermissionModeAfterMerge(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	tests := []struct {
		name, session string
	}{
		{"persona without mode", "members:\n  odd: {persona: \"ext:personas/nomode\"}\n"},
		{"mode removed", with("{permission_mode: null}")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.env.Team("", session(t, tt.session), vars())
			checkErr(t, err, "permission_mode")
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}

func TestPromptSourcesTwoMembersOnePersona(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  one: {persona: core:personas/lead}\n  two: {persona: core:personas/lead}\n",
	})
	team := build(t, f, teamT, "")
	want := []string{
		libCore + ":" + basePersona, libCore + ":" + claudePersona,
		libCore + ":personas/lead.yaml", libProject + ":" + teamTFile,
		libCore + ":" + rulesFragment, libCore + ":" + workFragment, libCore + ":" + briefProtocol,
		libCore + ":" + gitFragment, libCore + ":" + searchFragment, libCore + ":" + designProtocol,
		libCore + ":" + reviewProtocol, libCore + ":" + verdictProtocol,
		libCore + ":" + exceptionProtocol, libCore + ":" + cleanupFragment,
		libCore + ":" + skillsFragment, libCore + ":capabilities/superpowers.yaml",
		libCore + ":capabilities/plain-english.yaml", libCore + ":capabilities/tokeneconomizer.yaml",
		libCore + ":capabilities/codegraph.yaml", // the core tools
	}
	for _, name := range []string{"one", "two"} {
		var got []string
		for _, s := range member(t, team, name).Sources {
			got = append(got, s.Library+":"+s.Path)
		}
		if !slices.Equal(got, want) {
			t.Errorf("member %s: sources =\n%v\nwant\n%v", name, got, want)
		}
	}
}

func TestPromptCRLFLayers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\nprompt: \"A\\r\\n\"\n",
		teamTFile:   "name: t\nmembers:\n  solo: {persona: x, with: {prompt: \"B\\r\\n\"}}\n",
	})
	if got, want := personaPrompt(t, member(t, build(t, f, teamT, ""), "solo")), "A\n\nB\n"; got != want {
		t.Errorf("Prompt = %q, want %q", got, want)
	}
}

// TestBasePersonaProviderNeutral pins ADR 0008: the core base persona sets
// no provider key, so a persona that extends it without a provider fails.
func TestBasePersonaProviderNeutral(t *testing.T) {
	t.Parallel()
	t.Run("keys", func(t *testing.T) {
		t.Parallel()
		raw, err := fs.ReadFile(corelib.FS, basePersona)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		err = yaml.Unmarshal(raw, &doc)
		if err != nil {
			t.Fatal(err)
		}
		keys := slices.Sorted(maps.Keys(doc))
		if want := []string{"add_dirs", "capabilities", "herdr", "prompt", "workdir"}; !slices.Equal(keys, want) {
			t.Errorf("base keys = %v, want %v", keys, want)
		}
	})
	for _, tt := range []struct{ name, persona, want string }{
		{
			"extends base alone", "extends: core:personas/base\n",
			"missing properties 'provider', 'permission_mode', 'model'",
		},
		{
			"extends base with model and mode",
			"extends: core:personas/base\npermission_mode: manual\nmodel: {name: sonnet, effort: medium}\n",
			"missing property 'provider'",
		},
		{"provider null", "extends: " + claudeRef + "\nprovider: null\n", "missing property 'provider'"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{soloPersona: tt.persona})
			_, err := f.env.Team("", session(t, "members:\n  solo: {persona: x}\n"), vars())
			checkErr(t, err, tt.want)
			if !errors.Is(err, schema.ErrInvalid) {
				t.Error("err does not match schema.ErrInvalid")
			}
		})
	}
}

// personaRule is a rule of a tool list of a core persona file.
type personaRule struct {
	list string // list is "allow" or "deny".
	rule string
}

// adrDeny reports whether r is a deny rule that has an argument, such as an
// Edit or Read rule for a path or a Bash rule. ADR 0035 names these rules
// and not section 7 of the team workflow. A deny rule for a whole tool, such
// as Agent, has no argument, and section 7 names it.
func (r personaRule) adrDeny() bool {
	return r.list == "deny" && strings.Contains(r.rule, "(")
}

// personaRules returns the allow and deny rules that the core persona file
// path writes: a plain list, or the add and remove lists of a map.
func personaRules(t *testing.T, path string) []personaRule {
	t.Helper()
	var out []personaRule
	for list, v := range readPersona(t, path).Tools {
		rules := written(t, v)
		if m, ok := v.(map[string]any); ok && m["remove"] != nil {
			rules = append(rules, ruleStrings(t, m["remove"])...)
		}
		for _, rule := range rules {
			out = append(out, personaRule{list, rule})
		}
	}
	return out
}

// checkADRRule checks that the deny rule of the persona file p is in exactly
// one of the tables of the ADRs and not in section 7 of the team workflow
// design.
func checkADRRule(t *testing.T, p, rule, section string, tables []string) {
	t.Helper()
	name := "`" + rule + "`"
	n := 0
	for _, table := range tables {
		if strings.Contains(table, name) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d ADR tables name %s rule %q, want 1", n, p, rule)
	}
	if strings.Contains(section, name) {
		t.Errorf("section 7 names %s rule %q, which an ADR table owns", p, rule)
	}
}

// TestDesignNamesPersonaRules checks that the design names each tool rule of
// each core persona in its one home: each deny rule with an argument in one of
// the tables of ADR 0035, ADR 0041, ADR 0047, ADR 0049, ADR 0052 and ADR 0053 and not in
// section 7, and each other rule in section 7 of the team workflow design. It also checks
// that the tool lists of the `lead` bullet name each rule of the lead that
// section 7 holds, other than the shared git rules.
func TestDesignNamesPersonaRules(t *testing.T) {
	t.Parallel()
	section := testutil.PagePart(t, "docs/30-team-workflow.md", "\n## 7. Personas\n", "\n## 8.")
	const table = "\n### Boundaries and rules\n"
	tables := []string{
		testutil.PagePart(t, "docs/90-decisions/0035-auto-mode-and-named-deny-rules.md", table, "\n### "),
		testutil.PagePart(t, "docs/90-decisions/0041-built-in-plugins-that-stay-on.md", table, "\n## "),
		testutil.PagePart(t, "docs/90-decisions/0047-subfolders-of-a-task-folder.md", table, "\n## "),
		testutil.PagePart(t, "docs/90-decisions/0049-merge-gate-in-core.md", table, "\n## "),
		testutil.PagePart(t, "docs/90-decisions/0052-task-cleanup-command.md", table, "\n### "),
		testutil.PagePart(t, "docs/90-decisions/0053-start-and-stop.md", table, "\n### "),
	}
	_, leadBullet, _ := strings.Cut(section, "\n- `lead` adds to the lists of `claude`")
	leadBullet, _, _ = strings.Cut(leadBullet, "Its prompt gives")
	if leadBullet == "" {
		t.Fatal("the lead bullet of section 7 not found")
	}
	withoutLead := strings.Replace(section, leadBullet, "", 1)
	leadRules := personaRules(t, leadPersona)
	var inSection, inADR int
	personas := []string{
		claudePersona, devPersona, leadPersona, reviewPersona, adversarialPersona, architectPersona,
	}
	for _, p := range personas {
		for _, r := range personaRules(t, p) {
			if r.adrDeny() {
				inADR++
				rest := section
				// The lead may write a file that this member may not, with a rule
				// of the same text. Then only the lead bullet names it.
				if slices.Contains(leadRules, personaRule{"allow", r.rule}) {
					rest = withoutLead
				}
				checkADRRule(t, p, r.rule, rest, tables)
				continue
			}
			inSection++
			name := "`" + r.rule + "`"
			if !strings.Contains(section, name) {
				t.Errorf("section 7 does not name %s rule %q", p, r.rule)
			}
			if p == leadPersona && !slices.Contains(readGit(), r.rule) && !strings.Contains(leadBullet, name) {
				t.Errorf("the lead bullet does not name %q", r.rule)
			}
		}
	}
	// The rules that claude, developer, lead, reviewer, adversarial-reviewer and
	// architect write: the deny rules with an argument, and the others.
	const wantADR, wantSection = 118, 29
	if inADR != wantADR || inSection != wantSection {
		t.Errorf("compared %d rules in the ADRs and %d in section 7, want %d and %d",
			inADR, inSection, wantADR, wantSection)
	}
}
