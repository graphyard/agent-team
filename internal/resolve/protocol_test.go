// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	protoPath = "protocols/x.md"
	protoName = "lib:" + protoPath
)

// protocolFile returns a protocol file with the header lines header and the
// body body.
func protocolFile(header, body string) string {
	return "---\n" + header + "\n---\n" + body
}

// leadOnly declares the role lead, which needs no role.
const leadOnly = "roles: {lead: {}}"

// wantProtocolError is one expected error: the message, and the kind and line
// of a *resolve.ProtocolError when kind is not 0.
type wantProtocolError struct {
	msg  string
	kind resolve.ProtocolErrorKind
	line int
}

// checkProtocolError fails t unless err is want. A message that ends in ": "
// is the prefix of the message of a library.
func checkProtocolError(t *testing.T, err error, want wantProtocolError) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want %q", want.msg)
	}
	got := err.Error()
	if strings.HasSuffix(want.msg, ": ") && !strings.HasPrefix(got, want.msg) ||
		!strings.HasSuffix(want.msg, ": ") && got != want.msg {
		t.Fatalf("error %q, want %q", got, want.msg)
	}
	var perr *resolve.ProtocolError
	isProtocol := errors.As(err, &perr)
	if isProtocol != (want.kind != 0) || errors.Is(err, resolve.ErrProtocol) != isProtocol {
		t.Fatalf("protocol error = %v, want kind %v", isProtocol, want.kind)
	}
	if perr != nil && (perr.Kind != want.kind || perr.Line != want.line || perr.File != protoName) {
		t.Fatalf("protocol error = %+v, want kind %v, line %d", perr, want.kind, want.line)
	}
}

// protocolCase is a protocol file and its error.
type protocolCase struct {
	name, content string
	want          wantProtocolError
}

// headerCases are the rows of the two header tables of section 7.9.
func headerCases() []protocolCase {
	file := func(msg string) wantProtocolError { return wantProtocolError{msg: protoName + ": " + msg} }
	kind := func(msg string, k resolve.ProtocolErrorKind, line int) wantProtocolError {
		return wantProtocolError{msg: protoName + ":" + msg, kind: k, line: line}
	}
	return append(schemaCases(), []protocolCase{
		{"no-header", "# x\n", kind(`1: no header; a protocol starts with a "---" line`, resolve.ProtocolNoHeader, 1)},
		{"empty-file", "", kind(`1: no header; a protocol starts with a "---" line`, resolve.ProtocolNoHeader, 1)},
		{
			"open-header", "---\nroles: {lead: {}}\n## lead\n",
			kind(`1: the header has no closing "---" line`, resolve.ProtocolOpenHeader, 1),
		},
		{"bad-yaml", protocolFile("roles: {lead: {}", ""), file("yaml: ")},
		{"duplicate-key", protocolFile("roles:\n  lead: {}\n  lead: {}", ""), file("yaml: ")},
		{"after-end", protocolFile(leadOnly+"\n...\nfoo: 1", ""), file("yaml: ")},
		{
			"second-document", protocolFile(leadOnly+"\n--- x", ""),
			file("yaml: the header has more than one document"),
		},
		{"bool-key", protocolFile("roles: {true: {}}", ""), file("encode document: ")},
		{"null-key", protocolFile("roles: {null: {}}", ""), file("encode document: ")},
		{"infinite", protocolFile("limits: {a: .inf}", ""), file("encode document: json: unsupported value: +Inf")},
		{"self-need", protocolFile("roles: {lead: {needs: [lead]}}", ""), wantProtocolError{
			msg: protoName + ": role lead needs itself", kind: resolve.ProtocolSelfNeed,
		}},
		{"limit-too-large", protocolFile("limits: {a: 1000000000}", ""), wantProtocolError{
			msg: protoName + ": limit a is more than 999999999", kind: resolve.ProtocolLimitTooLarge,
		}},
		{"limit-far-too-large", protocolFile("limits: {a: 99999999999999999999}", ""), wantProtocolError{
			msg: protoName + ": limit a is more than 999999999", kind: resolve.ProtocolLimitTooLarge,
		}},
		{
			"self-need-before-limit", protocolFile("roles: {lead: {needs: [lead]}}\nlimits: {a: 1000000000}", ""),
			wantProtocolError{msg: protoName + ": role lead needs itself", kind: resolve.ProtocolSelfNeed},
		},
		{
			"schema-before-self-need", protocolFile("roles: {lead: {needs: [lead]}}\nlimits: {a: 0}", ""),
			file("/limits/a: minimum: got 0, want 1"),
		},
	}...)
}

