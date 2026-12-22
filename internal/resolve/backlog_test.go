// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/testutil"
)

// baseItem is a valid live item file. The cases of TestReadBacklog change it.
const baseItem = `# B-014: Move the tested note into one script

- Kind: tooling
- Priority: P2
- Status: open
- Target: tooling
- Recurring: no
- Source: 2026-12-18 S1 final review (M4, M6)
- Seen: 2026-12-18
- Closed: none

## What

One script with two commands, ` + "`record` and `check`" + `.

## Why it waits

The hook and the CI file work today.

## Done when

- A test records a note in a temporary repository and checks it.
`

// The lines and the words of baseItem that the cases change.
const (
	itemTitleText = "Move the tested note into one script"
	lineKind      = "- Kind: tooling"
	linePriority  = "- Priority: P2"
	lineStatus    = "- Status: open"
	lineSeen      = "- Seen: 2026-12-18"
	lineClosed    = "- Closed: none"
	lineSource    = "- Source: 2026-12-18 S1 final review (M4, M6)"
	textWhy       = "The hook and the CI file work today."
	textDone      = "- A test records a note in a temporary repository and checks it."
	endOfWhat     = "check`."
	closedDone    = "- Closed: 2026-12-21 2026-12-21-governance: landed in that task"
	closedMerged  = "2026-12-21 owner: merged into B-015"
)

// What the cases look for in a problem.
const (
	wantPriority  = "want the field Priority"
	wantSpace     = "has a space at an end"
	wantNotOneOf  = "is not one of"
	wantFolder    = "belongs in"
	wantSections  = "want the sections"
	wantOnly      = "is only"
	wantEmptyItem = "empty list item"
	wantHTTPS     = "https://"
	wantNotID     = "is not an item ID"
)

// editMissing starts the text that edit returns when old is not in the text, so
// that a case with a wrong edit fails and does not pass as a refused text.
const editMissing = "EDIT MISSING: "

// edit returns text with the first old replaced by repl.
func edit(text, old, repl string) string {
	if !strings.Contains(text, old) {
		return editMissing + old
	}
	return strings.Replace(text, old, repl, 1)
}

// change returns baseItem with the first old replaced by repl.
func change(old, repl string) string { return edit(baseItem, old, repl) }

// doneItem returns baseItem as a done item, with the Closed line of a done item.
func doneItem() string {
	return edit(change(lineStatus, "- Status: done"), lineClosed, closedDone)
}

// mergedItem returns baseItem as a merged item with the Closed reason reason.
func mergedItem(reason string) string {
	return edit(change(lineStatus, "- Status: merged"), lineClosed, "- Closed: "+reason)
}

// itemCase is one case of TestReadBacklog. A case with text puts it in the file
// named file, in the subfolder folder. A case with fsys reads that layout. want
// is "" for a layout that is valid, and parsed is the number of items that it
// holds.
type itemCase struct {
	name   string
	text   string
	file   string
	folder string
	fsys   fstest.MapFS
	want   string
	parsed int
}

