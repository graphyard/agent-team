// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/claude"
	"github.com/graphyard/agent-team/internal/resolve"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	allow     = "allow"
	deny      = "deny"
	keyDeny   = "deny"
	toolSend  = "SendMessage"
	toolList  = "ListAgents"
	developer = "t-developer-RUN"
	leadName  = "t-lead-RUN"
	memberA   = "t-a-RUN"
	memberB   = "t-b-RUN"
	// editSession is the deny rule for the session folder of dir, for a
	// member with recipients.
	editSession = "Edit(//t/**)"
	// projectRoot and workRoot are the project root and the work root that
	// TestMapMessages passes to Map.
	projectRoot = "/p"
	workRoot    = "/w"
	// udsAddress is the address of a sender, as a received message shows it.
	udsAddress = "uds:/run/user/1000/cc-socks/3133398.sock"
	// replyByName is the sentence that starts the reason of the hook for a
	// uds: address.
	replyByName = "Reply to a member by its session name (the `from-name` of a message), " +
		"never by the `uds:` address in `from`."
)

// editSettings returns the deny rules for the Claude settings files of the
// project root /p and of each worktree of the work root /w, for a member
// with recipients, sorted.
func editSettings() []string {
	return []string{
		"Edit(//p/.claude/settings.json)",
		"Edit(//p/.claude/settings.local.json)",
		"Edit(//w/*/worktrees/*/.claude/settings.json)",
		"Edit(//w/*/worktrees/*/.claude/settings.local.json)",
	}
}

// outside returns rules and the tools that each member is denied, sorted,
// without repeats.
func outside(rules ...string) []string {
	out := slices.Concat(rules, []string{
		"Artifact", "ArtifactCheck", "ArtifactComments", "ArtifactData", "CronCreate", "CronDelete", "CronList",
		"DesignSync", toolList, "PushNotification", "RemoteTrigger", "SavePlugin", "SendToProject",
		"SendToProjectContext", "mcp__claude-in-chrome",
	})
	slices.Sort(out)
	return slices.Compact(out)
}

// withSettings returns the sorted deny list of a member with recipients:
// rules, editSession, editSettings and the tools of outside.
func withSettings(rules ...string) []string {
	return outside(slices.Concat(rules, []string{editSession}, editSettings())...)
}

// hookEntry is one entry of hooks.PreToolUse in settings.json.
type hookEntry struct {
	Matcher string           `json:"matcher"`
	Hooks   []map[string]any `json:"hooks"`
}

// permissions holds the deny list of settings.json.
type permissions struct {
	Deny []string `json:"deny"`
}

// messageSettings holds the keys of settings.json that messages change.
type messageSettings struct {
	CrossSessionInbound *string                `json:"crossSessionInbound"` //nolint:tagliatelle // Claude's key.
	Hooks               map[string][]hookEntry `json:"hooks"`
	Permissions         permissions            `json:"permissions"`
}

