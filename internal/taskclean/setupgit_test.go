// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// gitUses are the uses of the git command of the product in Go texts.
type gitUses struct {
	hooks int      // the uses in a value of Hooks.Git, and in the declaration of gitCommand
	other []string // the places of the other uses
}

// isProductGit reports whether n names gitCommand or gitcache.Command.
func isProductGit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.Ident:
		return n.Name == "gitCommand"
	case *ast.SelectorExpr:
		pkg, ok := n.X.(*ast.Ident)
		return ok && pkg.Name == "gitcache" && n.Sel.Name == "Command"
	default:
		return false
	}
}

// hookValues returns the values that the node n gives to a field Git, in a literal
// or in an assignment. In these tests only Hooks has such a field.
func hookValues(n ast.Node) []ast.Expr {
	var values []ast.Expr
	switch n := n.(type) {
	case *ast.KeyValueExpr:
		if key, ok := n.Key.(*ast.Ident); ok && key.Name == "Git" {
			values = append(values, n.Value)
		}
	case *ast.AssignStmt:
		for i, value := range n.Rhs {
			if field, ok := n.Lhs[i].(*ast.SelectorExpr); ok && field.Sel.Name == "Git" {
				values = append(values, value)
			}
		}
	default:
	}
	return values
}

// add adds the uses in the Go text src of the file name. A value of Hooks.Git is
// the function itself or a function literal, not a call.
func (u *gitUses) add(tb testing.TB, name, src string) {
	tb.Helper()
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, src, 0)
	check(tb, err)
	allowed := map[ast.Node]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if f, ok := n.(*ast.FuncDecl); ok && isProductGit(f.Name) {
			allowed[f] = true
		}
		for _, value := range hookValues(n) {
			if _, isCall := value.(*ast.CallExpr); !isCall {
				allowed[value] = true
			}
		}
		if allowed[n] {
			ast.Inspect(n, func(n ast.Node) bool {
				if isProductGit(n) {
					u.hooks++
				}
				return true
			})
			return false
		}
		if isProductGit(n) {
			u.other = append(u.other, files.Position(n.Pos()).String())
		}
		return true
	})
}

// TestSetupsUseTheGitOfTests reads the test files of the package. The git command of
// the product leaves the automatic maintenance of git on, so a setup that uses it
// makes other tests fail by chance.
func TestSetupsUseTheGitOfTests(t *testing.T) {
	t.Parallel()
	names, err := filepath.Glob("*_test.go")
	check(t, err)
	var uses gitUses
	for _, name := range names {
		uses.add(t, name, text(t, name))
	}
	if len(names) < 10 || uses.hooks < 9 {
		t.Errorf("read %d files and %d uses in hooks, want at least 10 and 9", len(names), uses.hooks)
	}
	for _, place := range uses.other {
		t.Errorf("%s: only a value of Hooks.Git uses the git command of the product; a setup uses git or "+
			"testutil.GitCommand", place)
	}
}

func TestGitUses(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		src          string
		hooks, other int
	}{
		"value":                {`func f() { _ = taskclean.Hooks{Git: gitCommand} }`, 1, 0},
		"value of the package": {`func f() { _ = taskclean.Hooks{Git: gitcache.Command} }`, 1, 0},
		"call in a value": {
			`func f() { _ = taskclean.Hooks{Git: func() *exec.Cmd { return gitCommand(ctx, dir) }} }`, 1, 0,
		},
		"value in a table": {`var hooks = []taskclean.Hooks{{Git: gitCommand}}`, 1, 0},
		"assigned value":   {`func f() { h.Git = gitCommand }`, 1, 0},
		"gitCommand":       {`func gitCommand() *exec.Cmd { return gitcache.Command(ctx, dir) }`, 2, 0},
		"no use":           {`func f() { testutil.GitCommand(ctx, dir) }`, 0, 0},

		"call in a setup":              {`func f() { gitCommand(ctx, dir, "fetch").Run() }`, 0, 1},
		"call of the package":          {`func f() { gitcache.Command(ctx, dir, "fetch").Run() }`, 0, 1},
		"kept function":                {`func f() { run := gitCommand; run(ctx, dir) }`, 0, 1},
		"kept function of the package": {`var run = gitcache.Command`, 0, 1},
		"argument":                     {`func f() { setup(gitCommand) }`, 0, 1},
		"another field of Hooks":       {`func f() { _ = taskclean.Hooks{Sync: gitCommand} }`, 0, 1},
		"another assigned field":       {`func f() { h.Sync = gitCommand }`, 0, 1},
		"call as a value":              {`func f() { _ = taskclean.Hooks{Git: wrap(gitCommand(ctx, dir))} }`, 0, 1},
		"setup beside a value":         {`func f() { h.Git = gitCommand; gitCommand(ctx, dir).Run() }`, 1, 1},

		// The forms that the check passes, as docs/80-development/10-static-analysis.md says.
		"call through the field": {`func f() { taskclean.Hooks{Git: gitCommand}.Git(ctx, dir, "fetch").Run() }`, 1, 0},
		"another import name":    {`func f() { gc.Command(ctx, dir, "fetch").Run() }`, 0, 0},
		"setup in a value": {
			`func f() { h.Git = func() *exec.Cmd { gitCommand(ctx, dir, "commit").Run(); return nil } }`, 1, 0,
		},
	}
	compared := testutil.CountCases(t, 19)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var uses gitUses
			uses.add(t, "x.go", "package p\n"+tt.src+"\n")
			if uses.hooks != tt.hooks || len(uses.other) != tt.other {
				t.Errorf("%d uses in hooks and others at %q, want %d and %d",
					uses.hooks, uses.other, tt.hooks, tt.other)
			}
		})
	}
}
