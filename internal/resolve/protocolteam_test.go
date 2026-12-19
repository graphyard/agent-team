// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	xPath = "protocols/x.md"
	// coreX includes the sections of the core file of the protocol x.
	coreX   = "core:" + xPath + "#"
	mDev    = "developer"
	mLead   = "lead"
	mReview = "reviewer"
	badName = `: a protocol is a file <name>.md, with a name of lowercase letters, ` +
		`digits and "-" that starts with a letter`
	roleXLead = "x#lead"
	roleXDev  = "x#developer"
	// unknownLimit is the error of a limit outside a section.
	unknownLimit = "member developer: unknown variable {{limit.a}}"
	noHeader     = `:1: no header; a protocol starts with a "---" line`
)

// twoRoles is a protocol in which the developer needs a lead.
func twoRoles() string {
	return protocolFile("roles: {lead: {}, developer: {needs: [lead]}}", "## lead\nL\n\n## developer\nD\n")
}

// teamCase is a default team with protocol files, and project patches that
// add includes to members.
type teamCase struct {
	own, ext1, ext2, core libFiles
	includes              map[string][]string // member -> include specs
}

// env returns the environment of the case.
func (c teamCase) env(t *testing.T) *resolve.Env {
	t.Helper()
	own := libFiles{}
	maps.Copy(own, c.own)
	for member, specs := range c.includes {
		lines := append(make([]string, 0, 2+len(specs)), "patches: core:personas/"+member, "prompt: |")
		for _, s := range specs {
			lines = append(lines, "  "+includeOf(s))
		}
		own["personas/"+member+"-roles.yaml"] = strings.Join(lines, "\n") + "\n"
	}
	env := templateEnv(t, own, c.ext1, c.ext2)
	core, err := env.Libs.Get(libCore)
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, core.Root, c.core)
	env.DataDir = tempDataDir(t)
	env.Sources = testSources()
	return env
}

// team resolves the default team of env with the session file content.
func team(t *testing.T, env *resolve.Env, sessionContent string) (*resolve.Team, error) {
	t.Helper()
	return env.Team("", session(t, sessionContent), vars())
}

// mergeCase is a team and the error of its merge.
type mergeCase struct {
	name string
	c    teamCase
	want mergeWant
}

// devMerge is the error of the merge of kind k at the developer.
func devMerge(k resolve.ProtocolMergeErrorKind, msg string) mergeWant {
	return mergeWant{msg: "member developer: protocol x: " + msg, kind: k}
}

// fileX is a library that holds content as its file of the protocol x.
func fileX(content string) libFiles { return libFiles{xPath: content} }

// devIncludes are the includes of a developer that includes spec.
func devIncludes(spec string) map[string][]string { return map[string][]string{mDev: {spec}} }

// mergeReadCases show which files of a protocol the merge reads.
func mergeReadCases() []mergeCase {
	ops := protocolFile("roles: {developer: {needs: [ops]}, ops: {}}", "## ops\nO\n")
	qa := protocolFile("roles: {developer: {needs: [qa]}, qa: {}}", "## qa\nQ\n")
	devOnly := devIncludes(coreX + mDev)
	full := map[string][]string{mDev: {coreX + mDev}, mLead: {coreX + mLead}, mReview: {xPath + "#qa"}}
	dev := func(msg string) mergeWant { return mergeWant{msg: "member developer: " + msg} }
	return []mergeCase{
		{
			"needs-of-each-library",
			teamCase{own: fileX(qa), ext1: fileX(ops), core: fileX(twoRoles()), includes: full},
			dev("protocol x: role developer needs a member with the role ops, and the team has none; " +
				"the need is in ext1:protocols/x.md"),
		},
		{"not-included-not-read", teamCase{own: libFiles{"protocols/y.md": "no header\n"}}, mergeWant{}},
		{
			"bad-file-of-a-library",
			teamCase{ext1: fileX("no header\n"), core: fileX(twoRoles()), includes: devOnly},
			dev("ext1:" + xPath + noHeader),
		},
		{
			"first-bad-file-by-name",
			teamCase{
				own: fileX("no header\n"), ext1: fileX(twoRoles()), core: fileX("no header\n"),
				includes: devIncludes("ext1:" + xPath + "#developer"),
			},
			dev("core:" + xPath + noHeader),
		},
	}
}