// itemFormCases returns the cases of the checks of the text of a file: its
// form, its title and its fields (design section 7, Fields).
func itemFormCases() []itemCase {
	longTitle := func(n int) string { return change(itemTitleText, strings.Repeat("x", n)) }
	return []itemCase{
		{name: "a valid live item", text: baseItem, parsed: 1},
		{name: "a valid done item", text: doneItem(), folder: doneFolder, parsed: 1},
		{name: "a valid merged item", text: mergedItem(closedMerged), folder: closedFolder, parsed: 1},
		{name: "the kind feature", text: change(lineKind, "- Kind: feature"), parsed: 1},
		{name: "recurring yes", text: change("- Recurring: no", "- Recurring: yes"), parsed: 1},
		{name: "a byte order mark", text: "\ufeff" + baseItem, want: problemBOM},
		{name: "a carriage return", text: strings.ReplaceAll(baseItem, "\n", "\r\n"), want: "carriage return"},
		{name: "no line end at the end", text: strings.TrimSuffix(baseItem, "\n"), want: problemNoNewline},
		{name: "two line ends at the end", text: baseItem + "\n", want: "more than one line end"},
		{name: "a title with no text", text: change("B-014: "+itemTitleText, "B-014: "), want: "title line"},
		{name: "a title of 101 characters", text: longTitle(101), want: "more than 100 characters"},
		{name: "a title of 100 characters", text: longTitle(100), parsed: 1},
		{name: "a title ID that is not the file name", text: change("B-014:", "B-015:"), want: problemIDName},
		{name: "no blank line after the title", text: change("script\n\n", "script\n"), want: "blank line"},
		{name: "a missing field", text: change(linePriority+"\n", ""), want: wantPriority},
		{name: "an unknown field", text: change(linePriority, "- Mood: red"), want: wantPriority},
		{name: "a repeated field", text: change(linePriority, lineKind), want: wantPriority},
		{
			name: "a misordered field", want: "want the field",
			text: edit(change(lineKind, "@"), linePriority, lineKind+"\n"+linePriority),
		},
		{
			name: "a blank line between fields", text: change(linePriority, "\n"+linePriority),
			want: "line 4: " + wantPriority,
		},
		{name: "an empty value", text: change(lineSource, "- Source: "), want: wantSpace},
		{name: "a space at the end of a value", text: change(lineSeen, lineSeen+" "), want: wantSpace},
		{name: "a tab in a value", text: change("S1 final", "S1\tfinal"), want: "has a tab"},
		{name: "the priority P9", text: change(linePriority, "- Priority: P9"), want: wantNotOneOf},
		{name: "the kind Bug", text: change(lineKind, "- Kind: Bug"), want: wantNotOneOf},
		{name: "an unknown target", text: change("- Target: tooling", "- Target: x"), want: wantNotOneOf},
		{name: "an unknown status", text: change(lineStatus, "- Status: closed"), want: wantNotOneOf},
		{name: "recurring maybe", text: change("- Recurring: no", "- Recurring: maybe"), want: wantNotOneOf},
		{name: "a date that is not one", text: change(lineSeen, "- Seen: 2026-13-40"), want: "bad date"},
	}
}

// itemClosedCases returns the cases of the checks of the status, the folder and
// the Closed line (design section 7, Folder and Fields).
func itemClosedCases() []itemCase {
	closedOf := func(old, repl string) string { return edit(doneItem(), old, repl) }
	return []itemCase{
		{
			name: "a done item with Closed none", folder: doneFolder, want: fieldClosed,
			text: closedOf(closedDone, lineClosed),
		},
		{
			name: "a live item with a Closed reason", want: fieldClosed,
			text: change(lineClosed, "- Closed: 2026-12-21 owner: no"),
		},
		{
			name: "a Closed line with no colon", folder: doneFolder, want: fieldClosed,
			text: closedOf("governance: landed", "governance landed"),
		},
		{
			name: "a Closed line with no reason", folder: doneFolder, want: fieldClosed,
			text: closedOf("governance: landed in that task", "governance:"),
		},
		{
			name: "a Closed line with an unknown member", folder: doneFolder, want: fieldClosed,
			text: closedOf("2026-12-21-governance:", "nobody:"),
		},
		{
			name: "a merged item with another reason", folder: closedFolder, want: "merged into B-",
			text: mergedItem("2026-12-21 owner: it is the same"),
		},
		{name: "a done item in the live folder", text: doneItem(), want: wantFolder},
		{name: "an open item in done", text: baseItem, folder: doneFolder, want: wantFolder},
		{name: "a done item in closed", text: doneItem(), folder: closedFolder, want: wantFolder},
	}
}

