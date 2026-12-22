// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const closesScript = repoRoot + "/scripts/check-closes.sh"

// closesCase is a run of the landing check of closed items. The base commit has
// the item files in base (names below the backlog folder). Each step then
// changes the files for the tip: "add <name>" makes a file, "move <from> <to>"
// moves one with git.
type closesCase struct {
	name  string
	brief string
	base  []string
	steps []string
	// wantCode is the exit code. wantOut is text of stdout, and wantErr text of
	// stderr, that a run that fails must have.
	wantCode int
	wantOut  string
	wantErr  string
	// subdir is a folder of the repository that the script runs in, or "" for
	// the top.
	subdir string
}

// briefWith returns a brief with the lines between its first lines and the
// field lines of a brief of the lead.
func briefWith(lines ...string) string {
	return "GOAL: do the work\n" + strings.Join(lines, "\n") + "\nDONE WHEN: all of it\n"
}

// closesCases returns the cases of C15.
func closesCases() []closesCase {
	closes := func(ids string) string { return briefWith("Closes: " + ids) }
	return []closesCase{
		{
			name: "the brief names an item that the branch does not move", brief: closes("B-005"),
			base: []string{"B-005.md"}, wantCode: 1, wantOut: "B-005",
		},
		{
			name: "the branch closes an item that the brief does not name", brief: closes("none"),
			steps: []string{"add done/B-006.md"}, wantCode: 1, wantOut: "B-006",
		},
		{name: "no Closes line", brief: briefWith("LIMITS: none"), wantCode: 1, wantErr: "no line"},
		{
			name: "two Closes lines", brief: briefWith("Closes: none", "Closes: none"),
			wantCode: 1, wantErr: "more than one",
		},
		{
			name:  "the words inside the value of another field",
			brief: briefWith("CONSTRAINTS: write Closes: B-005 on a line of its own"), base: []string{"B-005.md"},
			steps: []string{"move B-005.md done/B-005.md"}, wantCode: 1, wantErr: "no line",
		},
		{
			name: "an item added in done that the brief names", brief: closes("B-007"),
			steps: []string{"add done/B-007.md"},
		},
		{
			name: "an item added in closed that the brief names", brief: closes("B-008"),
			steps: []string{"add closed/B-008.md"},
		},
		{
			name: "an item moved out of done is a reopen", brief: closes("none"),
			base: []string{"done/B-009.md"}, steps: []string{"move done/B-009.md B-009.md"},
		},
		{
			name: "equal sets of several items", brief: closes("B-010, B-011 B-012"),
			base:  []string{"B-010.md"},
			steps: []string{"move B-010.md done/B-010.md", "add closed/B-011.md", "add done/B-012.md"},
		},
		{name: "none and nothing moved", brief: closes("none")},
		{
			name: "a word that is no ID", brief: closes("B-013 and more"), steps: []string{"add done/B-013.md"},
			wantCode: 1, wantErr: "and",
		},
		{
			name: "none next to an ID", brief: closes("none B-017"), steps: []string{"add done/B-017.md"},
			wantCode: 1, wantErr: "none",
		},
		{name: "an ID with a leading zero", brief: closes("B-0007"), wantCode: 1, wantErr: "B-0007 is not an item ID"},
		{
			name: "run from a subfolder", brief: closes("B-020"), subdir: "docs/80-development",
			steps: []string{"add done/B-020.md"},
		},
		{
			name: "run from a subfolder, an item not named", brief: closes("none"), subdir: "docs/80-development",
			steps: []string{"add done/B-021.md"}, wantCode: 1, wantOut: "B-021",
		},
		{name: "a Closes line with no word", brief: briefWith("Closes:"), wantCode: 1, wantErr: "names no item"},
		{
			name: "a Closes line with only commas", brief: briefWith("Closes: , ,"),
			wantCode: 1, wantErr: "names no item",
		},
		{name: "a star is no pattern for file names", brief: closes("*"), wantCode: 1, wantErr: "* is not an item ID"},
		{
			name: "an ID with a letter", brief: closes("B-12x"), wantCode: 1, wantErr: "B-12x",
		},
		{
			name: "a line that ends with a carriage return", brief: closes("B-016\r"),
			steps: []string{"add done/B-016.md"},
		},
		{
			name: "an item that was done before the branch", brief: closes("none"),
			base: []string{"done/B-014.md"}, steps: []string{"add B-015.md"},
		},
	}
}

