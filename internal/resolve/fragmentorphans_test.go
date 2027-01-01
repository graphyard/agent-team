// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/library"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

// The files of a library that can hold an include. A fragment counts as used
// only when a chain of includes that starts in a persona, team or capability
// file reaches it. A role section of a protocol is named "<file>#<role>" and
// is used in the same way.
const (
	personaGlob    = "personas/*.yaml"
	fragmentGlob   = "fragments/*.md"
	teamGlob       = "teams/*.yaml"
	capabilityGlob = "capabilities/*.yaml"
	protocolGlob   = "protocols/*.md"
)

// libraryIncludes holds the files of the libraries that can hold an include,
// and the files that each one includes.
type libraryIncludes struct {
	// roots are the persona, team and capability files.
	roots []string
	// fragments are the fragment files and the role sections.
	fragments []string
	// checked is the number of fragments and role sections in each library, by
	// library name.
	checked map[string]int
	// includes maps a file or section to what it includes.
	includes map[string][]string
}

// readIncludes reads the persona, team, capability, fragment and protocol files
// of libs. An include that does not resolve is an error.
func readIncludes(libs []*library.Library) (libraryIncludes, error) {
	set, err := library.NewSet(libs...)
	if err != nil {
		return libraryIncludes{}, fmt.Errorf("library set: %w", err)
	}
	found := libraryIncludes{checked: map[string]int{}, includes: map[string][]string{}}
	for _, lib := range libs {
		err := found.addLib(lib, set)
		if err != nil {
			return libraryIncludes{}, err
		}
	}
	return found, nil
}

// addLib adds the persona, team, capability, fragment and protocol files of
// lib.
func (found *libraryIncludes) addLib(lib *library.Library, set *library.Set) error {
	for _, glob := range []string{fragmentGlob, personaGlob, teamGlob, capabilityGlob} {
		names, err := filepath.Glob(filepath.Join(lib.Root, glob))
		if err != nil {
			return fmt.Errorf("glob %s: %w", glob, err)
		}
		for _, name := range names {
			text, err := readText(name)
			if err != nil {
				return err
			}
			found.includes[name], err = textIncludes(text, name, lib, set)
			if err != nil {
				return err
			}
			if glob == fragmentGlob {
				found.fragments = append(found.fragments, name)
				found.checked[lib.Name]++
			} else {
				found.roots = append(found.roots, name)
			}
		}
	}
	return found.addSections(lib, set)
}

// addSections adds the role sections of the protocol files of lib.
func (found *libraryIncludes) addSections(lib *library.Library, set *library.Set) error {
	names, err := filepath.Glob(filepath.Join(lib.Root, protocolGlob))
	if err != nil {
		return fmt.Errorf("glob %s: %w", protocolGlob, err)
	}
	for _, name := range names {
		data, err := readText(name)
		if err != nil {
			return err
		}
		protocol, err := resolve.ReadProtocol(data, name)
		if err != nil {
			return err
		}
		for role, text := range protocol.Texts {
			section := name + "#" + role
			found.includes[section], err = textIncludes(text, name, lib, set)
			if err != nil {
				return err
			}
			found.fragments = append(found.fragments, section)
			found.checked[lib.Name]++
		}
	}
	return nil
}

// readText returns the content of the file name of a library of the test.
func readText(name string) (string, error) {
	b, err := os.ReadFile(name) //nolint:gosec // a file of a library of the test
	if err != nil {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return string(b), nil
}

// textIncludes returns what the text of the file name of the library lib
// includes: files, and role sections as "<file>#<role>".
func textIncludes(text, name string, lib *library.Library, set *library.Set) ([]string, error) {
	matches, err := resolve.IncludeMatches(text, name)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range matches {
		target, err := resolve.IncludeTarget(m.Path, filepath.Dir(name), lib, set, name)
		if err != nil {
			return nil, err
		}
		out = append(out, target)
	}
	return out, nil
}

// fragmentScan is the result of unusedFragments.
type fragmentScan struct {
	// unused are the fragment files that no used file includes, sorted.
	unused []string
	// checked is the number of fragments in each library, by library name.
	checked map[string]int
}

// unusedFragments finds the fragment files and role sections of the libraries
// that no persona, team or capability file includes, directly or through other
// fragments and sections that are themselves used. An include of a fragment of one library from a file of
// another library, for example core:fragments/x.md, counts. An include that
// does not resolve is an error.
func unusedFragments(libs ...*library.Library) (fragmentScan, error) {
	found, err := readIncludes(libs)
	if err != nil {
		return fragmentScan{}, err
	}
	reached := map[string]bool{}
	for queue := slices.Clone(found.roots); len(queue) > 0; queue = queue[1:] {
		for _, inc := range found.includes[queue[0]] {
			if !reached[inc] {
				reached[inc] = true
				queue = append(queue, inc)
			}
		}
	}
	var unused []string
	for _, f := range found.fragments {
		if !reached[f] {
			unused = append(unused, f)
		}
	}
	slices.Sort(unused)
	return fragmentScan{unused: unused, checked: found.checked}, nil
}

// writeLib writes the files of a library into a new folder and returns the
// library. files maps a path below the root to its content.
func writeLib(t *testing.T, name string, files map[string]string) *library.Library {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		writeFile(t, filepath.Join(root, filepath.FromSlash(rel)), content)
	}
	return &library.Library{Name: name, Root: root}
}

