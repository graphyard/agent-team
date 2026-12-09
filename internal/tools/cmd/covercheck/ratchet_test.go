// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testModule = "example.com/m"
	msgPkgA    = `package "a"`
	pkgNew     = "new"
	pkgGone    = "gone"
)

func TestMeasure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		profile        string
		wantTotal      float64
		wantPackages   map[string]float64
		wantStatements int
		wantErr        bool
	}{
		{
			// a: 3 of 4. b: 2 of 3, with one block listed twice. Root: 1 of 1.
			// The excluded paths do not count.
			name:           "per_package",
			profile:        "perpackage.out",
			wantTotal:      75,
			wantPackages:   map[string]float64{".": 100, "a": 75, "b": 66.6},
			wantStatements: 8,
		},
		{
			name:         "no_statements",
			profile:      "empty.out",
			wantPackages: map[string]float64{},
		},
		{
			name:    "malformed_profile",
			profile: "malformed.out",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			profile, err := os.ReadFile(filepath.Join("testdata", tt.profile))
			if err != nil {
				t.Fatal(err)
			}

			exclude := []string{"examples/", "internal/testutil/"}

			got, err := measure(bytes.NewReader(profile), testModule, exclude)
			if tt.wantErr {
				if err == nil {
					t.Fatal("measure() returned no error, want an error")
				}

				return
			}

			if err != nil {
				t.Fatalf("measure() error = %v", err)
			}

			if got.total != tt.wantTotal || got.statements != tt.wantStatements ||
				!maps.Equal(got.packages, tt.wantPackages) {
				t.Errorf("measure() = %+v; want total %v, packages %v, statements %d",
					got, tt.wantTotal, tt.wantPackages, tt.wantStatements)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		baseline Baseline
		total    float64
		packages map[string]float64
		want     []string // Substrings, one for each expected message.
	}{
		{
			name:     "package_drop_hidden_by_total",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Total: 85, Packages: map[string]float64{"a": 90, "b": 80}},
			total:    86,
			packages: map[string]float64{"a": 85, "b": 90},
			want:     []string{msgPkgA},
		},
		{
			name:     "within_tolerance",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Total: 80.3, Packages: map[string]float64{"a": 80.3}},
			total:    80.2,
			packages: map[string]float64{"a": 80.2},
		},
		{
			name:     "beyond_tolerance",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Total: 80.3, Packages: map[string]float64{"a": 80.3}},
			total:    80.1,
			packages: map[string]float64{"a": 80.1},
			want:     []string{"total", msgPkgA},
		},
		{
			name:     "below_floor",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Packages: map[string]float64{}},
			total:    79.9,
			packages: map[string]float64{"a": 79.9},
			want:     []string{"floor"},
		},
		{
			name:     "at_floor",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Packages: map[string]float64{}},
			total:    80,
			packages: map[string]float64{"a": 80},
		},
		{
			name:     "new_package_passes",
			baseline: Baseline{Floor: 80, Tolerance: 0.1, Total: 90, Packages: map[string]float64{}},
			total:    90,
			packages: map[string]float64{pkgNew: 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := check(tt.baseline, tt.total, tt.packages)
			assertMessages(t, got, tt.want)
		})
	}
}

func TestRaise(t *testing.T) {
	t.Parallel()

	base := Baseline{
		Floor: 80, Tolerance: 0.1, Total: 80,
		Packages: map[string]float64{"a": 80, "b": 70, pkgGone: 50},
	}

	tests := []struct {
		name        string
		total       float64
		packages    map[string]float64
		want        Baseline
		wantChanged bool
	}{
		{
			name:     "only_up",
			total:    79,
			packages: map[string]float64{"a": 85, "b": 60, pkgNew: 40},
			want: Baseline{
				Floor: 80, Tolerance: 0.1, Total: 80,
				Packages: map[string]float64{"a": 85, "b": 70, pkgNew: 40},
			},
			wantChanged: true,
		},
		{
			name:     "only_total_up",
			total:    81,
			packages: map[string]float64{"a": 80, "b": 70, pkgGone: 50},
			want: Baseline{
				Floor: 80, Tolerance: 0.1, Total: 81,
				Packages: map[string]float64{"a": 80, "b": 70, pkgGone: 50},
			},
			wantChanged: true,
		},
		{
			name:        "unchanged",
			total:       80,
			packages:    map[string]float64{"a": 80, "b": 70, pkgGone: 50},
			want:        base,
			wantChanged: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, changed := raise(base, tt.total, tt.packages)
			if changed != tt.wantChanged || !equalBaselines(got, tt.want) {
				t.Errorf("raise() = %+v, %v; want %+v, %v", got, changed, tt.want, tt.wantChanged)
			}
		})
	}
}

func TestLowered(t *testing.T) {
	t.Parallel()

	old := Baseline{Floor: 80, Tolerance: 0.1, Total: 85, Packages: map[string]float64{"a": 90, pkgGone: 70}}

	tests := []struct {
		name string
		cur  Baseline
		want []string // Substrings, one for each expected message.
	}{
		{
			name: "each_lower_number",
			cur:  Baseline{Floor: 79, Tolerance: 0.1, Total: 84, Packages: map[string]float64{"a": 89, pkgGone: 70}},
			want: []string{"floor", "total", msgPkgA},
		},
		{
			name: "removed_package",
			cur:  Baseline{Floor: 80, Tolerance: 0.1, Total: 85, Packages: map[string]float64{"a": 90}},
			want: []string{`package "gone" removed`},
		},
		{
			name: "raised_tolerance",
			cur:  Baseline{Floor: 80, Tolerance: 0.5, Total: 85, Packages: map[string]float64{"a": 90, pkgGone: 70}},
			want: []string{"tolerance"},
		},
		{
			name: "tolerance_within_a_tenth",
			cur:  Baseline{Floor: 80, Tolerance: 0.14, Total: 85, Packages: map[string]float64{"a": 90, pkgGone: 70}},
		},
		{
			name: "unchanged",
			cur:  old,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assertMessages(t, lowered(old, tt.cur), tt.want)
		})
	}
}

// assertMessages checks that got has one message for each substring in want,
// in order.
func assertMessages(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d messages %q, want %d with %q", len(got), got, len(want), want)
	}

	for i, sub := range want {
		if !strings.Contains(got[i], sub) {
			t.Errorf("message %d = %q, want it to contain %q", i, got[i], sub)
		}
	}
}

func equalBaselines(a, b Baseline) bool {
	return a.Floor == b.Floor && a.Tolerance == b.Tolerance && a.Total == b.Total &&
		maps.Equal(a.Packages, b.Packages)
}

func TestExcludedIsAPrefix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		file string
		want bool
	}{
		{file: "internal/testutil/x.go", want: true},
		{file: "pkg/internal/testutil/x.go", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			t.Parallel()

			if got := excluded(tt.file, []string{"internal/testutil/"}); got != tt.want {
				t.Errorf("excluded(%q) = %v, want %v", tt.file, got, tt.want)
			}
		})
	}
}

func TestParseLineNoColon(t *testing.T) {
	t.Parallel()

	_, _, err := parseLine("nocolon 1 1", testModule)
	if !errors.Is(err, errMalformedProfile) {
		t.Errorf("parseLine(no colon) error = %v, want errMalformedProfile", err)
	}
}