// closesRepo is a repository of a case, the commit before the changes and the
// path of the brief, which is outside the repository.
type closesRepo struct{ dir, base, brief string }

// buildClosesRepo makes the repository of the case.
func buildClosesRepo(t *testing.T, c *closesCase) closesRepo {
	t.Helper()

	dir := newRepo(t)
	writeFile(t, filepath.Join(dir, "README.md"), "x\n", 0o600)

	for _, name := range c.base {
		writeFile(t, filepath.Join(dir, backlogDir, name), "# item\n", 0o600)
	}

	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start the repository")

	base := git(t, dir, "rev-parse", "HEAD")

	for _, step := range c.steps {
		fields := strings.Fields(step)

		switch fields[0] {
		case "add":
			writeFile(t, filepath.Join(dir, backlogDir, fields[1]), "# item\n", 0o600)
		case "move":
			mkdir(t, filepath.Join(dir, backlogDir, filepath.Dir(fields[2])))

			git(t, dir, "mv", filepath.Join(backlogDir, fields[1]), filepath.Join(backlogDir, fields[2]))
		default:
			t.Fatalf("unknown step %q", step)
		}
	}

	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "Change the items")

	brief := filepath.Join(t.TempDir(), "brief.md")
	writeFile(t, brief, c.brief, 0o600)

	return closesRepo{dir: dir, base: base, brief: brief}
}

// mkdir makes the folder and its parents.
func mkdir(t *testing.T, dir string) {
	t.Helper()

	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
}

// TestCheckClosesScript checks C15 against git: the script exits 0 when the IDs
// of the Closes line of the brief are the item files that the branch adds to
// done/ or closed/, and exits 1 and prints each ID of the difference when they
// differ, when the file has no Closes line of its own and when it has two. An
// item that moves out of done/ is a reopen and no close.
func TestCheckClosesScript(t *testing.T) {
	t.Parallel()

	const wantCases = 21

	compared := countCases(t, wantCases)

	for _, c := range closesCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			repo := buildClosesRepo(t, &c)
			dir := filepath.Join(repo.dir, c.subdir)
			r := runScript(t, dir, closesScript, repo.base, repo.brief)

			if r.code != c.wantCode {
				t.Fatalf("exit %d, want %d; stdout %q, stderr %q", r.code, c.wantCode, r.stdout, r.stderr)
			}

			if c.wantCode == 0 && !strings.HasPrefix(r.stdout, "check-closes: ") {
				t.Errorf("stdout %q, want a line that starts with check-closes: ", r.stdout)
			}

			if !strings.Contains(r.stdout, c.wantOut) {
				t.Errorf("stdout %q, want %q", r.stdout, c.wantOut)
			}

			if !strings.Contains(r.stderr, c.wantErr) {
				t.Errorf("stderr %q, want %q", r.stderr, c.wantErr)
			}
		})
	}
}

// TestCheckClosesScriptUsage checks the arguments: no argument, one, an empty
// one, a base that is not a commit, a file that is not there and a folder that
// is not a repository exit 1 with a message.
func TestCheckClosesScriptUsage(t *testing.T) {
	t.Parallel()

	repo := buildMessageRepo(t, []string{cleanMessage})
	brief := filepath.Join(t.TempDir(), "brief.md")
	writeFile(t, brief, "Closes: none\n", 0o600)

	cases := []struct {
		name string
		dir  string
		args []string
		want string
	}{
		{"no argument", repo.dir, nil, wantUsage},
		{"one argument", repo.dir, []string{repo.base}, wantUsage},
		{"an empty base", repo.dir, []string{"", brief}, wantUsage},
		{"a base that is no commit", repo.dir, []string{"nothing", brief}, "is not a commit"},
		{"a file that is not there", repo.dir, []string{repo.base, brief + ".none"}, "is not a file"},
		{"not a repository", t.TempDir(), []string{"HEAD", brief}, "not a git repository"},
	}
	compared := countCases(t, 6)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()

			wantRefused(t, runScript(t, c.dir, closesScript, c.args...), c.want)
		})
	}
}
