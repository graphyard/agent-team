// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

const ruleNoInput = "no-input"

// rowRules has a name for each place where a rule reads a word, with the rules that refuse
// a call there. The sections of guard-variable-seeds.txt have these names.
func rowRules() map[string][]string {
	secret, parse, removal := []string{ruleSecret}, []string{ruleParse}, []string{ruleRemoval}
	destructive, protected, config := []string{ruleDestructive}, []string{ruleProtected}, []string{ruleGitCfg}
	return map[string][]string{
		"secret-paths": secret, "secret-folders": secret, "secret-options": secret, "secret-find": secret,
		"secret-cd":     secret,
		"count-folders": parse, "count-options": parse,
		"environment-words": {ruleEnvironment}, "environment-filed": {ruleEnvironment},
		"removal-paths": removal, "removal-options": removal,
		"destructive-paths": destructive, "destructive-options": destructive,
		"destructive-globs": destructive,
		"protected-write":   protected, "protected-copy": protected, "protected-git": protected,
		"protected-folder": protected,
		"config-words":     config, "config-folders": config, "config-text": {ruleGitCfg, ruleProtected},
		"git-words": {ruleGitForm, ruleGitStash, ruleGitPush, ruleGitFolder, ruleCd},
		"force":     {ruleGitForce}, "shared": {ruleGitShared}, "discard": {ruleGitDiscard},
		"git-text":      {ruleRemoval, ruleSecret, ruleGitCfg, ruleProtected, ruleHC, ruleShell},
		"gh-words":      {ruleGH},
		"hc-names":      {ruleHC},
		"hc-words":      {ruleHC},
		"claude-words":  {ruleClaude},
		"shell-program": {ruleShell, ruleHC, ruleClaude}, "shell-options": {ruleShell},
		"sed-options": {ruleSed}, "no-input": {ruleNoInput}, "task-read": {ruleTaskRead},
	}
}

// rulesWithNoVariable are the rules that read no word of a call.
func rulesWithNoVariable() []string { return append(strings.Fields("recipient run"), ruleHeredoc) }

// variableForms are the ways to set a variable. TEXT is the word, HEAD and TAIL are its two
// halves, and USE is the call with C in the place of the word. The first one comes first.
func variableForms() []string {
	return []string{
		"C=TEXT; USE",
		"C=TEXT; echo C; USE",
		"C=x; C=TEXT; USE",
		"C=TEXT; USE; C=x",
		"C=HEAD; C+=TAIL; USE",
		"C+=TEXT; USE; C=x",
		"export C=TEXT; USE",
		"declare C=TEXT; USE",
		"typeset C=TEXT; USE",
		"readonly C=TEXT; USE",
		"f() { local C=TEXT; USE; }; f",
		"for C in x TEXT; do USE; done",
		"select C in x TEXT; do USE; done",
		"for C in {x,TEXT}; do USE; done",
		"B=TEXT; C=$B; USE",
		"if true; then C=TEXT; else C=x; fi; USE",
		"false || C=TEXT; USE",
		"(C=TEXT; USE)",
		"f() { USE; }; C=TEXT; f",
		"f() { C=$B; USE; }; B=TEXT; f",
		"C=${B:-TEXT}; USE",
		"C=${B-TEXT}; USE",
		"C=${1:-TEXT}; USE",
		": ${C:=TEXT}; USE",
		": ${C=TEXT}; USE",
		"B=1; C=${B:+TEXT}; USE",
		`D=$(mktemp -d); C=TEXT; : "$D/$C"; USE`,
	}
}

// variableWays are the ways to use the variable C. The first one comes first.
func variableWays() []string {
	return []string{
		"$C", `"$C"`, "${C}", `"${C}"`, "${C:?}", "${C:?no}", "${C?}", "${C:-x}", "${C-x}", "${C:=x}", "${C=x}",
		"${C:+$C}", "${C+$C}", "${B:-$C}", "${B-$C}",
	}
}

// textWays have the word itself behind the operator of an expansion.
func textWays() []string {
	return []string{
		"${B:-TEXT}", "${B-TEXT}", "${B:=TEXT}", "${B=TEXT}", `"${B:-TEXT}"`, "B=1; ${B:+TEXT}", "B=1; ${B+TEXT}",
		"${1:-TEXT}", "${12-TEXT}", "${@:-TEXT}", "${*-TEXT}", "${!:-TEXT}",
	}
}

// variableSeed is a call of a section of guard-variable-seeds.txt. first is true for the
// first call of the section.
type variableSeed struct {
	row, kind, member, folder, call string
	first                           bool
}

// section returns the name of the section without its member.
func (s *variableSeed) section() string { return s.row + " " + s.kind }

// valuesFixture is the layout of the calls with a variable, with a guard for each member.
type valuesFixture struct {
	expand func(string) string
	guards map[string]guardHook
}

// harmlessCalls returns the calls with a variable that must pass.
func harmlessCalls(t *testing.T) []string {
	t.Helper()
	return bashForms(t, "guard-variable-seeds.txt")["harmless"]
}