// schemaCases are the rows of the schema table of section 7.9.
func schemaCases() []protocolCase {
	table := [][3]string{
		{"empty-header", "", "/: got null, want object"},
		{"no-key", "{}", "/: minProperties: got 0, want 1"},
		{"unknown-key", "{roles: {lead: {}}, other: 1}", "/: additional properties 'other' not allowed"},
		{"roles-null", "roles:", "/roles: got null, want object"},
		{"roles-empty", "roles: {}", "/roles: minProperties: got 0, want 1"},
		{"roles-list", "roles: [lead]", "/roles: got array, want object"},
		{"role-number", "roles: {1: {}}", "/roles: additional properties '1' not allowed"},
		{"role-null", "roles: {lead: }", "/roles/lead: got null, want object"},
		{"role-unknown-key", "roles: {lead: {want: 1}}", "/roles/lead: additional properties 'want' not allowed"},
		{"needs-empty", "roles: {lead: {needs: []}}", "/roles/lead/needs: minItems: got 0, want 1"},
		{"needs-null", "roles: {lead: {needs: }}", "/roles/lead/needs: got null, want array"},
		{"needs-string", "roles: {lead: {needs: dev}}", "/roles/lead/needs: got string, want array"},
		{
			"needs-twice", "roles: {reviewer: {needs: [lead, lead]}}",
			"/roles/reviewer/needs: items at 0 and 1 are equal",
		},
		{"role-name", "roles: {Lead: {}}", "/roles: additional properties 'Lead' not allowed"},
		{
			"role-name-with-limits", "roles: {Lead: {}}\nlimits: {a: 1}",
			"/roles: additional properties 'Lead' not allowed",
		},
		{
			"need-name", "roles: {reviewer: {needs: [Lead]}}",
			"/roles/reviewer/needs/0: 'Lead' does not match pattern '^[a-z][a-z0-9-]*$'",
		},
		{"limits-null", "limits:", "/limits: got null, want object"},
		{"limits-empty", "limits: {}", "/limits: minProperties: got 0, want 1"},
		{"limits-list", "limits: [a]", "/limits: got array, want object"},
		{"limit-zero", "limits: {code_rounds: 0}", "/limits/code_rounds: minimum: got 0, want 1"},
		{"limit-negative", "limits: {code_rounds: -1}", "/limits/code_rounds: minimum: got -1, want 1"},
		{"limit-fraction", "limits: {code_rounds: 1.5}", "/limits/code_rounds: got number, want integer"},
		{"limit-string", "limits: {code_rounds: '3'}", "/limits/code_rounds: got string, want integer"},
		{"limit-null", "limits: {code_rounds: }", "/limits/code_rounds: got null, want integer"},
		{"limit-name", "limits: {code-rounds: 3}", "/limits: additional properties 'code-rounds' not allowed"},
		{
			"limit-name-with-roles", "roles: {lead: {}}\nlimits: {code-rounds: 3}",
			"/limits: additional properties 'code-rounds' not allowed",
		},
	}
	rows := make([]protocolCase, len(table))
	for i, s := range table {
		rows[i].name, rows[i].content = s[0], protocolFile(s[1], "")
		rows[i].want = wantProtocolError{msg: protoName + ": " + s[2]}
	}
	return rows
}

