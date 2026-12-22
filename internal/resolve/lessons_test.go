// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The lesson files of this repository. Their design is section 8 of
// docs/80-development/50-process-feedback.md.
const (
	lessonsDir = ".agent-team/feedback/lessons"
	maxRecent  = 10
	// minLessons is the number of lessons when the lesson files began. A
	// lesson file stays for life, so the count never goes down.
	minLessons = 105
)

// The values of the Status line that a test names, and those of its Home that
// name no file, row or task.
const (
	statusProposed   = "proposed"
	statusTrial      = "trial"
	statusAdopted    = "adopted"
	statusPlanned    = "planned"
	statusCandidate  = "core candidate"
	statusBackported = "backported"
	statusDone       = "done"
	statusRetired    = "retired"
	homeNone         = "none"
	homeExpired      = "expired"
	// noDecision is the Decided value of a lesson with no decision.
	noDecision = "none"
)

// lesson holds the parts of a lesson file that a test reads.
type lesson struct {
	id          string
	status      string
	destination string
	runs        int
	helped      int
	broken      int
	notes       int
	// hasNotes tells a Tally line with no notes part from one with "notes 0".
	hasNotes bool
	home     string
	// streak is the streak part of the Tally line, and hasStreak tells a line
	// with no streak part from one with "streak 0".
	streak    int
	hasStreak bool
	// path is the name of the file that readLessons read.
	path string
	// title is the text of the title line after the ID, keywords the Keywords
	// line, and first the date of the First line. The lesson index shows them.
	title, keywords, first string
}

// lessonIDPattern matches the two ID forms: I-<n>, and L-<date>-<6 hex> with
// its date as the first group.
const lessonIDPattern = `I-[1-9]\d*|L-(\d{8})-[0-9a-f]{6}`

// lessonLine is one line of the fixed head of a lesson file.
type lessonLine struct {
	name    string
	pattern string
	// read keeps the parts of the line in l, and returns the problem of its
	// values, or "". Nil for a line whose pattern says all.
	read func(l *lesson, m []string) string
}

// lessonHead returns the fixed lines of a lesson file, in their order. After
// them, at most maxRecent Recent entries follow.
func lessonHead() []lessonLine {
	return []lessonLine{
		{name: "title", pattern: `^# (\S+): (\S.*)$`, read: func(l *lesson, m []string) string {
			l.id, l.title = m[1], m[2]
			return checkID(m[1])
		}},
		{
			name: "Status",
			pattern: `^Status: (proposed|trial|adopted|planned|core candidate|backported|done|retired)` +
				` \((project|core|unsure)\) \| Home: (\S(?:.*\S)?)$`,
			read: readStatus,
		},
		{name: "Keywords", pattern: `^Keywords: (.+)$`, read: func(l *lesson, m []string) string {
			l.keywords = m[1]
			return checkKeywords(m[1])
		}},
		{name: "Rule", pattern: `^Rule: \S.*$`},
		{name: "Measure", pattern: `^Measure: \S.*$`},
		{
			name:    decidedName,
			pattern: `^Decided: (?:none|(\d{4}-\d\d-\d\d) owner: \S.*)$`,
			read:    readDecided,
		},
		{
			name: "Tally",
			pattern: `^Tally: runs (\d+), helped (\d+), broken (\d+)(?: \(([^()]*)\))?(?:, notes (\d+))?` +
				`(?:, streak (\d+))?$`,
			read: readTally,
		},
		{
			name:    "First",
			pattern: `^First: (\d{4}-\d\d-\d\d) [a-z][a-z0-9-]*, \S.*$`,
			read: func(l *lesson, m []string) string {
				l.first = m[1]
				return checkDate(time.DateOnly, m[1])
			},
		},
		{name: "Recent", pattern: `^Recent:$`},
	}
}

// checkDate returns a problem when date is not a calendar date in the layout.
func checkDate(layout, date string) string {
	_, err := time.Parse(layout, date)
	if err != nil {
		return fmt.Sprintf("bad date %q: %v", date, err)
	}
	return ""
}