// readSettings decodes the settings.json data and fails t on an error.
func readSettings(t *testing.T, data []byte) messageSettings {
	t.Helper()
	var s messageSettings
	err := json.Unmarshal(data, &s)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// hookCommand returns the command of the one SendMessage hook of s, or ""
// when s does not have exactly one such hook.
func hookCommand(s messageSettings) string {
	var found []string
	for _, entry := range s.Hooks["PreToolUse"] {
		if entry.Matcher != toolSend {
			continue
		}
		for _, h := range entry.Hooks {
			command, ok := h["command"].(string)
			if !ok || h["type"] != "command" {
				return ""
			}
			found = append(found, command)
		}
	}
	if len(s.Hooks) != 1 || len(found) != 1 {
		return ""
	}
	return found[0]
}

// runHook runs cmd with stdin and returns the hookSpecificOutput of its
// decision. It fails t when the command exits with a status other than 0, is too
// slow for a team, or prints no PreToolUse decision.
func runHook(t *testing.T, cmd *exec.Cmd, stdin string) map[string]string {
	t.Helper()
	cmd.Stdin = strings.NewReader(stdin)
	stdout, err := hookOutputWithin(cmd, productLimit)
	if err != nil {
		t.Fatalf("hook with input %q: %v", stdin, err)
	}
	return hookOutput(t, stdin, stdout)
}

// hookOutput returns the hookSpecificOutput of the decision stdout of a hook
// run with stdin.
func hookOutput(t *testing.T, stdin string, stdout []byte) map[string]string {
	t.Helper()
	out, err := parseHookOutput(stdout)
	if err != nil {
		t.Fatalf("hook with input %q printed %q: %v", stdin, stdout, err)
	}
	return out
}

// parseHookOutput returns the hookSpecificOutput of the decision stdout of a
// hook. stdout must be one JSON object with the event PreToolUse.
func parseHookOutput(stdout []byte) (map[string]string, error) {
	var d map[string]map[string]string
	err := json.Unmarshal(stdout, &d)
	if err != nil {
		return nil, fmt.Errorf("read the output as JSON: %w", err)
	}
	out := d["hookSpecificOutput"]
	if out["hookEventName"] != "PreToolUse" {
		return nil, fmt.Errorf("%w: %q", errNotPreToolUse, out["hookEventName"])
	}
	return out, nil
}

var errNotPreToolUse = errors.New("the event of the decision is not PreToolUse")

// python returns the path of python3. It fails t when python3 is missing.
func python(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("python3")
	if err != nil {
		t.Fatalf("the hook needs python3: %v", err)
	}
	return p
}

// writeHook writes the hook of member with recipients to a temporary file
// and returns its path.
func writeHook(t *testing.T, member string, recipients []string) string {
	t.Helper()
	script := filepath.Join(t.TempDir(), "send-message.py")
	writeScript(t, script, claude.SendMessageHook(member, recipients))
	return script
}

// sendInput returns the hook input of a SendMessage call to a name, as
// Claude Code sends it, with the values to and recipient, each as JSON.
func sendInput(to, recipient string) string {
	return toolInput(`"type": "message", "recipient_kind": "name", "to": ` + to + `, "recipient": ` + recipient)
}

// toolInput returns the hook input whose tool_input object holds keys, a
// list of JSON object members.
func toolInput(keys string) string {
	return `{"tool_input": {` + keys + `}}`
}

func TestHookScript(t *testing.T) {
	t.Parallel()
	const reason = developer + " can send messages only to " + leadName
	script := writeHook(t, developer, []string{leadName})
	const lead, reviewer = `"` + leadName + `"`, `"t-reviewer-RUN"`
	const toLead = `"to": ` + lead + `, "recipient": ` + lead
	cases := []struct {
		name, stdin, want string
	}{
		{"recipient in list", sendInput(lead, lead), allow},
		{"recipient not in list", sendInput(reviewer, reviewer), deny},
		{"shared name identifier", sendInput(`"t-lead-RUN [a1b2]"`, `"t-lead-RUN [a1b2]"`), deny},
		{"own name", sendInput(`"`+developer+`"`, `"`+developer+`"`), deny},
		{"empty input", "", deny},
		{"not json", "not json", deny},
		{"empty object", "{}", deny},
		{"json list", "[]", deny},
		{"tool input not an object", `{"tool_input": "t-lead-RUN"}`, deny},
		{"number recipient", sendInput("3", "3"), deny},
		{"number recipient key", sendInput(lead, "3"), deny},
		{"list recipient", sendInput("["+lead+"]", "["+lead+"]"), deny},
		{"keys differ", sendInput(lead, reviewer), deny},
		{"keys differ other way", sendInput(reviewer, lead), deny},
		{"only to", `{"tool_input": {"to": "t-lead-RUN"}}`, deny},
		{"only recipient", `{"tool_input": {"recipient": "t-lead-RUN"}}`, deny},
		{"missing type", toolInput(`"recipient_kind": "name", ` + toLead), deny},
		{"type broadcast", toolInput(`"type": "broadcast", "recipient_kind": "name", ` + toLead), deny},
		{"missing recipient kind", toolInput(`"type": "message", ` + toLead), deny},
		{"recipient kind id", toolInput(`"type": "message", "recipient_kind": "id", ` + toLead), deny},
		{"recipient kind session", toolInput(`"type": "message", "recipient_kind": "session", ` + toLead), deny},
		{"number to", sendInput("3", lead), deny},
		{"null to", sendInput("null", lead), deny},
		{"list to with a uds address", sendInput(`["uds:/x"]`, lead), deny},
		{"missing to", toolInput(`"type": "message", "recipient_kind": "name", "recipient": ` + lead), deny},
		{"uds inside a name", sendInput(`"t-lead-RUN uds:"`, `"t-lead-RUN uds:"`), deny},
	}
	compared := testutil.CountCases(t, 26)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkDecision(t, script, c.stdin, c.want, reason)
		})
	}
}

