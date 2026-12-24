// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// The names that TestOneRemoval counts. Each one removes, renames or cuts a
// file, but for the first two.
const (
	theRemoval = "Remove"
	theCaller  = "removeName"
)

// countCalls adds to calls the uses of each name that can remove a file or
// write over it, in the Go text src.
func countCalls(tb testing.TB, src string, calls map[string]int) {
	tb.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	check(tb, err)
	names := []string{
		theRemoval, "RemoveAll", "Rename", "Truncate", "Unlink", "Unlinkat", "Rmdir", "WriteFile", "Create", "O_TRUNC",
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if slices.Contains(names, n.Sel.Name) {
				calls[n.Sel.Name]++
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == theCaller {
				calls[theCaller]++
			}
		case *ast.BasicLit:
			s, unquoteErr := strconv.Unquote(n.Value)
			if unquoteErr == nil && slices.Contains([]string{"rm", "rmdir", "unlink"}, s) {
				calls[s]++
			}
		default:
		}
		return true
	})
}

func TestOneRemoval(t *testing.T) {
	t.Parallel()
	names, err := filepath.Glob("*.go")
	check(t, err)
	calls, read := map[string]int{}, 0
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, readErr := os.ReadFile(name) //nolint:gosec // a file of this package
		check(t, readErr)
		countCalls(t, string(data), calls)
		read++
	}
	if read < 7 {
		t.Errorf("read %d files, want at least 7", read)
	}
	// The walk, cleanup.part, and the temporary list of the rebuilt files.
	if want := map[string]int{theRemoval: 1, theCaller: 3}; !maps.Equal(calls, want) {
		t.Errorf("the package calls %v, want %v: one function removes, and nothing writes over a file", calls, want)
	}
}

func TestCountCalls(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		theRemoval: `r.Remove("x")`, theCaller: `removeName(r, "x")`, "RemoveAll": `os.RemoveAll("x")`,
		"Rename": `r.Rename("x", "y")`, "Truncate": `f.Truncate(0)`, "Unlink": `syscall.Unlink("x")`,
		"Unlinkat": `syscall.Unlinkat(1, "x")`, "Rmdir": `syscall.Rmdir("x")`, "WriteFile": `os.WriteFile("x", nil, 0)`,
		"Create": `os.Create("x")`, "O_TRUNC": `r.OpenFile("x", os.O_TRUNC, 0)`, "rm": `exec.Command("rm", "x")`,
		"rmdir": `exec.Command("rmdir", "x")`, "unlink": "exec.Command(`unlink`, `x`)",
	}
	compared := testutil.CountCases(t, 14)
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			calls := map[string]int{}
			countCalls(t, "package p\nfunc f() { "+call+" }\n", calls)
			if want := map[string]int{name: 1}; !maps.Equal(calls, want) {
				t.Errorf("%s: %v, want %v", call, calls, want)
			}
		})
	}
}
