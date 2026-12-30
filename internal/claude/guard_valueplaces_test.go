// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// homeWay is the way to use the variable HOME that has no name in it.
const homeWay = "~"

// placedText is a call that the guard refuses with text in the place of WORD.
type placedText struct{ call, text string }

// asText returns the call with its text in the place of WORD, and of a variable T that holds WORD.
func (p placedText) asText() string {
	call := strings.Replace(p.call, "WORD", p.text, 1)
	if set, rest, ok := strings.Cut(call, "'; "); ok {
		return strings.ReplaceAll(rest, "$T", strings.TrimPrefix(set, "T='"))
	}
	return call
}

// valuePlaces returns the calls of each place of guard-variable-places.txt, by its name. The calls with a ~
// have the name behind "~ ".
func valuePlaces(t *testing.T, f *valuesFixture) map[string][]placedText {
	t.Helper()
	places := map[string][]placedText{}
	for name, lines := range bashForms(t, "guard-variable-places.txt") {
		for _, line := range lines {
			call, text, ok := strings.Cut(line, " ## ")
			if !ok || !strings.Contains(call, "WORD") {
				t.Fatalf("the line %q has no WORD or no text", line)
			}
			// A form cuts the text in two, so it has no marks.
			text = f.expand(text)
			if !strings.Contains(name, "text") {
				places[name] = append(places[name], placedText{call, text})
				continue
			}
			double, single := name+", double quotes", name+", single quotes"
			places[double] = append(places[double], placedText{call, text})
			places[single] = append(places[single], placedText{strings.ReplaceAll(call, `"`, "'"), text})
		}
	}
	return places
}

// combination is a way to set a variable, a way to use it and a place, by its name.
type combination struct{ form, way, place string }

// noSense returns the combinations that give no value in bash, with the reason. An empty
// part of one stands for each form or place. A program that comes whole from a variable is no
// place: the guard refuses it as it is written.
func noSense() map[combination]string {
	const (
		inValue = "bash reads no ~ in the value of a variable"
		start   = "HOME has a value before the call, so += never gives the text alone"
	)
	return map[combination]string{
		{"C+=TEXT; USE; C=x", homeWay, ""}:                                       start,
		{"", homeWay, "the whole text, single quotes"}:                           inValue,
		{"", homeWay, "the part of a text with its blank, single quotes"}:        inValue,
		{"", homeWay, "the part of a text of git with its blank, single quotes"}: inValue,
	}
}

// reasonOf returns the reason of the line of lines that has c, or "", and notes the line in used.
func reasonOf(lines map[combination]string, c combination, used map[combination]bool) string {
	reason := ""
	for _, line := range []combination{c, {"", c.way, c.place}, {c.form, c.way, ""}} {
		if lines[line] != "" {
			reason, used[line] = lines[line], true
		}
	}
	return reason
}

// placedCall returns the call of c for p, a call of its place.
func placedCall(c combination, p placedText) string {
	form, way := c.form, c.way
	if way == homeWay {
		form = variableC.ReplaceAllString(form, "HOME")
	}
	before, _, _ := strings.Cut(p.call, "WORD")
	if strings.Count(before, `"`)%2 == 1 {
		way = strings.ReplaceAll(way, `"`, `\"`)
	}
	return filledForm(form, p.text, strings.Replace(p.call, "WORD", way, 1), func(text string) string {
		if strings.Contains(text, " ") {
			return singleQuoted(text)
		}
		return text
	})
}

// placedPairs has the calls of a combination.
type placedPairs struct {
	of    combination
	calls []string
}

// combinations returns each combination of a form, a way and a place.
func combinations(places map[string][]placedText) []placedPairs {
	all := []placedPairs{}
	for name := range places {
		if strings.HasPrefix(name, homeWay) {
			continue
		}
		for _, form := range variableForms() {
			for _, way := range append(variableWays(), homeWay) {
				pairs, texts := placedPairs{of: combination{form, way, name}}, places[name]
				if way == homeWay {
					texts = places[homeWay+" "+name]
				}
				for _, p := range texts {
					pairs.calls = append(pairs.calls, placedCall(pairs.of, p))
				}
				all = append(all, pairs)
			}
		}
	}
	return all
}

// checkPairs reports a combination that has no pair and no reason, or both. got has the decision on each call.
func checkPairs(t *testing.T, pairs placedPairs, got []string, reason string) {
	t.Helper()
	at := slices.Index(got, pass)
	switch {
	case reason != "" && at < 0:
		t.Errorf("%q has a pair, and noSense has it with the reason %q", pairs.of, reason)
	case reason == "" && at >= 0:
		t.Errorf("%q: %q passes, and the call with the text is refused", pairs.of, pairs.calls[at])
	case reason == "" && len(got) != 2:
		t.Errorf("%q has %d pairs, want 2, or a line in noSense", pairs.of, len(got))
	default:
	}
}

// TestGuardVariablePlaces gives the guard the whole product of the ways to set a variable, the
// ways to use it with ~, and the places of a call, with calls that it refuses with the text. A
// combination has a pair when the guard refuses each of its calls. Each one has a pair or a
// line in noSense, and not both.
func TestGuardVariablePlaces(t *testing.T) {
	t.Parallel()
	f := newValuesFixture(t)
	places, without := valuePlaces(t, f), noSense()
	decide := func(calls []string) []string { return f.decide(t, f.guards[memberDev], "{own}", calls) }
	texts := []string{}
	for _, place := range places {
		for _, p := range place {
			texts = append(texts, p.asText())
		}
	}
	if len(texts) != 48 {
		t.Errorf("%d calls with a text, want 48", len(texts))
	}
	for i, got := range decide(texts) {
		if got == pass {
			t.Errorf("%q passes, want a refusal of the call with the text", texts[i])
		}
	}
	all, calls := combinations(places), []string{}
	for _, pairs := range all {
		calls = append(calls, pairs.calls...)
	}
	decisions := decide(calls)
	compared, used := testutil.CountCases(t, 27*16*12), map[combination]bool{}
	for _, pairs := range all {
		compared()
		checkPairs(t, pairs, decisions[:len(pairs.calls)], reasonOf(without, pairs.of, used))
		decisions = decisions[len(pairs.calls):]
	}
	if len(without) != 4 || len(used) != 4 {
		t.Errorf("noSense has %d lines and %d of them have a combination, want 4", len(without), len(used))
	}
}
