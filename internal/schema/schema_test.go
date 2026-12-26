// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package schema_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/graphyard/agent-team/internal/schema"
	"github.com/graphyard/agent-team/internal/testutil"
	corelib "github.com/graphyard/agent-team/library"
)

// keyPrompt is the persona key of the prompt.
const keyPrompt = "prompt"

// keyMessages is the team key of the messages setting.
const keyMessages = "messages"

func decode(t *testing.T, src string) any {
	t.Helper()

	var doc any
	err := yaml.Unmarshal([]byte(src), &doc)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestDecodeYAML checks that a file has one document at most, and that an error in
// the text behind it counts.
func TestDecodeYAML(t *testing.T) {
	t.Parallel()
	const one, many = "a: 1\n", "yaml: more than one document"
	value := map[string]any{"a": 1}
	tests := []struct {
		name, data string
		want       map[string]any
		err        string // err is the start of the error without the file; "" is none.
	}{
		{"one document", one, value, ""},
		{"a start line", "---\n" + one, value, ""},
		{"an end line", one + "...\n", value, ""},
		{"an end line and a comment", one + "...\n\n# b: 2\n", value, ""},
		{"comments and blank lines behind", one + "\n# b: 2\n\n", value, ""},
		{"a byte order mark", "\ufeff" + one, value, ""},
		{"no text", "", nil, ""},
		{"only a comment", "# a: 1\n", nil, ""},
		{"null", "null\n", nil, ""},
		{"a second document", one + "---\nb: 2\n", nil, many},
		{"a second document after an end line", one + "...\n---\nb: 2\n", nil, many},
		{"an empty second document", one + "---\n", nil, many},
		{"a second document with a comment", one + "---\n# b: 2\n", nil, many},
		{"a second document after an empty one", "---\n---\nb: 2\n", nil, many},
		{"an error behind the first document", one + "---\nb: [\n", nil, "yaml: line "},
		{"an error in the first document", "a: [\n", nil, "yaml: line "},
		{"a wrong type", "[1]\n", nil, "yaml: unmarshal errors:"},
	}
	compared := testutil.CountCases(t, 17)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			var got map[string]any
			err := schema.DecodeYAML("f.yaml", []byte(tt.data), &got)
			if tt.err == "" {
				if err != nil || !maps.Equal(got, tt.want) {
					t.Errorf("got %v, %v, want %v", got, err, tt.want)
				}
				return
			}
			if err == nil || !strings.HasPrefix(err.Error(), "f.yaml: "+tt.err) ||
				errors.Is(err, schema.ErrManyDocuments) != (tt.err == many) {
				t.Errorf("err = %v, want f.yaml: %s, and ErrManyDocuments for a second document", err, tt.err)
			}
		})
	}
}

// TestDecodeYAMLNotPointer checks each out that cannot take a value, also for a file with
// no document.
func TestDecodeYAMLNotPointer(t *testing.T) {
	t.Parallel()
	var none *map[string]any
	compared := testutil.CountCases(t, 3*2)
	for name, out := range map[string]any{"nil": nil, "a nil pointer": none, "no pointer": map[string]any{}} {
		for _, data := range []string{"a: 1\n", ""} {
			t.Run(fmt.Sprintf("%s/%d bytes", name, len(data)), func(t *testing.T) {
				t.Parallel()
				defer compared()
				err := schema.DecodeYAML("f.yaml", []byte(data), out)
				if !errors.Is(err, schema.ErrNotPointer) || !strings.HasPrefix(err.Error(), "f.yaml: ") {
					t.Errorf("err = %v, want ErrNotPointer with the file", err)
				}
			})
		}
	}
}

