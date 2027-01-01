// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// splitCalls are calls with a variable that bash splits. Each line has the
// member, the folder, the call, the same call with no variable, and the decision
// on both.
const splitCalls = `
developer | own | D="-P {top}/proj"; (cd $D && rm -f f) | (cd -P {top}/proj && rm -f f) | removal
developer | own | F="f.txt {top}/proj/f"; rm -f $F | rm -f f.txt {top}/proj/f | removal
developer | own | F="f.txt new.txt"; rm -f $F | rm -f f.txt new.txt | pass
developer | own | F="{top}/proj/a b"; mv $F | mv {top}/proj/a b | removal
developer | own | O="--remove-sent-files {top}/proj/f"; rsync $O x | rsync --remove-sent-files {top}/proj/f x | removal
developer | own | O="{top}/proj -delete"; find $O | find {top}/proj -delete | destructive
developer | own | F="x"; rm -f "a b"$F | rm -f "a bx" | pass
developer | own | F="x {top}/proj/f"; rm -f "a b"$F | rm -f "a bx" {top}/proj/f | removal
developer | own | F="b x"; rm -f {top}/proj/$F | rm -f {top}/proj/b x | removal
developer | own | F="x ~/f"; rm -f $F | rm -f x '~/f' | pass
developer | own | P=" "; printenv $P >f | printenv >f | environment
developer | own | O="-p -x"; declare $O >f | declare -p -x >f | environment
developer | own | R="origin main:other"; git fetch $R | git fetch origin main:other | git-shared
developer | own | R="origin/main main"; git rebase $R | git rebase origin/main main | git-shared
developer | own | R="HEAD refs/heads/x"; git symbolic-ref $R | git symbolic-ref HEAD refs/heads/x | git-shared
developer | own | R="expire --all"; git reflog $R | git reflog expire --all | git-shared
developer | own | R="-f other HEAD~1"; git branch $R | git branch -f other HEAD~1 | git-shared
developer | own | git rebase -x 'F="x {second}/f"; rm $F' @~ | git rebase -x 'F="x {second}/f"; rm $F' @~ | removal
developer | {second} | R="--hard HEAD~1"; git reset $R | git reset --hard HEAD~1 | git-discard
developer | {second} | R="deinit -f sub"; git submodule $R | git submodule deinit -f sub | git-discard
lead | {top}/proj | R="origin :b"; git push $R | git push origin :b | git-force
lead | {top}/proj | R="origin +b"; git push $R | git push origin +b | git-force
lead | {top}/proj | R="origin main"; git push $R | git push origin main | pass
lead | {top}/proj | R="o/r merge"; gh pr -R $R list | gh pr -R o/r merge list | gh
lead | {top}/proj | R="a -X DELETE"; gh api $R | gh api a -X DELETE | gh
lead | {top}/proj | V="o/r merge"; gh pr -R $V list | gh pr -R o/r merge list | gh
lead | {top}/proj | V="o/r list"; gh pr -R $V --web | gh pr -R o/r list --web | pass
`

// argumentsDriver runs a form with functions in the place of the programs. Each
// one prints its name and its arguments.
const argumentsDriver = `say() { printf '%s' "$1"; shift; printf ' [%s]' "$@"; echo; }
for p in cd rm mv rsync find printenv declare git gh; do eval "$p() { say $p \"\$@\"; }"; done
`

// TestGuardSplitsValuesAsBash checks that the guard judges a call with a variable
// as the call that bash runs, and that both calls of a line give the programs the
// same arguments in bash.
func TestGuardSplitsValuesAsBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	g := newGitTop(t)
	guards := map[string]guardHook{
		memberDev: layoutGuard(t, g.top, memberDev), memberLead: layoutGuard(t, g.top, memberLead),
	}
	arguments := func(form string) string {
		dir := t.TempDir()
		//nolint:gosec // G204: the forms of the test, with functions in the place of the programs
		bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", "-c", argumentsDriver+form)
		bash.Dir, bash.Env = dir, []string{"PATH=" + os.Getenv("PATH")}
		out, err := bash.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", form, err, out)
		}
		file, err := os.ReadFile(filepath.Join(dir, "f")) //nolint:gosec // G304: a file of the test
		if err != nil && strings.Contains(form, ">f") {
			t.Fatal(err)
		}
		return string(out) + string(file)
	}
	compared := testutil.CountCases(t, 27)
	for _, row := range tableRows(t, splitCalls, 5) {
		split, whole := g.expand(row[2]), g.expand(row[3])
		if got, want := arguments(split), arguments(whole); got != want || got == "" {
			t.Errorf("%s: bash gives the arguments %q, want %q", split, got, want)
		}
		folder := g.expand(row[1])
		if folder == "own" {
			folder = g.own()
		}
		got := commandDecisions(t, guards[row[0]], folder, g.expand, []string{row[2], row[3]})
		compared()
		if got[0] != row[4] || got[1] != row[4] {
			t.Errorf("%s: decision = %q, and with no variable %q, want %q", row[2], got[0], got[1], row[4])
		}
	}
}