// mergeDefectCases show each defect of a merge and their order.
func mergeDefectCases() []mergeCase {
	needsQA := protocolFile("roles: {developer: {needs: [qa]}}", "")
	devOnly := devIncludes(coreX + mDev)
	// inCore is a team whose core file has header and body.
	inCore := func(header, body string) teamCase {
		return teamCase{core: fileX(protocolFile(header, body)), includes: devOnly}
	}
	// inOwn is a team whose project file has header, and whose core file has
	// the two roles.
	inOwn := func(header string) teamCase {
		return teamCase{own: fileX(protocolFile(header, "")), core: fileX(twoRoles()), includes: devOnly}
	}
	with := func(c teamCase, own string) teamCase {
		c.own = fileX(own)
		return c
	}
	return []mergeCase{
		{
			"role-without-section", inOwn("roles: {ghost: {}}"),
			devMerge(resolve.ProtocolMergeNoSection,
				"role ghost has no section in any file; it is declared in project:protocols/x.md"),
		},
		{
			"unknown-need",
			teamCase{own: fileX(needsQA), ext1: fileX(needsQA), core: fileX(twoRoles()), includes: devOnly},
			devMerge(resolve.ProtocolMergeUnknownNeed,
				"role developer needs qa, which no file declares; the need is in "+
					"ext1:protocols/x.md, project:protocols/x.md"),
		},
		{
			"unset-limit", inCore("roles: {developer: {}}", "## developer\nD {{limit.a}}\n"),
			devMerge(resolve.ProtocolMergeUnsetLimit,
				"role developer names the limit a, which no file sets; the name is in core:protocols/x.md"),
		},
		{
			"unused-limit", inOwn("limits: {code_round: 5}"),
			devMerge(resolve.ProtocolMergeUnusedLimit,
				"no section names the limit code_round; it is set in project:protocols/x.md"),
		},
		{
			"first-role-of-one-kind",
			teamCase{
				own: fileX(protocolFile("roles: {b: {}, a: {}}", "")), ext2: fileX(protocolFile("roles: {a: {}}", "")),
				core: fileX(twoRoles()), includes: devOnly,
			},
			devMerge(resolve.ProtocolMergeNoSection,
				"role a has no section in any file; it is declared in ext2:protocols/x.md, project:protocols/x.md"),
		},
		{
			"no-section-before-unknown-need", inOwn("roles: {developer: {needs: [qa]}, zz: {}}"),
			devMerge(resolve.ProtocolMergeNoSection,
				"role zz has no section in any file; it is declared in project:protocols/x.md"),
		},
		{
			"need-before-limit", inCore("roles: {developer: {needs: [qa]}}", "## developer\n{{limit.a}}\n"),
			devMerge(resolve.ProtocolMergeUnknownNeed,
				"role developer needs qa, which no file declares; the need is in core:protocols/x.md"),
		},
		{
			"role-before-need",
			with(inCore("roles: {developer: {needs: [aa]}, b: {needs: [zz]}}", "## developer\nD\n## b\nB\n"),
				protocolFile("roles: {a: {needs: [zz]}}", "## a\nA\n")),
			devMerge(resolve.ProtocolMergeUnknownNeed,
				"role a needs zz, which no file declares; the need is in project:protocols/x.md"),
		},
		{
			"unset-before-unused", inCore("roles: {developer: {}}\nlimits: {a: 1}", "## developer\n{{limit.b}}\n"),
			devMerge(resolve.ProtocolMergeUnsetLimit,
				"role developer names the limit b, which no file sets; the name is in core:protocols/x.md"),
		},
		{
			"first-unused-by-name", inCore("roles: {developer: {}}\nlimits: {b: 1, a: 1}", "## developer\nD\n"),
			devMerge(resolve.ProtocolMergeUnusedLimit,
				"no section names the limit a; it is set in core:protocols/x.md"),
		},
	}
}

// TestProtocolMerge shows the merge of the files of one protocol. Each case has
// the same result in both orders of the libraries in project.yaml.
func TestProtocolMerge(t *testing.T) {
	t.Parallel()

	compared := testutil.CountCases(t, 28)
	for _, tc := range append(mergeReadCases(), mergeDefectCases()...) {
		for _, reversed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reversed=%t", tc.name, reversed), func(t *testing.T) {
				t.Parallel()
				compared()
				env := tc.c.env(t)
				if reversed {
					slices.Reverse(env.Project.Libraries)
				}
				_, err := team(t, env, "")
				tc.want.check(t, err)
			})
		}
	}
}

