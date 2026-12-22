// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var (
	errMalformedFuncLine = errors.New("malformed line of go tool cover -func")
	errAllowList         = errors.New("malformed allow list")
	errFuncCoverage      = errors.New("function coverage check failed")
)

const (
	// funcLineFields is the number of fields of a line of go tool cover -func:
	// the position, the name and the coverage.
	funcLineFields = 3
	floatBits      = 64
)

// The fields of a line of go tool cover -func, by index.
const (
	funcPosition = iota
	funcName
	funcPercent
)

// AllowedFunc is one entry of the allow list of the function coverage check:
// a function that no test covers, and the reason why. File is relative to the
// module. Function is the name that go tool cover -func prints, which is the
// name of a method without its receiver. An entry covers each function of that
// name in that file.
type AllowedFunc struct {
	File     string `json:"file"`
	Function string `json:"function"`
	Reason   string `json:"reason"`
}

// funcCover is the coverage of one function, from go tool cover -func.
type funcCover struct {
	file    string // Relative to the module.
	name    string
	percent float64
}

// parseFuncs reads the output of go tool cover -func and returns each
// function in it. The final "total:" line is not a function. A line whose
// file is not under modulePath is an error.
func parseFuncs(report io.Reader, modulePath string) ([]funcCover, error) {
	var funcs []funcCover

	scanner := bufio.NewScanner(report)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "total:") {
			continue
		}

		fn, err := parseFuncLine(line, modulePath)
		if err != nil {
			return nil, err
		}

		funcs = append(funcs, fn)
	}

	err := scanner.Err()
	if err != nil {
		return nil, fmt.Errorf("read function coverage: %w", err)
	}

	return funcs, nil
}

// parseFuncLine reads one line: "<module>/<file>:<line>:  <name>  <percent>%".
func parseFuncLine(line, modulePath string) (funcCover, error) {
	malformed := fmt.Errorf("%w: %q", errMalformedFuncLine, line)

	fields := strings.Fields(line)
	if len(fields) != funcLineFields {
		return funcCover{}, malformed
	}

	position, name, covered := fields[funcPosition], fields[funcName], fields[funcPercent]

	relative, ok := strings.CutPrefix(position, modulePath+"/")
	file, _, found := strings.Cut(relative, ":")
	number, hasPercent := strings.CutSuffix(covered, "%")

	percent, err := strconv.ParseFloat(number, floatBits)
	if !ok || !found || !hasPercent || err != nil {
		return funcCover{}, malformed
	}

	return funcCover{file: file, name: name, percent: percent}, nil
}

// checkFuncs returns one message for each function with 0.0% coverage that
// the allow list does not name, and for each entry of the allow list that has
// no reason, names no function, or names only functions that tests cover. It
// returns a message for no functions at all, because a check that compared
// nothing proves nothing.
func checkFuncs(funcs []funcCover, allow []AllowedFunc) []string {
	if len(funcs) == 0 {
		return []string{"the report has no function, so nothing was checked"}
	}

	type key struct{ file, name string }

	allowed := make(map[key]bool, len(allow))
	for _, a := range allow {
		allowed[key{a.File, a.Function}] = true
	}

	var failures []string

	uncovered := make(map[key]bool)
	known := make(map[key]bool)

	for _, f := range funcs {
		k := key{f.file, f.name}
		known[k] = true

		if f.percent != 0 {
			continue
		}

		uncovered[k] = true

		if !allowed[k] {
			failures = append(failures, fmt.Sprintf(
				"%s: %s has 0.0%% coverage; cover it with a test, or add it to the allow list with a reason",
				f.file, f.name))
		}
	}

	for _, a := range allow {
		k := key{a.File, a.Function}

		switch {
		case strings.TrimSpace(a.Reason) == "":
			failures = append(failures, fmt.Sprintf("allow list: %s: %s has no reason", a.File, a.Function))
		case !known[k]:
			failures = append(failures, fmt.Sprintf("allow list: %s: %s names no function", a.File, a.Function))
		case !uncovered[k]:
			failures = append(failures, fmt.Sprintf(
				"allow list: %s: %s is covered by a test; remove the entry", a.File, a.Function))
		default:
		}
	}

	return failures
}