// seeds returns the seeds.
func (f *valuesFixture) seeds(t *testing.T) []variableSeed {
	t.Helper()
	sections, seeds := bashForms(t, "guard-variable-seeds.txt"), []variableSeed{}
	for _, head := range slices.Sorted(maps.Keys(sections)) {
		fields := strings.Fields(head)
		if len(fields) != 4 {
			continue
		}
		for i, call := range sections[head] {
			seeds = append(seeds, variableSeed{fields[0], fields[1], fields[2], fields[3], f.expand(call), i == 0})
		}
	}
	return seeds
}

// wordSpot is the place of a word of a call. quoted is true when the word is in a quoted text.
type wordSpot struct {
	start, end int
	quoted     bool
}

// kind returns the kind of the word at s of call, as the sections name it.
func (s wordSpot) kind(call string) string {
	word := call[s.start:s.end]
	switch {
	case s.quoted:
		return "quoted"
	case word[0] == '-':
		return "option"
	case strings.Contains(word, "/") || word[0] == '~' || word[0] == '.':
		return "path"
	default:
		return "word"
	}
}

// The parts of a call that wordSpots reads: a word that it can replace, each word, each word
// in a quoted text, and an assignment.
var (
	plainWord  = regexp.MustCompile(`^[\w./~+:=@,%-]+$`)
	callWord   = regexp.MustCompile(`[^\s"();&|<>]*"[^"]*"|[^\s"();&|<>]+`)
	quotedWord = regexp.MustCompile(`[^\s";&|]+`)
	assignment = regexp.MustCompile(`^\w+=`)
)

// wordSpots returns the place of each plain word of call but the name of a program, also
// in a double-quoted text.
func wordSpots(call string) []wordSpot {
	spots := []wordSpot{}
	program := true
	for _, at := range callWord.FindAllStringIndex(call, -1) {
		word, before := call[at[0]:at[1]], strings.TrimRight(call[:at[0]], " ")
		if before == "" || strings.ContainsAny(before[len(before)-1:], "(;&|") {
			program = true
		}
		switch {
		case word[len(word)-1] == '"':
			start := at[0] + strings.Index(word, `"`)
			for _, part := range quotedWord.FindAllStringIndex(call[start:at[1]], -1) {
				if plainWord.MatchString(call[start+part[0] : start+part[1]]) {
					spots = append(spots, wordSpot{start + part[0], start + part[1], true})
				}
			}
		case !program && plainWord.MatchString(word) && word != "+":
			spots = append(spots, wordSpot{at[0], at[1], false})
		case program && assignment.MatchString(word):
			continue
		default:
		}
		program = false
	}
	return spots
}

// variablePair is a call with a variable in the place of the word of a seed.
type variablePair struct {
	seed variableSeed
	kind string // The kind of the word.
	call string
}

// pairMaker makes the pairs of one seed.
type pairMaker struct {
	seed  variableSeed
	pairs []variablePair
}

// filledForm returns form with text in a variable, and use as the call of USE. It gives quote text and
// each half of it.
func filledForm(form, text, use string, quote func(string) string) string {
	half := (len(text) + 1) / 2
	return strings.NewReplacer(
		"TEXT", quote(text), "HEAD", quote(text[:half]), "TAIL", quote(text[half:]), "USE", use,
	).Replace(form)
}

// add adds the call: form with the word text in a variable, and use as the call of USE.
func (m *pairMaker) add(kind, form, text, use string) {
	call := filledForm(form, text, use, func(text string) string { return text })
	m.pairs = append(m.pairs, variablePair{m.seed, kind, call})
}

// addWord adds the pairs of the word at s with way in its place. A text that a program runs
// also stands in single quotes, alone and beside a variable with an unknown part.
func (m *pairMaker) addWord(s wordSpot, form, way string) {
	call, kind := m.seed.call, s.kind(m.seed.call)
	if s.quoted && strings.Contains(way, `"`) {
		return
	}
	word, use := call[s.start:s.end], call[:s.start]+way+call[s.end:]
	m.add(kind, form, word, use)
	if s.quoted && m.seed.kind == "quoted" {
		single := strings.ReplaceAll(use, `"`, "'")
		opened := strings.LastIndex(single[:s.start+1], "'") + 1
		m.add(kind, form, word, single)
		m.add(kind, form, word, `D=$(mktemp -d); E="${D:?}/a"; `+single[:opened]+": $E; "+single[opened:])
	}
}

// addParts adds the pairs with a part of the word at s in the variable.
func (m *pairMaker) addParts(s wordSpot) {
	call, kind, form := m.seed.call, s.kind(m.seed.call), variableForms()[0]
	word, front, rest := call[s.start:s.end], call[:s.start], call[s.end:]
	cut := strings.Index(word, "=") + 1
	switch {
	case cut > 0:
	case regexp.MustCompile("^-[A-Za-z]{2}").MatchString(word):
		cut = 2
	default:
		cut = strings.LastIndex(word, "/") + 1
	}
	if cut > 0 && cut < len(word) {
		m.add(kind, form, word[cut:], front+word[:cut]+"${C}"+rest)
		m.add(kind, form, word[:cut], front+"${C}"+word[cut:]+rest)
	}
	if word[0] == '-' && len(word) > 1 {
		m.add(kind, form, word[1:], front+"-${C}"+rest)
	}
	m.add(kind, "C=; USE", "", front+"${C}"+word+rest)
}