// sectionCases are the rows of the section table of section 7.9. The header
// ends at line 3.
func sectionCases() []protocolCase {
	at := func(line int, msg string, k resolve.ProtocolErrorKind) wantProtocolError {
		return wantProtocolError{msg: protoName + ":" + msg, kind: k, line: line}
	}
	before := func(line int) wantProtocolError {
		return at(line, strconv.Itoa(line)+": text before the first role section", resolve.ProtocolTextBeforeRole)
	}
	form := func(line int) wantProtocolError {
		return at(line, strconv.Itoa(line)+`: a level-2 heading is "## <role>"`, resolve.ProtocolHeadingForm)
	}
	empty := at(4, "4: role lead has no text", resolve.ProtocolEmptySection)
	body := func(s string) string { return protocolFile(leadOnly, s) }
	return []protocolCase{
		{"text-before", body("# T\n\nText\n## lead\nL\n"), before(6)},
		{"second-title", body("# T\n# U\n## lead\nL\n"), before(5)},
		{"level-3-before", body("### a\n## lead\nL\n"), before(4)},
		{"fence-before", body("```\n```\n## lead\nL\n"), before(4)},
		{"title-without-blank", body("#T\n## lead\nL\n"), before(4)},
		{"upper-case", body("## Lead\nL\n"), form(4)},
		{"two-words", body("## lead role\nL\n"), form(4)},
		{"closing-hashes", body("## lead ##\nL\n"), form(4)},
		{
			"undeclared-role", body("## lead\nL\n## dev\nD\n"),
			at(6, "6: the header does not declare the role dev", resolve.ProtocolUndeclaredRole),
		},
		{
			"second", body("## lead\nL\n## lead\nM\n"),
			at(6, "6: a second section of role lead", resolve.ProtocolSecondSection),
		},
		{"empty-section", body("## lead\n\n  \n"), empty},
		{"empty-first-in-line-order", body("## lead\n## Lead\nL\n"), empty},
	}
}

func TestProtocolFile(t *testing.T) {
	t.Parallel()

	cases := append(headerCases(), sectionCases()...)
	compared := testutil.CountCases(t, 53)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			e := newIncludeEnv(t, map[string]string{protoPath: tc.content}, nil)
			_, _, err := e.expand(includeOf(protoPath + "#lead"))
			checkProtocolError(t, err, tc.want)
		})
	}
}

