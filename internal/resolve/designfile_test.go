// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// architectStart is the start of the part of the user guide for a team with an
// architect. It ends at the next section.
const architectStart = "\n### Add an architect\n"

// architect is the core persona that writes the design of a task, and the name
// of its member.
const architect = "architect"

// designTeamRole are the roles of design-file that the user guide includes with
// a patch of the core persona of the same name. The architect persona includes
// its own.
func designTeamRoles() []string { return []string{lead, developer, adversarial} }

// guideYAML matches a fenced YAML block.
var guideYAML = regexp.MustCompile("(?ms)^```yaml\n(.*?\n)```$")

// architectFiles returns the project files of the user guide for a team with an
// architect: the patch of the default team and the patch of the lead. The guide
// says to do the same for the other roles.
func architectFiles(t *testing.T) map[string]string {
	t.Helper()
	part := testutil.PagePart(t, guidePage, architectStart, ownLeadNext)
	blocks := guideYAML.FindAllStringSubmatch(part, -1)
	if len(blocks) != 2 {
		t.Fatalf("the guide has %d YAML blocks for an architect, want 2", len(blocks))
	}
	files := map[string]string{"teams/default.yaml": blocks[0][1]}
	for _, role := range designTeamRoles() {
		files["personas/"+role+"-design.yaml"] = strings.NewReplacer(
			"core:personas/"+lead, "core:personas/"+role, "#"+lead+`"`, "#"+role+`"`).Replace(blocks[1][1])
	}
	return files
}

// designTeam builds the team of the user guide with an architect.
func designTeam(t *testing.T) *resolve.Team {
	t.Helper()
	return build(t, newFixture(t, architectFiles(t)), defaultTeam, "")
}

// TestGuideArchitectBuilds checks that the default team builds with the patches
// of the user guide for an architect, and that each patch is needed for the
// architect: the role of the lead.
func TestGuideArchitectBuilds(t *testing.T) {
	t.Parallel()
	team := designTeam(t)
	names := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		names = append(names, m.Name)
	}
	slices.Sort(names)
	want := []string{adversarial, architect, developer, lead, reviewer}
	if !slices.Equal(names, want) {
		t.Errorf("members %q, want %q", names, want)
	}
	files := architectFiles(t)
	delete(files, "personas/"+lead+"-design.yaml")
	_, err := newFixture(t, files).env.Team(defaultTeam, session(t, ""), vars())
	checkErr(t, err, "needs a member with the role lead")
}

// designLeadRules returns the rules of the lead of a team with an architect.
func designLeadRules() []contractRule {
	texts := []string{
		"A task that changes product code or a rule gets a design before any code, from one member with the " +
			"architect role.",
		"Skip it only for a small task: one place, no design record (for example an ADR) and no open question, " +
			"and write that reason in `log.md`.",
		"When a small task turns out to need a second place or a record, or gets an open question, stop the " +
			"change and ask for a design.",
		"This rule, and not \"Plan review\", says which of these tasks needs a written plan.",
		"The design is that plan, and its review follows \"Plan review\", but the member that writes the design " +
			"fixes the findings, and the change then starts with the member that changes files.",
		"The design is `outputs/design-<member>.md` of the task folder, one for each task.",
		"Give each task a fresh context of this member, as \"Merge verdict\" says what that is.",
		"It keeps that process through the task, and a new process can go on from the files of the task folder.",
		"Write its first brief from the template of a review brief, after you listed the edge cases and the top " +
			"risks and before your batch of questions.",
		"Its `REVIEW SCOPE` is `the design`, its `FILE TO WRITE` is the name of the design, and its " +
			"`HOW TO REPORT` asks for one message with the path of the design.",
		"The member hands the design over with `VERDICT: needs-decision`.",
		"Put its requirements, its product questions and each conflict of its `FIT` into your batch, so that " +
			"the user stops one time.",
		"Send each answer, and each later change of a requirement, in a round file with the words of the owner " +
			"and their date.",
		"At the approval and at each such change, write each acceptance criterion, word for word, as an item " +
			"of `DONE WHEN` of `task-brief.md`.",
		"Give a new criterion the next free ID.",
		"Keep the item of a criterion that the owner takes away, and mark it as taken away, with the date.",
		"Nothing else changes that file after you wrote it.",
		"Hand the first brief to a member that changes files only after the approval and the review of the " +
			"design.",
		"Copy the design to `outputs/data-lead/reviewed-copy.md` of the task folder one time: when you first " +
			"hand it to its review, or before that first brief when it has no review.",
		"Treat each hand-over of the design as that of a report (\"Briefs and reports\").",
		"In each brief of a member that changes files, name the design under `READ FIRST`, and point its " +
			"`DEPENDENTS` to the field `CHANGE KINDS` of the design without a copy of the searches.",
		"In the brief of a verdict, name the design and the copy under `REQUIREMENT SOURCES`.",
		"With no adversarial reviewer, compare the fields from `GOALS` on of the two yourself before you land: " +
			"each difference has an item of `CHANGES`.",
		"A question about the design, from a report, a review or a verdict, goes to the architect in a round " +
			"file, and you do not decide it: this replaces \"Questions after the batch\" for such a question.",
		"Send the answer to the member that asked.",
		"A question that only the user can answer comes back in the `OPEN` of the design: ask the user, and " +
			"send the answer to the architect.",
		"When the design changes during the build, tell each member that builds from it to stop the parts that " +
			"the change touches, and send it a round file that names the changed fields.",
		"With the first review of the change, or before the first verdict in a team with no reviewer, ask the " +
			"architect for a fit check, with a brief from the template of a review brief with " +
			"`REVIEW SCOPE: the fit with the design`.",
		"Ask again before a verdict, or before the landing check in a team with no adversarial reviewer, only " +
			"if the code changed after it: compare its `COMMIT` with the tip of the task branch.",
		"A fit check is not a review that a landing needs, and no limit of review rounds counts it.",
		"Put its findings into `findings.md` with a rank.",
		"Ask for no new fit check only for their fixes: the one before the verdict or the landing check reads " +
			"a change of the code.",
		"For a fit check, this replaces the new review round of \"Review round\".",
		"When a finding says that the design has to follow the build, ask the architect for that change.",
		"The finding is `fix claimed` when `CHANGES` has its item.",
	}
	return rulesFor(lead, texts)
}