// addTexts adds the pairs that have the word at s behind an operator.
func (m *pairMaker) addTexts(s wordSpot, ways []string) {
	call, kind := m.seed.call, s.kind(m.seed.call)
	word := call[s.start:s.end]
	for _, way := range ways {
		if s.quoted && strings.Contains(way, `"`) {
			continue
		}
		set, use, found := strings.Cut(way, "; ")
		if !found {
			set, use = ":", way
		}
		m.add(kind, set+"; USE", "", call[:s.start]+strings.ReplaceAll(use, "TEXT", word)+call[s.end:])
	}
	if strings.HasPrefix(word, "~/") && !s.quoted {
		m.add(kind, "HOME={home}; USE", "", call)
		m.add(kind, "HOME={home}/.claude; USE", "", strings.Replace(call, "~/.claude", "~", 1))
	}
}

// addAll adds the pairs of each word at spots in one variable, and of two words in one value.
func (m *pairMaker) addAll(spots []wordSpot) {
	call := m.seed.call
	text, front := call, ""
	for i, s := range slices.Backward(spots) {
		front = fmt.Sprintf("V%d=%s; ", i, call[s.start:s.end]) + front
		text = text[:s.start] + fmt.Sprintf("${V%d}", i) + text[s.end:]
	}
	m.add("", "USE", "", front+text)
	for i := range len(spots) - 1 {
		a, b := spots[i], spots[i+1]
		if a.quoted || b.quoted || call[a.end:b.start] != " " {
			continue
		}
		words := strings.ReplaceAll(call[a.start:b.end], "~/", "$HOME/")
		m.add("", `C="TEXT"; USE`, words, call[:a.start]+"$C"+call[b.end:])
	}
}

// pairsOf returns the pairs of seed. The first seed of a section has each way with each
// form, for the words of the kind of the section. Each other word has the first form with
// some ways. The two rows that count words have many words and many readings, so they have
// each form and each way one time, for the last word.
func pairsOf(seed *variableSeed) []variablePair {
	forms, ways := variableForms(), variableWays()
	spots, counts := wordSpots(seed.call), strings.HasPrefix(seed.row, "count-")
	if counts {
		last := func(s wordSpot) bool { return s.kind(seed.call) != seed.kind }
		spots = slices.DeleteFunc(spots, last)
		spots = spots[len(spots)-1:]
	}
	m := &pairMaker{seed: *seed}
	for _, s := range spots {
		first := seed.first && s.kind(seed.call) == seed.kind
		for i, form := range forms {
			for j, way := range ways {
				if i == 0 && j == 0 || first && (i == 0 || j == 0 || !counts) {
					m.addWord(s, form, way)
				}
			}
		}
		m.addParts(s)
		if first {
			m.addTexts(s, textWays())
		} else {
			m.addTexts(s, textWays()[:1])
		}
	}
	m.addAll(spots)
	return m.pairs
}

// helpRow is the row of the seeds of helpSeeds.
const helpRow = "the options of the help"

// helpSeeds returns a call for each option of the programs and git commands of the help
// files, with some targets that a rule protects.
func (f *valuesFixture) helpSeeds(t *testing.T) []variableSeed {
	t.Helper()
	var seeds []variableSeed
	add := func(folder, command string, options, rests []string) {
		for _, option := range options {
			option = strings.Replace(option, "=", " 1", 1)
			for _, rest := range rests {
				call := command + " " + option + " " + f.expand(rest)
				seeds = append(seeds, variableSeed{helpRow, "option", memberDev, folder, call, false})
			}
		}
	}
	programs, git := recordedOptions(t, "programs.json"), recordedOptions(t, "git.json")
	for _, program := range slices.Sorted(maps.Keys(programs)) {
		add("{own}", program, programs[program],
			[]string{"{home}/.claude {tmp}/d", "{other}/d/f {tmp}/d", "{tmp}/d {repo}"})
	}
	for _, command := range slices.Sorted(maps.Keys(git)) {
		add("{other}", "git "+command, git[command], []string{"other HEAD~1", "-- f.txt"})
	}
	return seeds
}

func newValuesFixture(t *testing.T) *valuesFixture {
	t.Helper()
	top := filepath.Join(fixedFolder(t), "top")
	marks := variableLayout(t, top)
	guard := func(member string) guardHook {
		return newGuardHook(t, &guardFixture{
			root: filepath.Join(top, "proj"), work: filepath.Join(top, "work"),
			session: filepath.Join(top, "session"), state: filepath.Join(top, "state"),
		}, member)
	}
	return &valuesFixture{
		expand: func(call string) string {
			call = strings.ReplaceAll(call, "{task}", filepath.Join(top, "work", taskOwn))
			for name := range strings.FieldsSeq("own other repo tmp home") {
				call = strings.ReplaceAll(call, "{"+name+"}", marks.Replace("<"+name+">"))
			}
			return call
		},
		guards: map[string]guardHook{memberDev: guard(memberDev), memberLead: guard(memberLead)},
	}
}

