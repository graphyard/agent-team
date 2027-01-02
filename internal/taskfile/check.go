// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/graphyard/agent-team/internal/library"
)

const (
	briefSuffix = "-brief"
	// nameForms lists the names of the task files, for the message of file-name.
	nameForms = "task-brief.md, brief-<member>.md, brief-<member>-fix-<n>.md, report-<member>.md, " +
		"review-<member>.md, design-<member>.md, verdict-<n>-<member>.md, findings.md, status.md or log.md"
	// maxListed is the most missing round numbers that a message lists.
	maxListed = 10
	// listSep joins the names in a list, and itemSep the problems of one field.
	listSep = ", "
	itemSep = "; "
)

// The folders of a task folder that hold task files. The task brief stays at the
// top. A probe or data folder of a member is in outputsDir.
const (
	topDir = ""
	// BriefsDir is the folder of the briefs.
	BriefsDir    = "briefs"
	outputsDir   = "outputs"
	probesPrefix = "probes-"
	dataPrefix   = "data-"
)

// dirOf returns the folder of the file name in a task folder: the folder of its
// kind, and the top for a file of the lead and for a name that is not a task file.
func dirOf(name string) string {
	tf, _ := parseFileName(name)
	if tf.kind == kindBrief {
		return BriefsDir
	}
	if tf.kind == kindReport || tf.kind == kindReview || tf.kind == kindVerdict || tf.kind == kindDesign {
		return outputsDir
	}
	return topDir
}

// placeText says where the folder dir is, for a message.
func placeText(dir string) string {
	if dir == topDir {
		return "the top of the task folder"
	}
	return dir + "/"
}

// IsBriefTemplate reports whether name is the name of a template of a brief of a
// member: it ends in "-brief" and is not task-brief. Safe for concurrent use.
func IsBriefTemplate(name string) bool {
	return strings.HasSuffix(name, briefSuffix) && name != templateTaskBrief
}

// entryKey names an entry of the top of a task folder, of BriefsDir or of
// outputsDir.
type entryKey struct{ dir, name string }

// folder is a task folder that a check reads. It holds what the checks of one
// file need to know about the other files.
type folder struct {
	id      string
	path    string
	headers map[string][]Field // by template name
	entries map[entryKey]bool  // true for a regular file
	// stray are the problems of the default scan that are not about the content
	// of a file: a folder in a wrong place or with a wrong name.
	stray     []Problem
	listing   []string // the files that the default scan reads, sorted by name
	parsed    map[string]taskFile
	briefs    map[string][]string // by member: the first brief, then the round files by number
	cache     map[string][]byte
	names     *library.Set    // compares the names of a path with the listing of the folders
	taskIDs   map[string]bool // the IDs of the items of task-brief.md, once read
	templated bool            // a brief with a TEMPLATE field is among the checked files
}

// Check checks the task files of a task folder against the templates. The task
// brief, findings.md, status.md and log.md are at the top of the folder, a brief
// in briefs/ and a report, a review, a verdict or a design in outputs/; a file in another
// of these places is misplaced. A name is the bare name of a file. With no names
// it checks each regular file of these three places that has a name of the first
// four files, or starts with brief, report, review, verdict or design and ends in .md,
// and it reports a probe or data folder at the top; with names it checks those
// files, each one time. When a checked brief
// has a TEMPLATE field, it also checks task-brief.md, which the conditions of
// that brief name. For a path in the DESIGN CHOICES of a report it looks for the
// file in each folder of worktrees/. templates holds the text of each template by
// name, as the library loader gives it. The rules are in section 5.1 of the team
// workflow design.
//
// It returns [ErrNoTemplates] when a template that it needs is missing, and
// [ErrNoFiles] when it has no file to check. An error that reads the folder is
// wrapped and returned. A defect of a file is a [Problem] in the result, never
// an error. Safe for concurrent use when the arguments are not changed.
func Check(path string, names []string, templates map[string][]byte) (*Result, error) {
	return checkListed(path, names, templates, os.ReadDir)
}