// parseLesson reads the text of a lesson file into l. It returns the first rule
// of the format that the text breaks, or "" for a text that keeps them all.
func parseLesson(text string, l *lesson) string {
	switch {
	case strings.HasPrefix(text, string(rune(0xfeff))):
		return "byte order mark"
	case strings.Contains(text, "\r"):
		return "carriage return: use LF line ends"
	case !strings.HasSuffix(text, "\n"):
		return "no newline at the end"
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	head := lessonHead()
	for i, h := range head {
		if i >= len(lines) {
			return fmt.Sprintf("no %s line", h.name)
		}
		m := regexp.MustCompile(h.pattern).FindStringSubmatch(lines[i])
		if m == nil {
			return fmt.Sprintf("line %d: want the %s line", i+1, h.name)
		}
		if h.read == nil {
			continue
		}
		problem := h.read(l, m)
		if problem != "" {
			return problem
		}
	}
	return checkRecent(lines[len(head):], len(head))
}

// checkID returns a problem when id is not one of the two ID forms, or has no
// real date in the new form.
func checkID(id string) string {
	m := regexp.MustCompile(`^(?:` + lessonIDPattern + `)$`).FindStringSubmatch(id)
	switch {
	case m == nil:
		return fmt.Sprintf("bad ID %q", id)
	case m[1] != "":
		return checkDate("20060102", m[1])
	default:
		return ""
	}
}

// checkKeywords returns a problem when list is not 2 to 5 keywords, each with
// no space.
func checkKeywords(list string) string {
	words := strings.Split(list, ", ")
	spaced := regexp.MustCompile(`[\s,]`)
	bad := func(w string) bool { return w == "" || spaced.MatchString(w) }
	if len(words) < 2 || len(words) > 5 || slices.ContainsFunc(words, bad) {
		return fmt.Sprintf("want 2 to 5 keywords with no space, not %q", list)
	}
	return ""
}

// doneWas matches the part of the Decided line of a done lesson that names its
// former status. The reopen rule of the process page reads it.
var doneWas = regexp.MustCompile(`\bdone, was (?:adopted|backported)\b`)

// readDecided checks the Decided line. Only a proposed lesson has no decision,
// and a done lesson names the status that it had before, so that the steward
// can reopen it to that status.
func readDecided(l *lesson, m []string) string {
	switch {
	case m[1] == "" && l.status != statusProposed:
		return "Decided none is only for a proposed lesson"
	case m[1] == "":
		return ""
	case l.status == statusDone && !doneWas.MatchString(m[0]):
		return "the Decided line of a done lesson names its former status: done, was adopted or done, was backported"
	default:
		return checkDate(time.DateOnly, m[1])
	}
}

// readStatus keeps the status, destination and Home of a Status line in l. Only
// a retired lesson has the Home "expired", and the Home of a planned lesson
// names what it waits for.
func readStatus(l *lesson, m []string) string {
	l.status, l.destination = m[1], m[2]
	home := m[3]
	l.home = home
	switch {
	case home == homeExpired && l.status != statusRetired:
		return "Home expired is only for a retired lesson"
	case l.status == statusPlanned && (home == homeNone || strings.HasPrefix(home, "merged into ")):
		return fmt.Sprintf("the Home of a planned lesson names a backlog row or a task, not %q", home)
	default:
		return ""
	}
}

// readStreak keeps the streak part of a Tally line in l. Only an adopted,
// backported or done lesson has one, and it is at most helped.
func readStreak(l *lesson, part string, helped int) string {
	if part == "" {
		return ""
	}
	streak, err := strconv.Atoi(part)
	if err != nil {
		return "streak: " + err.Error()
	}
	l.streak, l.hasStreak = streak, true
	switch {
	case !slices.Contains([]string{statusAdopted, statusBackported, statusDone}, l.status):
		return fmt.Sprintf("a streak part is only for an adopted, backported or done lesson, not %q", l.status)
	case streak > helped:
		return fmt.Sprintf("want streak <= helped, not streak %d, helped %d", streak, helped)
	default:
		return ""
	}
}

// readTally keeps the runs, broken and notes counts of a Tally line in l.
// helped is at most runs, and each other run has at least one break. A member
// part, when the line has one, adds up to broken. The notes part is optional,
// and no other count bounds it.
func readTally(l *lesson, m []string) string {
	runs, err := strconv.Atoi(m[1])
	if err != nil {
		return "runs: " + err.Error()
	}
	helped, err := strconv.Atoi(m[2])
	if err != nil {
		return "helped: " + err.Error()
	}
	broken, err := strconv.Atoi(m[3])
	if err != nil {
		return "broken: " + err.Error()
	}
	l.runs, l.helped, l.broken = runs, helped, broken
	if m[5] != "" {
		l.notes, err = strconv.Atoi(m[5])
		if err != nil {
			return "notes: " + err.Error()
		}
		l.hasNotes = true
	}
	if helped > runs || broken < runs-helped {
		return fmt.Sprintf("want helped <= runs and broken >= runs - helped, not runs %d, helped %d, broken %d",
			runs, helped, broken)
	}
	if problem := readStreak(l, m[6], helped); problem != "" {
		return problem
	}
	if !strings.Contains(m[0], "(") {
		return ""
	}
	sum := 0
	part := regexp.MustCompile(`^[a-z][a-z0-9-]* (\d+)$`)
	for member := range strings.SplitSeq(m[4], ", ") {
		p := part.FindStringSubmatch(member)
		if p == nil {
			return fmt.Sprintf("bad member part %q", m[4])
		}
		n, err := strconv.Atoi(p[1])
		if err != nil {
			return "member part: " + err.Error()
		}
		sum += n
	}
	if sum != broken {
		return fmt.Sprintf("member part adds up to %d, not %d", sum, broken)
	}
	return ""
}

// checkRecent returns a problem when lines, which start after line offset, are
// not at most maxRecent Recent entries with the oldest first.
func checkRecent(lines []string, offset int) string {
	if len(lines) > maxRecent {
		return fmt.Sprintf("want at most %d Recent entries, not %d", maxRecent, len(lines))
	}
	entry := regexp.MustCompile(`^- (\d{4}-\d\d-\d\d) [a-z][a-z0-9-]*: \S.*$`)
	last := ""
	for i, line := range lines {
		m := entry.FindStringSubmatch(line)
		if m == nil {
			return fmt.Sprintf("line %d: want a Recent entry", offset+i+1)
		}
		problem := checkDate(time.DateOnly, m[1])
		if problem != "" {
			return problem
		}
		if m[1] < last {
			return fmt.Sprintf("line %d: Recent entries go oldest first", offset+i+1)
		}
		last = m[1]
	}
	return ""
}

// lessonFolder is what readLessons found: each lesson that parses, by ID, each
// problem, and each lesson that is in the folder of another status. misplaced
// is apart from problems so that TestLessonFiles can tell the lessons that wait
// for the move (lessonsMoved) from a real mistake.
type lessonFolder struct {
	lessons   map[string]lesson
	problems  []string
	misplaced []string
}

// The two folders of the lesson folder that hold the lessons that are over.
const (
	doneFolder    = "done"
	retiredFolder = "retired"
)

// lessonFolderOf returns the folder below the lesson folder that holds status:
// "" for a live status.
func lessonFolderOf(status string) string {
	switch status {
	case statusDone:
		return doneFolder
	case statusRetired:
		return retiredFolder
	default:
		return ""
	}
}

// lessonReader collects the lessons of the folders that readLessons reads. seen
// maps the lower-case ID of each file to its name, across the folders.
type lessonReader struct {
	fsys fs.FS
	dir  string
	seen map[string]string
	out  lessonFolder
}

// readLessons reads the lesson folder dir of fsys: one file for each lesson,
// and the folders done and retired, which hold the lessons of those statuses.
// A missing done or retired folder is an empty one.
func readLessons(fsys fs.FS, dir string) lessonFolder {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return lessonFolder{problems: []string{err.Error()}}
	}
	r := lessonReader{
		fsys: fsys, dir: dir, seen: map[string]string{},
		out: lessonFolder{lessons: map[string]lesson{}},
	}
	r.readFolder("", entries)
	for _, sub := range []string{doneFolder, retiredFolder} {
		i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == sub })
		if i < 0 {
			continue
		}
		name := path.Join(dir, sub)
		if !entries[i].IsDir() {
			r.out.problems = append(r.out.problems, name+": not a folder")
			continue
		}
		subEntries, err := fs.ReadDir(fsys, name)
		if err != nil {
			r.out.problems = append(r.out.problems, err.Error())
			continue
		}
		r.readFolder(sub, subEntries)
	}
	if len(r.out.lessons) == 0 && len(r.out.problems) == 0 {
		r.out.problems = append(r.out.problems, dir+": no lesson file")
	}
	return r.out
}