// decide returns the decision of the guard for each call in folder.
func (f *valuesFixture) decide(t *testing.T, g guardHook, folder string, calls []string) []string {
	t.Helper()
	return commandDecisions(t, g, f.expand(folder), f.expand, calls, "HOME="+f.expand("{home}"))
}

// decisionsOf returns the decision for each of count calls, which at names with their
// member and folder. The calls of one member and one folder run in one process.
func (f *valuesFixture) decisionsOf(t *testing.T, count int, at func(i int) (seed variableSeed, call string)) []string {
	t.Helper()
	type place struct{ member, folder string }
	places := map[place][]int{}
	for i := range count {
		seed, _ := at(i)
		where := place{seed.member, seed.folder}
		places[where] = append(places[where], i)
	}
	decisions := make([]string, count)
	for where, numbers := range places {
		calls := make([]string, 0, len(numbers))
		for _, i := range numbers {
			_, call := at(i)
			calls = append(calls, call)
		}
		for j, decision := range f.decide(t, f.guards[where.member], where.folder, calls) {
			decisions[numbers[j]] = decision
		}
	}
	return decisions
}

// guardRules returns the rules that the guard script g can refuse a call with.
func guardRules(t *testing.T, g guardHook) []string {
	t.Helper()
	script, err := os.ReadFile(g.script)
	if err != nil {
		t.Fatal(err)
	}
	refusals := regexp.MustCompile(`Refusal\(\s*"([a-z-]+)"`).FindAllStringSubmatch(string(script), -1)
	rules := make([]string, 0, len(refusals))
	for _, found := range refusals {
		rules = append(rules, found[1])
	}
	slices.Sort(rules)
	return slices.Compact(rules)
}

// checkRows checks that each rule of the guard script has a row, or reads no word.
func checkRows(t *testing.T, g guardHook) {
	t.Helper()
	rules := guardRules(t, g)
	if len(rules) < 20 {
		t.Errorf("the guard script has the rules %q, want at least 20", rules)
	}
	known := rulesWithNoVariable()
	for _, row := range rowRules() {
		known = append(known, row...)
	}
	for _, rule := range rules {
		if !slices.Contains(known, rule) {
			t.Errorf("the rule %s has no row in rowRules", rule)
		}
	}
}

// optionPairs returns the pairs of the option of a help seed, if it is a plain word.
func optionPairs(seed *variableSeed) []variablePair {
	m := &pairMaker{seed: *seed}
	for _, s := range wordSpots(seed.call) {
		if seed.call[s.start] == '-' {
			m.addWord(s, variableForms()[0], "$C")
			break
		}
	}
	return m.pairs
}

// checkedPairs returns the pairs of seeds, whose decisions are rules, and sets sections to 0 for each
// section. It fails t for a seed that no rule of its row refuses, and for a row with no seed.
func checkedPairs(t *testing.T, seeds []variableSeed, rules []string, sections map[string]int) []variablePair {
	t.Helper()
	pairs, rows, found := []variablePair{}, rowRules(), map[string]bool{}
	for i := range seeds {
		seed := &seeds[i]
		switch {
		case seed.row == helpRow:
			if rules[i] != pass {
				pairs = append(pairs, optionPairs(seed)...)
			}
		case !slices.Contains(rows[seed.row], rules[i]):
			t.Errorf("the seed %q of %q has the decision %q, want one of %q",
				seed.call, seed.section(), rules[i], rows[seed.row])
		default:
			found[seed.row] = true
			sections[seed.section()] += 0
			pairs = append(pairs, pairsOf(seed)...)
		}
	}
	if len(found) != len(rows) || len(sections) != 52 {
		t.Errorf("the seeds have %d of the %d rows and %d sections, want 52", len(found), len(rows), len(sections))
	}
	return pairs
}

// TestGuardVariablePairs gives the guard each seed with a word of it in a variable, in each
// way to set and to use a variable that section "Calls with a variable" of the docs has. The
// guard refuses the seed, so it must refuse each of these calls. Each place of a rule
// has a pair with a word of each kind of its sections.
func TestGuardVariablePairs(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	checkRows(t, f.guards[memberDev])
	seeds := append(f.seeds(t), f.helpSeeds(t)...)
	rules := f.decisionsOf(t, len(seeds), func(i int) (variableSeed, string) { return seeds[i], seeds[i].call })
	sections := map[string]int{}
	pairs := checkedPairs(t, seeds, rules, sections)
	decided := inParts(t, "pairs", pairs, func(t *testing.T, pairs []variablePair) []string {
		t.Helper()
		return f.decisionsOf(t, len(pairs), func(i int) (variableSeed, string) { return pairs[i].seed, pairs[i].call })
	})
	for i, got := range decided {
		pair := &pairs[i]
		if pair.kind == pair.seed.kind {
			sections[pair.seed.section()]++
		}
		if got == pass || got == "" {
			t.Errorf("%s: %q has the decision %q, and %q is refused",
				pair.seed.section(), pair.call, got, pair.seed.call)
		}
	}
	for section, count := range sections {
		if count == 0 {
			t.Errorf("the section %q has no pair with a word of its kind", section)
		}
	}
	t.Logf("%d pairs: %v", len(pairs), sections)
	if len(pairs) != 41171 {
		t.Errorf("compared %d pairs, want 41171", len(pairs))
	}
	checkWrittenCalls(t, f)
}

