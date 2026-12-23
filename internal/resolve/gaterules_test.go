// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// registerRules returns the rules of the lead for the findings register.
func registerRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{33, "Keep each finding of a task in `findings.md` of the task folder, in the table of the template `" +
			templatesDir + "findings.md`.", l},
		{33, "Make the file at the first finding. Only you write it. " +
			"Give each finding one row, and never delete a row.", l},
		{33, "The ID is the ID that the review or the verdict gives.", l},
		{33, "If two members write reviews, or two write verdicts, in one task, put the member name before each " +
			"ID, for example `reviewer-2:R1-1`.", l},
		{33, "Give a finding with no ID the next free number of its file.", l},
		{33, "Give a problem that only a report or you found the ID `N<n>`, with `<n>` from 1.", l},
		{33, "The kind is a short name for the mistake, for example `limit not tested`. Read the kinds in the " +
			"table before you write one, and use the same words for the same mistake.", l},
		{33, "A finding that is in the table already gets no second row. Add its new ID to the row, and keep " +
			"the higher rank.", l},
		{33, "A finding of a review or a verdict with no rank counts as P1.", l},
		{33, "Give a finding `N<n>` its rank yourself: P1 when, because of it, an item of the `DONE WHEN` of " +
			"`task-brief.md` is not met, or the change behaves wrongly, can lose data, can leak a secret, or can " +
			"run a command or change the context of another member without a question; else P2.", l},
		{33, "Each finding has one of these states:", l},
		{33, "`open`: the finding has no fix.", l},
		{33, "`fix claimed`: the report of the author names the commit and the test, or says why no test fits.", l},
		{33, "`verified`: a review or a verdict says, with evidence, that the fix closes the finding. " +
			"No other member decides this, also not you. The evidence in the row names the file of that review or " +
			"verdict. A verdict has no finding IDs of others: its `met` for the item of `DONE WHEN` that you wrote " +
			"for the fix is the confirmation.", l},
		{33, "`deferred`: the fix is work for a later task. The row holds the content of the proposed " +
			"follow-up task.", l},
		{33, "`waived`: the user decided that the finding needs no fix. The row holds the date and the reason.", l},
		{33, "When the user waives a finding, or defers a P0 or P1 finding, name this decision in each later " +
			"brief for a reviewer or an adversarial reviewer.", l},
		{33, "In the rules of the lead, an open P0 or P1 finding is one with the state `open` or `fix claimed`.", l},
		{33, "If a task has reviews or verdicts and no `findings.md`, make the file from them before the next " +
			"brief.", l},
		{33, "If `findings.md` is a link or a folder, or you cannot write it, stop and ask the user.", l},
		{33, "When a finding has a kind with 2 or more rows from earlier rounds, its fix round file asks for a " +
			"generated test over each place where the mistake can occur, or, where no test fits, for a check that " +
			"finds each case.", l},
		{33, "Name it in `OPEN FINDINGS`, on a line `Generated test for <ID>: <the test or the check>`.", l},
		{33, "`agent-team task check` refuses the file without this line.", l},
	}
}

// p2Rules returns the rules of the lead for a P2 finding.
func p2Rules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{34, "Only a P0 or P1 finding asks for another review round.", l},
		{34, "The author fixes each P2 finding in the same fix round as the P0 and P1 findings, with a test " +
			"where one fits.", l},
		{34, "If a review has only P2 findings, write a fix round file for them, and ask for no review round " +
			"only to check them.", l},
		{34, "The merge verdict verifies these fixes.", l},
		{34, "In a team with no adversarial reviewer, the review that the landing check needs verifies them.", l},
		{34, "You can defer a P2 finding.", l},
		{34, "Defer one when its fix makes the scope of the task larger.", l},
		{34, "Defer each P2 finding of the `merge` verdict that the landing check needs, because a fix needs a " +
			"new verdict.", l},
		{34, "In a team with no adversarial reviewer, do only one fix round that has only P2 findings.", l},
		{34, "After it, defer each P2 finding of a review of the whole task branch that has no P0 or P1 " +
			"finding.", l},
		{34, "Do not ask the user about one P2 finding during the task: the landing check gives the user all of " +
			"them at one time.", l},
		{34, "Only the user waives a finding, and only the user defers a P0 or P1 finding.", l},
		{34, "The lead decides if the author fixes it in this task.", []string{reviewer, adversarial}},
	}
}