// readFolder reads the entries of the folder sub of the lesson folder ("" for
// the lesson folder itself). The lesson folder skips the entries done and
// retired, which readLessons checks as folders.
func (r *lessonReader) readFolder(sub string, entries []fs.DirEntry) {
	for _, e := range entries {
		if sub == "" && slices.Contains([]string{doneFolder, retiredFolder}, e.Name()) {
			continue
		}
		name := path.Join(r.dir, sub, e.Name())
		id, isMarkdown := strings.CutSuffix(e.Name(), ".md")
		switch {
		case !e.Type().IsRegular():
			r.problem(name + ": not a regular file")
		case !isMarkdown:
			r.problem(name + ": not a .md file")
		default:
			r.readFile(sub, name, id)
		}
	}
}

// readFile reads the lesson file name, whose name without .md is id.
func (r *lessonReader) readFile(sub, name, id string) {
	if other, ok := r.seen[strings.ToLower(id)]; ok {
		if strings.TrimSuffix(path.Base(other), ".md") == id {
			r.problem(name + ": " + id + " is also in " + other)
		} else {
			r.problem(name + ": differs only in case from " + other)
		}
		return
	}
	r.seen[strings.ToLower(id)] = name
	b, err := fs.ReadFile(r.fsys, name)
	if err != nil {
		r.problem(err.Error())
		return
	}
	l := lesson{path: name}
	problem := parseLesson(string(b), &l)
	switch {
	case problem != "":
		r.problem(name + ": " + problem)
		return
	case l.id != id:
		r.problem(name + ": the title ID " + l.id + " does not equal the file name")
		return
	default:
	}
	r.out.lessons[id] = l
	if want := lessonFolderOf(l.status); want != sub {
		r.out.misplaced = append(r.out.misplaced, fmt.Sprintf("%s: the status %q belongs in %s, not in %s",
			name, l.status, path.Join(r.dir, want)+"/", path.Join(r.dir, sub)+"/"))
	}
}