// designArchitectRules returns the rules of the architect.
func designArchitectRules() []contractRule {
	texts := []string{
		"You write the design of a task before any code, and you are responsible that it is complete and " +
			"agrees with the design pages.",
		"You write no code of the change.",
		"Run each throwaway test in your scratchpad, not in a worktree.",
		"Write the design as `outputs/design-architect.md` of the task folder, from `" + templatesDir +
			"design.md`, in place of a report. Only you write it.",
		"It is one current document: change it in place and add no round section, also in a later round.",
		"For the design, this replaces the rule on a new round of an output file.",
		"Run `agent-team task check` on it before each hand-over, and write `open` in each field that you did " +
			"not fill yet.",
		"Work in this order: 1. Read the design pages and the design records (for example ADRs) that the task " +
			"touches, and fill `FIT`.",
		"Write the requirements: `GOALS`, `NON GOALS`, `ACCEPTANCE CRITERIA` and `PRODUCT QUESTIONS`, each " +
			"question with its options and your proposal.",
		"Set `VERDICT: needs-decision`, write in `OPEN` that the requirements wait for the approval of the " +
			"owner, with each conflict of `FIT`, and hand the design over.",
		"A conflict goes to the owner before any code.",
		"When a round file brings the answer of the owner, write it with its date in `APPROVAL`.",
		"Only the owner changes an approved requirement.",
		"Fill each other field.",
		"Try each unknown first with a short throwaway test.",
		"In a task across repositories, name its repository with each search and each file.",
		"Set `VERDICT: done` and hand the design over.",
		"Answer a question of a member from the design pages and the records when they have the answer, and " +
			"name the place.",
		"A question of design that they do not answer is yours to decide inside the approved requirements, " +
			"with its reason.",
		"A question that needs a new or changed requirement, or that conflicts with a record, is for the " +
			"owner: write it in `OPEN` and set `VERDICT: needs-decision`.",
		"Write each answer into the field that it changes.",
		"When no field changes, give the answer and its place as the evidence of the item in `DONE WHEN`.",
		"Fix the findings of the review of the design in the design.",
		"After you hand it over with `VERDICT: done`, each change gets an item in `CHANGES`: the date, who " +
			"asked, what changed and why.",
		"Write no finding ID and no words of a review or a verdict in the design, because the member that " +
			"gives the verdict reads it.",
		"Put the word `private` before a text that must not go into the repository, for example the details of " +
			"a security fault.",
		"When your brief says `REVIEW SCOPE: the fit with the design`, check that the build matches the design " +
			"in every place: run each search of `CHANGE KINDS` on the branch, and look for each case of `CASES` " +
			"in the code, the tests and the docs.",
		"Write `outputs/review-architect.md` from the template of a review.",
		"Give each difference a rank and the ID `FIT<n>-<k>`: `<n>` counts your fit checks of the task from 1.",
		"Say for each difference which side is right.",
		"When the build is right and the design has to follow, the rank is P2.",
		"Do not change the design in a fit check: it changes only when the lead asks for it.",
	}
	return rulesFor(architect, texts)
}