// mergeVerdictRules returns the rules of the lead for the merge verdict.
func mergeVerdictRules() []contractRule {
	l := []string{lead}
	return []contractRule{
		{35, "This section is for a team with an adversarial reviewer. \"Landing check\" says how you find out " +
			"which members your team has.", l},
		{35, "The review of a plan is no merge verdict: \"Plan review\" has the rules for its `VERDICT`.", l},
		{35, "Ask for a verdict on the whole task branch when no finding has the state `open` and, in a team " +
			"with a reviewer, no P0 or P1 finding has the state `fix claimed`.", l},
		{35, "In the brief, list each finding with the state `fix claimed` as an item of `DONE WHEN`: the place, " +
			"what must be true now, and its test.", l},
		{35, "Give no finding ID, no reviewer and no conclusion.", l},
		{35, "Do not give the member a review, an earlier verdict, `findings.md`, `log.md` or your " +
			"conclusions.", l},
		{35, "Each verdict comes from a fresh context: a member that got no message and no brief in this run, " +
			"or a new process of the member.", l},
		{35, "If each adversarial reviewer got one, ask the user to restart one, and hand over the brief after " +
			"the restart.", l},
		{35, "Only a verdict file that fails `agent-team task check` goes back to the same process, and that " +
			"failed file does not count as a verdict.", l},
		{13, "These are the rules for the `VERDICT` of a verdict:", l},
		{13, "`merge` (verdict): Update `findings.md` and rewrite `status.md`. If the scope is the whole task " +
			"branch, defer its P2 findings (see \"P2 findings\") and do the \"Landing check\".", l},
		{13, "The lead still lands only when the user asks.", l},
		{13, "If the scope is smaller, the verdict can verify findings, but it does not count for the landing " +
			"check: fix or defer each P2 finding that it gives, then ask for a verdict on the whole task branch.", l},
		{13, "`no merge` (verdict): If the verdict has a finding, or an item under `## Not checked` that needs " +
			"a change, write a fix round file with each finding, also each P2 finding, and each such item.", l},
		{13, "Get the missing input of each other item, and put it in the next brief.", l},
		{13, "If the verdict has a P0 or P1 finding and your team has a reviewer, ask for a review round of the " +
			"fixes. Then ask for a new verdict on the whole task branch.", l},
		{36, "If a `no merge` verdict gives a fix for each of its P0 and P1 findings as code that it tested, " +
			"tell the author in the fix round file to apply that code as written.", l},
		{36, "Then ask for one scoped verdict in place of the review round.", l},
		{36, "Its scope is the fixes, their diff and the probes that found the problems.", l},
		{36, "Do not ask for two scoped verdicts in a row.", l},
		{37, "Count the `no merge` verdicts on the whole task branch in a row.", l},
		{37, "A scoped verdict does not change the count. A `merge` verdict on the whole task branch sets it " +
			"to 0.", l},
		{37, "When the count is 2 or more, ask the user before each further verdict, also a scoped one, and " +
			"list the findings that are open.", l},
		{37, "One yes of the user allows one verdict.", l},
	}
}

