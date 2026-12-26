// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Command covercheck is the coverage ratchet of agent-team.
//
// Usage:
//
//	covercheck -profile coverage.out -baseline .coverage-baseline.json \
//		-module github.com/graphyard/agent-team -exclude internal/testutil/ [-write]
//	covercheck -baseline .coverage-baseline.json -against old-baseline.json [-allow-lower]
//	covercheck -funcs coverage-funcs.txt -allow .coverage-funcs.json -module github.com/graphyard/agent-team
//
// In the first form, covercheck measures the cover profile and fails if the
// total is below the floor, or if the total or a package dropped by more than
// the tolerance. With -write, it then raises the baseline file to the measured
// values. It never lowers a number. A profile without statements passes.
//
// In the second form, covercheck fails if the baseline file has a number that
// is lower than in the older baseline file. With -allow-lower, it only reports
// the lowered numbers.
//
// In the third form, covercheck reads the output of go tool cover -func and
// fails if a function has 0.0% coverage and the allow file does not name it.
// Each entry of the allow file needs a reason, and it fails if it names no
// function or a function that a test covers. The report must have at least
// one function. This form never writes a file.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

// baselineMode is the file mode of a written baseline. The file is committed.
const baselineMode = 0o644

var (
	errRatchet = errors.New("coverage ratchet failed")
	errLowered = errors.New("coverage baseline lowered; add a Coverage-Lower: <reason> trailer to allow it")
)

type options struct {
	profile    string
	baseline   string
	module     string
	exclude    string
	write      bool
	against    string
	allowLower bool
	funcs      string
	allow      string
}

func main() {
	var o options

	flag.StringVar(&o.profile, "profile", "coverage.out", "cover profile to measure")
	flag.StringVar(&o.baseline, "baseline", ".coverage-baseline.json", "baseline file")
	flag.StringVar(&o.module, "module", "", "module path of the measured module")
	flag.StringVar(&o.exclude, "exclude", "", "comma-separated module-relative path prefixes to leave out")
	flag.BoolVar(&o.write, "write", false, "after a passing check, raise the baseline file")
	flag.StringVar(&o.against, "against", "", "older baseline file; fail if the baseline is lower")
	flag.BoolVar(&o.allowLower, "allow-lower", false, "with -against, report lowered numbers without a failure")
	flag.StringVar(&o.funcs, "funcs", "", "output of go tool cover -func; fail on a function at 0.0% coverage")
	flag.StringVar(&o.allow, "allow", ".coverage-funcs.json", "with -funcs, functions that no test covers")
	flag.Parse()

	err := run(&o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "covercheck:", err)
		os.Exit(1)
	}
}

// run does the form of the command that the options select.
func run(o *options) error {
	switch {
	case o.funcs != "":
		return runFuncs(o)
	case o.against != "":
		return runAgainst(o)
	default:
		return runCheck(o)
	}
}

func runCheck(o *options) error {
	baseline, err := readBaseline(o.baseline)
	if err != nil {
		return err
	}

	profile, err := os.ReadFile(o.profile)
	if err != nil {
		return fmt.Errorf("read profile: %w", err)
	}

	var exclude []string
	if o.exclude != "" {
		exclude = strings.Split(o.exclude, ",")
	}

	m, err := measure(bytes.NewReader(profile), o.module, exclude)
	if err != nil {
		return err
	}

	if m.statements == 0 {
		return printf("coverage: no statements to cover\n")
	}

	err = printf("coverage: total %.1f%% (baseline %.1f%%, floor %.1f%%)\n", m.total, baseline.Total, baseline.Floor)
	if err != nil {
		return err
	}

	failures := check(baseline, m.total, m.packages)
	if len(failures) > 0 {
		return fmt.Errorf("%w:\n  %s", errRatchet, strings.Join(failures, "\n  "))
	}

	if !o.write {
		return nil
	}

	raised, changed := raise(baseline, m.total, m.packages)
	if !changed {
		return nil
	}

	err = writeBaseline(o.baseline, raised)
	if err != nil {
		return err
	}

	return printf("coverage: raised the baseline in %s\n", o.baseline)
}

func runAgainst(o *options) error {
	cur, err := readBaseline(o.baseline)
	if err != nil {
		return err
	}

	old, err := readBaseline(o.against)
	if err != nil {
		return err
	}

	messages := lowered(old, cur)
	if len(messages) == 0 {
		return nil
	}

	text := strings.Join(messages, "\n  ")
	if o.allowLower {
		return printf("coverage: baseline lowered, allowed by a Coverage-Lower trailer:\n  %s\n", text)
	}

	return fmt.Errorf("%w:\n  %s", errLowered, text)
}

func runFuncs(o *options) error {
	data, err := os.ReadFile(o.allow)
	if err != nil {
		return fmt.Errorf("read allow list: %w", err)
	}

	var allow []AllowedFunc

	err = json.Unmarshal(data, &allow)
	if err != nil {
		return fmt.Errorf("%w %s: %w", errAllowList, o.allow, err)
	}

	report, err := os.ReadFile(o.funcs)
	if err != nil {
		return fmt.Errorf("read function coverage: %w", err)
	}

	funcs, err := parseFuncs(bytes.NewReader(report), o.module)
	if err != nil {
		return err
	}

	failures := checkFuncs(funcs, allow)
	if len(failures) > 0 {
		return fmt.Errorf("%w:\n  %s", errFuncCoverage, strings.Join(failures, "\n  "))
	}

	return printf("coverage: checked %d functions, %d allowed at 0.0%%\n", len(funcs), len(allow))
}

func readBaseline(name string) (Baseline, error) {
	var b Baseline

	data, err := os.ReadFile(name) //nolint:gosec // The path comes from the command line by design.
	if err != nil {
		return b, fmt.Errorf("read baseline: %w", err)
	}

	err = json.Unmarshal(data, &b)
	if err != nil {
		return b, fmt.Errorf("parse baseline %s: %w", name, err)
	}

	return b, nil
}

func writeBaseline(name string, b Baseline) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return fmt.Errorf("encode baseline: %w", err)
	}

	err = os.WriteFile(name, append(data, '\n'), baselineMode) //nolint:gosec // G306: a file that git tracks
	if err != nil {
		return fmt.Errorf("write baseline: %w", err)
	}

	return nil
}

func printf(format string, args ...any) error {
	_, err := fmt.Fprintf(os.Stdout, format, args...)
	if err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	return nil
}
