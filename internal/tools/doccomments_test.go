// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The rules of the doc-comment check. A marker //doccheck:ignore <rule>
// <reason> in a doc comment turns off one rule for that identifier.
const (
	ruleLink        = "link"
	ruleConcurrency = "concurrency"
	ruleErrors      = "errors"
	modulePath      = "github.com/graphyard/agent-team"
)

// docLinkShape matches a token in plain text that has the shape of a doc
// link: [Name], [Name.Name], [pkg.Name] or [pkg.Name.Name], with an optional
// "*". The token starts at a word boundary, so s[i] and Map[K] do not match.
var (
	docLinkShape = regexp.MustCompile(`(?:^|[^\w\])])\[(\*?(?:[a-z]\w*\.)?[A-Z]\w*(?:\.[A-Z]\w*)?)\](?:[^\w(]|$)`)
	ignoreMarker = regexp.MustCompile(`^//doccheck:ignore(?:\s+(\S+))?(?:\s+(\S.*))?$`)
)

// ruleNames returns the rule names that a //doccheck:ignore marker accepts.
func ruleNames() []string { return []string{ruleLink, ruleConcurrency, ruleErrors} }

// concurrencyWords returns the phrases that state a concurrency contract.
// "safe for concurrent use" also matches "not safe for concurrent use".
func concurrencyWords() []string {
	return []string{"safe for concurrent use", "safe for concurrent reads"}
}

// docChecker checks the doc comments of one package. symbols holds the
// exported names of each package of the module, by import path. A method, an
// interface method or a struct field is "Type.Name". imports maps the name of
// each imported package to its import path.
type docChecker struct {
	pkg      *doc.Package
	parser   *comment.Parser
	universe []string
	symbols  map[string][]string
	imports  map[string]string
	problems []string
}

func newDocChecker(pkg *doc.Package, symbols map[string][]string) *docChecker {
	imports := make(map[string]string, len(pkg.Imports))
	for _, p := range pkg.Imports {
		imports[path.Base(p)] = p
	}

	return &docChecker{
		pkg: pkg, parser: pkg.Parser(), universe: types.Universe.Names(), symbols: symbols, imports: imports,
	}
}

// ignored returns the rules that the //doccheck:ignore markers of groups turn
// off. A marker with no rule or no reason is a problem.
func (c *docChecker) ignored(name string, groups ...*ast.CommentGroup) []string {
	var rules []string

	for _, g := range groups {
		if g == nil {
			continue
		}

		for _, line := range g.List {
			m := ignoreMarker.FindStringSubmatch(line.Text)
			if m == nil {
				continue
			}

			if m[1] == "" || m[2] == "" || !slices.Contains(ruleNames(), m[1]) {
				c.report(name, "a //doccheck:ignore marker needs a known rule and a reason: "+line.Text)

				continue
			}

			rules = append(rules, m[1])
		}
	}

	return rules
}

func (c *docChecker) report(name, problem string) {
	c.problems = append(c.problems, fmt.Sprintf("%s.%s: %s", c.pkg.ImportPath, name, problem))
}

// docText is the text of a parsed doc comment, without code blocks: the
// plain text and the resolved doc links.
type docText struct {
	plain []string
	links []*comment.DocLink
}

func (d *docText) addBlocks(blocks []comment.Block) {
	for _, b := range blocks {
		switch b := b.(type) {
		case *comment.Paragraph:
			d.addText(b.Text)
		case *comment.Heading:
			d.addText(b.Text)
		case *comment.List:
			for _, item := range b.Items {
				d.addBlocks(item.Content)
			}
		default:
		}
	}
}

func (d *docText) addText(texts []comment.Text) {
	for _, t := range texts {
		switch t := t.(type) {
		case comment.Plain:
			d.plain = append(d.plain, string(t))
		case comment.Italic:
			d.plain = append(d.plain, string(t))
		case *comment.Link:
			d.addText(t.Text)
		case *comment.DocLink:
			d.links = append(d.links, t)
		default:
		}
	}
}

// checkLinks reports each doc link of text that does not resolve.
func (c *docChecker) checkLinks(name, text string, ignored []string) {
	if slices.Contains(ignored, ruleLink) {
		return
	}

	var d docText
	d.addBlocks(c.parser.Parse(text).Content)

	// The parser leaves a link that it cannot resolve as plain text. The
	// parser does not know struct fields and interface methods, so the
	// checker resolves those links itself.
	for _, plain := range d.plain {
		for _, m := range docLinkShape.FindAllStringSubmatch(plain, -1) {
			if !c.resolves(m[1]) {
				c.report(name, fmt.Sprintf("doc link [%s] does not resolve", m[1]))
			}
		}
	}

	// The parser resolves a qualified link by the package name only. A link
	// into a package of the module must also name a symbol of that package.
	for _, l := range d.links {
		importPath := l.ImportPath
		if importPath == "" {
			importPath = c.pkg.ImportPath
		}

		syms, inModule := c.symbols[importPath]

		sym := l.Name
		if l.Recv != "" {
			sym = l.Recv + "." + l.Name
		}

		if inModule && !slices.Contains(syms, sym) {
			c.report(name, fmt.Sprintf("doc link [%s.%s] does not resolve", path.Base(importPath), sym))
		}
	}
}