// itemSectionCases returns the cases of the checks of the sections and the links
// (design section 7, Sections and Links).
func itemSectionCases() []itemCase {
	return []itemCase{
		{name: "an https link", text: change(endOfWhat, endOfWhat+" See [x](https://example.org)."), parsed: 1},
		{name: "a missing section", text: change("## Why it waits\n\n"+textWhy+"\n\n", ""), want: wantSections},
		{
			name: "a repeated section", want: wantSections,
			text: change("## Why it waits", "## What\n\nx\n\n## Why it waits"),
		},
		{
			name: "a misordered section", want: wantSections,
			text: edit(change("## What", "## Why it waits"), "\n## Why it waits\n\nThe hook", "\n## What\n\nThe hook"),
		},
		{name: "an extra section", text: baseItem + "\n## Notes\n\nx\n", want: wantSections},
		{name: "an empty section", text: change(textWhy+"\n", ""), want: "is empty"},
		{name: "Done when with no list item", text: change("- A test records", "A test records"), want: "no list item"},
		{name: "a section that is only none", text: change(textWhy, "None."), want: wantOnly},
		{name: "a section that is only n/a", text: change(textWhy, "n/a"), want: wantOnly},
		{name: "a Done when item that is only TODO", text: change(textDone, "- TODO"), want: wantOnly},
		{name: "an empty Done when item", text: change(textDone, textDone+"\n- "), want: wantEmptyItem},
		{name: "a dash with no space is no list item", text: change(textDone, "-TODO"), want: "no list item"},
		{name: "a bare dash in Done when", text: change(textDone, textDone+"\n-"), want: wantEmptyItem},
		{name: "a Done when item of spaces", text: change(textDone, textDone+"\n-   "), want: wantEmptyItem},
		{
			name: "a link to a file in the same folder", want: wantHTTPS,
			text: change(endOfWhat, endOfWhat+" See [x](B-015.md)."),
		},
		{name: "a link with ../", text: change(endOfWhat, endOfWhat+" See [x](../x.md)."), want: wantHTTPS},
		{name: "a link from the root", text: change(endOfWhat, endOfWhat+" See [x](docs/x.md)."), want: wantHTTPS},
		{name: "a bare anchor", text: change(endOfWhat, endOfWhat+" See [x](#a)."), want: wantHTTPS},
	}
}

// itemIDCases returns the cases of the ID of a file name (design section 3.1).
func itemIDCases() []itemCase {
	id := func(name, want string) itemCase {
		c := itemCase{name: "the ID " + name, file: name + ".md", text: change("B-014", name), want: want}
		if want == "" {
			c.parsed = 1
		}
		return c
	}
	return []itemCase{
		id("B-001", ""), id("B-100", ""), id("B-1000", ""),
		id("B-0101", wantNotID), id("B-000", wantNotID), id("b-014", wantNotID),
	}
}

// itemLayoutCases returns the cases that read a layout of files, one for each
// refusal of the checks Names and Duplicates of the design (section 7).
func itemLayoutCases() []itemCase {
	const live = backlogDir + "/B-014.md"
	file := func(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }
	other := func(name string, f *fstest.MapFile) fstest.MapFS {
		return fstest.MapFS{live: file(baseItem), path.Join(backlogDir, name): f}
	}
	return []itemCase{
		{
			name: "one ID in two folders", parsed: 1, want: "B-014 is also in " + live,
			fsys: other("done/B-014.md", file(doneItem())),
		},
		{name: "names that differ only in case", parsed: 1, want: problemCase, fsys: other("b-014.md", file(baseItem))},
		{name: "a file that is not .md", parsed: 1, want: wantNotMarkdown, fsys: other("notes.txt", file("x"))},
		{
			name: "a subfolder that is not done or closed", parsed: 1, want: wantNotRegular,
			fsys: other("old/B-015.md", file(baseItem)),
		},
		{
			name: "a link in place of a file", parsed: 1, want: wantNotRegular,
			fsys: other("B-015.md", &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("B-014.md")}),
		},
		{name: "done is a file", parsed: 1, want: backlogDir + "/done: not a folder", fsys: other("done", file("x"))},
		{
			name: "closed is a link", parsed: 1, want: backlogDir + "/closed: not a folder",
			fsys: other("closed", &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("done")}),
		},
		{
			name: "an item only in closed", parsed: 1,
			fsys: fstest.MapFS{backlogDir + "/closed/B-014.md": file(mergedItem(closedMerged))},
		},
		{name: "no item file", want: "no item file", fsys: fstest.MapFS{backlogDir + "/done": {Mode: fs.ModeDir}}},
	}
}