// mergeWant is one expected error of a team, empty for none, and the kind of
// a *resolve.ProtocolMergeError when kind is not 0.
type mergeWant struct {
	msg  string
	kind resolve.ProtocolMergeErrorKind
}

func (w mergeWant) check(t *testing.T, err error) {
	t.Helper()
	if w.msg == "" {
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	if err == nil || err.Error() != w.msg {
		t.Fatalf("error %v, want %q", err, w.msg)
	}
	var merr *resolve.ProtocolMergeError
	isMerge := errors.As(err, &merr)
	if isMerge != (w.kind != 0) || errors.Is(err, resolve.ErrProtocolMerge) != isMerge {
		t.Fatalf("merge error = %v, want kind %v", isMerge, w.kind)
	}
	if merr != nil && (merr.Kind != w.kind || merr.Protocol != "x") {
		t.Fatalf("merge error = %+v, want kind %v", merr, w.kind)
	}
}

// entryCase is one entry of a protocols folder and the error of a team that
// includes the protocol x of the core.
type entryCase struct {
	name string
	// make makes the entry below the project layer, root[0], or below the
	// library ext1, root[1].
	make func(t *testing.T, root [2]string)
	// want is the error, with {project} for the folder of the project layer,
	// or empty.
	want     string
	skipRoot bool // the case takes a permission away, which root does not lose
}

func entryCases() []entryCase {
	const (
		project = 0
		ext     = 1
		atDev   = "member developer: project:personas/developer-roles.yaml: "
	)
	file := filepath.FromSlash(xPath)
	linkTo := func(lib int, path, target string) func(*testing.T, [2]string) {
		return func(t *testing.T, root [2]string) {
			t.Helper()
			link(t, filepath.Join(t.TempDir(), target), filepath.Join(root[lib], path))
		}
	}
	// without writes the project file of x and then sets the mode of path.
	without := func(path string, mode os.FileMode) func(*testing.T, [2]string) {
		return func(t *testing.T, root [2]string) {
			t.Helper()
			writeFile(t, filepath.Join(root[project], file), protocolFile("limits: {a: 1}", ""))
			p := filepath.Join(root[project], path)
			err := os.Chmod(p, mode)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				err := os.Chmod(p, 0o700) //nolint:gosec // a folder needs the x bit
				if err != nil {
					t.Error(err)
				}
			})
		}
	}
	return []entryCase{
		{
			name: "no-file-of-the-name",
			make: func(t *testing.T, root [2]string) {
				t.Helper()
				writeFile(t, filepath.Join(root[project], "protocols", "y.md"), "no header\n")
			},
		},
		{
			name: "file-leaves-its-library",
			make: func(t *testing.T, root [2]string) {
				t.Helper()
				outside := filepath.Join(t.TempDir(), "x.md")
				writeFile(t, outside, twoRoles())
				link(t, outside, filepath.Join(root[ext], file))
			},
			want: atDev + "ext1:protocols/x.md: outside library ext1",
		},
		{
			name: "project-file-is-a-link-to-nothing", make: linkTo(project, file, "absent.md"),
			want: atDev + "project:protocols/x.md: not found",
		},
		{
			name: "library-file-is-a-link-to-nothing", make: linkTo(ext, file, "absent.md"),
			want: atDev + "ext1:protocols/x.md: not found",
		},
		{
			name: "folder-is-a-link-to-nothing", make: linkTo(project, "protocols", "absent"),
			want: "library project: stat {project}/protocols: no such file or directory",
		},
		{
			name: "folder-cannot-be-searched", make: without("protocols", 0o400),
			// The first protocol that the developer includes is the core one.
			want:     "member developer: core:fragments/work-folder.md: project:protocols/brief-report.md: not found",
			skipRoot: true,
		},
		{
			name: "folder-cannot-be-read", make: without("protocols", 0),
			want: "library project: open {project}/protocols: permission denied", skipRoot: true,
		},
		{
			name: "file-cannot-be-read", make: without(file, 0),
			want: atDev + "read: open {project}/protocols/x.md: permission denied", skipRoot: true,
		},
	}
}