// problem adds a problem to the result.
func (r *lessonReader) problem(text string) {
	r.out.problems = append(r.out.problems, text)
}

// baseLesson is a valid lesson file. The cases of TestParseLesson change it.
const baseLesson = `# I-94: cd and its check in sequence
Status: core candidate (project) | Home: .agent-team/fragments/cd-in-sequence.md
Keywords: cd, batch, worktree
Rule: A command in another folder runs in a subshell.
Measure: Count plain cd slips in the next run.
Decided: 2026-12-15 owner: backport queued
Tally: runs 14, helped 5, broken 9
First: 2026-12-14 lead, cd and git rev-parse in one batch
Recent:
- 2026-12-15 lead: cd and check in one batch, check ran first
- 2026-12-16 lead: again
`

// The texts of baseLesson and of the problems that several cases use.
const (
	titleID    = "I-94:"
	broken9    = "broken 9"
	wantBounds = "want helped <= runs"
	keywords   = "cd, batch, worktree"
	i94File    = "l/I-94.md"
	wantDate   = "date"
	wantStatus = "Status line"
	wantWords  = "keywords"
	wantEntry  = "Recent entry"
	wantSum    = "member part"
	wantTally  = "Tally line"
	wantHome   = "Home"
	// wantNotMarkdown and wantNotRegular are the problems of an entry that is not
	// a lesson file.
	wantNotMarkdown = "not a .md file"
	wantNotRegular  = "not a regular file"
	// decidedName names the Decided line, and a problem with it.
	decidedName = "Decided"
	// statusAndHome is the part of the Status line of baseLesson that
	// statusCases change.
	statusAndHome = "core candidate (project) | Home: .agent-team/fragments/cd-in-sequence.md"
)

// recentLines returns n Recent lines of one date.
func recentLines(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "- 2026-12-16 lead: entry %d\n", i)
	}
	return b.String()
}

// parseCase replaces old with new in baseLesson, or uses text. An empty want
// means that the text parses.
type parseCase struct {
	name, old, new, text, want string
}

