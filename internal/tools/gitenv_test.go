// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dotGit is the name of the git folder of a repository.
const dotGit = ".git"

// envSource reports whether name is one of the functions whose result is an
// environment with no GIT_ variable of the caller that selects a repository.
// The check trusts them by their names.
func envSource(name string) bool {
	switch name {
	case "GitEnv", "WithoutGitVars", "childEnv", "gitFormEnv", "gitTopEnv", "scriptEnv":
		return true
	default:
		return false
	}
}

// calledName returns the name of the function of call, without its package or
// receiver.
func calledName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fun.Sel.Name
	default:
		return ""
	}
}

// isGitStart reports whether call is exec.Command or exec.CommandContext with
// the program "git".
func isGitStart(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if pkg, isIdent := sel.X.(*ast.Ident); !isIdent || pkg.Name != "exec" {
		return false
	}

	at := slices.Index([]string{"Command", "CommandContext"}, sel.Sel.Name)
	if at < 0 || len(call.Args) <= at {
		return false
	}

	program, ok := call.Args[at].(*ast.BasicLit)

	return ok && program.Value == `"git"`
}

// fromSource reports whether e is an environment from a source: a list literal,
// a call of an envSource, a variable in vars, or an append to one of these.
func fromSource(e ast.Expr, vars map[string]bool) bool {
	switch x := e.(type) {
	case *ast.CompositeLit:
		return true
	case *ast.Ident:
		return vars[x.Name]
	case *ast.CallExpr:
		if calledName(x) == "append" {
			return fromSource(x.Args[0], vars)
		}

		return envSource(calledName(x))
	default:
		return false
	}
}

// gitUse is what readFunc finds in one function.
type gitUse struct {
	// starts counts the git starts, and envs the values from a source that the
	// function gives to an Env field.
	starts, envs int
	// inherits reports a call of Environ outside the arguments of an envSource.
	inherits bool
	vars     map[string]bool
}

// call reads one call. It reports whether to read the arguments too: those of
// an envSource may call Environ.
func (u *gitUse) call(call *ast.CallExpr) bool {
	if isGitStart(call) {
		u.starts++
	}

	name := calledName(call)
	u.inherits = u.inherits || name == "Environ"

	return !envSource(name)
}

func (u *gitUse) assign(stmt *ast.AssignStmt) {
	if len(stmt.Lhs) != len(stmt.Rhs) {
		return
	}

	for i, rhs := range stmt.Rhs {
		if !fromSource(rhs, u.vars) {
			continue
		}

		if name, ok := stmt.Lhs[i].(*ast.Ident); ok {
			u.vars[name.Name] = true
		}

		if field, ok := stmt.Lhs[i].(*ast.SelectorExpr); ok && field.Sel.Name == "Env" {
			u.envs++
		}
	}
}

// readFunc reads the git starts and the environments of fn, in the order of
// the source.
func readFunc(fn ast.Node) gitUse {
	use := gitUse{vars: map[string]bool{}}

	ast.Inspect(fn, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.CallExpr:
			return use.call(x)
		case *ast.AssignStmt:
			use.assign(x)
		default:
		}

		return true
	})

	return use
}

// gitStarts returns the number of functions of the Go source that start git by
// name, and the names of the functions that break its rule: a function that has
// fewer environments from a source than starts of git, and a function that
// starts git, or is an envSource, and calls Environ outside the arguments of an
// envSource.
func gitStarts(t *testing.T, source string) (funcs int, bad []string) { //nolint:nonamedreturns // names the results
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}

		use := readFunc(fn)
		if use.starts > 0 {
			funcs++
		}

		if use.envs < use.starts || use.inherits && (use.starts > 0 || envSource(fn.Name.Name)) {
			bad = append(bad, fn.Name.Name)
		}
	}

	return funcs, bad
}