// includeFile returns the content of a persona file whose prompt includes
// path.
func includeFile(path string) string {
	return "prompt: |\n  {{include \"" + path + "\"}}\n"
}

// unusedCase is a case of TestUnusedFragments: the files of the two
// libraries, the fragments that no file reaches, written as "<library>/<path>",
// and the number of fragments that the check counts in each library.
type unusedCase struct {
	name    string
	core    map[string]string
	project map[string]string
	unused  []string
	checked map[string]int
}

const (
	personaFile = "personas/a.yaml"
	fragOuter   = "fragments/outer.md"
	fragInner   = "fragments/inner.md"
)

func unusedCases() []unusedCase {
	return []unusedCase{
		{
			name: "a fragment that no file includes",
			core: map[string]string{
				personaFile: includeFile("fragments/used.md"), "fragments/used.md": "x", "fragments/orphan.md": "y",
			},
			unused:  []string{"core/fragments/orphan.md"},
			checked: map[string]int{libCore: 2},
		},
		{
			name: "a nested include through a used fragment",
			core: map[string]string{
				personaFile: includeFile(fragOuter), fragOuter: `{{include "./inner.md"}}`, fragInner: "y",
			},
			checked: map[string]int{libCore: 2},
		},
		{
			name: "two fragments that only include each other",
			core: map[string]string{
				fragA: `{{include "fragments/b.md"}}`, fragB: `{{include "fragments/a.md"}}`,
			},
			unused:  []string{"core/fragments/a.md", "core/fragments/b.md"},
			checked: map[string]int{libCore: 2},
		},
		{
			name:    "a fragment that only an unused fragment includes",
			core:    map[string]string{fragOuter: `{{include "fragments/inner.md"}}`, fragInner: "y"},
			unused:  []string{"core/fragments/inner.md", "core/fragments/outer.md"},
			checked: map[string]int{libCore: 2},
		},
		{
			name: "a core fragment that only a project persona includes",
			core: map[string]string{"fragments/c.md": "x"},
			project: map[string]string{
				"personas/p.yaml": includeFile("core:fragments/c.md"), "fragments/own.md": "y",
			},
			unused:  []string{"project/fragments/own.md"},
			checked: map[string]int{libCore: 1, libProject: 1},
		},
		{
			name:    "an include from a team file",
			core:    map[string]string{"teams/t.yaml": includeFile("fragments/t.md"), "fragments/t.md": "x"},
			checked: map[string]int{libCore: 1},
		},
		{
			name:    "an include from a capability file",
			core:    map[string]string{"capabilities/k.yaml": includeFile("fragments/k.md"), "fragments/k.md": "x"},
			checked: map[string]int{libCore: 1},
		},
		{name: "a library without fragments", core: map[string]string{personaFile: "prompt: x\n"}},
		{
			name: "a role section that no prompt includes",
			core: map[string]string{
				personaFile: includeFile("protocols/x.md#lead"),
				protoPath:   protocolFile("roles: {lead: {}, dev: {}}", "## lead\nA\n## dev\nB\n"),
			},
			unused:  []string{"core/protocols/x.md#dev"},
			checked: map[string]int{libCore: 2},
		},
		{
			name: "a section that a project persona includes, with a fragment",
			core: map[string]string{
				protoPath: protocolFile(leadOnly, "## lead\n"+includeOf(fragInner)+"\n"), fragInner: "y",
			},
			project: map[string]string{patchFile: includeFile("core:protocols/x.md#lead")},
			checked: map[string]int{libCore: 2},
		},
		{
			name: "an unused section does not use its fragment",
			core: map[string]string{
				protoPath: protocolFile(leadOnly, "## lead\n"+includeOf(fragInner)+"\n"), fragInner: "y",
			},
			unused:  []string{"core/" + fragInner, "core/protocols/x.md#lead"},
			checked: map[string]int{libCore: 2},
		},
	}
}