// tallyCases returns the cases of TestParseLesson for the Tally line.
func tallyCases() []parseCase {
	return []parseCase{
		{name: "negative count", old: "helped 5", new: "helped -1", want: wantTally},
		{name: "member sum differs", old: broken9, new: "broken 9 (lead 5, developer 3)", want: wantSum},
		{name: "missing part", old: "helped 5, ", new: "", want: wantTally},
		{name: "each run helped", old: "helped 5, broken 9", new: "helped 14, broken 0"},
		{name: "helped above runs", old: "helped 5", new: "helped 15", want: wantBounds},
		{name: "a run with a break and no count", old: broken9, new: "broken 8", want: wantBounds},
		{name: "member with no count", old: broken9, new: "broken 9 (lead)", want: wantSum},
		{name: "empty member part", old: broken9, new: "broken 9 ()", want: wantSum},
		{name: "notes with no member part", old: broken9, new: "broken 9, notes 38"},
		{
			name: "notes after the member part", old: broken9,
			new: "broken 9 (lead 5, developer 3, reviewer 1), notes 12",
		},
		{name: "member sum differs before notes", old: broken9, new: "broken 9 (lead 5), notes 12", want: wantSum},
		{name: "notes before the member part", old: broken9, new: "broken 9, notes 12 (lead 9)", want: wantTally},
		{name: "notes with no number", old: broken9, new: "broken 9, notes", want: wantTally},
		{name: "negative notes", old: broken9, new: "broken 9, notes -1", want: wantTally},
		{name: "notes two times", old: broken9, new: "broken 9, notes 1, notes 2", want: wantTally},
		{name: "notes too large", old: broken9, new: "broken 9, notes 99999999999999999999", want: "notes: "},
	}
}

// statusCases returns the cases of TestParseLesson for the status and the Home
// of the Status line.
func statusCases() []parseCase {
	line := func(name, status, home, want string) parseCase {
		return parseCase{name: name, old: statusAndHome, new: status + " (project) | Home: " + home, want: want}
	}
	return []parseCase{
		line("planned for a backlog row", statusPlanned, `backlog row "Write two scripts"`, ""),
		line("planned for a task", statusPlanned, "task 2026-12-20-improve-rules", ""),
		line("planned with no Home", statusPlanned, homeNone, wantHome),
		line("planned and merged", statusPlanned, "merged into "+newID, wantHome),
		line("retired and expired", statusRetired, homeExpired, ""),
		line("retired with no Home", statusRetired, homeNone, ""),
		line("retired and merged", statusRetired, "merged into "+newID, ""),
		line("a space at the end of Home", statusTrial, homeExpired+" ", wantStatus),
		line("expired and proposed", statusProposed, homeExpired, wantHome),
		line("expired and trial", statusTrial, homeExpired, wantHome),
		line("expired and adopted", statusAdopted, homeExpired, wantHome),
		line("expired and planned", statusPlanned, homeExpired, wantHome),
		line("expired and core candidate", statusCandidate, homeExpired, wantHome),
		line("expired and backported", statusBackported, homeExpired, wantHome),
	}
}