// TestTestsStartGitWithoutCallerVariables checks each function of the test
// files and of internal/testutil with gitStarts. TestGitStartsPasses shows
// forms that the check passes.
func TestTestsStartGitWithoutCallerVariables(t *testing.T) {
	t.Parallel()

	files, err := goFiles(repoRoot)
	if err != nil {
		t.Fatal(err)
	}

	total := 0

	for _, path := range files {
		if !strings.HasSuffix(path, "_test.go") && !strings.Contains(filepath.ToSlash(path), "/internal/testutil/") {
			continue
		}

		funcs, bad := gitStarts(t, readText(t, path))
		total += funcs

		for _, name := range bad {
			t.Errorf("%s: func %s can give git a GIT_ variable of the caller: give each start of git "+
				"an environment from testutil.GitEnv", path, name)
		}
	}

	// The functions that start git by name. Change the number with them.
	if total != 11 {
		t.Errorf("checked %d functions that start git, want 11", total)
	}
}

// startOfGit is a start of git in the cases of gitStarts.
const startOfGit = `c := exec.CommandContext(t.Context(), "git", "status")` + "\n"

// inFunc returns the source of the function f with body.
func inFunc(body string) string { return "func f() {\n" + body + "\n}" }

// startsCase is a declaration and what gitStarts finds in it.
type startsCase struct {
	name, decl string
	funcs      int
	bad        []string
}

// checkStarts runs gitStarts on each case and calls compared for it.
func checkStarts(t *testing.T, cases []startsCase, compared func()) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			funcs, bad := gitStarts(t, "package a\n\n"+tc.decl+"\n")

			compared()

			if funcs != tc.funcs || !slices.Equal(bad, tc.bad) {
				t.Errorf("gitStarts = %d, %q; want %d, %q", funcs, bad, tc.funcs, tc.bad)
			}
		})
	}
}

// TestGitStarts gives the check of the functions that start git its cases.
func TestGitStarts(t *testing.T) {
	t.Parallel()

	flagged := []string{"f"}

	checkStarts(t, []startsCase{
		{"no environment", inFunc(startOfGit + `c.Run()`), 1, flagged},
		{"the environment of the process", inFunc(startOfGit + `c.Env = append(os.Environ(), "A=1")`), 1, flagged},
		{"the environment of the command", inFunc(startOfGit + `c.Env = append(c.Environ(), "A=1")`), 1, flagged},
		{"the arguments on the next line", inFunc("exec.Command(\n\"git\", \"status\").Run()"), 1, flagged},
		{"the environment of GitEnv", inFunc(startOfGit + `c.Env = testutil.GitEnv()`), 1, nil},
		{
			"GitEnv and the environment of the process",
			inFunc(startOfGit + `c.Env = append(GitEnv(), os.Environ()...)`), 1, flagged,
		},
		{"the environment of the process added later", inFunc(startOfGit + "c.Env = testutil.GitEnv()\n" +
			`c.Env = append(c.Env, os.Environ()...)`), 1, flagged},
		{"WithoutGitVars", inFunc(startOfGit + `c.Env = testutil.WithoutGitVars(os.Environ())`), 1, nil},
		{"the filter of the product", inFunc(startOfGit + `c.Env = append(childEnv(os.Environ()), "A=1")`), 1, nil},
		{"scriptEnv", inFunc(startOfGit + `c.Env = append(scriptEnv(dir), "A=1")`), 1, nil},
		{"a list", inFunc(startOfGit + `c.Dir, c.Env = dir, []string{"A=1"}`), 1, nil},
		{"a variable of a list", inFunc("env := []string{\"A=1\"}\nenv = append(env, \"B=2\")\n" +
			startOfGit + `c.Env = env`), 1, nil},
		{"an environment from another function", inFunc(startOfGit + `c.Env = oldEnv()`), 1, flagged},
		{
			"an append to an environment from another function",
			inFunc(startOfGit + `c.Env = append(oldEnv(), "A=1")`), 1, flagged,
		},
		{"a variable from another function", inFunc("env := oldEnv()\n" + startOfGit + `c.Env = env`), 1, flagged},
		{"a second start with no environment", inFunc(startOfGit + "c.Env = testutil.GitEnv()\n" +
			`exec.Command("git", "gc").Run()`), 1, flagged},
		{"a second start beside a filter", inFunc("env := testutil.WithoutGitVars(os.Environ())\n" + startOfGit +
			"c.Env = env\n" + `exec.Command("git", "gc").Run()`), 1, flagged},
		{"a comment does not excuse", inFunc(startOfGit + "// c.Env = testutil.GitEnv()\nc.Run()"), 1, flagged},
		{
			"a helper that keeps the environment", `func GitEnv() []string { return append(os.Environ(), "A=1") }`,
			0,
			[]string{"GitEnv"},
		},
		{
			"a helper that filters", `func GitEnv() []string { return append(WithoutGitVars(os.Environ()), "A=1") }`,
			0, nil,
		},
		{"git as an argument of another call", inFunc(`fake.Command("git")`), 0, nil},
	}, countCases(t, 21))
}