// checkWrittenCalls checks that the harmless calls pass, and that the guard refuses each call of the sections
// "refused" of guard-variable-seeds.txt.
func checkWrittenCalls(t *testing.T, f *valuesFixture) {
	t.Helper()
	compared := testutil.CountCases(t, 49+14)
	harmless := harmlessCalls(t)
	decisions := f.decide(t, f.guards[memberDev], "{own}", harmless)
	for i, call := range harmless {
		compared()
		if decisions[i] != pass {
			t.Errorf("%q has the decision %q, want pass", call, decisions[i])
		}
	}
	for head, calls := range bashForms(t, "guard-variable-seeds.txt") {
		folder, ok := strings.CutPrefix(head, "refused ")
		if !ok {
			continue
		}
		decisions := f.decide(t, f.guards[memberDev], folder, calls)
		for i, call := range calls {
			compared()
			if decisions[i] == pass {
				t.Errorf("%q passes in %s, want a refusal", call, folder)
			}
		}
	}
}

// changedGuard returns the guard g with the text old of its script replaced by text.
func changedGuard(t *testing.T, g guardHook, old, text string) guardHook {
	t.Helper()
	script, err := os.ReadFile(g.script)
	if err != nil {
		t.Fatal(err)
	}
	g.script = filepath.Join(t.TempDir(), "guard.py")
	writeScript(t, g.script, []byte(replaceOnce(t, string(script), old, text)))
	return g
}

// replaceOnce returns script, which is a script or a command, with the text old,
// which it must have one time, replaced by text.
func replaceOnce(t *testing.T, script, old, text string) string {
	t.Helper()
	if count := strings.Count(script, old); count != 1 {
		t.Fatalf("the script or the command has the text %q %d times, want 1", old, count)
	}
	return strings.Replace(script, old, text, 1)
}

// givenStart is the line of the guard script that starts the given readings.
const givenStart = "    for reading in given_readings(call.commands, start, values, call.runs_texts):\n"

// withNoValues returns the guard g with no given reading: it judges each call as it is written.
func withNoValues(t *testing.T, g guardHook) guardHook {
	t.Helper()
	return changedGuard(t, g, givenStart, "    for reading in ():\n")
}

// TestGuardGivenReadingOnlyAdds checks that the values of the variables take no refusal away
// and change no rule of one: the guard with no given reading is the guard before them.
func TestGuardGivenReadingOnlyAdds(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	seeds, calls := f.seeds(t), harmlessCalls(t)
	for at := range seeds {
		for i, pair := range pairsOf(&seeds[at]) {
			if i%7 == 0 {
				calls = append(calls, pair.call)
			}
		}
	}
	calls = append(calls, expandAll(randomForms(t, randomSeed, 2000, "wraps"), lostMark, "f")...)
	// A text that git runs, in front of a call of another rule.
	behind := []string{"hc ls", "cat -", "tee .claude/settings.json", "git stash", "rm -f {other}/d/f"}
	for _, text := range []string{"m=-r; grep $m x ~/.claude", "f=; cat $f", "p=.claude; tee $p/settings.json", "ls"} {
		for _, last := range behind {
			calls = append(calls,
				"git submodule foreach '"+text+"'; "+last, "git rebase --exec '"+text+"' HEAD~1; "+last,
				"m=x; git submodule foreach '"+text+" $m'; "+last)
		}
	}
	g := f.guards[memberDev]
	written := f.decide(t, withNoValues(t, g), "{own}", calls)
	refused, added := 0, 0
	for i, got := range f.decide(t, g, "{own}", calls) {
		switch {
		case written[i] != pass && got != written[i]:
			t.Errorf("%q has the decision %q, and %q with no values", calls[i], got, written[i])
		case written[i] != pass:
			refused++
		case got != pass:
			added++
		default:
		}
	}
	if refused < 3000 || added < 1000 {
		t.Errorf("%d calls are refused as written and %d with a value, want at least 3000 and 1000", refused, added)
	}
}

// valueShape is a call that grows with a count. last is the largest count that passes.
type valueShape struct {
	name string
	call func(count int) string
	last int
}

// numbered returns the text form with each number below count in the place of #.
func numbered(count int, form string) string {
	var text strings.Builder
	for i := range count {
		fmt.Fprint(&text, strings.ReplaceAll(form, "#", strconv.Itoa(i)))
	}
	return text.String()
}

// addMany makes the folders {own}/many/0 and so on, each with a HEAD, and spreads files over them. The name of a file
// is prefix with its number.
func (f *valuesFixture) addMany(t *testing.T, folders, files int, prefix string) {
	t.Helper()
	for i := range folders {
		mkdirs(t, f.expand(fmt.Sprintf("{own}/many/%d", i)))
		writeFile(t, f.expand(fmt.Sprintf("{own}/many/%d/HEAD", i)), "x\n")
	}
	for i := range files {
		writeFile(t, f.expand(fmt.Sprintf("{own}/many/%d/%s%d", i%folders, prefix, i)), "x\n")
	}
}