// TestProtocolMergeEntries shows that only a library with no entry of the name
// of a protocol gives the merge no file. Each other entry that the build cannot
// read is an error.
func TestProtocolMergeEntries(t *testing.T) {
	t.Parallel()

	compared := testutil.CountCases(t, 8)
	for _, tc := range entryCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			if tc.skipRoot && os.Geteuid() == 0 {
				t.Skip("root reads each file")
			}
			env := teamCase{
				ext1: libFiles{"README": ""}, core: libFiles{xPath: twoRoles()},
				includes: map[string][]string{mDev: {coreX + mDev}, mLead: {coreX + mLead}},
			}.env(t)
			ext, err := env.Libs.Get(libOne)
			if err != nil {
				t.Fatal(err)
			}
			tc.make(t, [2]string{env.Project.Dir, ext.Root})
			_, err = team(t, env, "")
			checkErr(t, err, strings.ReplaceAll(tc.want, "{project}", env.Project.Dir))
		})
	}
}

func TestProtocolLimits(t *testing.T) {
	t.Parallel()

	core := libFiles{
		xPath: protocolFile("roles: {developer: {}}\nlimits: {a: 1, b: 2, c: 3}",
			"## developer\nA={{limit.a}} B={{ limit.b }} C={{limit.c}} N="+
				includeOf("core:protocols/y.md#developer")+"\n"),
		"protocols/y.md": protocolFile("roles: {developer: {}}\nlimits: {a: 7}",
			"## developer\nY={{limit.a}}\n```\n{{limit.a}}\n```\n"),
	}
	limits := func(s string) libFiles { return libFiles{xPath: protocolFile("limits: "+s, "")} }
	ext1, ext2 := limits("{a: 10, b: 20}"), limits("{a: 100, b: 200, c: 300}")
	cases := []struct {
		name     string
		own      libFiles
		reversed bool // ext2 before ext1 in project.yaml
		noExt    bool
		want     string
	}{
		{name: "project-first", own: limits("{a: 1000}"), want: "A=1000 B=20 C=300 N=Y=7"},
		{name: "libraries-in-order", own: limits("{a: 1000}"), reversed: true, want: "A=1000 B=200 C=300 N=Y=7"},
		{name: "library-before-core", want: "A=10 B=20 C=300 N=Y=7"},
		{name: "core", noExt: true, want: "A=1 B=2 C=3 N=Y=7"},
		{name: "whole-fraction", own: limits("{a: 3.0}"), noExt: true, want: "A=3 B=2 C=3 N=Y=7"},
	}
	compared := testutil.CountCases(t, 5)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			c := teamCase{own: tc.own, ext1: ext1, ext2: ext2, core: core, includes: map[string][]string{
				mDev: {coreX + mDev},
			}}
			if tc.noExt {
				c.ext1, c.ext2 = nil, nil
			}
			env := c.env(t)
			if tc.reversed {
				slices.Reverse(env.Project.Libraries)
			}
			tm, err := team(t, env, "")
			if err != nil {
				t.Fatal(err)
			}
			if got := member(t, tm, mDev).Prompt; !strings.Contains(got, tc.want+"\n```\n7\n```\n") {
				t.Fatalf("prompt %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLimitVariables(t *testing.T) {
	t.Parallel()

	withLimit := func(body string) libFiles {
		return libFiles{xPath: protocolFile("roles: {developer: {}, lead: {}}\nlimits: {a: 1}",
			"## developer\n"+body+"\n\n## lead\n{{limit.a}}\n")}
	}
	dev := map[string][]string{mDev: {coreX + mDev}}
	cases := []struct {
		name string
		c    teamCase
		want mergeWant
	}{
		{
			"outside-a-section",
			teamCase{
				own:  libFiles{patchFile: "patches: core:personas/developer\nprompt: \"{{limit.a}}\"\n"},
				core: withLimit("D"), includes: dev,
			},
			mergeWant{msg: unknownLimit},
		},
		{
			"fragment-of-a-section",
			teamCase{
				own:  libFiles{"fragments/f.md": "{{limit.a}}\n"},
				core: withLimit(includeOf("project:fragments/f.md")), includes: dev,
			},
			mergeWant{msg: unknownLimit},
		},
		{
			"other-field",
			teamCase{
				own: libFiles{patchFile: "patches: core:personas/developer\nworkdir: \"{{limit.a}}\"\n"},
			},
			mergeWant{msg: "member developer: workdir: unknown variable {{limit.a}}"},
		},
		{
			"no-limit-has-the-name",
			teamCase{core: withLimit("{{limit.plan-rounds}}"), includes: dev},
			devMerge(resolve.ProtocolMergeUnsetLimit,
				"role developer names the limit plan-rounds, which no file sets; the name is in core:protocols/x.md"),
		},
		{"named-by-another-role", teamCase{core: withLimit("D"), includes: dev}, mergeWant{}},
		{
			"with-prompt",
			teamCase{core: withLimit("D"), includes: dev},
			mergeWant{msg: unknownLimit},
		},
	}
	sessions := map[string]string{"with-prompt": "members:\n  developer:\n    with: {prompt: \"{{limit.a}}\"}\n"}
	compared := testutil.CountCases(t, 6)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			_, err := team(t, tc.c.env(t), sessions[tc.name])
			tc.want.check(t, err)
		})
	}
}