func TestProtocolFileValid(t *testing.T) {
	t.Parallel()

	noSection := "lib:personas/p.yaml: include of protocols/x.md#lead: the file has no section for role lead"
	// A core file gives the sections that a case declares without one.
	dev := protocolFile("roles: {dev: {}}", "## dev\nV\n")
	named := protocolFile(leadOnly, "## lead\n{{limit.a}}\n")
	cases := []struct {
		name, content, core, spec, want, wantErr string
	}{
		{name: "section", content: protocolFile(leadOnly, "# T\n\n## lead\n\n  A\n\nB\n\n\n"), want: "  A\n\nB"},
		{name: "no-title", content: protocolFile(leadOnly, "\n## lead\nA"), want: "A"},
		{name: "blanks-at-the-end", content: protocolFile(leadOnly, "## lead\n \t\nA\n  \n\t\n"), want: "A"},
		{name: "bom-crlf", content: "\ufeff---\r\nroles: {lead: {}}\r\n---  \r\n## lead\r\nA\r\nB\r\n", want: "A\nB"},
		{name: "header-comment", content: protocolFile("## dev\nroles: {lead: {}}", "## lead\nA"), want: "A"},
		{
			name: "fenced-heading", content: protocolFile(leadOnly, "## lead\n```\n## dev\n```\n"),
			want: "```\n## dev\n```",
		},
		{
			name: "rule-and-subheading", content: protocolFile(leadOnly, "## lead\n---\n### a\n# b\n"),
			want: "---\n### a\n# b",
		},
		{
			name: "declared-without-section", content: protocolFile("roles: {lead: {}, dev: {}}", "## lead\nA\n"),
			core: dev, want: "A",
		},
		{
			name: "limits-only", content: protocolFile("limits: {a: 999999999}", ""), core: named,
			spec: "core:" + protoPath, want: "999999999",
		},
		{
			name: "lacks-the-section", content: protocolFile(leadOnly, "# T\n"),
			core: protocolFile(leadOnly, "## lead\nL\n"), wantErr: noSection,
		},
		{
			name: "whole-fraction", want: "3",
			content: protocolFile("roles: {lead: {}}\nlimits: {a: 3.0}", "## lead\n{{limit.a}}"),
		},
	}
	compared := testutil.CountCases(t, 11)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			core := map[string]string{}
			if tc.core != "" {
				core[protoPath] = tc.core
			}
			e := newIncludeEnv(t, map[string]string{protoPath: tc.content}, core)
			spec := tc.spec
			if spec == "" {
				spec = protoPath
			}
			got, _, err := e.expand(includeOf(spec + "#lead"))
			if tc.wantErr != "" {
				checkErr(t, err, tc.wantErr)
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

// includeRoleEnv holds the files of the include cases.
func includeRoleEnv(t *testing.T) includeEnv {
	t.Helper()
	two := protocolFile("roles: {lead: {}, dev: {}}",
		"# X\n\n## lead\nL "+includeOf(fragA)+" {{persona.name}}\n\n## dev\nD\n")
	e := newIncludeEnv(t, map[string]string{
		protoPath:            two,
		"protocols/Y.md":     two,
		"protocols/sub/y.md": two,
		"protocols/x.txt":    two,
		"protocols/bad.md":   "no header\n",
		"protocols/own.md":   protocolFile(leadOnly, "## lead\n"+includeOf("./own.md#lead")),
		patchFile:            "{}",
		"personas/x.md":      two,
		fragA:                "A",
		fragX:                "X",
	}, map[string]string{"protocols/core.md": protocolFile(leadOnly, "## lead\nC\n")})
	link(t, filepath.Join("..", protoPath), filepath.Join(e.lib.Root, "fragments", "alias.md"))
	link(t, filepath.Join("..", fragX), filepath.Join(e.lib.Root, "protocols", "link.md"))
	return e
}

func TestIncludeRole(t *testing.T) {
	t.Parallel()

	name := func(path string) string {
		return layerName + ": include of " + path +
			`: a protocol is protocols/<name>.md, with a name of lowercase letters, digits and "-"`
	}
	needsRole := func(path string) string {
		return layerName + ": include of " + path + ": a protocol needs a role, as " + path + "#<role>"
	}
	notProtocol := func(spec string) string {
		return layerName + ": include of " + spec + ": only a protocol takes a role"
	}
	noSection := func(spec string) string {
		return layerName + ": include of " + spec + ": the file has no section for role " +
			spec[strings.Index(spec, "#")+1:]
	}
	const lead = "L A {{persona.name}}"
	cases := []struct {
		spec, want, wantErr string
		kind                resolve.IncludeRoleKind
	}{
		{spec: protoPath + "#lead", want: lead},
		{spec: protoPath + "#dev", want: "D"},
		{spec: "lib:" + protoPath + "#dev", want: "D"},
		{spec: "core:protocols/core.md#lead", want: "C"},
		{spec: "../protocols/x.md#dev", want: "D"},
		{spec: "fragments/../protocols/x.md#dev", want: "D"},
		{spec: "protocols/./x.md#dev", want: "D"},
		{spec: "protocols/sub/../x.md#dev", want: "D"},
		{
			spec: "fragments/alias.md",
			want: "---\nroles: {lead: {}, dev: {}}\n---\n# X\n\n## lead\nL A {{persona.name}}\n\n## dev\nD",
		},
		{spec: "protocols/none.md#lead", wantErr: layerName + ": protocols/none.md: not found"},
		{spec: "protocols/none.md", wantErr: layerName + ": protocols/none.md: not found"},
		{spec: "PROTOCOLS/x.md", wantErr: layerName + ": PROTOCOLS/x.md: not found"},
		{spec: "../../nope.md#lead", wantErr: layerName + ": ../../nope.md: outside library lib"},
		{spec: "protocols/Y.md#lead", wantErr: name("protocols/Y.md"), kind: resolve.IncludeRoleFileName},
		{spec: "protocols/Y.md", wantErr: name("protocols/Y.md"), kind: resolve.IncludeRoleFileName},
		{spec: "protocols/sub/y.md#lead", wantErr: name("protocols/sub/y.md"), kind: resolve.IncludeRoleFileName},
		{spec: "protocols/x.txt#lead", wantErr: name("protocols/x.txt"), kind: resolve.IncludeRoleFileName},
		{spec: protoPath, wantErr: needsRole(protoPath), kind: resolve.IncludeRoleMissing},
		{spec: protoPath + "#", wantErr: needsRole(protoPath), kind: resolve.IncludeRoleMissing},
		{spec: "../protocols/x.md", wantErr: needsRole("../protocols/x.md"), kind: resolve.IncludeRoleMissing},
		{
			spec: "fragments/../protocols/x.md", wantErr: needsRole("fragments/../protocols/x.md"),
			kind: resolve.IncludeRoleMissing,
		},
		{spec: "protocols/./x.md", wantErr: needsRole("protocols/./x.md"), kind: resolve.IncludeRoleMissing},
		{spec: "protocols/bad.md", wantErr: needsRole("protocols/bad.md"), kind: resolve.IncludeRoleMissing},
		{spec: fragX + "#lead", wantErr: notProtocol(fragX + "#lead"), kind: resolve.IncludeRoleNotProtocol},
		{spec: "personas/x.md#lead", wantErr: notProtocol("personas/x.md#lead"), kind: resolve.IncludeRoleNotProtocol},
		{spec: fragX + "#", wantErr: notProtocol(fragX + "#"), kind: resolve.IncludeRoleNotProtocol},
		{
			spec: "fragments/alias.md#lead", wantErr: notProtocol("fragments/alias.md#lead"),
			kind: resolve.IncludeRoleNotProtocol,
		},
		{spec: protoPath + "#qa", wantErr: noSection(protoPath + "#qa"), kind: resolve.IncludeRoleNoSection},
		{spec: protoPath + "#dev#x", wantErr: noSection(protoPath + "#dev#x"), kind: resolve.IncludeRoleNoSection},
		{spec: "protocols/link.md#lead", wantErr: "lib:protocols/link.md:1: no header"},
		{spec: "protocols/bad.md#lead", wantErr: "lib:protocols/bad.md:1: no header"},
		{spec: "protocols/own.md#lead", wantErr: "include cycle: "},
	}
	compared := testutil.CountCases(t, 32)
	for _, tc := range cases {
		t.Run(tc.spec, func(t *testing.T) {
			t.Parallel()
			compared()
			e := includeRoleEnv(t)
			got, _, err := e.expand(includeOf(tc.spec))
			if tc.wantErr == "" {
				if err != nil || got != tc.want {
					t.Fatalf("got %q, %v, want %q", got, err, tc.want)
				}
				return
			}
			checkIncludeRole(t, err, tc.wantErr, tc.kind)
		})
	}
}

// checkIncludeRole fails t unless err has the message want, and is a
// *resolve.IncludeRoleError of kind when kind is not 0, whose Spec is the path
// that the message names, without the role.
func checkIncludeRole(t *testing.T, err error, want string, kind resolve.IncludeRoleKind) {
	t.Helper()
	checkErr(t, err, want)
	var rerr *resolve.IncludeRoleError
	isRole := errors.As(err, &rerr)
	if isRole != (kind != 0) || errors.Is(err, resolve.ErrIncludeRole) != isRole {
		t.Fatalf("include role error = %v, want kind %v", isRole, kind)
	}
	if rerr != nil && (rerr.Kind != kind || rerr.File != layerName || err.Error() != want ||
		strings.Contains(rerr.Spec, "#") || !strings.Contains(want, "include of "+rerr.Spec)) {
		t.Fatalf("include role error = %+v (%q), want kind %v, %q", rerr, err, kind, want)
	}
}

// TestIncludeRoleSession shows that a session file, which has no library,
// names a protocol only with a qualified path.
func TestIncludeRoleSession(t *testing.T) {
	t.Parallel()

	e := includeRoleEnv(t)
	dir := t.TempDir()
	writeInc(t, filepath.Join(dir, filepath.FromSlash(protoPath)), protocolFile(leadOnly, "## lead\nS\n"))
	sessionFile := filepath.Join(dir, "session.yaml")
	expand := func(spec string) (string, error) {
		got, _, err := resolve.Expand(e.env, sessionFile, includeOf(spec), dir, nil, []string{sessionFile})
		return got, err
	}
	got, err := expand("core:protocols/core.md#lead")
	if err != nil || got != "C" {
		t.Fatalf("qualified: got %q, %v", got, err)
	}
	refused := 0
	for _, spec := range []string{protoPath + "#lead", "./" + protoPath + "#lead"} {
		_, err = expand(spec)
		checkErr(t, err, sessionFile+": include of "+spec+": only a protocol takes a role")
		refused++
	}
	const wantRefused = 2
	if refused != wantRefused {
		t.Errorf("compared %d includes, want %d", refused, wantRefused)
	}
}

// TestIncludeRoleMember shows that a member gets the text of one section, with
// its includes and variables expanded, and that two layers can include it.
func TestIncludeRoleMember(t *testing.T) {
	t.Parallel()

	include := includeText("protocols/x.md#lead")
	f := newFixture(t, map[string]string{
		protoPath: protocolFile("roles: {lead: {}, dev: {}}",
			"## lead\nLead of {{team.name}}. {{include \"fragments/a.md\"}}\n\n## dev\nNot the lead.\n"),
		fragA:               "Fragment for {{persona.name}}.\n",
		"personas/add.yaml": "patches: core:personas/lead\nprompt: " + include + "\n",
	})
	fromSession := includeText("project:protocols/x.md#lead")
	m := member(t, build(t, f, "", with("{prompt: "+fromSession+"}")), "lead")
	const text = "Lead of default. Fragment for lead."
	if got := strings.Count(m.Prompt, text); got != 2 || strings.Contains(m.Prompt, "Not the lead.") {
		t.Fatalf("section text %d times, want 2, in %q", got, m.Prompt)
	}
}

func TestIncludeRoleRepeat(t *testing.T) {
	t.Parallel()

	lead, dev := includeOf(protoPath+"#lead"), includeOf(protoPath+"#dev")
	const name = protoName + "#lead"
	repeat := func(first, second string) string {
		return second + ": repeated include of " + name + "; " + first + " includes it first"
	}
	const self = "include cycle: lib:protocols/c.md -> lib:protocols/c.md"
	cases := []struct {
		name, text, want, wantErr string
	}{
		{"two-roles", lead + " " + dev, "L D", ""},
		{"same-role", lead + " " + lead, "", repeat(layerName, layerName)},
		{"two-spellings", lead + includeOf("protocols/./x.md#lead"), "", repeat(layerName, layerName)},
		{"through-fragment", includeOf("fragments/l.md") + lead, "", repeat("lib:fragments/l.md", layerName)},
		{"cycle-same-role", includeOf("protocols/c.md#lead"), "", self},
		{"cycle-other-role", includeOf("protocols/c.md#dev"), "", self},
		{
			"cycle-two-files", includeOf("protocols/c.md#qa"), "",
			"include cycle: lib:protocols/c.md -> lib:protocols/d.md -> lib:protocols/c.md",
		},
	}
	compared := testutil.CountCases(t, 7)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			e := newIncludeEnv(t, map[string]string{
				protoPath:        protocolFile("roles: {lead: {}, dev: {}}", "## lead\nL\n## dev\nD\n"),
				"fragments/l.md": lead,
				"protocols/c.md": protocolFile("roles: {lead: {}, dev: {}, qa: {}}",
					"## lead\n"+includeOf("protocols/c.md#lead")+
						"\n## dev\n"+includeOf("protocols/c.md#lead")+
						"\n## qa\n"+includeOf("protocols/d.md#lead")+"\n"),
				"protocols/d.md": protocolFile(leadOnly, "## lead\n"+includeOf("protocols/c.md#dev")+"\n"),
			}, nil)
			got, _, err := e.expand(tc.text)
			if tc.wantErr == "" {
				if err != nil || got != tc.want {
					t.Fatalf("got %q, %v, want %q", got, err, tc.want)
				}
				return
			}
			if err == nil || err.Error() != tc.wantErr {
				t.Fatalf("error %v, want %q", err, tc.wantErr)
			}
		})
	}
}