// resolves reports whether the doc link text (without brackets) names a
// predeclared identifier, a symbol of the package, or a symbol of an imported
// package of the module. A link into a package outside the module resolves
// if that package is imported.
func (c *docChecker) resolves(link string) bool {
	link = strings.TrimPrefix(link, "*")
	if slices.Contains(c.universe, link) || slices.Contains(c.symbols[c.pkg.ImportPath], link) {
		return true
	}

	pkgName, sym, ok := strings.Cut(link, ".")
	importPath, imported := c.imports[pkgName]

	if !ok || !imported {
		return false
	}

	syms, inModule := c.symbols[importPath]

	return !inModule || slices.Contains(syms, sym)
}

// memberNames returns the exported struct fields and interface methods of
// the type t.
func memberNames(t *doc.Type) []string {
	var names []string

	for _, spec := range t.Decl.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		var fields *ast.FieldList

		switch typ := ts.Type.(type) {
		case *ast.StructType:
			fields = typ.Fields
		case *ast.InterfaceType:
			fields = typ.Methods
		default:
			continue
		}

		for _, f := range fields.List {
			for _, n := range f.Names {
				if n.IsExported() {
					names = append(names, n.Name)
				}
			}
		}
	}

	return names
}

// exportedSymbols returns the exported names of pkg. A method, an interface
// method or a struct field is "Type.Name".
func exportedSymbols(pkg *doc.Package) []string {
	var syms []string

	values := slices.Concat(pkg.Consts, pkg.Vars)
	funcs := pkg.Funcs

	for _, t := range pkg.Types {
		syms = append(syms, t.Name)
		values = slices.Concat(values, t.Consts, t.Vars)
		funcs = slices.Concat(funcs, t.Funcs)

		for _, m := range t.Methods {
			syms = append(syms, t.Name+"."+m.Name)
		}

		for _, m := range memberNames(t) {
			syms = append(syms, t.Name+"."+m)
		}
	}

	for _, v := range values {
		syms = append(syms, v.Names...)
	}

	for _, fn := range funcs {
		syms = append(syms, fn.Name)
	}

	return syms
}

// returnsError reports whether the last result of fn is error.
func returnsError(fn *ast.FuncDecl) bool {
	res := fn.Type.Results
	if res == nil || len(res.List) == 0 {
		return false
	}

	id, ok := res.List[len(res.List)-1].Type.(*ast.Ident)

	return ok && id.Name == "error"
}

func (c *docChecker) checkFunc(name string, fn *doc.Func) {
	ignored := c.ignored(name, fn.Decl.Doc)
	c.checkLinks(name, fn.Doc, ignored)

	mentionsErrors := strings.Contains(fn.Doc, "error") || strings.Contains(fn.Doc, "Err")
	if returnsError(fn.Decl) && !mentionsErrors && !slices.Contains(ignored, ruleErrors) {
		c.report(name, "returns an error, but the doc comment does not tell which errors")
	}
}

// hasMethods reports whether the type t has methods, or is an interface
// with methods.
func hasMethods(t *doc.Type) bool {
	if len(t.Methods) > 0 {
		return true
	}

	for _, spec := range t.Decl.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		if it, ok := ts.Type.(*ast.InterfaceType); ok && len(it.Methods.List) > 0 {
			return true
		}
	}

	return false
}

func (c *docChecker) checkType(t *doc.Type) {
	groups := []*ast.CommentGroup{t.Decl.Doc}
	for _, spec := range t.Decl.Specs {
		if ts, ok := spec.(*ast.TypeSpec); ok {
			groups = append(groups, ts.Doc)
		}
	}

	ignored := c.ignored(t.Name, groups...)
	c.checkLinks(t.Name, t.Doc, ignored)

	text := strings.Join(strings.Fields(t.Doc), " ")
	safe := slices.ContainsFunc(concurrencyWords(), func(w string) bool { return strings.Contains(text, w) })

	if hasMethods(t) && !safe && !slices.Contains(ignored, ruleConcurrency) {
		c.report(t.Name, "has methods, but the doc comment states no concurrency contract")
	}

	for _, fn := range t.Funcs {
		c.checkFunc(fn.Name, fn)
	}

	for _, m := range t.Methods {
		c.checkFunc(t.Name+"."+m.Name, m)
	}

	c.checkValues(t.Consts)
	c.checkValues(t.Vars)
}

func (c *docChecker) checkValues(values []*doc.Value) {
	for _, v := range values {
		name := strings.Join(v.Names, ",")
		c.checkLinks(name, v.Doc, c.ignored(name, v.Decl.Doc))
	}
}