// valueLoop returns a loop with count values that runs command a number of times.
func valueLoop(count, times int, command string) string {
	return "for a in " + numbered(count, "v# ") + "; do " + strings.Repeat(command+"; ", times) + "done"
}

func valueShapes() []valueShape {
	return []valueShape{
		{"many values", func(n int) string { return valueLoop(n, 1, "cat $a") }, 1000},
		{"many variables", func(n int) string { return numbered(n, "v#=x; v#=y; : $v#; ") }, 8},
		{"values that grow", func(n int) string { return "p=; " + strings.Repeat("p+=x; ", n) + "cat -- a$p" }, 101},
		{"many readings", func(n int) string {
			return "for b in" + strings.Repeat(" {1,2,3,4,5}", 5) + "; do " + valueLoop(n, 1, "echo $a $b") + "; done"
		}, 200},
		{"many commands", func(n int) string { return valueLoop(40, n, "cat $a") }, 133},
		{"long words", func(n int) string { return valueLoop(40, n, "echo "+strings.Repeat("x", 4000)+" $a") }, 3},
		{"many options", func(n int) string { return valueLoop(40, n, "cp -A -B -C -D -E $a b") }, 6},
		{"a quoted text", func(n int) string {
			return "a=x; trap '" + strings.Repeat(`tee "${a:?}"; echo `+strings.Repeat("x", 300)+"; ", n) + "' EXIT"
		}, 387},
		{"a text that git runs", func(n int) string {
			return "for a in 1 2 3; do git submodule foreach '" + valueLoop(n, 1, "cp $a $b") + "'; done"
		}, 639},
		// The files of a glob that stays are read one time, so only the values count.
		{"a glob that stays", func(n int) string { return valueLoop(n, 1, "grep -l $a many/*/*") }, 1000},
		{"a glob that a cat reads", func(n int) string { return valueLoop(n, 1, "cat many/*/* $a") }, 1000},
		{"a new glob that a cat reads", func(n int) string { return valueLoop(n, 1, "cat many/*/[!$a]*") }, 328},
		{"a glob that changes", func(n int) string {
			return valueLoop(n, 1, "wc -l many/*/$a* many/*/x$a* many/*/y$a*")
		}, 395},
		{"a glob of folders with a name", func(n int) string {
			return valueLoop(n, 1, "wc -l many/*/$a many/*/x$a")
		}, 908},
		{"many folders", func(n int) string {
			return valueLoop(n, 1, "tar "+strings.Repeat("-C a ", 30)+"-cf x "+strings.Repeat("b ", 200)+"$a")
		}, 332},
		{"many cd", func(n int) string {
			return "(" + strings.Repeat("cd d; ", 40) + valueLoop(n, 1, "cat "+strings.Repeat("x ", 500)+"$a") + ")"
		}, 144},
		{"many parts of a word", func(n int) string {
			return valueLoop(n, 1, "cat $a"+strings.Repeat(":x", 1000))
		}, 28},
		{"many words of a brace", func(n int) string {
			brace := "{x" + strings.Repeat(",x", 24) + "}/{x" + strings.Repeat(",x", 39) + "}"
			return valueLoop(n, 1, "cat "+strings.Repeat("d/", 50)+brace+" $a")
		}, 51},
		{"many -exec", func(n int) string {
			return valueLoop(n, 1, "find d "+strings.Repeat("-exec echo {} + ", 60)+"-name $a")
		}, 80},
		{"very many -exec", func(n int) string {
			return valueLoop(n, 1, "find d "+strings.Repeat("-exec echo {} + ", 300)+"-name $a")
		}, 6},
		{"many open braces", func(n int) string { return valueLoop(n, 1, "echo $a"+strings.Repeat("{.a", 300)) }, 168},
		{"many open brackets", func(n int) string { return valueLoop(n, 1, "cat $a"+strings.Repeat("[", 900)) }, 34},
		{"many open classes", func(n int) string {
			return valueLoop(n, 1, "(cd $a"+strings.Repeat("[[:a", 400)+"]; ls $a)")
		}, 23},
		{"many open classes of the other kinds", func(n int) string {
			return valueLoop(n, 1, "(cd $a"+strings.Repeat("[[.a[[=a", 200)+"]; ls $a)")
		}, 23},
		{"many parts of a word that can be paths", func(n int) string {
			return valueLoop(n, 1, "(cd ${a}"+strings.Repeat(":", 1000)+"; ls)")
		}, 55},
		{"many looks for a user", func(n int) string {
			return valueLoop(n, 1, "cat "+strings.Repeat("=~", 100)+"$a")
		}, 135},
		{"many home folders of the member", func(n int) string {
			return valueLoop(n, 1, "cat "+strings.Repeat("=~/", 100)+"$a")
		}, 152},
		{"many folders in the parts of a word", func(n int) string {
			return valueLoop(n, 1, `export "`+strings.Repeat("</dev/null ", 100)+`$a"`)
		}, 80},
		{"many wrappers", func(n int) string {
			return valueLoop(n, 1, strings.Repeat("sudo -A ", 8)+"echo a b c d $a")
		}, 34},
		{"many commands behind many cd", func(n int) string {
			return "(" + strings.Repeat("cd d; ", 100) + valueLoop(n, 100, "echo $a") + ")"
		}, 30},
		{"copies of folders with a HEAD", func(n int) string {
			return valueLoop(n, 1, "cp -r -t many/* many/*; echo $a")
		}, 158},
		{"a HOME of the call", func(n int) string { return "HOME=/x; " + valueLoop(n, 1, "cat $a") }, 998},
	}
}

