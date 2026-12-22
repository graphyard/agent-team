// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	// clusterLetter and lastLetter are short options that no table of the guard
	// lists. The test fails when one does.
	clusterLetter = "Z"
	lastLetter    = "Y"

	ruleSed      = "sed"
	ruleGitForce = "git-force"
)

// clusterCase is a form with a cluster of short options and the form with the
// same options split in separate words. The guard must give both the decision
// want. The member and the folder of the form are those of member.
type clusterCase struct {
	member, cluster, split, want string
}

// clusterTemplate is a form of a program with a cluster, and the decision. {p}
// is the program, with its wrapper words, and {o} is the second letter of the
// cluster. The cluster has the unlisted letter Z first, so that one reading of Z
// takes the rest of the cluster, {o} included. The split spelling is
// `-Z -{o}`. The text after the cluster is a word that the letter {o} takes
// when it takes a value, and that decides the form when it does not.
type clusterTemplate struct{ cluster, want string }

// clusterFolders returns the folder of the shell of each member of the test.
func clusterFolders() map[string]string {
	return map[string]string{memberDev: "wt", memberLead: "main"}
}

// readerTemplates returns the template of each program of READERS, which
// includes the subcommands of git. The programs chmod, chown and chgrp share
// one.
func readerTemplates() map[string]clusterTemplate {
	owner := clusterTemplate{"{p} -Z{o} -R 755 .", ruleDestructive}
	return map[string]clusterTemplate{
		"chgrp":      owner,
		"chmod":      owner,
		"chown":      owner,
		"git branch": {"{p} -Z{o} -D x", ruleGitForce},
		"git clean":  {"{p} -Z{o} -fd .", ruleDestructive},
		"git push":   {"{p} -Z{o} -f", ruleGitForce},
		"rsync":      {"{p} -Z{o} --delete .", ruleDestructive},
		"sed":        {"{p} -Z{o} -i f", ruleSed},
		"shred":      {"{p} -Z{o} 3 '{scratch}/tree'", ruleDestructive},
	}
}

// clusterCases returns, for each program whose options the guard reads both
// ways, and for each short option that its table lists as taking a value, the
// cluster of the letter Z, which no table lists, and that option, and its
// split spelling. Each program also has the cluster of two letters that no
// table lists, Z and Y, where the unlisted letter is the last. The lists come
// from the guard script.
func clusterCases(t *testing.T, lists guardLists) []clusterCase {
	t.Helper()
	var cases []clusterCase
	add := func(member, program, letters string, tpl clusterTemplate) {
		if strings.ContainsAny(letters, clusterLetter+lastLetter) {
			t.Fatalf("a table lists %q: the letters %s and %s must be unlisted", letters, clusterLetter, lastLetter)
		}
		for _, letter := range letters + lastLetter {
			r := strings.NewReplacer("{p}", program, "{o}", string(letter))
			cluster := r.Replace(tpl.cluster)
			split := strings.Replace(cluster, "-Z"+string(letter), "-Z -"+string(letter), 1)
			if split == cluster {
				t.Fatalf("the split spelling of %q is the cluster: the template has no -Z{o}", tpl.cluster)
			}
			cases = append(cases, clusterCase{member, cluster, split, tpl.want})
		}
	}
	wrapper := clusterTemplate{"{p} -Z{o} git -C /x status", ruleGitForm}
	for _, name := range slices.Sorted(maps.Keys(lists.Wrappers)) {
		add(memberDev, lists.optionWord(name), lists.valueLetters(name), wrapper)
	}
	// A shell script file and source take the same words as the standard input.
	stdin := clusterTemplate{"{p} -Z{o} /dev/stdin x", ruleShell}
	for _, shell := range lists.Shells {
		add(memberDev, shell, lists.ShellValues, stdin)
	}
	for _, src := range sourcePrograms() {
		add(memberDev, src, "", stdin)
	}
	writer := clusterTemplate{"{p} -Z{o} /tmp/a '{session}/f'", ruleProtected}
	for _, name := range slices.Sorted(maps.Keys(lists.FileWriters)) {
		add(memberDev, name, lists.FileWriters[name].Short, writer)
	}
	templates := readerTemplates()
	for _, name := range slices.Sorted(maps.Keys(lists.Readers)) {
		tpl, ok := templates[name]
		if !ok {
			t.Fatalf("no cluster template for %q: add one to readerTemplates", name)
		}
		member := memberDev
		if name == "git push" {
			member = memberLead
		}
		add(member, name, lists.Readers[name].Short, tpl)
	}
	return cases
}

// guardClusterCases is the number of cases of TestGuardClusters. Each short
// option that a table lists as taking a value has one case, and each program has
// one case for the letter Y. The 13 wrappers have 34 short options without the
// -S of env, and the 5 shells have the 2 options o and O each. The 5 programs of
// FILE_WRITERS have 13, and the 9 programs of READERS have 13. source and the
// dot have no option. A new shell, program or short option changes it.
const guardClusterCases = (34 + 13) + 5*(2+1) + 2 + (13 + 5) + (13 + 9)

// TestGuardClusters checks that each program whose options the guard reads both
// ways gives the same decision to a cluster of short options and to its split
// spelling. A cluster has the letter Z, which no table lists, before a letter
// that a table lists as taking a value, and before a second unlisted letter. In
// one reading Z takes the rest of the cluster, so that the listed letter takes
// no value, and in the split spelling Z takes the next word, which is the
// option of the listed letter. The lists come from the guard script, so a
// program or an option that a table gains gets these cases.
func TestGuardClusters(t *testing.T) {
	t.Parallel()
	f := newGuardFixture(t)
	hooks := map[string]guardHook{memberDev: newGuardHook(t, f, memberDev), memberLead: newGuardHook(t, f, memberLead)}
	cases := clusterCases(t, readGuardLists(t, hooks[memberDev]))
	inputs, at := map[string][]string{}, make([]int, len(cases))
	for i, c := range cases {
		at[i] = len(inputs[c.member])
		for _, form := range []string{c.cluster, c.split} {
			in := hookInput(t, guardBash, f.folder(clusterFolders()[c.member]), commandInput(f.expand(form)))
			inputs[c.member] = append(inputs[c.member], in)
		}
	}
	results := map[string][]batchResult{}
	for member, list := range inputs {
		results[member] = runBatch(t, hooks[member].script, list)
	}
	compared := testutil.CountCases(t, guardClusterCases)
	for i, c := range cases {
		t.Run(c.member+" "+c.cluster, func(t *testing.T) {
			t.Parallel()
			defer compared()
			cluster, err := results[c.member][at[i]].decision()
			if err != nil {
				t.Fatalf("form %q: %v", c.cluster, err)
			}
			split, err := results[c.member][at[i]+1].decision()
			if err != nil {
				t.Fatalf("form %q: %v", c.split, err)
			}
			if cluster != c.want || split != c.want {
				t.Errorf("decision of the cluster %q = %q, of the split form %q = %q, want %q for both",
					c.cluster, cluster, c.split, split, c.want)
			}
		})
	}
}