func TestParseLesson(t *testing.T) {
	t.Parallel()
	const recent = "- 2026-12-15 lead: cd and check in one batch, check ran first\n- 2026-12-16 lead: again\n"
	tests := slices.Concat(tallyCases(), statusCases(), []parseCase{
		{name: "base"},
		{name: "a new ID form", old: titleID, new: "L-20261216-a3f9c2:"},
		{name: "member part", old: broken9, new: "broken 9 (lead 5, developer 3, reviewer 1)"},
		{name: "no Recent line", old: recent, new: ""},
		{name: "10 Recent lines", old: recent, new: recentLines(10)},
		{name: "not decided", text: strings.Replace(
			strings.Replace(baseLesson, statusCandidate, statusProposed, 1),
			"Decided: 2026-12-15 owner: backport queued", "Decided: none", 1)},
		{name: "empty file", text: "\n", want: "title"},
		{name: "no text at all", text: "x", want: "newline"},
		{name: "a BOM", text: string(rune(0xfeff)) + baseLesson, want: "byte order mark"},
		{name: "CRLF", text: strings.ReplaceAll(baseLesson, "\n", "\r\n"), want: "carriage return"},
		{name: "no newline at the end", text: strings.TrimSuffix(baseLesson, "\n"), want: "newline"},
		{
			name: "a missing line", old: "Rule: A command in another folder runs in a subshell.\n",
			new: "", want: "Rule line",
		},
		{name: "lines out of order", old: "Keywords: cd, batch, worktree\nRule:", new: "Rule:", want: "Keywords line"},
		{name: "a missing last line", text: "# I-94: x\n", want: "no Status line"},
		{name: "an unknown key", old: "Recent:\n", new: "Owner: x\nRecent:\n", want: "Recent line"},
		{name: "text after Recent", old: recent, new: recent + "notes\n", want: wantEntry},
		{name: "a blank line at the end", old: recent, new: recent + "\n", want: wantEntry},
		{name: "a leading zero", old: titleID, new: "I-012:", want: "ID"},
		{name: "number zero", old: titleID, new: "I-0:", want: "ID"},
		{name: "lower case", old: titleID, new: "i-94:", want: "ID"},
		{name: "no such date", old: titleID, new: "L-20261316-a3f9c2:", want: wantDate},
		{name: "upper case hex", old: titleID, new: "L-20261216-A3F9C2:", want: "ID"},
		{name: "5 hex", old: titleID, new: "L-20261216-a3f9c:", want: "ID"},
		{name: "7 hex", old: titleID, new: "L-20261216-a3f9c21:", want: "ID"},
		{name: "unknown status", old: statusCandidate, new: "finished", want: wantStatus},
		{name: "unknown destination", old: "(project)", new: "(other)", want: wantStatus},
		{name: "no destination", old: " (project)", new: "", want: wantStatus},
		{name: "no Home", old: "Home: .agent-team/fragments/cd-in-sequence.md", new: "Home: ", want: wantStatus},
		{name: "one keyword", old: keywords, new: "cd", want: wantWords},
		{name: "6 keywords", old: keywords, new: "a, b, c, d, e, f", want: wantWords},
		{name: "a keyword with a space", old: keywords, new: "cd, a batch", want: wantWords},
		{name: "empty Rule", old: "A command in another folder runs in a subshell.", new: "", want: "Rule line"},
		{name: "empty Measure", old: "Count plain cd slips in the next run.", new: "", want: "Measure line"},
		{name: "none for a decided status", old: "2026-12-15 owner: backport queued", new: noDecision, want: "Decided"},
		{name: "no owner", old: "owner: backport", new: "backport", want: "Decided line"},
		{name: "bad Decided date", old: "Decided: 2026-12-15", new: "Decided: 2026-02-30", want: wantDate},
		{name: "First with no member", old: "First: 2026-12-14 lead,", new: "First: 2026-12-14,", want: "First line"},
		{name: "First with a bad date", old: "First: 2026-12-14", new: "First: 2026-12-32", want: wantDate},
		{name: "11 Recent lines", old: recent, new: recentLines(11), want: "at most 10"},
		{name: "Recent with no date", old: "- 2026-12-16 lead: again", new: "- lead: again", want: wantEntry},
		{name: "Recent with no member", old: "16 lead: again", new: "16: again", want: wantEntry},
		{name: "Recent with a bad date", old: "- 2026-12-16 lead", new: "- 2026-13-16 lead", want: wantDate},
		{name: "Recent out of order", old: "- 2026-12-16 lead", new: "- 2026-12-14 lead", want: "oldest first"},
	})
	compared := testutil.CountCases(t, 73)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			text := tt.text
			if text == "" {
				if !strings.Contains(baseLesson, tt.old) {
					t.Fatalf("the base has no %q", tt.old)
				}
				text = strings.Replace(baseLesson, tt.old, tt.new, 1)
			}
			got := parseLesson(text, &lesson{})
			if (tt.want == "") != (got == "") || !strings.Contains(got, tt.want) {
				t.Errorf("parseLesson = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLessonValues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, part string
		notes      int
		hasNotes   bool
	}{
		{name: "no notes part"},
		{name: "notes 0", part: ", notes 0", hasNotes: true},
		{name: "more notes than runs", part: ", notes 38", notes: 38, hasNotes: true},
	}
	compared := testutil.CountCases(t, 3)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var got lesson
			problem := parseLesson(strings.Replace(baseLesson, broken9, broken9+tt.part, 1), &got)
			if problem != "" {
				t.Fatal(problem)
			}
			want := lesson{
				id: "I-94", status: statusCandidate, destination: "project", runs: 14, helped: 5, broken: 9,
				notes: tt.notes, hasNotes: tt.hasNotes, home: ".agent-team/fragments/cd-in-sequence.md",
				title: "cd and its check in sequence", keywords: "cd, batch, worktree", first: "2026-12-14",
			}
			if got != want {
				t.Errorf("parseLesson = %+v, want %+v", got, want)
			}
		})
	}
}