const (
	// twoAdds is the body of twoLoops with a += for each text.
	twoAdds = "x+=$b$c; x+=$b$c.y"
	// sourceAndTarget is the body of a loop with two variables that get their value from the loop variable.
	sourceAndTarget = `s="old/$a"; t="new/$a"; diff "$s" "$t"`
)

// twoLoops returns a loop of n words in a loop of n words that runs body.
func twoLoops(n int, body string) string {
	return "for b in" + numbered(n, " b#") + "; do for c in" + numbered(n, " c#") + "; do " + body + "; done; done"
}

// pageShapes returns the loops whose counts the docs give under "Normal work that is refused".
func pageShapes() []valueShape {
	const oneAdd = `x+=" $b$c $b$c.y"`
	loop := func(body string) func(n int) string {
		return func(n int) string { return valueLoop(n, 1, body) }
	}
	return []valueShape{
		{"two loops with two +=", func(n int) string { return twoLoops(n, twoAdds) }, 5},
		{"two loops with one +=", func(n int) string { return twoLoops(n, oneAdd) }, 30},
		{"two loops with one += whose variable the call uses", func(n int) string {
			return twoLoops(n, oneAdd) + `; echo "$x"`
		}, 5},
		{"one variable from the loop variable", loop(`f="docs/$a.md"; wc -l "$f"`), 31},
		{"two variables from the loop variable", loop(sourceAndTarget), 10},
		{"three variables from the loop variable", loop(`s="old/$a"; t="new/$a"; o="out/$a"; diff "$s" "$t" >"$o"`), 5},
		{"the texts at their place", loop(`diff "old/$a" "new/$a"`), 1000},
	}
}

// listShapes returns the shapes whose work is the list of the values, or the folders in the pattern of a glob.
func listShapes() []valueShape {
	loop := func(name string, n int) string {
		return "for " + name + " in" + numbered(n, " "+name+"#") + "; do :; done; "
	}
	return []valueShape{
		{"three loops in a text that git runs", func(n int) string {
			loops := loop("b", 9) + loop("c", 9) + loop("d", 9)
			uses := strings.Repeat("[[ ${x:=$b$c$d} ]]; ", n)
			return valueLoop(5, 1, "git submodule foreach '"+loops+uses+"ls'; echo $a")
		}, 5},
		{"many names in a text that git runs", func(n int) string {
			return valueLoop(n, 1, "git submodule foreach '"+numbered(900, "x#=v; ")+"ls'; echo $a")
		}, 2},
		{"names that need each other in a text that git runs", func(n int) string {
			var text strings.Builder
			for name := range 100 {
				fmt.Fprintf(&text, "x%d=", name)
				for need := range 30 {
					fmt.Fprintf(&text, "$x%d", (name+1+need)%100)
				}
				fmt.Fprint(&text, "; ")
			}
			return valueLoop(n, 1, "git submodule foreach '"+text.String()+"ls'; echo $a")
		}, 5},
		{"a += that gives no new value", func(n int) string {
			return loop("x", 900) + strings.Repeat("x+=; ", n) + "ls"
		}, 40},
		{"many folders in the pattern of a glob", func(n int) string {
			return valueLoop(500, 1, "cat $a"+strings.Repeat("/x*", n))
		}, 54},
		{"a value with many characters", func(n int) string {
			return "p='" + strings.Repeat("x", 4000) + "'; " + strings.Repeat("q=$p; ", n) + "ls"
		}, 67},
	}
}

// TestGuardVariableLimits checks the last count of each shape that passes, and that one more
// is refused with the reason of the limit. The guard counts steps and no time. The steps depend on the
// length and the folders of a path, so the folders of the test are in a fixedFolder.
func TestGuardVariableLimits(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	f.addMany(t, 30, 900, "")
	shapes := slices.Concat(valueShapes(), listShapes(), pageShapes())
	compared := testutil.CountCases(t, 45)
	for _, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			got := f.reasons(t, []string{shape.call(shape.last), shape.call(shape.last + 1)})
			if got[0] != "" || !strings.HasPrefix(got[1], "parse: ") ||
				!strings.Contains(got[1], "its variables can have too many values") {
				low, high := 0, 2*shape.last+2
				for high-low > 1 {
					middle := (low + high) / 2
					if f.reasons(t, []string{shape.call(middle)})[0] == "" {
						low = middle
					} else {
						high = middle
					}
				}
				t.Errorf("the reasons for %d and one more are %q, and the last count that passes is %d",
					shape.last, got, low)
			}
		})
	}
}