func TestProtocolNames(t *testing.T) {
	t.Parallel()

	bad := func(path string) string { return path + badName }
	f := func(path string) libFiles { return libFiles{path: "x"} }
	cases := []struct {
		name string
		c    teamCase
		want string
	}{
		{"underscore", teamCase{own: f("protocols/review_round.md")}, bad("project:protocols/review_round.md")},
		{"folder", teamCase{own: f("protocols/sub/x.md")}, bad("project:protocols/sub")},
		{"readme", teamCase{own: f("protocols/README.md")}, bad("project:protocols/README.md")},
		{"ds-store", teamCase{own: f("protocols/.DS_Store")}, bad("project:protocols/.DS_Store")},
		{"extension", teamCase{ext1: f("protocols/x.txt")}, bad("ext1:protocols/x.txt")},
		{"core", teamCase{core: f("protocols/X.md")}, bad("core:protocols/X.md")},
		{
			"project-first",
			teamCase{own: f("protocols/B.md"), ext1: f("protocols/A.md")},
			bad("project:protocols/B.md"),
		},
		{
			"libraries-before-core",
			teamCase{ext2: f("protocols/B.md"), core: f("protocols/A.md")},
			bad("ext2:protocols/B.md"),
		},
		{
			"first-by-name",
			teamCase{own: libFiles{"protocols/B.md": "", "protocols/A.md": ""}},
			bad("project:protocols/A.md"),
		},
		{"good-name-not-read", teamCase{own: f("protocols/a-1.md")}, ""},
		{
			"before-members",
			teamCase{own: f("protocols/README.md"), includes: map[string][]string{mDev: {"fragments/absent.md"}}},
			bad("project:protocols/README.md"),
		},
	}
	compared := testutil.CountCases(t, 11)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			_, err := team(t, tc.c.env(t), "")
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var nerr *resolve.ProtocolNameError
			if err == nil || err.Error() != tc.want || !errors.As(err, &nerr) ||
				!errors.Is(err, resolve.ErrProtocolName) || nerr.File+badName != tc.want {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}

// TestProtocolNamesAfterHub shows that the hub of messages is checked before
// the file names.
func TestProtocolNamesAfterHub(t *testing.T) {
	t.Parallel()

	env := teamCase{own: libFiles{"protocols/A.md": ""}}.env(t)
	_, err := team(t, env, "messages: {hub: ghost}\n")
	if !errors.Is(err, resolve.ErrHub) {
		t.Fatalf("error %v, want a hub error", err)
	}
}

func TestMemberRoles(t *testing.T) {
	t.Parallel()

	files := teamCase{
		own: libFiles{
			"fragments/r.md": includeOf(coreX+mLead) + "\n",
			patchFile: "patches: core:personas/developer\nprompt: " + includeText(coreX+mDev) +
				"\n",
		},
		core: libFiles{xPath: twoRoles()},
		includes: map[string][]string{
			mDev:  {"fragments/r.md", coreX + mDev},
			mLead: {coreX + mLead},
		},
	}
	replace := func(prompt string) string {
		return "members:\n  developer:\n    with: {" + prompt + "}\n"
	}
	// The developer also takes two roles of the core protocol: developer in its
	// persona, and member in the work folder text of the base persona.
	const member1 = "brief-report#member"
	both := []string{"brief-report#developer", member1, roleXDev, roleXLead}
	cases := []struct {
		name, session string
		want          []string
	}{
		{"sorted-without-repeats", "", both},
		{"replaced-prompt", replace("prompt_mode: replace, prompt: bare"), nil},
		{"null-prompt", replace("prompt: null"), nil},
		{
			"replaced-with-a-role", replace("prompt_mode: replace, prompt: " + includeText(coreX+mLead)),
			[]string{roleXLead},
		},
		{"appended", replace("prompt: more"), both},
		{"empty-prompt", replace(`prompt: ""`), both},
	}
	compared := testutil.CountCases(t, 6)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			tm, err := team(t, files.env(t), tc.session)
			if err != nil {
				t.Fatal(err)
			}
			dev := member(t, tm, mDev)
			if !slices.Equal(dev.ProtocolRoles, tc.want) || (dev.ProtocolRoles == nil) != (tc.want == nil) {
				t.Fatalf("roles %q, want %q", dev.ProtocolRoles, tc.want)
			}
			other := member(t, tm, mReview).ProtocolRoles
			if !slices.Equal(other, []string{member1, "review-round#reviewer"}) {
				t.Fatalf("roles of the reviewer %q", other)
			}
			// A dropped include still lists its file.
			if !slices.ContainsFunc(dev.Sources, func(s resolve.Source) bool { return s.Path == xPath }) {
				t.Fatalf("sources %+v lack %s", dev.Sources, xPath)
			}
		})
	}
}

