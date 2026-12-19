// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// phraseLength is the fewest words of a shared phrase.
const phraseLength = 8

// sharedPhrase is a run of words that two texts share.
type sharedPhrase struct{ words, a, b string }

// allowedPhrase is a shared phrase that the core library keeps, with the
// reason.
type allowedPhrase struct {
	sharedPhrase

	reason string
}

// allowedPhrases are the phrases that the core library states two times.
func allowedPhrases() []allowedPhrase {
	const contract = "a rule of a contract between members, which moves to a protocol"
	return []allowedPhrase{
		{
			sharedPhrase{"stop a process that you did not start", searchFragment, gitFragment},
			"two steps, the copy of an index and the removal of a worktree, each need the rule where it is read",
		},
		{
			sharedPhrase{
				"a second way to do what the package already does",
				qualityFragment, "fragments/review-rubric.md",
			},
			"the rubric names the violations of the standard that it ranks",
		},
		{sharedPhrase{"a review whose scope is the whole task branch", gitFragment, leadPersona}, contract},
		{
			sharedPhrase{
				"as reviewed and no review may have an open p0 or p1 finding " +
					"a review of a slice or another partial review does not count for this commit",
				gitFragment, leadPersona,
			},
			contract,
		},
		{sharedPhrase{"if no review of the whole task branch names it", gitFragment, leadPersona}, contract},
		{
			sharedPhrase{
				"change the code under test in a way that the test must catch remove a check " +
					"flip a condition change a bound",
				doneFragment, adversarialPersona,
			},
			contract,
		},
		{sharedPhrase{"do not change the files in a worktree", adversarialPersona, reviewPersona}, contract},
	}
}

// phraseText is a text of the core library that a member can get: a fragment, a
// role section of a protocol or a persona prompt, as written.
type phraseText struct{ name, text string }