// lessonNamed returns baseLesson with the ID id.
func lessonNamed(id string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(strings.Replace(baseLesson, "I-94:", id+":", 1))}
}

func TestReadLessons(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fsys fstest.MapFS
		want string
		// parsed is the number of lessons that readLessons returns.
		parsed int
	}{
		{name: "two files", parsed: 2, fsys: fstest.MapFS{
			i94File: lessonNamed("I-94"), "l/I-2.md": lessonNamed("I-2"),
		}},
		{name: "no file", fsys: fstest.MapFS{"l": {Mode: fs.ModeDir}}, want: "no lesson file"},
		{name: "no folder", fsys: fstest.MapFS{}, want: "file does not exist"},
		{
			name: "title differs from name", fsys: fstest.MapFS{i94File: lessonNamed("I-95")},
			want: "does not equal the file name",
		},
		{name: "one ID in two files", want: "does not equal the file name", parsed: 1, fsys: fstest.MapFS{
			i94File: lessonNamed("I-94"), "l/I-95.md": lessonNamed("I-94"),
		}},
		{name: "names that differ only in case", fsys: fstest.MapFS{
			i94File:     lessonNamed("I-94"),
			"l/i-94.md": lessonNamed("I-94"),
		}, want: "differs only in case", parsed: 1},
		{name: "a bad file", fsys: fstest.MapFS{i94File: {Data: []byte("x\n")}}, want: "l/I-94.md: line 1"},
		{
			name: "not a .md file", fsys: fstest.MapFS{i94File: lessonNamed("I-94"), "l/notes.txt": {}},
			want: wantNotMarkdown, parsed: 1,
		},
		{
			name: "a folder", fsys: fstest.MapFS{i94File: lessonNamed("I-94"), "l/old/I-2.md": lessonNamed("I-2")},
			want: wantNotRegular, parsed: 1,
		},
		{name: "a link", fsys: fstest.MapFS{
			i94File:    lessonNamed("I-94"),
			"l/I-2.md": {Mode: fs.ModeSymlink, Data: []byte("I-94.md")},
		}, want: wantNotRegular, parsed: 1},
	}
	compared := testutil.CountCases(t, 10)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkLessonFolder(t, tt.fsys, tt.want, tt.parsed)
		})
	}
}

// TestReadLessonsOnDisk checks the file types that the operating system
// gives for a link and a folder.
func TestReadLessonsOnDisk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "l", "I-94.md"), baseLesson)
	err := os.Symlink("I-94.md", filepath.Join(dir, "l", "I-2.md"))
	if err != nil {
		t.Skipf("no links on this system: %v", err)
	}
	err = os.Mkdir(filepath.Join(dir, "l", "I-3.md"), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	problems := readLessons(os.DirFS(dir), "l").problems
	want := []string{"l/I-2.md: not a regular file", "l/I-3.md: not a regular file"}
	if !slices.Equal(problems, want) {
		t.Errorf("readLessons = %q, want %q", problems, want)
	}
}

// checkLessonFolder reads the folder l of fsys, and checks that the problems
// hold want (none for an empty want) and that parsed lessons parse.
func checkLessonFolder(t *testing.T, fsys fs.FS, want string, parsed int) {
	t.Helper()
	got := readLessons(fsys, "l")
	if len(got.lessons) != parsed {
		t.Errorf("readLessons = %d lessons, want %d", len(got.lessons), parsed)
	}
	text := strings.Join(got.problems, "\n")
	if want == "" && text != "" {
		t.Errorf("problems = %q, want none", text)
	}
	if want != "" && !strings.Contains(text, want) {
		t.Errorf("problems = %q, want %q", text, want)
	}
}