// TestProtocolErrors checks the token of each kind, and that a nil error and
// a zero error have the text of their sentinel.
func TestProtocolErrors(t *testing.T) {
	t.Parallel()

	protocol := []string{
		"no-header", "open-header", "self-need", "limit-too-large", "text-before-role",
		"heading-form", "undeclared-role", "second-section", "empty-section",
	}
	include := []string{"file-name", "missing-role", "not-protocol", "no-section"}
	texts, tokens := 0, 0
	for i, want := range protocol {
		tokens++
		if got := resolve.ProtocolErrorKind(i + 1).String(); got != want {
			t.Errorf("ProtocolErrorKind(%d) = %q, want %q", i+1, got, want)
		}
	}
	for i, want := range include {
		tokens++
		if got := resolve.IncludeRoleKind(i + 1).String(); got != want {
			t.Errorf("IncludeRoleKind(%d) = %q, want %q", i+1, got, want)
		}
	}
	for _, got := range []string{
		resolve.ProtocolErrorKind(0).String(), resolve.ProtocolErrorKind(len(protocol) + 1).String(),
		resolve.IncludeRoleKind(0).String(), resolve.IncludeRoleKind(len(include) + 1).String(),
	} {
		// goconst counts a literal in a comparison, and not in a call.
		if strings.Compare(got, "unknown") != 0 {
			t.Errorf("token of no kind = %q", got)
		}
	}
	merge := []string{"no-section", "unknown-need", "unset-limit", "unused-limit"}
	for i, want := range merge {
		tokens++
		if got := resolve.ProtocolMergeErrorKind(i + 1).String(); got != want {
			t.Errorf("ProtocolMergeErrorKind(%d) = %q, want %q", i+1, got, want)
		}
	}
	var (
		perr *resolve.ProtocolError
		rerr *resolve.IncludeRoleError
		merr *resolve.ProtocolMergeError
		nerr *resolve.ProtocolNameError
		need *resolve.RoleNeedError
	)
	for _, tc := range []struct{ got, want string }{
		{perr.Error(), resolve.ErrProtocol.Error()},
		{(&resolve.ProtocolError{}).Error(), resolve.ErrProtocol.Error()},
		{rerr.Error(), resolve.ErrIncludeRole.Error()},
		{(&resolve.IncludeRoleError{}).Error(), resolve.ErrIncludeRole.Error()},
		{merr.Error(), resolve.ErrProtocolMerge.Error()},
		{(&resolve.ProtocolMergeError{}).Error(), resolve.ErrProtocolMerge.Error()},
		{nerr.Error(), resolve.ErrProtocolName.Error()},
		{need.Error(), resolve.ErrRoleNeed.Error()},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
		texts++
	}
	const wantTexts, wantTokens = 8, 17
	if texts != wantTexts || tokens != wantTokens {
		t.Errorf("compared %d texts and %d tokens, want %d and %d", texts, tokens, wantTexts, wantTokens)
	}
	if errors.Is(perr, schema.ErrInvalid) {
		t.Error("a protocol error is not a schema error")
	}
}