// findingRules returns the rules of a reviewer and of the adversarial reviewer
// for the IDs of their findings and for the order in which they read.
func findingRules() []contractRule {
	r, a := []string{reviewer}, []string{adversarial}
	return []contractRule{
		{38, "Give each finding the ID `R<round>-<n>`. `<round>` is 1 for your first review of the task, and " +
			"goes up by 1 with each later review.", r},
		{38, "It is not the number in the field `ROUND` of your brief. `<n>` counts the findings of the round " +
			"from 1.", r},
		{38, "Check each finding that your brief gives in `OPEN FINDINGS`, and in a later round also each open " +
			"finding of your earlier rounds.", r},
		{38, "For each ID, write under `## Findings` that the fix closes it, with the evidence, or that it is " +
			"still open.", r},
		{38, "Give each finding the ID `V<n>-<k>`: `<n>` is the verdict number, and `<k>` counts the findings " +
			"of the verdict.", a},
		{39, "Write your own findings before you read a report of another member, also when your brief names " +
			"the report.", []string{reviewer, adversarial}},
		{39, "The same holds for `findings.md` and for each review or verdict of another member.", r},
		{39, "Then read these files, and add what you missed.", r},
	}
}

// TestDefaultTeamHasVerdictGate checks that the core default team has the
// adversarial reviewer, whose verdict the landing check asks for.
func TestDefaultTeamHasVerdictGate(t *testing.T) {
	t.Parallel()
	team := build(t, newFixture(t, nil), defaultTeam, "")
	if want, got := []string{adversarial, developer, lead, reviewer}, memberNames(team); !slices.Equal(got, want) {
		t.Errorf("members of the core default team = %v, want %v", got, want)
	}
	if got := member(t, team, adversarial).PersonaRef; got != "core:"+strings.TrimSuffix(adversarialPersona, ".yaml") {
		t.Errorf("persona of the adversarial reviewer = %s", got)
	}
}

// The start of a paragraph of the landing check that is only for some teams.
const (
	forVerdict = "With an adversarial reviewer, "
	forReview  = "With a reviewer and no adversarial reviewer, "
	forNeither = "With no reviewer and no adversarial reviewer, "
	forEither  = "With a reviewer or an adversarial reviewer, "
)

// Parts of the landing check. Each one asks for the work of a member, or says
// that no member did it.
const (
	needsVerdict   = "a landing needs a `merge` verdict whose scope is the whole task branch"
	needsReview    = "a landing needs a review whose scope is the whole task branch, in a `review-<member>.md`"
	needsUser      = "tell the user that no member checked the work"
	needsUserGo    = "Land only when the user then says so."
	namesCommit    = "The verdict or the review must name this commit id as reviewed."
	asksForNewOne  = "ask for a new one first."
	noOpenFindings = "No P0 or P1 finding may be open, and each P2 finding is verified, deferred or waived."
	asksUser       = "If it has no list, or a name does not show what the member does, ask the user before the " +
		"first brief"
	givesList    = "give the user the list of all P2 findings with their states"
	givesRulings = "and the list of your lead rulings, with each owner question of a review or a verdict."
	leftToUser   = "Land only after the user answers each question that \"Questions after the batch\" leaves " +
		"to the user."
	runsCheck  = "run `agent-team task check --landing '"
	corrects   = "With a reviewer or an adversarial reviewer, correct each problem before you land."
	givesLines = "With neither, its output is your list of the findings that are not verified."
)

// The gate of a team: what its landing needs.
const (
	gateVerdict = "verdict"
	gateReview  = "review"
	gateUser    = "user"
)