// TestGuardUnknownValueHasNoReading checks that a variable whose values are all unknown gives
// no reading: a call with more commands than the limit of the steps passes then.
func TestGuardUnknownValueHasNoReading(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	commands := strings.Repeat(": $p; ", 11001)
	got := f.reasons(t, []string{"p=$(date); " + commands, "p=$(date); p=x; " + commands})
	if got[0] != "" || !strings.HasPrefix(got[1], "parse: ") {
		t.Errorf("the reasons are %q, want none, and parse when one value is known", got)
	}
}

// reasons returns the reason of the refusal of each call in the worktree, or "".
func (f *valuesFixture) reasons(t *testing.T, calls []string) []string {
	t.Helper()
	inputs := make([]string, len(calls))
	for i, call := range calls {
		inputs[i] = hookInput(t, guardBash, f.expand("{own}"), commandInput(f.expand(call)))
	}
	found := make([]string, 0, len(calls))
	for _, result := range runBatch(t, f.guards[memberDev].script, inputs, "HOME="+f.expand("{home}")) {
		got, err := result.decision()
		if err != nil {
			t.Fatal(err)
		}
		reason := ""
		if got != pass {
			reason = hookOutput(t, "", []byte(result.Stdout))["permissionDecisionReason"]
		}
		found = append(found, reason)
	}
	return found
}

// The advice at the end of a refusal that only the values of the variables give: valueReason is for a rule that refuses
// a value, and limitReason for a call past a limit.
const (
	valueReason = "A variable of the call gives this. Put the variable in double quotes, and give each other value a " +
		"name of its own, or write the text out"
	limitReason = "The guard judges the call one time for each choice of the values of its variables, and a " +
		"variable that gets its value from another one multiplies the choices. Write the text at its place, as in " +
		"`\"old/$w\"`, or split the call into smaller ones"
)

// TestGuardValueReason checks that a refusal ends with the advice for its cause, one time, and only when the call
// passes as it is written. The calls of the rule parse that have limitReason reach each limit on the values, the
// readings and the steps.
func TestGuardValueReason(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	pairs := valueLoop(12, 1, sourceAndTarget)
	cases := []struct{ call, rule, advice string }{
		{"f=; for n in a b; do f=\"$f $n\"; done; cat $f", ruleNoInput, valueReason},
		{"f=; test -t 1 && f=x.sh; bash $f", ruleShell, valueReason},
		{"v=; v=HOME; printenv $v >f", ruleEnvironment, valueReason},
		{"f=.claude/settings.json; cat $f; f=out; echo x >$f", ruleProtected, valueReason},
		{"o=-r; grep $o x ~/.claude", ruleSecret, valueReason},
		{"git submodule foreach 'm=-r; grep $m x ~/.claude'", ruleSecret, valueReason},
		{"m=1; git submodule foreach 'm=-r; grep $m x ~/.claude'", ruleSecret, valueReason},
		// A limit that is not on the values: the options that no table lists.
		{"o=--u; cp $o a " + numbered(8, "--u# a ") + "f g", ruleParse, valueReason},

		{pairs, ruleParse, limitReason},
		{"git submodule foreach '" + pairs + "'", ruleParse, limitReason},
		{valueLoop(1001, 1, "cat $a"), ruleParse, limitReason},
		{numbered(1001, "v#=x; ") + "ls", ruleParse, limitReason},
		{twoLoops(40, "x=$b$c"), ruleParse, limitReason},
		{"p=x; " + strings.Repeat(": $p; ", 11001), ruleParse, limitReason},

		{`d=$(mktemp -d); e="$d/../x"; false && e=$PWD; rm -f "$e"`, ruleRemoval, ""},
		{"n=x; cat $n; cat", ruleNoInput, ""},
		{"cat", ruleNoInput, ""},
		{"p=/proc/self/environ; cat $p", ruleSecret, ""},
		{"n=x; git submodule foreach 'cat /proc/self/environ'", ruleSecret, ""},
	}
	calls := make([]string, len(cases))
	for i, c := range cases {
		calls[i] = c.call
	}
	compared := testutil.CountCases(t, 19)
	for i, reason := range f.reasons(t, calls) {
		compared()
		call := calls[i][:min(len(calls[i]), 100)]
		if strings.Contains(reason, unknownText) {
			t.Errorf("%q has the reason %q, with the mark of a part that is not known", call, reason)
		}
		if !strings.HasPrefix(reason, cases[i].rule+": ") || !strings.HasSuffix(reason, cases[i].advice) {
			t.Errorf("%q has the reason %q, want the rule %q and the end %q",
				call, reason, cases[i].rule, cases[i].advice)
		}
		for _, advice := range []string{valueReason, limitReason} {
			want := 0
			if advice == cases[i].advice {
				want = 1
			}
			if got := strings.Count(reason, advice); got != want {
				t.Errorf("%q has the reason %q, with %d times %q, want %d", call, reason, got, advice, want)
			}
		}
	}
}