// phraseTexts returns the texts of the library fsys, in walk order.
func phraseTexts(t *testing.T, fsys fs.FS) []phraseText {
	t.Helper()
	var out []phraseText
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		out = append(out, textsOf(t, p, data)...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// textsOf returns the texts of the file p of a library, with the content data.
func textsOf(t *testing.T, p string, data []byte) []phraseText {
	t.Helper()
	folder, _, _ := strings.Cut(p, "/")
	switch {
	case folder == "fragments" && strings.HasSuffix(p, extMarkdown):
		return []phraseText{{p, string(data)}}
	case folder == "protocols":
		sections, err := resolve.ProtocolSections(string(data), p)
		if err != nil {
			t.Fatal(err)
		}
		var out []phraseText
		for _, role := range slices.Sorted(maps.Keys(sections)) {
			out = append(out, phraseText{p + "#" + role, sections[role]})
		}
		return out
	case folder == "personas":
		return []phraseText{{p, parsePersona(t, data).Prompt}}
	default:
		return nil
	}
}

// lineMarker matches a list marker or a heading mark at the start of a line.
var lineMarker = regexp.MustCompile(`(?m)^[ \t]*(?:(?:[-*+]|\d+\.)|#+)[ \t]+`)

// wordRuns returns the runs of words of text. An include ends a run, so no
// phrase crosses it.
func wordRuns(text, name string) ([][]string, error) {
	includes, err := resolve.IncludeMatches(text, name)
	if err != nil {
		return nil, err
	}
	runs := make([][]string, 0, len(includes)+1)
	last := 0
	// The text after the last include ends at the end of the text.
	for _, inc := range append(includes, resolve.IncludeMatch{Start: len(text)}) {
		var words []string
		for f := range strings.FieldsSeq(lineMarker.ReplaceAllString(text[last:inc.Start], "")) {
			word := strings.ToLower(strings.Trim(f, "`*_\"'.,:;!?()[]{}|<>"))
			if word != "" {
				words = append(words, word)
			}
		}
		runs, last = append(runs, words), inc.End
	}
	return runs, nil
}

// commonRuns returns each run of at least phraseLength words that x and y
// share, taken as long as it goes.
func commonRuns(x, y []string) []string {
	var out []string
	for s := range x {
		for t := range y {
			if s > 0 && t > 0 && x[s-1] == y[t-1] {
				continue
			}
			n := 0
			for s+n < len(x) && t+n < len(y) && x[s+n] == y[t+n] {
				n++
			}
			if n >= phraseLength {
				out = append(out, strings.Join(x[s:s+n], " "))
			}
		}
	}
	return out
}

// pairPhrases returns the phrases that the texts a and b share, each one time,
// from their runs of words.
func pairPhrases(a, b string, runsA, runsB [][]string) []sharedPhrase {
	var out []sharedPhrase
	for _, x := range runsA {
		for _, y := range runsB {
			for _, words := range commonRuns(x, y) {
				p := sharedPhrase{words: words, a: a, b: b}
				if !slices.Contains(out, p) {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// sharedPhrases compares each pair of texts, and returns the phrases that they
// share and the number of pairs.
func sharedPhrases(texts []phraseText) ([]sharedPhrase, int, error) {
	runs := make([][][]string, len(texts))
	for i, t := range texts {
		var err error
		runs[i], err = wordRuns(t.text, t.name)
		if err != nil {
			return nil, 0, err
		}
	}
	var found []sharedPhrase
	pairs := 0
	for i := range texts {
		for j := i + 1; j < len(texts); j++ {
			pairs++
			found = append(found, pairPhrases(texts[i].name, texts[j].name, runs[i], runs[j])...)
		}
	}
	return found, pairs, nil
}

// phraseProblems returns the problems of the phrases found with the allow list
// allow: a phrase with no entry, an entry that matches nothing and an entry with
// no reason.
func phraseProblems(found []sharedPhrase, allow []allowedPhrase) []string {
	var out []string
	matched := map[sharedPhrase]bool{}
	for _, a := range allow {
		if a.reason == "" {
			out = append(out, fmt.Sprintf("no reason: %q of %s and %s", a.words, a.a, a.b))
		}
		matched[a.sharedPhrase] = false
	}
	for _, p := range found {
		if _, ok := matched[p]; !ok {
			out = append(out, fmt.Sprintf("shared phrase: %q in %s and %s", p.words, p.a, p.b))
			continue
		}
		matched[p] = true
	}
	for _, a := range allow {
		if !matched[a.sharedPhrase] {
			out = append(out, fmt.Sprintf("matches nothing: %q of %s and %s", a.words, a.a, a.b))
		}
	}
	return out
}

// TestSharedPhrases checks that the core library states a phrase of
// phraseLength words or more one time, except for the allowed phrases.
func TestSharedPhrases(t *testing.T) {
	t.Parallel()

	texts := phraseTexts(t, corelib.FS)
	found, pairs, err := sharedPhrases(texts)
	if err != nil {
		t.Fatal(err)
	}
	const wantTexts, wantPairs = 15, 105
	if len(texts) != wantTexts || pairs != wantPairs {
		t.Errorf("compared %d pairs of %d texts, want %d of %d", pairs, len(texts), wantPairs, wantTexts)
	}
	for _, p := range phraseProblems(found, allowedPhrases()) {
		t.Error(p)
	}
}

// scanCase is a library, an allow list and the problems of its phrases.
type scanCase struct {
	name  string
	lib   fstest.MapFS
	allow []allowedPhrase
	want  []string
}

// scanCases show each rule of the phrase scan.
func scanCases() []scanCase {
	const (
		a, b  = "fragments/a.md", "fragments/b.md"
		eight = "one two three four five six seven eight"
		seven = "one two three four five six seven"
	)
	split := "one two three four " + includeOf("x.md") + " five six seven eight"
	frags := func(x, y string) fstest.MapFS {
		return fstest.MapFS{a: {Data: []byte(x)}, b: {Data: []byte(y)}}
	}
	shared := func(words string) []string { return []string{`shared phrase: "` + words + `" in ` + a + " and " + b} }
	entry := allowedPhrase{sharedPhrase{eight, a, b}, "r"}
	noReason := allowedPhrase{sharedPhrase: entry.sharedPhrase}
	return []scanCase{
		{"seven-words", frags(seven+" x", seven+" y"), nil, nil},
		{"eight-words", frags("x "+eight, "y "+eight), nil, shared(eight)},
		{"as-long-as-it-goes", frags(eight+" nine", eight+" nine"), nil, shared(eight + " nine")},
		{"case", frags(strings.ToUpper(eight), eight), nil, shared(eight)},
		{
			"punctuation-and-code-marks",
			frags("(one), \"two\" `three` **four** five: six; <seven> eight.", eight), nil,
			shared(eight),
		},
		{
			"crlf-and-list-numbers",
			frags("1. one two\r\n2. three four five\r\n- six seven\r\n## eight\r\n", eight), nil,
			shared(eight),
		},
		{
			"include-ends-a-run",
			frags(split, split), nil, nil,
		},
		{"repeat-in-one-text", frags(eight+" "+eight, "other"), nil, nil},
		{"two-places-of-one-pair", frags(eight+" x "+eight, "y "+eight), nil, shared(eight)},
		{
			"persona-keys-are-not-read", fstest.MapFS{
				a:              {Data: []byte(eight)},
				patchFile:      {Data: []byte("name: " + eight + "\nprompt: other\n")},
				"teams/t.yaml": {Data: []byte("name: " + eight + "\n")},
			}, nil, nil,
		},
		{
			"persona-prompt", fstest.MapFS{
				a:         {Data: []byte(eight)},
				patchFile: {Data: []byte("prompt: |\n  " + eight + "\n")},
			}, nil, []string{`shared phrase: "` + eight + `" in ` + a + " and " + patchFile},
		},
		{
			"protocol-sections", fstest.MapFS{
				"protocols/x.md": {Data: []byte("---\nroles: {r: {}, s: {}}\n---\n# " + eight + "\n## r\n" + eight +
					"\n## s\n" + eight + "\n")},
			}, nil, []string{`shared phrase: "` + eight + `" in protocols/x.md#r and protocols/x.md#s`},
		},
		{"allowed", frags(eight, eight), []allowedPhrase{entry}, nil},
		{
			"grown-phrase", frags(eight+" nine", eight+" nine"),
			[]allowedPhrase{entry},
			append(shared(eight+" nine"), `matches nothing: "`+eight+`" of `+a+" and "+b),
		},
		{
			"no-reason", frags(eight, eight),
			[]allowedPhrase{noReason},
			[]string{`no reason: "` + eight + `" of ` + a + " and " + b},
		},
	}
}

func TestSharedPhrasesScan(t *testing.T) {
	t.Parallel()

	compared := testutil.CountCases(t, 15)
	for _, tc := range scanCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			texts := phraseTexts(t, tc.lib)
			found, _, err := sharedPhrases(texts)
			if err != nil {
				t.Fatal(err)
			}
			if got := phraseProblems(found, tc.allow); !slices.Equal(got, tc.want) {
				t.Errorf("problems %q, want %q", got, tc.want)
			}
		})
	}
}