// landingFor returns the paragraphs of the landing check in prompt that hold for
// a team with the given gate. A paragraph with none of the four starts holds for
// each team.
func landingFor(t *testing.T, prompt, gate string) string {
	t.Helper()
	_, section, ok := strings.Cut(prompt, "\n### Landing check\n")
	if !ok {
		t.Fatal("the prompt of the lead has no section Landing check")
	}
	section, _, _ = strings.Cut(section, "\n#")
	holds := map[string]bool{
		forVerdict: gate == gateVerdict, forReview: gate == gateReview,
		forNeither: gate == gateUser, forEither: gate != gateUser,
	}
	var out []string
	parts := strings.Split(strings.ReplaceAll(strings.TrimSpace(section), "\n- ", "\n\n"), "\n\n")
	if len(parts) != 7 {
		t.Errorf("the landing check has %d paragraphs, want 7", len(parts))
	}
	for _, p := range parts {
		p = strings.TrimPrefix(words(p), "- ")
		keep := true
		for start, forTeam := range holds {
			if strings.HasPrefix(p, start) {
				keep = forTeam
			}
		}
		if keep {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

// landingCase is a team and its gate.
type landingCase struct {
	name, session string
	files         map[string]string
	members       []string
	gate          string
	noList        bool // Hand-offs has no list of the members
}

// landingCases returns the eight teams of the landing check and of the plan
// review.
func landingCases() []landingCase {
	const ownName = "security-verdict"
	return []landingCase{
		{name: "default", members: []string{adversarial, developer, lead, reviewer}, gate: gateVerdict},
		{
			name: "no adversarial reviewer", session: "members:\n  adversarial-reviewer: null\n",
			members: []string{developer, lead, reviewer}, gate: gateReview,
		},
		{
			name: "no reviewer", session: "members:\n  reviewer: null\n",
			members: []string{adversarial, developer, lead}, gate: gateVerdict,
		},
		{
			name: "neither", session: "members:\n  reviewer: null\n  adversarial-reviewer: null\n",
			members: []string{developer, lead}, gate: gateUser,
		},
		{
			name: "two reviewers", session: "members:\n  second: {persona: core:personas/reviewer}\n",
			members: []string{adversarial, developer, lead, reviewer, "second"}, gate: gateVerdict,
		},
		{
			name:    "two adversarial reviewers",
			session: "members:\n  adversarial-2: {persona: core:personas/adversarial-reviewer}\n",
			members: []string{"adversarial-2", adversarial, developer, lead, reviewer}, gate: gateVerdict,
		},
		{
			name: "a persona with another name",
			session: "members:\n  adversarial-reviewer: null\n  " + ownName +
				": {persona: \"project:personas/" + ownName + "\"}\n",
			files: map[string]string{
				"personas/" + ownName + ".yaml": "extends: core:personas/adversarial-reviewer\n",
			},
			members: []string{developer, lead, reviewer, ownName}, gate: gateVerdict,
		},
		{
			name: "messages off", session: "messages: null\n",
			members: []string{adversarial, developer, lead, reviewer}, gate: gateVerdict, noList: true,
		},
	}
}

// lead builds the team of the case, checks its members and returns its lead.
func (c *landingCase) lead(t *testing.T) *resolve.Member {
	t.Helper()
	team := build(t, newFixture(t, c.files), defaultTeam, c.session)
	if got := memberNames(team); !slices.Equal(got, c.members) {
		t.Fatalf("members = %v, want %v", got, c.members)
	}
	return member(t, team, lead)
}

// landingParts returns the parts of the landing check, each with the gates of
// the teams that it holds for. It must hold for no other team.
func landingParts() map[string][]string {
	member := []string{gateVerdict, gateReview}
	each := []string{gateVerdict, gateReview, gateUser}
	return map[string][]string{
		needsVerdict: {gateVerdict}, needsReview: {gateReview}, needsUser: {gateUser}, needsUserGo: {gateUser},
		namesCommit: member, asksForNewOne: member, noOpenFindings: member,
		givesList: each, givesRulings: each, leftToUser: each, asksUser: each,
		// This paragraph is for each team, and it names the team of each step.
		runsCheck: each, corrects: each, givesLines: each,
	}
}

// TestLandingCheckNamesEachTeam checks that the landing check gives each team
// its own check: the parts that hold for the team, and none that asks for the
// work of a member that the team does not have. The lead finds its team in the
// section Hand-offs, or asks the user.
func TestLandingCheckNamesEachTeam(t *testing.T) {
	t.Parallel()
	compared := testutil.CountCases(t, 8)
	texts := testutil.CountCases(t, 142)
	once := map[bool]int{true: 1}
	for _, tt := range landingCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			m := tt.lead(t)
			check := landingFor(t, personaPrompt(t, m), tt.gate)
			for part, gates := range landingParts() {
				texts()
				checkCount(t, check, part, once[slices.Contains(gates, tt.gate)])
			}
			for _, name := range tt.members {
				texts()
				checkCount(t, handoffsSection(t, m), "`default-"+name+"-", once[!tt.noList])
			}
		})
	}
}