// checkListed is [Check] with the listing of the folder.
func checkListed(
	path string, names []string, templates map[string][]byte, readDir func(dir string) ([]fs.DirEntry, error),
) (*Result, error) {
	f, err := openFolder(path, templates, readDir)
	if err != nil {
		return nil, err
	}
	selected, stray := f.listing, f.stray
	if len(names) > 0 {
		selected, stray = slices.Compact(slices.Sorted(slices.Values(names))), nil
	}
	if len(selected)+len(stray) == 0 {
		return nil, ErrNoFiles
	}
	res := &Result{Checked: len(selected) + len(stray), Problems: stray}
	for _, name := range selected {
		f.checkFile(&sink{file: name, res: res})
	}
	if f.templated {
		f.checkTaskBriefOfBriefs(res, slices.Contains(selected, TaskBriefName))
	}
	// The problems of a stray folder and of the task brief are out of order.
	slices.SortStableFunc(res.Problems, func(a, b Problem) int { return cmp.Compare(a.File, b.File) })
	return res, nil
}

// checkTaskBriefOfBriefs checks what a brief from the templates needs: the
// folder has task-brief.md, and the file is checked and counted. checked
// reports that it is one of the files that are checked already.
func (f *folder) checkTaskBriefOfBriefs(res *Result, checked bool) {
	s := &sink{file: TaskBriefName, res: res}
	switch {
	case len(f.places(TaskBriefName)) == 0:
		s.addf(NoTaskBrief, "the folder has a brief from the templates and no %s: write it from the template %s",
			TaskBriefName, templateTaskBrief)
	case !checked:
		res.Checked++
		f.checkFile(s)
	default:
	}
}