// checkItemCase runs one case of TestReadBacklog.
func checkItemCase(t *testing.T, tt *itemCase) {
	t.Helper()
	if missing, ok := strings.CutPrefix(tt.text, editMissing); ok {
		t.Fatalf("the edit of the case finds no %q in the item", missing)
	}
	fsys := tt.fsys
	if fsys == nil {
		name := tt.file
		if name == "" {
			name = "B-014.md"
		}
		fsys = fstest.MapFS{path.Join(backlogDir, tt.folder, name): {Data: []byte(tt.text)}}
	}
	got := readBacklog(fsys, backlogDir)
	problems := strings.Join(got.problems, "\n")
	if len(got.items) != tt.parsed {
		t.Errorf("readBacklog = %d items, want %d (problems %q)", len(got.items), tt.parsed, problems)
	}
	if tt.want == "" && problems != "" {
		t.Errorf("problems = %q, want none", problems)
	}
	if tt.want != "" && !strings.Contains(problems, tt.want) {
		t.Errorf("problems = %q, want %q", problems, tt.want)
	}
}

func TestReadBacklog(t *testing.T) {
	t.Parallel()
	var tests []itemCase
	for _, list := range [][]itemCase{
		itemFormCases(), itemClosedCases(), itemSectionCases(), itemIDCases(), itemLayoutCases(),
	} {
		tests = append(tests, list...)
	}
	compared := testutil.CountCases(t, 70)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkItemCase(t, &tt)
		})
	}
}

// diskBacklog reads the backlog folder of this repository, and skips t until
// the files have moved (filesMoved).
func diskBacklog(t *testing.T) backlogFolder {
	t.Helper()
	if !filesMoved {
		t.Skip("the backlog is still a table of rows: no item file exists (filesMoved is false)")
	}
	folder := readBacklog(os.DirFS(repoDir()), backlogDir)
	if len(folder.problems) > 0 {
		t.Fatal(strings.Join(folder.problems, "\n"))
	}
	return folder
}

// diskItems returns the items of this repository, or none until the files have
// moved (filesMoved), when the lesson tests that read the items still run.
func diskItems(t *testing.T) map[string]item {
	t.Helper()
	if !filesMoved {
		return nil
	}
	return diskBacklog(t).items
}

// TestBacklogFiles checks the format of each item file of this repository.
func TestBacklogFiles(t *testing.T) {
	t.Parallel()
	got := diskBacklog(t)
	if len(got.items) < minBacklogItems {
		t.Errorf("read %d items, want at least %d", len(got.items), minBacklogItems)
	}
}

// TestBacklogMergesOnDisk checks the merges of the item files of this
// repository.
func TestBacklogMergesOnDisk(t *testing.T) {
	t.Parallel()
	for _, p := range checkItemMerges(diskBacklog(t).items) {
		t.Error(p)
	}
}

func TestMergedItems(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		items map[string]string
		want  string
	}{
		{name: "a merge into an item", items: map[string]string{itemB1: itemB2, itemB2: ""}},
		{
			name: "a name with no item", items: map[string]string{itemB1: "B-9"},
			want: "B-1: merged into B-9, which is no item",
		},
		{name: "the item itself", items: map[string]string{itemB1: itemB1}, want: "B-1: merged into itself"},
		{name: "a cycle of two", items: map[string]string{itemB1: itemB2, itemB2: itemB1}, want: problemCycle},
	}
	compared := testutil.CountCases(t, 4)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			items := map[string]item{}
			for id, target := range tt.items {
				items[id] = item{id: id, mergedInto: target}
			}
			got := strings.Join(checkItemMerges(items), "\n")
			if tt.want == "" && got != "" {
				t.Errorf("checkItemMerges = %q, want none", got)
			}
			if tt.want != "" && !strings.Contains(got, tt.want) {
				t.Errorf("checkItemMerges = %q, want %q", got, tt.want)
			}
		})
	}
}