// checkCount checks that text has part want times.
func checkCount(t *testing.T, text, part string, want int) {
	t.Helper()
	if got := strings.Count(text, part); got != want {
		t.Errorf("the text of this team has %q %d times, want %d", part, got, want)
	}
}

// TestFindingStatesHaveOneHome checks that the role lead of the core protocol
// review-round defines each state of a finding, one time, and that no other text
// of the core library or of the project layer defines one.
func TestFindingStatesHaveOneHome(t *testing.T) {
	t.Parallel()
	texts := map[string]string{}
	for _, text := range phraseTexts(t, corelib.FS) {
		texts["core:"+text.name] = words(text.text)
	}
	for name, text := range layerFiles(t) {
		texts["project:"+name] = words(text)
	}
	const home = "core:" + reviewProtocol + "#" + mLead
	compared := testutil.CountCases(t, 5)
	for state := range strings.SplitSeq("open, fix claimed, verified, deferred, waived", ", ") {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			defer compared()
			for name, text := range texts {
				want := 0
				if name == home {
					want = 1
				}
				// A definition starts with the state and a colon, or is an item of a list of states.
				got := strings.Count(text, "`"+state+"`: ") + strings.Count(text, ", "+state+" (")
				if got != want {
					t.Errorf("%s defines the state %q %d times, want %d", name, state, got, want)
				}
			}
		})
	}
}

// TestOneRuleForP2 checks that the core library has one rule for a P2 finding: a
// follow-up task is only the form of a finding that the lead defers, which the
// role lead of the protocol review-round says.
func TestOneRuleForP2(t *testing.T) {
	t.Parallel()
	const phrase = `follow-up\s+task`
	scan, err := scanGeneral(corelib.FS, []denyTerm{{phrase, "a follow-up task"}},
		[]allowEntry{{reviewProtocol, phrase, "the form of a deferral"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.problems) > 0 {
		t.Errorf("a second rule for P2 findings: %v", scan.problems)
	}
	if n := strings.Count(words(fragment(t, reviewProtocol)), "follow-up task"); n != 2 {
		t.Errorf("%s has the phrase %d times, want 2", reviewProtocol, n)
	}
}

// fixesText is a text of section 5 of the quality rules.
func fixesText(name, want string) pageText {
	return pageText{name, qualityRulesFile, "\n## 5. Fixes", "\n## 6. ", want}
}

// TestQualityRulesNameTheVerdictPersona checks that the quality rules of this
// repository take the merge verdict from the adversarial reviewer alone, in each
// section that names the verdict: a verdict from another new reviewer is none.
func TestQualityRulesNameTheVerdictPersona(t *testing.T) {
	t.Parallel()
	checkPageTexts(t, []pageText{
		{
			"review", qualityRulesFile, "\n## 4. Independent review", "\n## 5. ",
			"The merge verdict comes from a reviewer that follows the persona " +
				"[adversarial reviewer](../../library/personas/adversarial-reviewer.yaml), " +
				"also in work outside a team run.",
		},
		fixesText("fixes",
			"The merge verdict comes from a new reviewer that follows the persona of section 4. "+
				"A reviewer that saw earlier rounds cannot give the final verdict."),
		{
			"merge", qualityRulesFile, "\n## 6. Before the merge", "\n## 7. ",
			"A new reviewer that follows the persona of section 4 gave the verdict `merge` on the commit that lands.",
		},
	}, 3)
}