// openFolder reads the names in the folder and the headers of the templates.
func openFolder(
	path string, templates map[string][]byte, readDir func(dir string) ([]fs.DirEntry, error),
) (*folder, error) {
	f := &folder{
		path: path, headers: map[string][]Field{}, entries: map[entryKey]bool{},
		parsed: map[string]taskFile{}, briefs: map[string][]string{}, cache: map[string][]byte{},
		names: new(library.Set).WithReadDir(readDir),
	}
	for name, data := range templates {
		f.headers[name] = HeaderFields(data)
	}
	for _, name := range []string{templateTaskBrief, templateReport, templateReview, templateVerdict, templateDesign} {
		if len(f.headers[name]) == 0 {
			return nil, fmt.Errorf("%w: %s", ErrNoTemplates, name)
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("task folder: %w", err)
	}
	f.id = filepath.Base(abs)
	err = f.scan(readDir)
	if err != nil {
		return nil, fmt.Errorf("read task folder: %w", err)
	}
	slices.Sort(f.listing)
	f.listing = slices.Compact(f.listing) // a name can be in two places
	for _, list := range f.briefs {
		slices.SortFunc(list, func(a, b string) int { return cmp.Compare(f.parsed[a].round, f.parsed[b].round) })
	}
	return f, nil
}

// scan records the entries of the top of the folder, of briefs/ and of
// outputs/. It lists no other folder, and it follows no link.
func (f *folder) scan(readDir func(dir string) ([]fs.DirEntry, error)) error {
	top, err := readDir(f.path)
	if err != nil {
		return err
	}
	for _, e := range top {
		name := e.Name()
		switch {
		case name == BriefsDir || name == outputsDir:
			if !e.IsDir() {
				f.addStray(name, FileName, "is not a folder")
				continue
			}
			sub, err := readDir(filepath.Join(f.path, name))
			if err != nil {
				return err
			}
			for _, entry := range sub {
				f.add(name, entry)
			}
		case e.IsDir() && (strings.EqualFold(name, BriefsDir) || strings.EqualFold(name, outputsDir)):
			f.addStray(name, FileName, "is not the folder "+strings.ToLower(name)+"/: rename it")
		case e.IsDir() && (strings.HasPrefix(name, probesPrefix) || strings.HasPrefix(name, dataPrefix)):
			f.addStray(name, Misplaced, "is a folder at "+placeText(topDir)+": move it to "+placeText(outputsDir))
		default:
			f.add(topDir, e)
		}
	}
	return nil
}

// addStray records a problem of the default scan that names an entry of the top.
func (f *folder) addStray(name string, kind ProblemKind, message string) {
	f.stray = append(f.stray, Problem{File: name, Kind: kind, Message: message})
}

// add records an entry of the folder dir, and lists the files that the default
// scan reads. Only a brief in briefs/ is a brief of its member.
func (f *folder) add(dir string, e fs.DirEntry) {
	name, regular := e.Name(), e.Type().IsRegular()
	f.entries[entryKey{dir, name}] = regular
	if !regular || !scansByDefault(name) {
		return
	}
	f.listing = append(f.listing, name)
	if tf, ok := parseFileName(name); ok {
		f.parsed[name] = tf
		if tf.kind == kindBrief && dir == BriefsDir {
			f.briefs[tf.member] = append(f.briefs[tf.member], name)
		}
	}
}

// has reports whether the file name is a regular file in its folder.
func (f *folder) has(name string) bool { return f.entries[entryKey{dirOf(name), name}] }

// places returns each folder of the task folder that holds a regular file name.
func (f *folder) places(name string) []string {
	return slices.DeleteFunc([]string{topDir, BriefsDir, outputsDir}, func(dir string) bool {
		return !f.entries[entryKey{dir, name}]
	})
}

// read returns the content of a file of the folder. It reads each file one time.
func (f *folder) read(name string) ([]byte, error) {
	if data, ok := f.cache[name]; ok {
		return data, nil
	}
	data, err := os.ReadFile(filepath.Join(f.path, dirOf(name), name)) //nolint:gosec // a file of the task folder
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	f.cache[name] = data
	return data, nil
}

// checkFile checks the file that s names.
func (f *folder) checkFile(s *sink) {
	tf, ok := parseFileName(s.file)
	if !ok {
		s.addf(FileName, "is not the name of a task file: use %s", nameForms)
		return
	}
	dir, found := dirOf(s.file), f.places(s.file)
	for _, other := range found {
		if other != dir {
			s.addf(Misplaced, "is in %s: move it to %s", placeText(other), placeText(dir))
		}
	}
	if !f.has(s.file) {
		// The line of a misplaced file says where it is.
		if _, there := f.entries[entryKey{dir, s.file}]; there || len(found) == 0 {
			s.add(FileName, f.unreadable(s.file))
		}
		return
	}
	data, err := f.read(s.file)
	if err != nil {
		s.addf(FileName, "cannot be read: %v", err)
		return
	}
	checkFence(s, tf.kind, data)
	switch tf.kind {
	case kindTaskBrief:
		f.checkTaskBrief(s, data)
	case kindBrief:
		f.checkBrief(s, tf, data)
		f.checkSequence(s, tf)
	case kindReport, kindReview, kindVerdict, kindDesign:
		f.checkOutput(s, tf, data)
	case kindFindings:
		checkRegister(s, parseRegister(data))
	case kindStatus:
		f.checkStatus(s, data)
	case kindLog:
		checkLog(s, data)
	default:
	}
}

// checkFence checks that the last fenced block of a file ends: it hides each line below
// it. That is a problem of findings.md and of log.md, where a row or an entry is lost.
// Another file gets a note, because its newest round can be there and be good.
func checkFence(s *sink, kind fileKind, data []byte) {
	const text = "line %d: the fenced block does not end, so no row, field or heading below it is read: write its end"
	line := unfenced(Lines(data)).openFence
	switch {
	case line == 0:
	case kind == kindFindings:
		s.addf(RegisterForm, text, line)
	case kind == kindLog:
		s.addf(LogOrder, text, line)
	default:
		s.notef(text, line)
	}
}

// unreadable says why a named file is not a regular file of its folder. It
// takes name as the folder lists it, so a name of another case does not exist.
func (f *folder) unreadable(name string) string {
	dir := dirOf(name)
	if _, ok := f.entries[entryKey{dir, name}]; ok {
		return "is not a regular file"
	}
	if dir == topDir {
		return "does not exist"
	}
	return "does not exist in " + placeText(dir)
}

// checkTaskBrief checks task-brief.md.
func (f *folder) checkTaskBrief(s *sink, data []byte) {
	values := s.header(data, f.headers[templateTaskBrief])
	f.checkTaskID(s, values)
	if v, ok := values[fieldDoneWhen]; ok {
		if l := taskItems(v); len(l.bad) > 0 {
			s.add(DoneWhen, strings.Join(l.bad, itemSep))
		}
	}
}

// checkTaskID checks that TASK ID is the name of the task folder.
func (f *folder) checkTaskID(s *sink, values map[string]string) {
	if v, ok := values[fieldTaskID]; ok && v != f.id {
		s.addf(BadValue, "%s is %q, but the task folder is %q", fieldTaskID, v, f.id)
	}
}

// taskItemIDs returns the IDs of the items of the DONE WHEN of task-brief.md,
// which is empty when the file has no such item. It returns nil when the file
// is missing or cannot be read: then no ID is known to be wrong.
func (f *folder) taskItemIDs() map[string]bool {
	if f.taskIDs != nil || !f.has(TaskBriefName) {
		return f.taskIDs
	}
	data, err := f.read(TaskBriefName) // the check of task-brief.md reports err
	if err != nil {
		return nil
	}
	v, _ := firstValue(data, fieldDoneWhen)
	f.taskIDs = map[string]bool{}
	for _, id := range taskItems(v).ids {
		f.taskIDs[id] = true
	}
	return f.taskIDs
}

// firstValue returns the value of the first field with the name anywhere in data,
// and whether the file has such a field. A brief that other files read for its
// conditions needs no header of its own to give them: the problem of its header
// is reported on the brief.
func firstValue(data []byte, name string) (string, bool) {
	return fieldValue(scan(data).fields, name)
}

// checkBrief checks a brief against the brief template that it names.
func (f *folder) checkBrief(s *sink, tf taskFile, data []byte) {
	name, ok := firstValue(data, fieldTemplate)
	if !ok {
		s.notef("has no %s field: a brief from before the templates, not checked against a template", fieldTemplate)
		return
	}
	f.templated = true
	want, known := f.headers[name]
	if !known || !IsBriefTemplate(name) {
		s.addf(UnknownTemplate, "%s is %q, which is not a brief template; the brief templates are %s",
			fieldTemplate, name, strings.Join(f.briefTemplates(), listSep))
		return
	}
	values := s.header(data, want)
	f.checkTaskID(s, values)
	checkBriefName(s, tf, values)
	if builds := values[fieldBuildsOn]; tf.round > 0 && builds != "" {
		f.checkBuildsOn(s, tf, builds)
	}
	if v, ok := values[fieldVerdictNumber]; ok {
		f.checkVerdictNumber(s, tf, v)
	}
	if v, ok := values[fieldDoneWhen]; ok {
		if l := briefItems(v, f.taskItemIDs()); len(l.bad) > 0 {
			s.add(DoneWhen, strings.Join(l.bad, itemSep))
		}
	}
	if v, ok := values[fieldDependents]; ok {
		checkDependents(s, fieldDependents, v)
		// Only a brief for a change has DEPENDENTS, and only a change fixes a finding.
		if tf.round > 0 {
			f.checkRepeatedKinds(s, values[fieldOpenFindings])
		}
	}
}

// checkDependents checks the value of a field that says what depends on the
// change: DEPENDENTS of a brief, or CHANGE KINDS of a design.
func checkDependents(s *sink, field, value string) {
	if msg := noneProblem(value); msg != "" {
		s.addf(EmptyField, `%s %s: write what depends on each thing that the change touches, or "none: <reason>"`,
			field, msg)
	}
	if msg := searchProblem(value); msg != "" {
		s.addf(NoControl, "%s %s", field, msg)
	}
}

// checkBuildsOn checks the file that the round file tf builds on: it is a
// regular file in the folder of its kind, by its exact name, and it is not tf or
// a later round file of its member.
func (f *folder) checkBuildsOn(s *sink, tf taskFile, builds string) {
	if !f.has(builds) {
		in := "the task folder"
		if dir := dirOf(builds); dir != topDir {
			in = placeText(dir)
		}
		s.addf(BadValue, "%s is %q, which is not a file of %s", fieldBuildsOn, builds, in)
		return
	}
	if b, ok := parseFileName(builds); ok && b.kind == kindBrief && b.member == tf.member && b.round >= tf.round {
		s.addf(BadValue, "%s is %q, but a round file does not build on itself or on a later round of its member",
			fieldBuildsOn, builds)
	}
}

// checkVerdictNumber checks the VERDICT NUMBER of the brief tf: a number from 1
// with no leading zero, which no earlier brief of its member has.
func (f *folder) checkVerdictNumber(s *sink, tf taskFile, value string) {
	if !isNumber(value) {
		s.addf(BadValue, "%s is %q, which is not a number from 1 with no leading zero", fieldVerdictNumber, value)
		return
	}
	for _, name := range f.briefs[tf.member] {
		if name == s.file {
			return
		}
		data, err := f.read(name)
		if err != nil {
			s.addf(FileName, "cannot read an earlier brief of the member: %v", err)
			return
		}
		if n, _ := firstValue(data, fieldVerdictNumber); n == value {
			s.addf(BadValue, "%s is %q, which %s has too: give each verdict brief its own number",
				fieldVerdictNumber, value, name)
			return
		}
	}
}

// briefTemplates returns the names of the brief templates, sorted.
func (f *folder) briefTemplates() []string {
	var out []string
	for name := range f.headers {
		if IsBriefTemplate(name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// checkBriefName compares MEMBER, ROUND and BUILDS ON of a brief with its file
// name. A first brief has the round "first brief" and builds on nothing; a round
// file has the round of its name, and with a VERDICT NUMBER the round "Verdict "
// and that number. Whether the file that it builds on exists is not checked here.
func checkBriefName(s *sink, tf taskFile, values map[string]string) {
	if v, ok := values[fieldMember]; ok && v != tf.member {
		s.addf(BadValue, "%s is %q, but the file name says %q", fieldMember, v, tf.member)
	}
	round, hasRound := values[fieldRound]
	builds, hasBuilds := values[fieldBuildsOn]
	if tf.round == 0 {
		if hasRound && round != firstBriefValue {
			s.addf(BadValue, "%s is %q, but a first brief has %q", fieldRound, round, firstBriefValue)
		}
		if hasBuilds && builds != noBuildsOn {
			s.addf(BadValue, "%s is %q, but a first brief has %q", fieldBuildsOn, builds, noBuildsOn)
		}
		return
	}
	if !hasRound {
		return
	}
	number, isVerdict := values[fieldVerdictNumber]
	if !isVerdict {
		if n := named(roundForm, round)[groupN]; n != strconv.Itoa(tf.round) {
			s.addf(BadValue, "%s is %q, but the file name says round %d: use Fix round %[3]d or Review round %[3]d",
				fieldRound, round, tf.round)
		}
		return
	}
	// checkVerdictNumber reports a value that is not a number.
	if want := verdictRound + number; isNumber(number) && round != want {
		s.addf(BadValue, "%s is %q, but %s is %s: write %s", fieldRound, round, fieldVerdictNumber, number, want)
	}
}

// checkSequence checks the round files of the member of a brief: the first brief
// must exist, and the numbers must have no gap. It adds a problem only to the
// file that the problem names.
func (f *folder) checkSequence(s *sink, tf taskFile) {
	var numbers []int
	hasFirst := false
	for _, name := range f.briefs[tf.member] {
		if n := f.parsed[name].round; n == 0 {
			hasFirst = true
		} else {
			numbers = append(numbers, n)
		}
	}
	if len(numbers) == 0 {
		return
	}
	if !hasFirst && tf.round == numbers[0] {
		s.addf(NoFirstBrief, "is a round file, and its first brief brief-%s.md does not exist", tf.member)
	}
	if g := findGap(numbers); len(g.missing) > 0 && tf.round == g.after {
		s.addf(RoundGap, "round numbers missing: %s; the round files of %s are numbered 1, 2, 3 with no gap",
			strings.Join(g.missing, listSep), tf.member)
	}
}

// gap is the first gap in the round numbers of a member.
type gap struct {
	missing []string // the numbers from 1 that are missing, at most maxListed of them
	after   int      // the first number after the first gap; 0 when there is no gap
}

// findGap finds the numbers from 1 that numbers (sorted, with no repeat) lacks.
func findGap(numbers []int) gap {
	var g gap
	expected := 1
	for _, n := range numbers {
		if n > expected && g.after == 0 {
			g.after = n
		}
		for m := expected; m < n && len(g.missing) < maxListed; m++ {
			g.missing = append(g.missing, strconv.Itoa(m))
		}
		expected = n + 1
	}
	return g
}

// outputBrief is the brief that an output file answers.
type outputBrief struct {
	name string
	data []byte
}

// briefOf returns the brief that the output file tf answers: the newest brief of
// the member whose FILE TO WRITE does not name another task file of the member,
// and else the newest brief. For a verdict file, only a brief whose VERDICT NUMBER is the
// number of the file counts. When there is none, it adds the problem or the note
// to s and returns false.
func (f *folder) briefOf(s *sink, tf taskFile) (outputBrief, bool) {
	briefs := f.briefs[tf.member]
	if len(briefs) == 0 {
		s.addf(NoBrief, "has no brief of the member %s: write brief-%[1]s.md first", tf.member)
		return outputBrief{}, false
	}
	untemplated := false
	var other outputBrief // the newest brief that names another file
	for _, name := range slices.Backward(briefs) {
		data, err := f.read(name)
		if err != nil {
			s.addf(FileName, "cannot read its brief: %v", err)
			return outputBrief{}, false
		}
		fields := scan(data).fields
		if n, _ := fieldValue(fields, fieldVerdictNumber); tf.kind == kindVerdict && n != strconv.Itoa(tf.round) {
			_, templated := fieldValue(fields, fieldTemplate)
			untemplated = untemplated || !templated
			continue
		}
		if !namesOtherFile(fields, tf.member, s.file) {
			return outputBrief{name, data}, true
		}
		if other.name == "" {
			other = outputBrief{name, data}
		}
	}
	if other.name != "" {
		return other, true
	}
	if untemplated {
		s.notef("no brief of %s has %s %d, and a brief of the member has no %s field: not checked against a template",
			tf.member, fieldVerdictNumber, tf.round, fieldTemplate)
	} else {
		s.addf(NoBrief, "no brief of %s has %s %d: write the verdict brief with that number first",
			tf.member, fieldVerdictNumber, tf.round)
	}
	return outputBrief{}, false
}

// namesOtherFile reports whether the FILE TO WRITE of the fields of a brief is
// the name of a task file of member other than file. A name of another member is
// a slip of the writer of the brief, which counts as one that names no file.
func namesOtherFile(fields []Field, member, file string) bool {
	value, _ := fieldValue(fields, fieldFileToWrite)
	name := bareWord(value)
	named, ok := parseFileName(name)
	return ok && name != file && named.member == member
}

// checkOutput checks a report, a review, a verdict or a design against the
// template of its kind and against the brief that it answers.
func (f *folder) checkOutput(s *sink, tf taskFile, data []byte) {
	brief, ok := f.briefOf(s, tf)
	if !ok {
		return
	}
	if _, ok := firstValue(brief.data, fieldTemplate); !ok {
		s.notef("its brief, %s, has no %s field: not checked against a template", brief.name, fieldTemplate)
		return
	}
	values := s.header(data, f.headers[outputTemplate(tf.kind)])
	checkVerdictValues(s, tf, data, values)
	checkOutputDoneWhen(s, tf, values, brief)
	checkOpenFit(s, tf, values)
	f.checkChoices(s, values)
	if tf.kind == kindDesign {
		f.checkDesign(s, data, values)
	}
}

// checkDesign checks what only a design has: CHANGE KINDS, one round, and an
// answer in each field of a design that is done.
func (f *folder) checkDesign(s *sink, data []byte, values map[string]string) {
	if v, ok := values[fieldChangeKinds]; ok {
		checkDependents(s, fieldChangeKinds, v)
	}
	checkOneRound(s, data)
	if values[fieldVerdict] == verdictDone {
		checkAnswered(s, f.headers[templateDesign], values)
	}
}

// checkOneRound checks that a design has no second round section. Its writer
// changes it in place, and a check reads only the newest round.
func checkOneRound(s *sink, data []byte) {
	if rounds := scan(data).shape().rounds; len(rounds) > 1 {
		s.addf(FieldOrder, "line %d: the section %q is a second round, but a design is one document: "+
			"change its fields in place", rounds[1].heading.Line, rounds[1].heading.Text)
	}
}

// checkAnswered checks the values of a design that is done, whose template has
// the fields of header. No field is left open. A field after DONE WHEN, which
// only a design has, has no word for none without a reason. The approval of the
// owner is no form of none and does not start with the word open.
// [checkDependents] reports the word for none of CHANGE KINDS.
func checkAnswered(s *sink, header []Field, values map[string]string) {
	own := false // the field is one that only a design has
	for _, field := range header {
		value, approval := values[field.Name], field.Name == fieldApproval
		word, _, _ := strings.Cut(value, ":")
		none := noneProblem(value)
		switch {
		case isOpenWord(value) || approval && saysOpen.MatchString(value):
			s.addf(UnfilledField, "the field %s is left open, but %s is %s: fill it, or report %s",
				field.Name, fieldVerdict, verdictDone, verdictNeeds)
		case approval && (isNoneWord(word) || saysNone.MatchString(value)):
			s.addf(EmptyField, "%s is a word for none, but %s is %s: write the date and the words of the owner, "+
				"or report %s", field.Name, fieldVerdict, verdictDone, verdictNeeds)
		case own && field.Name != fieldChangeKinds && none != "":
			s.addf(EmptyField, `%s %s: fill it, or write "none: <reason>"`, field.Name, none)
		default: // the field has its answer
		}
		own = own || field.Name == fieldDoneWhen
	}
}

// checkOpenFit checks that a report or a design that is blocked or needs a
// decision has an open question for the lead.
func checkOpenFit(s *sink, tf taskFile, values map[string]string) {
	verdict, open := values[fieldVerdict], values[fieldOpen]
	if tf.kind.reportsWork() && (verdict == verdictBlocked || verdict == verdictNeeds) && isNoneWord(open) {
		s.addf(OpenFit, "%s is %q, but %s %s needs an open question for the lead",
			fieldOpen, open, fieldVerdict, verdict)
	}
}

// checkVerdictValues checks VERDICT, FINDINGS and COMMIT of an output file, and
// that the VERDICT fits the counts.
func checkVerdictValues(s *sink, tf taskFile, data []byte, values map[string]string) {
	verdict, hasVerdict := values[fieldVerdict]
	if hasVerdict && !slices.Contains(verdictValues(tf.kind), verdict) {
		s.addf(BadValue, "%s is %q, but a %s uses one of: %s", fieldVerdict, verdict, outputTemplate(tf.kind),
			strings.Join(verdictValues(tf.kind), listSep))
		hasVerdict = false
	}
	if v, ok := values[fieldCommit]; ok && !commitID.MatchString(v) {
		s.addf(BadValue, "%s is %q, which has no full commit id", fieldCommit, v)
	}
	v, ok := values[fieldFindings]
	if !ok {
		return
	}
	c, valid := parseFindings(v)
	if !valid {
		s.addf(BadValue, "%s is %q, but the form is P0 <n>, P1 <n>, P2 <n>", fieldFindings, v)
		return
	}
	if msg := fitProblem(verdict, c, uncheckedItems(data)); hasVerdict && msg != "" {
		s.addf(VerdictFit, "%s %q does not fit %s %q: %s", fieldVerdict, verdict, fieldFindings, v, msg)
	}
}

// checkOutputDoneWhen compares the DONE WHEN of an output file with the
// conditions of the brief that it answers.
func checkOutputDoneWhen(s *sink, tf taskFile, values map[string]string, brief outputBrief) {
	v, ok := values[fieldDoneWhen]
	if !ok {
		return
	}
	want, _ := firstValue(brief.data, fieldDoneWhen)
	wantIDs := briefItems(want, nil).ids
	got := outputItems(v)
	bad := got.bad
	for _, id := range wantIDs {
		if !slices.Contains(got.ids, id) {
			bad = append(bad, fmt.Sprintf("lacks %s of %s", id, brief.name))
		}
	}
	for _, id := range got.ids {
		if !slices.Contains(wantIDs, id) {
			bad = append(bad, fmt.Sprintf("%s is not a condition of %s", id, brief.name))
		}
	}
	if values[fieldVerdict] == verdictDone && tf.kind.reportsWork() && len(got.unmet) > 0 {
		bad = append(bad, fmt.Sprintf("%s is %s, but %s is not met",
			fieldVerdict, verdictDone, strings.Join(got.unmet, listSep)))
	}
	if len(bad) > 0 {
		s.add(DoneWhen, strings.Join(bad, itemSep))
	}
}