// TestRoleTexts shows that each include gets the text of the file it names,
// with the needs of each file.
func TestRoleTexts(t *testing.T) {
	t.Parallel()

	c := teamCase{
		own:  libFiles{xPath: protocolFile("roles: {developer: {}}", "## developer\nOwn text.\n")},
		core: libFiles{xPath: twoRoles()},
		includes: map[string][]string{
			mDev:    {coreX + mDev},
			mLead:   {coreX + mLead},
			mReview: {xPath + "#developer"},
		},
	}
	tm, err := team(t, c.env(t), "")
	if err != nil {
		t.Fatal(err)
	}
	compared := testutil.CountCases(t, 2)
	for name, want := range map[string]string{mDev: "\nD\n", mReview: "\nOwn text.\n"} {
		compared()
		if got := member(t, tm, name).Prompt; !strings.Contains(got, want) {
			t.Errorf("%s: prompt lacks %q", name, want)
		}
	}
}

func TestRoleNeeds(t *testing.T) {
	t.Parallel()

	x := libFiles{
		xPath: protocolFile("roles: {lead: {}, developer: {needs: [lead]}, reviewer: {needs: [lead, developer]}}",
			"## lead\nL\n## developer\nD\n## reviewer\nR\n"),
		"protocols/a.md": protocolFile("roles: {developer: {needs: [qa]}, qa: {}}", "## developer\nD\n## qa\nQ\n"),
		"protocols/z.md": protocolFile("roles: {lead: {}}", "## lead\nZ\n"),
	}
	const (
		devInc  = coreX + mDev
		leadInc = coreX + mLead
		revInc  = coreX + mReview
		zLead   = "core:protocols/z.md#lead"
	)
	need := func(member, protocol, role, needed string) string {
		return "member " + member + ": protocol " + protocol + ": role " + role + " needs a member with the role " +
			needed + ", and the team has none; the need is in core:protocols/" + protocol + ".md"
	}
	noHub := "messages: null\nmembers:\n  lead: null\n"
	type inc = map[string][]string
	cases := []struct {
		name     string
		includes inc
		session  string
		want     string
	}{
		{"unmet", inc{mDev: {devInc}}, "", need(mDev, "x", mDev, mLead)},
		{"met", inc{mDev: {devInc}, mLead: {leadInc}}, "", ""},
		{"met-by-itself", inc{mDev: {leadInc, devInc}}, "", ""},
		// The developer also takes a core role, whose protocol comes first.
		{"removed-member", inc{mDev: {devInc}, mLead: {leadInc}}, noHub, need(mDev, "brief-report", mDev, mLead)},
		{"two-on-one-role", inc{mDev: {devInc}, mReview: {devInc}, mLead: {leadInc}}, "", ""},
		{"another-name", inc{mDev: {devInc}, mReview: {leadInc}}, "", ""},
		{"other-protocol-lead", inc{mDev: {devInc}, mReview: {zLead}}, "", need(mDev, "x", mDev, mLead)},
		{"need-order", inc{mReview: {revInc}}, "", need(mReview, "x", mReview, mDev)},
		{"two-needs-one-met", inc{mReview: {revInc}, mDev: {devInc}}, "", need(mDev, "x", mDev, mLead)},
		{"member-order", inc{mReview: {revInc}, mDev: {devInc}, mLead: {}}, "", need(mDev, "x", mDev, mLead)},
		{
			"protocol-order",
			inc{mDev: {devInc, "core:protocols/a.md#developer"}},
			"",
			need(mDev, "a", mDev, "qa"),
		},
		{
			"dropped-role",
			inc{mDev: {devInc}},
			"members:\n  developer:\n    with: {prompt_mode: replace, prompt: bare}\n", "",
		},
		{
			"one-member",
			inc{mDev: {devInc}},
			"messages: null\nmembers:\n  lead: null\n  reviewer: null\n", need(mDev, "brief-report", mDev, mLead),
		},
		{
			"session-adds-the-role",
			inc{mDev: {devInc}},
			"members:\n  lead:\n    with: {prompt: " + includeText(leadInc) + "}\n", "",
		},
	}
	compared := testutil.CountCases(t, 14)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			compared()
			_, err := team(t, teamCase{core: x, includes: tc.includes}.env(t), tc.session)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var nerr *resolve.RoleNeedError
			if err == nil || err.Error() != tc.want || !errors.As(err, &nerr) || !errors.Is(err, resolve.ErrRoleNeed) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
			if nerr.Member == "" || nerr.Role == "" || nerr.Need == "" || len(nerr.Files) != 1 {
				t.Fatalf("role need error = %+v", nerr)
			}
		})
	}
}

