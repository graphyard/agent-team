// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// wordsProgram reads a JSON list of words of a command. For each one it prints the texts
// that the guard script at its first argument reads for it (patterns), and whether the
// word counts as built.
const wordsProgram = loadGuard + `found = []
for text in json.load(sys.stdin):
    word = guard.parse("p " + text)[0].words[1]
    texts = guard.patterns(word)
    found.append({"texts": [guard.unquoted(t) for t in texts], "built": bool(word.built),
                  "unknown": any(guard.UNKNOWN in t for t in texts)})
print(json.dumps(found))
`

// guardWord is what wordsProgram prints for a word. unknown is true when the guard does
// not know a text of it, so each rule for a path refuses the word.
type guardWord struct {
	Texts   []string `json:"texts"`
	Built   bool     `json:"built"`
	Unknown bool     `json:"unknown"`
}

// guardWordsOf returns how the guard g reads each of words.
func guardWordsOf(t *testing.T, g guardHook, words []string) []guardWord {
	t.Helper()
	var found []guardWord
	askGuard(t, g, wordsProgram, words, &found)
	if len(found) != len(words) {
		t.Fatalf("the guard reads %d of %d words", len(found), len(words))
	}
	return found
}

// bashWordsOf returns the texts that bash makes of each of words, with no glob. One bash
// reads them all.
func bashWordsOf(t *testing.T, words []string) [][]string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "words")
	writeFile(t, file, "set -f\np() { printf '%s\\1' \"$@\"; echo; }\np "+strings.Join(words, "\np ")+"\n")
	//nolint:gosec // G204: the words of the test, as arguments of a function that prints them
	bash := exec.CommandContext(t.Context(), "bash", "--norc", "--noprofile", file)
	bash.Dir, bash.Env = t.TempDir(), []string{"LC_ALL=C"}
	out, err := startedOutput(t, bash)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != len(words) {
		t.Fatalf("bash printed %d lines for %d words", len(lines), len(words))
	}
	found := make([][]string, len(words))
	for i, line := range lines {
		found[i] = strings.Split(strings.TrimSuffix(line, "\x01"), "\x01")
	}
	return found
}

// braceWords returns each word of at most length pieces that has an open brace.
func braceWords(length int, pieces ...string) []string {
	var found []string
	longest := []string{""}
	for range length {
		longer := make([]string, 0, len(longest)*len(pieces))
		for _, start := range longest {
			for _, piece := range pieces {
				longer = append(longer, start+piece)
			}
		}
		longest = longer
		for _, word := range longest {
			if strings.Contains(word, "{") {
				found = append(found, word)
			}
		}
	}
	return found
}

// TestGuardBracesAgreeWithBash gives bash each small word with a brace, and compares the
// words that bash makes of it with the texts that each rule of the guard reads. bash
// closes a brace only at a } behind a comma or a .., and a { with no such } is text.
// A word that the guard takes as written is one that bash leaves as it is.
func TestGuardBracesAgreeWithBash(t *testing.T) {
	t.Parallel()
	testutil.NeedBash(t, 3, 2)
	words := slices.Concat(
		braceWords(6, "{", "}", ",", ".", "a"),
		braceWords(4, "{", "}", ",", "a", "..", `"{"`, `\}`, `','`),
		// The .. of the inner brace does not count for the outer one.
		[]string{"{{a..b,c}}"},
	)
	g := newGuardHook(t, newGuardFixture(t), memberDev)
	read := guardWordsOf(t, g, words)
	unknown, wrong := 0, 0
	for i, texts := range bashWordsOf(t, words) {
		written := strings.NewReplacer(`"{"`, "{", `\}`, "}", `','`, ",").Replace(words[i])
		plain := len(texts) == 1 && texts[0] == written
		// bash drops an empty word.
		seen := slices.DeleteFunc(slices.Clone(read[i].Texts), func(text string) bool { return text == "" })
		if len(seen) == 0 {
			seen = []string{""}
		}
		if read[i].Unknown {
			unknown++
		}
		if !read[i].Unknown && !slices.Equal(seen, texts) || !plain && !read[i].Built {
			wrong++
			if wrong <= 20 {
				t.Errorf("%s: the guard reads %q, built: %t, and bash gives %q",
					words[i], read[i].Texts, read[i].Built, texts)
			}
		}
	}
	compared := len(words) - unknown
	t.Logf("%d words, %d compared, %d unknown, %d wrong", len(words), compared, unknown, wrong)
	// The guard alone decides which words are unknown. bash has no part in this number.
	if compared < 17000 || unknown != 34 {
		t.Errorf("compared %d of %d words, want at least 17000, and %d are unknown, want 34",
			compared, len(words), unknown)
	}
}

// TestGuardBracesLimit gives the guard a word with some open braces and one with so many
// that the search for their ends would take long.
func TestGuardBracesLimit(t *testing.T) {
	t.Parallel()
	calls := []string{"rm -f /tmp/x/" + strings.Repeat("{", 100), "rm -f /tmp/x/" + strings.Repeat("{", 2000)}
	if got := manyDecisions(t, calls); !slices.Equal(got, []string{pass, ruleParse}) {
		t.Errorf("decisions %q, want %q for 100 braces and %q for 2000", got, pass, ruleParse)
	}
}