func TestCheckVersion(t *testing.T) {
	t.Parallel()

	for _, v := range []int{0, 1, 2} {
		err := schema.CheckVersion("x.yaml", v)
		if err != nil {
			t.Fatalf("version %d: %v", v, err)
		}
	}
	err := schema.CheckVersion("lib/library.yaml", 3)
	want := "lib/library.yaml uses schema 3; this agent-team reads up to 2; upgrade agent-team"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
	var verr *schema.VersionError
	if !errors.Is(err, schema.ErrUnsupportedSchema) || !errors.As(err, &verr) || verr.Version != 3 {
		t.Fatalf("error does not match: %v", err)
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	const (
		goodMember = `{a: {persona: p}}`
		teamHead   = `{name: t, members: ` + goodMember + `, messages: `
		goodLib    = `{name: a, git: g, ref: v1}`
		goodModel  = `model: {name: opus, effort: high}`
		planHead   = `{provider: claude, permission_mode: plan, `
		goodLock   = `{name: a, git: g, ref: v1, kind: tag, commit: "` +
			`aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`
	)
	tests := []struct {
		name    string
		kind    schema.Kind
		doc     string
		wantErr string // empty means valid
	}{
		{"unknown key", schema.Persona, planHead + goodModel + `, mdl: 1}`, "mdl"},
		{"missing permission_mode", schema.Persona, `{provider: claude}`, "permission_mode"},
		{"missing provider", schema.Persona, `{permission_mode: plan, ` + goodModel + `}`, "provider"},
		{"valid persona", schema.Persona, planHead + goodModel + `}`, ""},
		{"missing model", schema.Persona, `{provider: claude, permission_mode: plan}`, "model"},
		{"missing effort", schema.Persona, planHead + `model: {name: opus}}`, "effort"},
		{
			"bad permission_mode", schema.Persona,
			`{provider: claude, permission_mode: default, ` + goodModel + `}`, "permission_mode",
		},
		{"layer allows null", schema.PersonaLayer, `{budget_usd: null}`, ""},
		{
			"persona rejects null",
			schema.Persona, planHead + goodModel + `, budget_usd: null}`, "budget_usd",
		},
		{"layer rejects zero budget", schema.PersonaLayer, `{budget_usd: 0}`, "budget_usd"},
		{"persona guard", schema.Persona, planHead + goodModel + `, guard: {git: worktree, status: true}}`, ""},
		{"persona guard coordinator", schema.Persona, planHead + goodModel + `, guard: {git: coordinator}}`, ""},
		{"persona guard other class", schema.Persona, planHead + goodModel + `, guard: {git: lead}}`, "git"},
		{"persona guard other key", schema.Persona, planHead + goodModel + `, guard: {sed: true}}`, "sed"},
		{"persona guard status text", schema.Persona, planHead + goodModel + `, guard: {status: "yes"}}`, "status"},
		{"layer guard status null", schema.PersonaLayer, `{guard: {status: null}}`, ""},
		{"layer guard null", schema.PersonaLayer, `{guard: null}`, ""},
		{"layer guard git null", schema.PersonaLayer, `{guard: {git: null}}`, ""},
		{"layer guard other class", schema.PersonaLayer, `{guard: {git: lead}}`, "git"},
		{"prompt text", schema.PersonaLayer, `{prompt: b}`, ""},
		{"prompt null", schema.PersonaLayer, `{prompt: null}`, ""},
		{"prompt list", schema.PersonaLayer, `{prompt: [{text: b}]}`, keyPrompt},
		{"persona prompt text", schema.Persona, planHead + goodModel + `, prompt: b}`, ""},
		{"persona prompt list", schema.Persona, planHead + goodModel + `, prompt: [b]}`, keyPrompt},
		{"persona prompt null", schema.Persona, planHead + goodModel + `, prompt: null}`, keyPrompt},
		{"prompt_mode replace", schema.PersonaLayer, `{prompt_mode: replace}`, ""},
		{"prompt_mode other", schema.PersonaLayer, `{prompt_mode: append}`, "prompt_mode"},
		{"team broker value", schema.TeamLayer, `{broker: {url: x}}`, "broker"},
		{"team broker null", schema.TeamLayer, `{broker: null}`, ""},
		{"team messages hub", schema.TeamLayer, `{messages: {hub: lead}}`, ""},
		{"team messages null", schema.TeamLayer, `{messages: null}`, ""},
		{"team messages hub number", schema.TeamLayer, `{messages: {hub: 3}}`, keyMessages},
		{"team messages other key", schema.TeamLayer, `{messages: {hub: lead, other: 1}}`, keyMessages},
		{"team messages hub number strict", schema.Team, teamHead + `{hub: 3}}`, keyMessages},
		{"team messages other key strict", schema.Team, teamHead + `{hub: lead, other: 1}}`, keyMessages},
		{"team machine", schema.TeamLayer, `{machine: remote}`, "machine"},
		{"team member null", schema.TeamLayer, `{members: {lead: null}}`, ""},
		{"member with extends", schema.TeamLayer, `{members: {lead: {persona: p, with: {extends: x}}}}`, "extends"},
		{"team member bad name", schema.TeamLayer, `{members: {Lead: null}}`, "Lead"},
		{"team without members", schema.Team, `{name: t, members: {}}`, "members"},
		{"team with member", schema.Team, `{name: t, members: ` + goodMember + `}`, ""},
		{"team rejects schema", schema.Team, `{name: t, schema: 1, members: ` + goodMember + `}`, "schema"},
		{"requires ok", schema.Library, `{name: x, requires: {core: ">=0.4", o: null}}`, ""},
		{"requires caret", schema.Library, `{name: x, requires: {core: "^0.4"}}`, "core"},
		{"library without name", schema.Library, `{schema: 1}`, "name"},
		{"project", schema.Project, `{libraries: [` + goodLib + `], default_team: "core:teams/default"}`, ""},
		{"project library missing ref", schema.Project, `{libraries: [{name: a, git: g}]}`, "ref"},
		{"lock", schema.Lock, `{core: {version: 0.1.0, content_hash: h}, libraries: [` + goodLock + `]}`, ""},
		{"short commit", schema.Lock, `{libraries: [{name: a, git: g, ref: v1, kind: tag, commit: abc}]}`, "commit"},
		{"unknown kind", schema.Kind("nope"), `{}`, "nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkValidate(t, tt.kind, tt.doc, tt.wantErr)
		})
	}
}