// TestHookScriptUDS checks that the hook denies each call whose to or
// recipient is a uds: address, with the reason that says to reply by name.
func TestHookScriptUDS(t *testing.T) {
	t.Parallel()
	const reason = replyByName + " " + developer + " can send messages only to " + leadName
	script := writeHook(t, developer, []string{leadName})
	const lead, uds = `"` + leadName + `"`, `"` + udsAddress + `"`
	// sendBoth is a call to a name whose to and recipient are both value.
	sendBoth := func(value string) string { return sendInput(value, value) }
	// merged is the hook input that Claude Code 2.1.348 sent for a call to a
	// uds: address: the keys of the model and the keys that Claude Code adds
	// (docs/35-member-messages.md, section 4).
	const merged = `{"hook_event_name": "PreToolUse", "tool_name": "SendMessage", "tool_input": {` +
		`"to": "uds:/run/user/1000/cc-socks/999999.sock", "summary": "probe", "message": "probe", ` +
		`"type": "message", "recipient": "uds:/run/user/1000/cc-socks/999999.sock", ` +
		`"recipient_kind": "session", "content": "probe"}}`
	cases := []struct{ name, stdin string }{
		{"merged form of Claude Code 2.1.348", merged},
		{"model form", toolInput(`"to": ` + uds + `, "message": "m", "summary": "s"`)},
		{
			"form with a session kind",
			toolInput(`"type": "message", "recipient": ` + uds + `, "recipient_kind": "session", "content": "c"`),
		},
		{"kind name", sendBoth(uds)},
		{"kind missing", toolInput(`"type": "message", "to": ` + uds + `, "recipient": ` + uds)},
		{"the scheme alone", sendBoth(`"uds:"`)},
		{"upper case", sendBoth(`"UDS:/x"`)},
		{"leading spaces", sendBoth(`"  uds:/x"`)},
		{"leading line break and tab", sendBoth(`"\n\tuds:/x"`)},
		{"to is a name, recipient is uds", sendInput(lead, uds)},
		{"recipient is a name, to is uds", sendInput(uds, lead)},
		{"to is a number, recipient is uds", sendInput("3", uds)},
		{"only to", toolInput(`"to": ` + uds)},
		{"only recipient", toolInput(`"recipient": ` + uds)},
	}
	compared := testutil.CountCases(t, 14)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			checkDecision(t, script, c.stdin, deny, reason)
		})
	}
}

// TestHookScriptNeverAllowsUDS checks that the hook denies a uds: address
// that its own list of recipients holds, and still allows a name of the list.
func TestHookScriptNeverAllowsUDS(t *testing.T) {
	t.Parallel()
	recipients := []string{leadName, udsAddress, "  uds:/x", "UDS:/x"}
	script := writeHook(t, developer, recipients)
	reason := replyByName + " " + developer + " can send messages only to " + strings.Join(recipients, ", ")
	compared := testutil.CountCases(t, 4)
	for _, to := range recipients {
		t.Run(to, func(t *testing.T) {
			t.Parallel()
			defer compared()
			want := deny
			if to == leadName {
				want = allow
			}
			quoted := `"` + to + `"`
			checkDecision(t, script, sendInput(quoted, quoted), want, reason)
		})
	}
}

func TestHookScriptRecipients(t *testing.T) {
	t.Parallel()
	script := writeHook(t, leadName, []string{memberA, memberB})
	const reason = leadName + " can send messages only to t-a-RUN, t-b-RUN"
	compared := testutil.CountCases(t, 4)
	for _, c := range []struct{ to, want, reason string }{
		{memberA, allow, reason},
		{memberB, allow, reason},
		{"t-c-RUN", deny, reason},
		{udsAddress, deny, replyByName + " " + reason},
	} {
		t.Run(c.to, func(t *testing.T) {
			t.Parallel()
			defer compared()
			to := `"` + c.to + `"`
			checkDecision(t, script, sendInput(to, to), c.want, c.reason)
		})
	}
}

// checkDecision runs the hook script with stdin and checks that it decides
// want and, for a denial, gives reason.
func checkDecision(t *testing.T, script, stdin, want, reason string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), python(t), "-I", script) //nolint:gosec // G204: python3 on the test hook
	got := runHook(t, cmd, stdin)
	if got["permissionDecision"] != want {
		t.Errorf("decision = %q, want %q", got["permissionDecision"], want)
	}
	if want == deny && got["permissionDecisionReason"] != reason {
		t.Errorf("reason = %q, want %q", got["permissionDecisionReason"], reason)
	}
}