func (c *docChecker) check() {
	c.checkLinks("package", c.pkg.Doc, nil)
	c.checkValues(c.pkg.Consts)
	c.checkValues(c.pkg.Vars)

	for _, fn := range c.pkg.Funcs {
		c.checkFunc(fn.Name, fn)
	}

	for _, t := range c.pkg.Types {
		c.checkType(t)
	}
}

// loadPackage returns the documentation of the package in dir, a directory
// relative to the root, or nil for a main package.
func loadPackage(t *testing.T, dir string) *doc.Package {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(repoRoot, dir))
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	fset := token.NewFileSet()

	var files []*ast.File

	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		f, parseErr := parser.ParseFile(fset, filepath.Join(repoRoot, dir, name), nil, parser.ParseComments)
		if parseErr != nil {
			t.Fatalf("parse %s/%s: %v", dir, name, parseErr)
		}

		files = append(files, f)
	}

	if len(files) == 0 || files[0].Name.Name == "main" {
		return nil
	}

	return newDocPackage(t, fset, files, modulePath+"/"+dir)
}

func newDocPackage(t *testing.T, fset *token.FileSet, files []*ast.File, importPath string) *doc.Package {
	t.Helper()

	pkg, err := doc.NewFromFiles(fset, files, importPath, doc.PreserveAST)
	if err != nil {
		t.Fatalf("doc %s: %v", importPath, err)
	}

	return pkg
}

// docProblems returns the doc-comment problems of pkgs.
func docProblems(pkgs []*doc.Package) []string {
	symbols := make(map[string][]string, len(pkgs))
	for _, pkg := range pkgs {
		symbols[pkg.ImportPath] = exportedSymbols(pkg)
	}

	var problems []string

	for _, pkg := range pkgs {
		c := newDocChecker(pkg, symbols)
		c.check()
		problems = append(problems, c.problems...)
	}

	return problems
}

func TestDocComments(t *testing.T) {
	t.Parallel()

	var pkgs []*doc.Package

	// agent-team is a command, so nearly all of its packages are internal.
	// The check covers each package that is not a main package.
	for _, dir := range corePackages(t) {
		if pkg := loadPackage(t, dir); pkg != nil {
			pkgs = append(pkgs, pkg)
		}
	}

	problems := docProblems(pkgs)
	for _, p := range problems {
		t.Error(p)
	}

	if len(problems) > 0 {
		t.Logf("%d doc-comment problems", len(problems))
	}
}

// sourcePackage returns the documentation of a package made from src, with
// the import path importPath.
func sourcePackage(t *testing.T, importPath, src string) *doc.Package {
	t.Helper()

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, path.Base(importPath)+".go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", importPath, err)
	}

	return newDocPackage(t, fset, []*ast.File{f}, importPath)
}

const (
	sampleStore = `package store

// Tracker records calls. Each implementation must be safe for concurrent use.
type Tracker interface{ Record() error }

// Summary holds totals. Summary is a plain value and is safe for concurrent reads.
type Summary struct{ Total int }

// Map is a plain value and is safe for concurrent reads.
type Map map[string]int
`
	sampleUser = `package user

import "example.com/m/store"

// Use calls [store.Tracker.Record] and reads [store.Summary.Total] and [Local.Name].
// Prose with s[i] and Map[K] has no doc link.
func Use() {}

// Local is a plain value and is safe for concurrent reads.
type Local struct{ Name string }

// Bad links [store.Nope], [Nope] and [Local.Nope].
func Bad() {}

// Marked has a marker with no reason.
//
//doccheck:ignore errors
func Marked() error { return nil }

// Unknown has a marker with an unknown rule.
//
//doccheck:ignore spelling The rule does not exist.
func Unknown() {}

// Methods has a method and no concurrency contract.
type Methods struct{}

// Do does nothing.
func (Methods) Do() {}
`
)

func TestDocCommentRules(t *testing.T) {
	t.Parallel()

	pkgs := []*doc.Package{
		sourcePackage(t, "example.com/m/store", sampleStore),
		sourcePackage(t, "example.com/m/user", sampleUser),
	}

	got := strings.Join(docProblems(pkgs), "\n")

	want := []string{
		"user.Bad: doc link [store.Nope] does not resolve",
		"user.Bad: doc link [Nope] does not resolve",
		"user.Bad: doc link [Local.Nope] does not resolve",
		"user.Marked: a //doccheck:ignore marker needs a known rule and a reason",
		"user.Marked: returns an error, but the doc comment does not tell which errors",
		"user.Unknown: a //doccheck:ignore marker needs a known rule and a reason",
		"user.Methods: has methods, but the doc comment states no concurrency contract",
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("problems do not include %q:\n%s", w, got)
		}
	}

	for _, bad := range []string{"user.Use:", "user.Local:", "m/store."} {
		if strings.Contains(got, bad) {
			t.Errorf("problems include %q:\n%s", bad, got)
		}
	}
}