// TestRoleNeedsBeforeRoots shows that the needs of the roles are checked
// before the roots: the work root of each case is inside the project root.
func TestRoleNeedsBeforeRoots(t *testing.T) {
	t.Parallel()

	compared := testutil.CountCases(t, 2)
	for name, tc := range map[string]struct {
		includes map[string][]string
		want     error
	}{
		"need-not-met": {map[string][]string{mDev: {coreX + mDev}}, resolve.ErrRoleNeed},
		"need-met": {
			map[string][]string{mDev: {coreX + mDev}, mLead: {coreX + mLead}}, resolve.ErrWorkRootInRoot,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			compared()
			env := teamCase{core: libFiles{xPath: twoRoles()}, includes: tc.includes}.env(t)
			env.DataDir = filepath.Join(env.Project.Root, "data")
			_, err := team(t, env, "")
			if !errors.Is(err, tc.want) {
				t.Fatalf("error %v, want %v", err, tc.want)
			}
		})
	}
}

func TestProtocolSources(t *testing.T) {
	t.Parallel()

	c := teamCase{
		core: libFiles{xPath: protocolFile("roles: {lead: {}, developer: {needs: [lead]}}\nlimits: {b: 2}",
			"## lead\nL\n## developer\nD {{limit.b}}\n")},
		ext1: libFiles{xPath: protocolFile("roles: {developer: {needs: [qa]}, qa: {}}", "## qa\nQ\n")},
		ext2: libFiles{xPath: protocolFile("limits: {b: 5}", "")},
		own:  libFiles{xPath: protocolFile("roles: {lead: {needs: [qa]}}", "")},
		includes: map[string][]string{
			mDev:    {coreX + mDev},
			mLead:   {coreX + mLead},
			mReview: {"ext1:" + xPath + "#qa"},
		},
	}
	tm, err := team(t, c.env(t), "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		mDev:    {libCore, libOne, libTwo},
		mLead:   {libCore, libProject},
		mReview: {libOne},
	}
	compared := testutil.CountCases(t, 3)
	for name, libs := range want {
		compared()
		var got []string
		for _, s := range member(t, tm, name).Sources {
			if s.Path == xPath {
				got = append(got, s.Library)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, libs) {
			t.Errorf("%s: protocol sources of %q, want %q", name, got, libs)
		}
	}
}