func TestMapMessages(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		deny       []any
		recipients []string
		wantDeny   []string
	}{
		{
			"persona denies send",
			[]any{toolSend, toolFetch},
			[]string{leadName},
			withSettings(toolFetch),
		},
		{"persona denies both", []any{toolList, toolSend}, []string{leadName}, withSettings()},
		{"persona denies neither", []any{}, []string{memberA, memberB}, withSettings()},
		{"persona denies session folder", []any{editSession}, []string{leadName}, withSettings()},
		{"persona denies a settings file", []any{editSettings()[0]}, []string{leadName}, withSettings()},
		{"no recipients", []any{toolSend, toolFetch}, nil, outside(toolSend, toolFetch)},
		{"empty recipients", []any{toolSend, toolFetch}, []string{}, outside(toolSend, toolFetch)},
		{"no recipients, no deny", []any{}, nil, outside(toolSend)},
		{"no recipients, persona denies neither", []any{toolAgent}, nil, outside(toolAgent, toolSend)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := full()
			m.SessionName = developer
			m.Recipients = c.recipients
			m.Persona["tools"] = map[string]any{keyDeny: c.deny}
			paths := claude.Paths{SessionDir: sessionDir, MemberDir: dir, Root: projectRoot, WorkRoot: workRoot}
			out, err := claude.Map(m, paths)
			if err != nil {
				t.Fatal(err)
			}
			checkMessageArgs(t, out.Args, c.wantDeny)
			if !slices.Equal(out.Effective.Tools.Deny, c.wantDeny) {
				t.Errorf("effective deny = %q, want %q", out.Effective.Tools.Deny, c.wantDeny)
			}
			checkMessageSettings(t, out, c.recipients, c.wantDeny)
		})
	}
}

// TestMapMessagesNoRoots checks that a member with recipients gets no deny
// rule for the settings files of the project or of the worktrees when Map
// has no project root or no work root.
func TestMapMessagesNoRoots(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, root, work string
		want             []string
	}{
		{"neither", "", "", outside(editSession)},
		{"no work root", projectRoot, "", outside(slices.Concat([]string{editSession}, editSettings()[:2])...)},
		{"no root", "", workRoot, outside(slices.Concat([]string{editSession}, editSettings()[2:])...)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			paths := claude.Paths{SessionDir: sessionDir, MemberDir: dir, Root: c.root, WorkRoot: c.work}
			out, err := claude.Map(hookMember(), paths)
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Clone(out.Effective.Tools.Deny)
			slices.Sort(c.want)
			if !slices.Equal(got, c.want) {
				t.Errorf("deny = %q, want %q", got, c.want)
			}
		})
	}
}

// checkMessageArgs checks that args pass --name t-developer-RUN and the
// deny list wantDeny.
func checkMessageArgs(t *testing.T, args, wantDeny []string) {
	t.Helper()
	if i := slices.Index(args, "--name"); i < 0 || i+1 >= len(args) || args[i+1] != developer {
		t.Errorf("args = %q, want --name %s", args, developer)
	}
	got := ""
	if i := slices.Index(args, "--disallowed-tools"); i >= 0 {
		if i+1 >= len(args) {
			t.Fatalf("args = %q end with --disallowed-tools", args)
		}
		got = args[i+1]
	}
	if got != strings.Join(wantDeny, ",") {
		t.Errorf("--disallowed-tools = %q, want %q", got, wantDeny)
	}
}

// checkMessageSettings checks the settings.json and the hook of out: with
// recipients, the inbound setting, the SendMessage hook entry and the script;
// with no recipients, none of them. The settings deny list must be wantDeny.
func checkMessageSettings(t *testing.T, out *claude.Output, recipients, wantDeny []string) {
	t.Helper()
	s := readSettings(t, out.Settings)
	if !slices.Equal(s.Permissions.Deny, wantDeny) {
		t.Errorf("settings deny = %q, want %q", s.Permissions.Deny, wantDeny)
	}
	if len(recipients) == 0 {
		send := slices.ContainsFunc(s.Hooks["PreToolUse"], func(e hookEntry) bool { return e.Matcher == toolSend })
		if s.CrossSessionInbound != nil || send || out.Hook != nil {
			t.Errorf("no recipients: settings %s, hook %q", out.Settings, out.Hook)
		}
		return
	}
	if s.CrossSessionInbound == nil || *s.CrossSessionInbound != "accept" {
		t.Errorf("crossSessionInbound = %v", s.CrossSessionInbound)
	}
	const want = `trap 'echo '\''t-developer-RUN: the send-message hook could not run'\'' >&2; exit 2' EXIT; ` +
		"command -p python3 -I '" + dir + "/claude/hooks/send-message.py' && trap - EXIT"
	if got := hookCommand(s); got != want {
		t.Errorf("hook command = %q, want %q in %s", got, want, out.Settings)
	}
	if out.Hook == nil {
		t.Error("hook script is nil")
	}
}