// TestValidateProtocol checks the schema of a protocol header. A bad name is
// also in a header that has both keys, so that the path of the message is the
// right one. The schema library walks the keys of a map in a random order, so
// each case runs many times.
func TestValidateProtocol(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, doc, wantErr string // an empty wantErr means valid
	}{
		{"full", `{roles: {lead: {}, reviewer: {needs: [lead]}}, limits: {plan_rounds: 3.0}}`, ""},
		{"limits only", `{limits: {a: 1}}`, ""},
		{"no key", `{}`, "/: minProperties: got 0, want 1"},
		{
			"bad role name with limits", `{roles: {Lead: {}}, limits: {a: 1}}`,
			"/roles: additional properties 'Lead' not allowed",
		},
		{
			"bad limit name with roles", `{roles: {lead: {}}, limits: {code-rounds: 1}}`,
			"/limits: additional properties 'code-rounds' not allowed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for range 100 {
				checkValidate(t, schema.Protocol, tt.doc, tt.wantErr)
			}
		})
	}
}

func TestValidateCapability(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    schema.Kind
		doc     string
		wantErr string // empty means valid
	}{
		{
			"capability", schema.Capability,
			`{description: d, mcp_servers: {s: {command: c}}, claude: {plugins: [plugins/x]}}`, "",
		},
		{
			"capability full", schema.Capability,
			`{mcp_servers: {s: {command: c, args: [a], env: {K: v}}}, env: {K: v}, ` +
				`tools: {allow: [Read], deny: [Bash]}}`, "",
		},
		{"capability server list", schema.Capability, `{mcp_servers: [s]}`, "mcp_servers"},
		{"capability server without command", schema.Capability, `{mcp_servers: {s: {args: [a]}}}`, "command"},
		{"capability server empty command", schema.Capability, `{mcp_servers: {s: {command: ""}}}`, "command"},
		{"capability server unknown key", schema.Capability, `{mcp_servers: {s: {command: c, cwd: d}}}`, "cwd"},
		{"capability env not string", schema.Capability, `{env: {K: [v]}}`, "env"},
		{"capability env bad key", schema.Capability, `{env: {"BAD KEY": v}}`, "BAD KEY"},
		{"capability env digit first", schema.Capability, `{env: {1X: v}}`, "1X"},
		{"capability env good key", schema.Capability, `{env: {_a1: v}}`, ""},
		{"persona layer env bad key", schema.PersonaLayer, `{env: {"BAD KEY": v}}`, "BAD KEY"},
		{"persona layer env null value", schema.PersonaLayer, `{env: {GOOD: null}}`, ""},
		{
			"persona env bad key", schema.Persona,
			`{provider: claude, permission_mode: plan, model: {name: o, effort: high}, env: {"A-B": v}}`, "A-B",
		},
		{"capability tools unknown key", schema.Capability, `{tools: {ask: [Read]}}`, "ask"},
		{"capability unknown", schema.Capability, `{claude: {skills: []}}`, "skills"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkValidate(t, tt.kind, tt.doc, tt.wantErr)
		})
	}
}

