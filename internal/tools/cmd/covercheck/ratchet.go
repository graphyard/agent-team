// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
)

const (
	// tenthsPerPercent converts percentages to integer tenths of a percentage
	// point. All comparisons use tenths, so that float rounding cannot change a
	// result.
	tenthsPerPercent = 10
	hundredPercent   = 100
)

var errMalformedProfile = errors.New("malformed cover profile line")

// Baseline is the content of .coverage-baseline.json. All numbers are
// percentages. Packages holds the coverage of each package, keyed by its path
// relative to the module ("." for the module root).
type Baseline struct {
	Floor     float64            `json:"floor"`
	Tolerance float64            `json:"tolerance"`
	Total     float64            `json:"total"`
	Packages  map[string]float64 `json:"packages"`
}

type block struct {
	file       string // Relative to the module.
	statements int
	covered    bool
}

// measurement is the coverage that a cover profile shows. The percentages are
// rounded down to one decimal place.
type measurement struct {
	total      float64
	packages   map[string]float64
	statements int
}

type counts struct {
	statements int
	covered    int
}

// measure reads a cover profile and returns the total coverage, the coverage of
// each package, and the number of statements. It leaves out files under the
// exclude path prefixes, which are relative to modulePath. A block that appears
// more than once counts once, and it is covered if any of its entries has a
// hit.
func measure(profile io.Reader, modulePath string, exclude []string) (measurement, error) {
	blocks := make(map[string]block)

	scanner := bufio.NewScanner(profile)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}

		position, b, err := parseLine(line, modulePath)
		if err != nil {
			return measurement{}, err
		}

		if excluded(b.file, exclude) {
			continue
		}

		b.covered = b.covered || blocks[position].covered
		blocks[position] = b
	}

	err := scanner.Err()
	if err != nil {
		return measurement{}, fmt.Errorf("read profile: %w", err)
	}

	var total counts

	byPackage := make(map[string]counts)

	for _, b := range blocks {
		pkg := path.Dir(b.file)
		c := byPackage[pkg]
		c.statements += b.statements
		total.statements += b.statements

		if b.covered {
			c.covered += b.statements
			total.covered += b.statements
		}

		byPackage[pkg] = c
	}

	packages := make(map[string]float64, len(byPackage))
	for pkg, c := range byPackage {
		packages[pkg] = c.percent()
	}

	return measurement{total: total.percent(), packages: packages, statements: total.statements}, nil
}

// percent returns the coverage rounded down to one decimal place.
func (c counts) percent() float64 {
	if c.statements == 0 {
		return 0
	}

	return float64(hundredPercent*tenthsPerPercent*c.covered/c.statements) / tenthsPerPercent
}

// parseLine parses one "file:range statements hits" line of a cover profile.
// It returns the block position ("file:range") and the block.
func parseLine(line, modulePath string) (string, block, error) {
	var (
		position   string
		statements int
		hits       int
	)

	_, err := fmt.Sscan(line, &position, &statements, &hits)
	colon := strings.LastIndex(position, ":")

	if err != nil || colon < 0 {
		return "", block{}, fmt.Errorf("%w: %q", errMalformedProfile, line)
	}

	file := strings.TrimPrefix(strings.TrimPrefix(position[:colon], modulePath), "/")

	return position, block{file: file, statements: statements, covered: hits > 0}, nil
}

func excluded(file string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(file, prefix) {
			return true
		}
	}

	return false
}

// check returns one message for each failure: the total is below the floor, or
// the total or a package is lower than its baseline by more than the tolerance.
// A package that is not in the baseline passes.
func check(b Baseline, total float64, packages map[string]float64) []string {
	var failures []string

	if tenths(total) < tenths(b.Floor) {
		failures = append(failures, fmt.Sprintf("total coverage %.1f%% is below the floor %.1f%%", total, b.Floor))
	}

	if dropped(b.Total, total, b.Tolerance) {
		failures = append(failures, fmt.Sprintf("total coverage dropped from %.1f%% to %.1f%%", b.Total, total))
	}

	for _, pkg := range slices.Sorted(maps.Keys(packages)) {
		base, ok := b.Packages[pkg]
		if ok && dropped(base, packages[pkg], b.Tolerance) {
			failures = append(failures,
				fmt.Sprintf("coverage of package %q dropped from %.1f%% to %.1f%%", pkg, base, packages[pkg]))
		}
	}

	return failures
}

// raise returns b with the total and each package raised to the measured value
// if that value is higher. It adds new packages and drops removed packages. It
// never lowers a number. The second result reports whether anything changed.
func raise(b Baseline, total float64, packages map[string]float64) (Baseline, bool) {
	raised := Baseline{
		Floor:     b.Floor,
		Tolerance: b.Tolerance,
		Total:     max(b.Total, total),
		Packages:  make(map[string]float64, len(packages)),
	}

	for pkg, value := range packages {
		base, ok := b.Packages[pkg]
		if ok {
			value = max(base, value)
		}

		raised.Packages[pkg] = value
	}

	changed := raised.Total != b.Total || !maps.Equal(raised.Packages, b.Packages)

	return raised, changed
}

// lowered returns one message for each change from old to cur that weakens the
// ratchet: a lower floor, a raised tolerance, a lower total, a lower package, or
// a package that is in old but not in cur.
func lowered(old, cur Baseline) []string {
	var messages []string

	if tenths(cur.Floor) < tenths(old.Floor) {
		messages = append(messages, fmt.Sprintf("floor lowered from %.1f%% to %.1f%%", old.Floor, cur.Floor))
	}

	if tenths(cur.Tolerance) > tenths(old.Tolerance) {
		messages = append(messages,
			fmt.Sprintf("tolerance raised from %.1f to %.1f points", old.Tolerance, cur.Tolerance))
	}

	if tenths(cur.Total) < tenths(old.Total) {
		messages = append(messages, fmt.Sprintf("total lowered from %.1f%% to %.1f%%", old.Total, cur.Total))
	}

	for _, pkg := range slices.Sorted(maps.Keys(old.Packages)) {
		value, ok := cur.Packages[pkg]

		if !ok {
			messages = append(messages, fmt.Sprintf("package %q removed from the baseline", pkg))
		} else if tenths(value) < tenths(old.Packages[pkg]) {
			messages = append(messages,
				fmt.Sprintf("package %q lowered from %.1f%% to %.1f%%", pkg, old.Packages[pkg], value))
		}
	}

	return messages
}

// dropped reports whether cur is lower than base by more than tolerance.
func dropped(base, cur, tolerance float64) bool {
	return tenths(base)-tenths(cur) > tenths(tolerance)
}

func tenths(percent float64) int {
	return int(math.Round(percent * tenthsPerPercent))
}