// hookMember returns the member dev that can send messages to the lead.
func hookMember() *resolve.Member {
	return &resolve.Member{
		Name: "dev", SessionName: developer, Recipients: []string{leadName},
		Persona: map[string]any{keyModel: map[string]any{keyName: modelOpus, keyEffort: effHigh}, keyMode: "auto"},
	}
}

// quotedName is a session name with a single quote, a space and a double quote.
const quotedName = `t-it's a "dev"-RUN`

// quotedHook writes the send-message hook of a member whose folder has a space and a
// single quote and whose name is quotedName, with the state folder state, and returns
// it.
func quotedHook(t *testing.T, state string) guardHook {
	t.Helper()
	memberDir := filepath.Join(t.TempDir(), "it's a dir", "dev")
	m := hookMember()
	m.SessionName = quotedName
	out, err := claude.Map(m, claude.Paths{SessionDir: filepath.Dir(memberDir), MemberDir: memberDir, StateDir: state})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(memberDir, "claude", filepath.FromSlash(claude.HookFile))
	writeScript(t, path, out.Hook)
	return guardHook{command: hookCommand(readSettings(t, out.Settings)), script: path}
}

// TestHookCommandQuoting runs the settings command of a member whose folder, state
// folder and name have quotes and spaces with sh -c, as Claude Code runs a hook:
// once with its script, and once with no script.
func TestHookCommandQuoting(t *testing.T) {
	t.Parallel()
	state := filepath.Join(t.TempDir(), "it's a state")
	h := quotedHook(t, state)
	run := func() *exec.Cmd { return shellCommand(t, h.command, filepath.Dir(python(t))+":"+systemPath) }
	stdin := sendInput(`"`+leadName+`"`, `"`+leadName+`"`)
	if got := runHook(t, run(), stdin); got["permissionDecision"] != allow {
		t.Errorf("command %q: decision %v", h.command, got)
	}
	err := os.Remove(h.script)
	if err != nil {
		t.Fatal(err)
	}
	stderr := expectExit(t, run(), stdin, 2)
	const failure = "the send-message hook could not run"
	checkOneLine(t, quotedName, stderr, quotedName+": "+failure+"\n")
	lines := readRefusals(t, filepath.Join(state, "refusals-dev.log"))
	if len(lines) != 1 || lines[0].Member != quotedName || lines[0].Rule != ruleRun || lines[0].Reason != failure {
		t.Errorf("log = %+v, want one line of rule %s for %q", lines, ruleRun, quotedName)
	}
}

// TestMapMessagesSessionDir checks that the Edit deny rule of a member with
// recipients names the session folder that Map gets, not a folder that Map
// finds from the member folder. An empty session folder denies each edit.
func TestMapMessagesSessionDir(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, session, rule string }{
		{"session folder", "/s", "Edit(//s/**)"},
		{"no session folder", "", "Edit(//**)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out, err := claude.Map(hookMember(), claude.Paths{SessionDir: c.session, MemberDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			want := outside(c.rule)
			if !slices.Equal(out.Effective.Tools.Deny, want) {
				t.Errorf("deny = %q, want %q", out.Effective.Tools.Deny, want)
			}
		})
	}
}

// TestMapMessagesSessionFolder checks that the Edit deny rule of a member
// with recipients covers the hook and the settings of each member of the
// session, also of another member.
func TestMapMessagesSessionFolder(t *testing.T) {
	t.Parallel()
	out, err := claude.Map(hookMember(), claude.Paths{SessionDir: sessionDir, MemberDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	var folders []string
	for _, rule := range out.Effective.Tools.Deny {
		if f, ok := strings.CutPrefix(rule, "Edit(/"); ok && strings.HasSuffix(f, "/**)") {
			folders = append(folders, strings.TrimSuffix(f, "**)"))
		}
	}
	for _, path := range []string{
		dir + "/claude/" + claude.HookFile,
		dir + "/claude/settings.json",
		"/t/machines/local/lead/claude/" + claude.HookFile,
		"/t/machines/local/lead/claude/settings.json",
		"/t/machines/other/reviewer/claude/settings.json",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			if !slices.ContainsFunc(folders, func(f string) bool { return strings.HasPrefix(path, f) }) {
				t.Errorf("no Edit deny rule of %q covers %s", out.Effective.Tools.Deny, path)
			}
		})
	}
}