// repoDir is the root of this repository, from this package.
func repoDir() string {
	return filepath.Join("..", "..")
}

// lessonsMoved is false until the steward moves the done and retired lessons
// into their folders (round 4 of the governance task, plan section 6). Until
// then 113 retired lessons are in the live folder, and TestLessonFiles accepts
// exactly those (preMoveProblems). Round 4 sets it to true and deletes
// preMoveProblems.
const lessonsMoved = false

// preMoveProblems returns the misplaced lessons of f that are not a retired
// lesson in the live folder dir, which is the layout before the move.
func preMoveProblems(f lessonFolder, dir string) []string {
	var problems []string
	for _, p := range f.misplaced {
		name, _, _ := strings.Cut(p, ": ")
		l := f.lessons[strings.TrimSuffix(path.Base(name), ".md")]
		if l.status != statusRetired || path.Dir(name) != dir {
			problems = append(problems, p)
		}
	}
	return problems
}

// TestLessonFiles checks the format of each lesson file of this repository, and
// that each lesson is in the folder of its status once the files have moved.
func TestLessonFiles(t *testing.T) {
	t.Parallel()
	got := readLessons(os.DirFS(repoDir()), lessonsDir)
	for _, p := range got.problems {
		t.Error(p)
	}
	misplaced := got.misplaced
	if !lessonsMoved {
		misplaced = preMoveProblems(got, lessonsDir)
	}
	for _, p := range misplaced {
		t.Error(p)
	}
	if len(got.lessons) < minLessons {
		t.Errorf("read %d lessons, want at least %d", len(got.lessons), minLessons)
	}
}

// TestPreMoveProblems checks that the exception for the lessons that have not
// moved excuses a retired lesson in the live folder and nothing else.
func TestPreMoveProblems(t *testing.T) {
	t.Parallel()
	const (
		dir = "lessons"
		one = "lessons/I-1.md"
		two = "lessons/I-2.md"
	)
	tests := []struct {
		name  string
		files fstest.MapFS
		want  int
	}{
		{name: "no lesson is misplaced", files: fstest.MapFS{one: lessonOf("I-1", statusTrial)}},
		{name: "a retired lesson in the live folder", files: fstest.MapFS{
			one: lessonOf("I-1", statusRetired), two: lessonOf("I-2", statusRetired),
		}},
		{name: "a done lesson in the live folder", want: 1, files: fstest.MapFS{
			one: lessonOf("I-1", statusRetired), two: lessonOf("I-2", statusDone),
		}},
		{name: "a retired lesson in the done folder", want: 1, files: fstest.MapFS{
			"lessons/done/I-1.md": lessonOf("I-1", statusRetired),
		}},
		{name: "a live lesson in the retired folder", want: 1, files: fstest.MapFS{
			"lessons/retired/I-1.md": lessonOf("I-1", statusTrial), two: lessonOf("I-2", statusRetired),
		}},
	}
	compared := testutil.CountCases(t, 5)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			f := readLessons(tt.files, dir)
			if len(f.problems) > 0 {
				t.Fatal(f.problems)
			}
			if got := preMoveProblems(f, dir); len(got) != tt.want {
				t.Errorf("preMoveProblems = %q, want %d problems", got, tt.want)
			}
		})
	}
}

// diskLessons reads the lesson folder of this repository, and fails t if it
// cannot read it.
func diskLessons(t *testing.T) lessonFolder {
	t.Helper()
	folder := readLessons(os.DirFS(repoDir()), lessonsDir)
	if len(folder.problems) > 0 {
		t.Fatal(strings.Join(folder.problems, "\n"))
	}
	return folder
}

// TestLessonMergesOnDisk checks the merges of the lesson files of this
// repository.
func TestLessonMergesOnDisk(t *testing.T) {
	t.Parallel()
	for _, p := range checkMerges(diskLessons(t).lessons) {
		t.Error(p)
	}
}

// TestLessonLinksOnDisk checks the links of the lesson files of this
// repository.
func TestLessonLinksOnDisk(t *testing.T) {
	t.Parallel()
	for _, p := range brokenLessonLinks(os.DirFS(repoDir()), lessonsDir) {
		t.Error(p)
	}
}
