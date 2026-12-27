// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// destructiveRow is a call of a row of the table of the destructive commands, with a
// literal path in the worktree of another task.
type destructiveRow struct {
	row, call string // row is a part of the first cell of the row.
	name      string // The page names the command so, in the text about the own places.
	want      string
}

func destructiveRows() []destructiveRow {
	const find, chmod = "`find` with", "`chmod`, `chown` or `chgrp`"
	return []destructiveRow{
		{"`rm` with", "rm -r {other}/d", "`rm`", ruleRemoval},
		{find, "find {other}/d -delete", "`find`", ruleRemoval},
		{find, "find {other}/d -exec rm -f {} +", "`find`", ruleRemoval},
		{find, "find {other}/d -exec chmod -R 700 {} +", "`find -exec chmod -R`", pass},
		{chmod, "chmod -R 700 {other}/d", "`chmod -R`", pass},
		{chmod, "chown -R a {other}/d", "`chown -R`", pass},
		{chmod, "chgrp -R a {other}/d", "`chgrp -R`", pass},
		{"`git clean`", "git clean -fdx {other}/d", "`git clean`", pass},
		{"`rsync` with", "rsync -a --delete {tmp}/d/ {other}/d/", "`rsync --delete`", ruleRemoval},
		{"`dd` with", "dd if=/dev/zero of={other}/d/x", "`dd of=`", pass},
		{"`shred`", "shred {other}/d/x", "`shred` with no `-u`", pass},
		{"`shred`", "shred -u {other}/d/x", "`shred -u`", ruleRemoval},
		// The guard refuses these two for each path.
		{"`docker system prune`", "docker system prune", "", ruleDestructive},
		{"behind `xargs`", "ls {other}/d | xargs chmod -R 700", "", ruleDestructive},
	}
}

// TestGuardDestructiveOutsideOwnPlaces runs each row of the table with a path in
// another repository. The page names each command that the guard refuses there below
// the table, and each command that it lets pass in the paragraph on rule 1.
func TestGuardDestructiveOutsideOwnPlaces(t *testing.T) {
	t.Parallel()
	const start = "| Command | It is refused |\n|---|---|\n"
	table := strings.Split(strings.TrimSpace(testutil.PagePart(t, designPage, start, "\n\n")), "\n")
	texts := map[string]string{
		ruleRemoval: testutil.PagePart(t, designPage, "built when it runs |\n", "must also be in an"),
		pass:        testutil.PagePart(t, designPage, "and the guard does not check.**", "\n\n"),
	}
	top := makeSharedLayout(t, t.TempDir())
	expand := strings.NewReplacer("{other}", top+"/work/"+treeOther, "{tmp}", top+"/tmp").Replace
	rows, found := destructiveRows(), map[string]bool{}
	calls := make([]string, 0, len(rows))
	for _, row := range rows {
		calls = append(calls, row.call)
	}
	cwd := filepath.Join(top, "work", treeOwn)
	compared := testutil.CountCases(t, 14)
	for i, got := range commandDecisions(t, layoutGuard(t, top, memberDev), cwd, expand, calls) {
		compared()
		row := rows[i]
		if got != row.want {
			t.Errorf("%s: decision %q, want %q", row.call, got, row.want)
		}
		for rule, text := range texts {
			if row.name != "" && strings.Contains(text, row.name) != (rule == got) {
				t.Errorf("%s: decision %q, and the text of %q is wrong about %s", row.call, got, rule, row.name)
			}
		}
		for _, line := range table {
			cell, _, _ := strings.Cut(strings.TrimPrefix(line, "| "), " |")
			if strings.Contains(cell, row.row) {
				found[line] = true
			}
		}
	}
	if len(table) != 9 || len(found) != len(table) {
		t.Errorf("the cases have %d of the %d rows of the table, want 9 of 9", len(found), len(table))
	}
}