// libraryRelative writes each file of files as "<library>/<path below its
// root>".
func libraryRelative(files []string, libs map[string]*library.Library) []string {
	var out []string
	for _, f := range files {
		for name, lib := range libs {
			if rel, ok := strings.CutPrefix(f, lib.Root+string(filepath.Separator)); ok {
				out = append(out, name+"/"+filepath.ToSlash(rel))
			}
		}
	}
	return out
}

func TestUnusedFragments(t *testing.T) {
	t.Parallel()
	cases := unusedCases()
	compared := testutil.CountCases(t, 11)
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			libs := map[string]*library.Library{
				libCore: writeLib(t, libCore, tt.core), libProject: writeLib(t, libProject, tt.project),
			}
			scan, err := unusedFragments(libs[libCore], libs[libProject])
			if err != nil {
				t.Fatal(err)
			}
			if got := libraryRelative(scan.unused, libs); !slices.Equal(got, tt.unused) {
				t.Errorf("unused = %q, want %q", got, tt.unused)
			}
			if scan.checked[libCore] != tt.checked[libCore] || scan.checked[libProject] != tt.checked[libProject] {
				t.Errorf("checked = %v, want %v", scan.checked, tt.checked)
			}
		})
	}
}

func TestUnusedFragmentsErrors(t *testing.T) {
	t.Parallel()
	missing := writeLib(t, libCore, map[string]string{personaFile: includeFile("fragments/none.md")})
	_, err := unusedFragments(missing)
	if err == nil || !strings.Contains(err.Error(), "fragments/none.md") {
		t.Errorf("an include of a missing fragment returned %v, want an error that names it", err)
	}
	_, err = unusedFragments(missing, missing)
	if err == nil {
		t.Error("two libraries with one name returned no error")
	}
	// An include that the build refuses is an error too.
	noRole := writeLib(t, libCore, map[string]string{
		personaFile: includeFile("protocols/x.md"), protoPath: protocolFile(leadOnly, "## lead\nA\n"),
	})
	_, err = unusedFragments(noRole)
	if !errors.As(err, new(*resolve.IncludeRoleError)) {
		t.Errorf("a protocol with no role returned %v, want an *IncludeRoleError", err)
	}
	// Text that starts like an include and is not one is an error of the
	// expander, so it is an error of the orphan check too.
	malformed := writeLib(t, libCore, map[string]string{personaFile: "prompt: |\n  {{include fragments/a.md}}\n"})
	_, err = unusedFragments(malformed)
	if !errors.As(err, new(*resolve.IncludeSyntaxError)) {
		t.Errorf("a malformed include returned %v, want an *IncludeSyntaxError", err)
	}
}

// TestFragmentsAreIncluded checks that each fragment and role section of the
// core library (library/) and of the project layer of this repository
// (.agent-team/) is included by a persona, a team or a capability file of
// either of them, directly or through other fragments and sections that are
// used. It reads only these two folders of this repository. So a fragment or a
// section that a change leaves with no include fails the test.
func TestFragmentsAreIncluded(t *testing.T) {
	t.Parallel()
	coreRoot, err := filepath.Abs(filepath.Join("..", "..", "library"))
	if err != nil {
		t.Fatal(err)
	}
	projectRoot, err := filepath.Abs(layerDir())
	if err != nil {
		t.Fatal(err)
	}
	scan, err := unusedFragments(
		&library.Library{Name: libCore, Root: coreRoot}, &library.Library{Name: libProject, Root: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range scan.unused {
		t.Errorf("no persona, team, capability or used fragment includes %s", u)
	}
	// claude-coding, codegraph, definition-of-done, design-quality,
	// git-workflow, mutants, no-worktree-change, operating-rules,
	// own-findings-first, plan-questions, recorded-reasons, red-run,
	// review-rubric, skills, task-cleanup and work-folder, the sections lead, member and developer of brief-report, the
	// sections lead, developer and reviewer of red-run-exception, the sections
	// lead and reviewer of review-round, the sections lead and
	// adversarial-reviewer of merge-verdict, and the sections lead, reviewer and
	// adversarial-reviewer of task-design, and the sections lead, architect,
	// developer and adversarial-reviewer of design-file.
	// The project layer changes with the improve step, so its count is not fixed.
	const wantCore = 33
	if scan.checked[libCore] != wantCore || scan.checked[libProject] == 0 {
		t.Errorf("checked %d core and %d project fragments, want %d and at least 1",
			scan.checked[libCore], scan.checked[libProject], wantCore)
	}
}
