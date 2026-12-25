// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"slices"
	"strings"
	"testing"
)

const ruleGH = "gh"

// ghReads are the commands of gh that the lead can run. All but "pr create" only
// read. The forms of "api" have their own cases.
func ghReads() []string {
	return []string{
		"api", "auth status", "issue list", "issue status", "issue view",
		"pr checks", "pr create", "pr diff", "pr list", "pr status", "pr view",
		"release list", "release view", "repo list", "repo view", "run list", "run view", "run watch",
		"search", "search code", "search commits", "search issues", "search prs", "search repos",
		"workflow list", "workflow view",
	}
}

// ghCase is a form of gh with the decision for a developer and for the lead.
type ghCase struct {
	developer, lead, form string
}

// TestGuardGH checks each command of the recorded help of gh with no word, with
// an operand, with --help, and with --help as the value of each option that takes
// one, which is no help. It does not run gh, because gh acts on GitHub.
func TestGuardGH(t *testing.T) {
	t.Parallel()
	var cases []ghCase
	for command, options := range recordedOptions(t, "gh.json") {
		lead := ruleGH
		if slices.Contains(ghReads(), command) {
			lead = pass
		}
		cases = append(cases,
			ghCase{ruleGH, lead, "gh " + command}, ghCase{ruleGH, lead, "gh " + command + " 5"},
			ghCase{pass, pass, "gh " + command + " --help"})
		for _, option := range options {
			// A method or a field makes a write of a call of the API.
			want := lead
			writes := []string{"-X", "--method", "-F", "--field", "-f", "--raw-field", "--input"}
			if command == "api" && slices.Contains(writes, option) {
				want = ruleGH
			}
			cases = append(cases, ghCase{ruleGH, want, "gh " + command + " " + option + " --help"})
		}
	}
	checkGH(t, cases, 1813)
}

// ghLimits are forms at the limits of the rule: the decision for a developer, the
// one for the lead, and the form.
const ghLimits = `
pass | pass | gh --version
pass | pass | gh version
pass | pass | gh help
pass | pass | gh help pr merge
pass | pass | gh --help
gh | gh | gh pr merge 5 -h
gh | gh | gh auth login -h --help
gh | gh | gh pr merge --help 5
gh | gh | gh pr merge 5 --delete-branch --help
gh | gh | gh myalias
gh | gh | gh pr
gh | pass | gh pr ls
gh | pass | gh issue ls
gh | pass | gh release ls
gh | pass | gh repo ls
gh | pass | gh run ls
gh | pass | gh workflow ls
gh | gh | xargs gh pr view <<<5
gh | pass | gh pr new --fill
gh | pass | gh pr -R o/r list
gh | pass | gh pr --repo o/r view 5
gh | pass | gh pr --repo "$r" view 5
gh | gh | gh pr --repo $r view 5
gh | pass | gh pr --repo=o/r view 5
gh | gh | gh pr -R o/r merge 5
gh | gh | gh pr -R list merge 5
gh | gh | gh -R o/r pr list
gh | pass | gh run view 5 --log-failed
gh | gh | gh run rerun 5
gh | gh | gh workflow run platforms.yml
gh | pass | gh auth status
gh | gh | gh auth status -t
gh | gh | gh auth status -at
gh | gh | gh auth status --show-token
gh | gh | gh auth status --show-t
gh | gh | gh auth status "$x"
gh | gh | gh auth token
gh | pass | gh api repos/o/r
gh | pass | gh api -X GET repos/o/r
gh | pass | gh api -XGET repos/o/r
gh | pass | gh api -X get repos/o/r
gh | pass | gh api --method=GET repos/o/r
gh | pass | gh api -H 'Accept: x' --jq .a repos/o/r
gh | pass | gh api -i --paginate repos/o/r
gh | gh | gh api -X DELETE repos/o/r
gh | gh | gh api -XDELETE repos/o/r
gh | gh | gh api -iXDELETE repos/o/r
gh | gh | gh api -X=DELETE repos/o/r
gh | gh | gh api --method DELETE repos/o/r
gh | gh | gh api --method=DELETE repos/o/r
gh | gh | gh api -X GET -X DELETE repos/o/r
gh | gh | gh api repos/o/r -X "$m"
gh | gh | gh api repos/o/r -f a=b
gh | gh | gh api repos/o/r -fa=b
gh | gh | gh api repos/o/r -F a=b
gh | gh | gh api repos/o/r -Fa=b
gh | gh | gh api repos/o/r --field=a=b
gh | gh | gh api repos/o/r --raw-field a=b
gh | gh | gh api repos/o/r --input x.json
gh | gh | gh api graphql
gh | gh | gh api /graphql
gh | gh | gh api "$path"
gh | gh | gh api -X GET "$path"
gh | gh | gh api -H "$h" repos/o/r
gh | gh | gh api --jq $q repos/o/r
gh | pass | gh api --jq "$q" repos/o/r
gh | gh | gh api -H 'X-HTTP-Method-Override: DELETE' repos/o/r
gh | gh | gh api --header='x-http-method-override: DELETE' repos/o/r
gh | gh | gh "$c" list
gh | gh | gh pr "$c" 5
gh | gh | echo 5 @ xargs gh pr merge
gh | gh | echo merge @ xargs gh pr
gh | gh | echo --help @ xargs gh pr merge 5
gh | gh | command gh pr merge 5
gh | gh | (gh pr merge 5)
gh | gh | true && GH_REPO=o/r gh pr merge 5
gh | pass | GH_REPO=o/r gh pr list
pass | pass | grep -n 'gh pr merge' README.md
pass | pass | echo gh pr merge
pass | pass | gh myalias --help
pass | pass | curl -X DELETE https://api.example.invalid/repos/o/r
gh | pass | gh
`

// TestGuardGHLimits checks the forms of ghLimits. An @ in a form stands for a
// pipe.
func TestGuardGHLimits(t *testing.T) {
	t.Parallel()
	rows := tableRows(t, ghLimits, 3)
	cases := make([]ghCase, len(rows))
	for i, row := range rows {
		cases[i] = ghCase{row[0], row[1], strings.ReplaceAll(row[2], "@", "|")}
	}
	checkGH(t, cases, 82)
}

// checkGH checks the decisions of the count cases. A member with no git class has
// no rule for gh.
func checkGH(t *testing.T, cases []ghCase, count int) {
	t.Helper()
	if len(cases) != count {
		t.Fatalf("%d forms, want %d", len(cases), count)
	}
	forms := make([]string, count)
	for i, c := range cases {
		forms[i] = c.form
	}
	f := newGuardFixture(t)
	same := func(form string) string { return form }
	for _, name := range []string{memberDev, memberLead, memberSolo} {
		for i, got := range commandDecisions(t, newGuardHook(t, f, name), f.root, same, forms) {
			want := map[string]string{memberDev: cases[i].developer, memberLead: cases[i].lead, memberSolo: pass}[name]
			if got != want {
				t.Errorf("%s: %s: decision = %q, want %q", name, forms[i], got, want)
			}
		}
	}
}