// checkValidate validates the YAML doc as kind. An empty wantErr means
// valid; otherwise the error must name the file and contain wantErr.
func checkValidate(t *testing.T, kind schema.Kind, doc, wantErr string) {
	t.Helper()
	err := schema.Validate(kind, "dir/f.yaml", decode(t, doc))
	if wantErr == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	if !strings.HasPrefix(err.Error(), "dir/f.yaml") || !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("got %q, want prefix dir/f.yaml and %q", err, wantErr)
	}
	var verr *schema.ValidationError
	if !errors.Is(err, schema.ErrInvalid) || !errors.As(err, &verr) || verr.File != "dir/f.yaml" {
		t.Fatalf("error does not match: %v", err)
	}
}

func TestErrorNamesPath(t *testing.T) {
	t.Parallel()

	doc := decode(t, `{provider: claude, permission_mode: plan, model: {name: opus, effort: huge}}`)
	err := schema.Validate(schema.Persona, "p.yaml", doc)
	if err == nil || !strings.HasPrefix(err.Error(), "p.yaml: /model/effort: ") {
		t.Fatalf("got %v", err)
	}
}

func TestYAMLIntsValidate(t *testing.T) {
	t.Parallel()

	doc := decode(t, `
name: default
members:
  lead: {persona: personas/lead}
herdr:
  shell: ["/bin/bash"]
  wait_timeout: 600
broker: null
machine: local
`)
	err := schema.Validate(schema.Team, "team.yaml", doc)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNilReceiverErrors(t *testing.T) {
	t.Parallel()

	var verr *schema.VersionError
	if !strings.Contains(verr.Error(), "unsupported") {
		t.Fatalf("got %q", verr.Error())
	}
	var invalid *schema.ValidationError
	if !strings.Contains(invalid.Error(), "invalid") {
		t.Fatalf("got %q", invalid.Error())
	}
}

func TestValidateUnencodableDocument(t *testing.T) {
	t.Parallel()

	err := schema.Validate(schema.Team, "t.yaml", make(chan int))
	if err == nil || !strings.HasPrefix(err.Error(), "t.yaml: ") {
		t.Fatalf("got %v", err)
	}
}

func TestCoreLibraryValidates(t *testing.T) {
	t.Parallel()

	files := map[string]schema.Kind{"library.yaml": schema.Library}
	for dir, kind := range map[string]schema.Kind{
		"personas": schema.PersonaLayer, "teams": schema.TeamLayer, "capabilities": schema.Capability,
	} {
		entries, err := fs.ReadDir(corelib.FS, dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			files[dir+"/"+e.Name()] = kind
		}
	}
	for name, kind := range files {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data, err := fs.ReadFile(corelib.FS, name)
			if err != nil {
				t.Fatal(err)
			}
			err = schema.Validate(kind, name, decode(t, string(data)))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