// designBuildRules returns the rules of the developer and of the adversarial
// reviewer for a design.
func designBuildRules() []contractRule {
	return slices.Concat(rulesFor(developer, []string{
		"A design that your brief names is the plan of the task.",
		"Build from it and do not edit it.",
		"Move what should last into the docs, with the reasons of the design choices, in the commit of the " +
			"code, and leave out each text that it marks `private`.",
		"When a case or a design choice, as \"Recorded reasons\" defines it, is not in the design, or the " +
			"design is wrong, do not decide it: stop that part, write the question in `OPEN` and report " +
			"`needs-decision`.",
	}), rulesFor(adversarial, []string{
		"When your brief names a design as the plan, break it for completeness and fit, not only for flaws:",
		"Find a kind of input or condition that `CASES` does not have.",
		"Run each search of `CHANGE KINDS`, compare its hits, and find a place of the change that no search " +
			"finds.",
		"Find an item of `UNKNOWNS` with no test that ran.",
		"Find a page or a record that the task touches and that `FIT` leaves out, or a conflict with one that " +
			"it does not report.",
		"Find an acceptance criterion with no item of the same words in the `DONE WHEN` of `task-brief.md`, " +
			"and an item there that the design does not serve, but for one that is marked as taken away.",
		"When your brief names a copy of the reviewed design, compare its fields from `GOALS` on with the " +
			"design of today.",
		"Each difference has an item in `CHANGES`, and a requirement that the owner approved changes only with " +
			"the words of the owner.",
		"Rank a difference without these P1.",
	}))
}

// designRules returns each rule of the protocol design-file, with the member
// that reads it in a team with an architect.
func designRules() []contractRule {
	return slices.Concat(designLeadRules(), designArchitectRules(), designBuildRules())
}

// rulesFor returns a rule of the protocol design-file for each text, read by
// member.
func rulesFor(member string, texts []string) []contractRule {
	rules := make([]contractRule, len(texts))
	for i, text := range texts {
		rules[i] = contractRule{text: text, members: []string{member}}
	}
	return rules
}

// TestArchitectPersona checks the parts of the core architect that no rule of
// the protocol design-file pins: its model, its git guard, and the text that it
// writes or includes itself.
func TestArchitectPersona(t *testing.T) {
	t.Parallel()
	m := member(t, designTeam(t), architect)
	// Owner decision of 2027-01-01: the architect runs on opus.
	if got := m.Persona["model"]; !reflect.DeepEqual(got, model("opus", "high")) {
		t.Errorf("model = %v, want opus with high effort", got)
	}
	if got := sub(t, m.Persona, "guard")["git"]; got != "worktree" {
		t.Errorf("guard git = %v, want worktree", got)
	}
	prompt := words(personaPrompt(t, m))
	compared := testutil.CountCases(t, 5)
	for _, text := range []string{
		"You are the architect. You think through the solution of a task before any code.",
		"This standard is a requirement of each change.",
		"make no link from the copy into a worktree. Do not commit.",
		"In a fit check: Write your own findings before you read a report of another member, " +
			"also when your brief names the report.",
		"Rank each finding with this rubric.",
	} {
		t.Run(text[:12], func(t *testing.T) {
			t.Parallel()
			defer compared()
			if got := strings.Count(prompt, text); got != 1 {
				t.Errorf("the prompt has %q %d times, want 1", text, got)
			}
		})
	}
}

// TestDesignRules checks that each rule of the protocol design-file is one time
// in the prompt of its member in a team with an architect, in the prompt of no
// other member, and in no prompt of the core team.
func TestDesignRules(t *testing.T) {
	t.Parallel()
	prompts := map[string]string{}
	for _, m := range designTeam(t).Members {
		prompts[m.Name] = words(personaPrompt(t, m))
	}
	core := corePrompts(t)
	if len(prompts) != 5 || len(core) != 4 {
		t.Fatalf("read %d and %d prompts, want 5 and 4", len(prompts), len(core))
	}
	compared := testutil.CountCases(t, 80)
	for i, rule := range designRules() {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkDesignRule(t, rule, prompts, core)
		})
	}
}

// checkDesignRule checks that rule is one time in the prompt of each of its
// members of prompts, in no other of them and in no prompt of core.
func checkDesignRule(t *testing.T, rule contractRule, prompts, core map[string]string) {
	t.Helper()
	checkRuleCounts(t, rule, prompts)
	for name, prompt := range core {
		if strings.Contains(prompt, rule.text) {
			t.Errorf("the prompt of %s of the core team has %q", name, rule.text)
		}
	}
}