// TestGitStartsPasses holds forms of a start that the check does not find or
// does not refuse. The static analysis page names these forms.
func TestGitStartsPasses(t *testing.T) {
	t.Parallel()

	checkStarts(t, []startsCase{
		{"git through a shell", inFunc(`exec.Command("sh", "-c", "git status").Run()`), 0, nil},
		{
			"the program in a variable",
			inFunc(`name := "git"` + "\n" + `exec.Command(name, "status").Run()`), 0, nil,
		},
		{"a path to git", inFunc(`exec.Command("/usr/bin/git", "status").Run()`), 0, nil},
		{"os/exec under another name", inFunc(`osexec.Command("git", "status").Run()`), 0, nil},
		{"a command literal", inFunc(`(&exec.Cmd{Path: "/usr/bin/git"}).Run()`), 0, nil},
		{"a start at package level", `var c = exec.Command("git", "status")`, 0, nil},
		{
			"a variable of the caller in a list",
			inFunc(startOfGit + `c.Env = []string{"GIT_DIR=" + os.Getenv("GIT_DIR")}`), 1, nil,
		},
		{
			"a variable of the caller in an append",
			inFunc(startOfGit + `c.Env = append(testutil.GitEnv(), "GIT_DIR="+os.Getenv("GIT_DIR"))`), 1, nil,
		},
		{
			"a function with a trusted name",
			`func childEnv(env []string) []string { return env }`, 0, nil,
		},
		{"two environments for one of two commands", inFunc(startOfGit + `d := exec.Command("git", "gc")` +
			"\nc.Env = testutil.GitEnv()\nc.Env = testutil.GitEnv()"), 1, nil},
		{"an environment after the start", inFunc(startOfGit + "c.Run()\nc.Env = testutil.GitEnv()"), 1, nil},
		{"an environment in one branch", inFunc(startOfGit + "if ok {\nc.Env = testutil.GitEnv()\n}"), 1, nil},
	}, countCases(t, 12))
}

// TestGitHelpersIgnoreCallerRepository runs the two helpers that give git its
// arguments with GIT_DIR of another repository: git, which runs it through
// runWithInput, and fixture.git. Each must read the repository of its own
// folder.
//
// Not parallel: t.Setenv changes the environment.
func TestGitHelpersIgnoreCallerRepository(t *testing.T) {
	dir, other := newRepo(t), newRepo(t)
	f := &fixture{repo: dir, realGit: "git"}
	t.Setenv("GIT_DIR", filepath.Join(other, dotGit))

	if got := git(t, dir, "rev-parse", "--git-dir"); got != dotGit {
		t.Errorf("git: the git folder is %q, want .git of its own folder", got)
	}

	if got := f.git(t, "rev-parse", "--git-dir"); got != dotGit {
		t.Errorf("fixture.git: the git folder is %q, want .git of its own folder", got)
	}
}

// TestSearchIgnoresCallerRepository runs the documented search of
// TestSameKindScript with GIT_DIR of another repository. It must search the
// files of its own folder.
//
// Not parallel: t.Setenv changes the environment.
func TestSearchIgnoresCallerRepository(t *testing.T) {
	dir, other := newRepo(t), newRepo(t)
	writeFile(t, filepath.Join(dir, "own.md"), "same kind\n", 0o600)
	writeFile(t, filepath.Join(other, "other.md"), "same kind\n", 0o600)
	git(t, dir, "add", "own.md")
	git(t, other, "add", "other.md")
	t.Setenv("GIT_DIR", filepath.Join(other, dotGit))

	if got := documentedSearch(t, dir, "same kind"); !slices.Equal(got, []string{"own.md:1"}) {
		t.Errorf("documented search = %q, want the hit of own.md", got)
	}
}
