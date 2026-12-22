// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve_test

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/resolve"
)

// handoffsHeading starts the generated section Hand-offs of each prompt.
const handoffsHeading = "## Hand-offs\n"

// noMessagesHandoffs is the section Hand-offs of each member of a team
// without messages.
const noMessagesHandoffs = handoffsHeading + `
Members do not send messages. The lead tells the user the path of each
brief, the start tip of its round and the member that it is for, and the
user passes them. Tell the user the path of each brief, the start tip of
its round and the member that it is for, if you are the lead.
`

// personaPrompt returns the prompt of m without its section Hand-offs, the
// persona part as it was before the section, and fails t when the prompt
// does not end with the section after one blank line.
func personaPrompt(t *testing.T, m *resolve.Member) string {
	t.Helper()
	i := strings.LastIndex(m.Prompt, handoffsHeading)
	if i < 0 {
		t.Fatalf("member %s: prompt %q has no section Hand-offs", m.Name, m.Prompt)
	}
	text := m.Prompt[:i]
	if text == "" {
		return ""
	}
	if !strings.HasSuffix(text, "\n\n") || strings.HasSuffix(text, "\n\n\n") {
		t.Fatalf("member %s: prompt %q has no single blank line before Hand-offs", m.Name, m.Prompt)
	}
	return strings.TrimSuffix(text, "\n")
}

func TestPersonaPrompt(t *testing.T) {
	t.Parallel()
	tests := []struct{ prompt, want string }{
		{"A\n\n" + noMessagesHandoffs, "A\n"},
		{noMessagesHandoffs, ""},
		{"A\n\n## Hand-offs\n\nB\n\n" + noMessagesHandoffs, "A\n\n## Hand-offs\n\nB\n"},
	}
	for _, tt := range tests {
		t.Run(tt.prompt, func(t *testing.T) {
			t.Parallel()
			if got := personaPrompt(t, &resolve.Member{Prompt: tt.prompt}); got != tt.want {
				t.Errorf("personaPrompt = %q, want %q", got, tt.want)
			}
		})
	}
}

// run returns the run part of the session names of the session id.
func run(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])[:6]
}

// handoffsTeam returns the source of the team t with the members lead,
// developer and reviewer and the extra team lines.
func handoffsTeam(extra string) string {
	return messagesTeam("  reviewer: {persona: \"ext:personas/tester\"}\n" + extra)
}

// hubHandoffs is the section Hand-offs of the hub lead of handoffsTeam in
// the run r.
func hubHandoffs(r string) string {
	return handoffsHeading + "\nYour Claude session is `t-lead-" + r + "`. The members of your team are\n" +
		"`t-developer-" + r + "`, `t-reviewer-" + r + "`." + `
Send each member the path of its brief and the start tip of its round by
message, for example "Your brief is ` + "`<path>`" + `. Its start tip is ` + "`<commit>`" + `."
Do not ask the user to pass a brief or a
report. Each member sends you the path of its report, review or verdict by
message.
` + sendTool
}

// memberHandoffs is the section Hand-offs of the member name of
// handoffsTeam in the run r.
func memberHandoffs(name, r string) string {
	hub := "`t-lead-" + r + "`"
	return handoffsHeading + "\nYour Claude session is `t-" + name + "-" + r +
		"`. Your team hands work over through\n" + hub + ". When your report, review or verdict is written, send " +
		hub + " one\nmessage with its path. Send no other message unless your brief says\nso.\n" + sendTool
}

// replyByName is the sentence that tells a member how to address a reply.
const replyByName = "Reply to a member by its session name (the `from-name` of a message), " +
	"never by the `uds:` address in `from`."

// sendTool ends the section Hand-offs of each member with recipients.
const sendTool = "`SendMessage` is a deferred tool: load it with the tool search\n" +
	"(`select:SendMessage`) before your first message.\n" +
	replyByName + "\n" +
	"Do not send a refused message by another path, such as `hc send`.\n" +
	"Report the refusal.\n"

// words returns text with each run of white space as one space.
func words(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func TestHandoffs(t *testing.T) {
	t.Parallel()
	const (
		msgs     = "messages: {hub: lead}\n"
		id1, id2 = "s1", "s2"
	)
	if run(id1) == run(id2) {
		t.Fatalf("run(%q) = run(%q) = %q", id1, id2, run(id1))
	}
	tests := []struct {
		name, extra, id string
		recipients      map[string][]string
		sections        map[string]string
		phrases         map[string][]string
	}{
		{
			name: "hub run 1", extra: msgs, id: id1,
			recipients: map[string][]string{
				lead:      {"t-developer-" + run(id1), "t-reviewer-" + run(id1)},
				developer: {"t-lead-" + run(id1)}, reviewer: {"t-lead-" + run(id1)},
			},
			sections: map[string]string{
				lead: hubHandoffs(run(id1)), developer: memberHandoffs(developer, run(id1)),
				reviewer: memberHandoffs(reviewer, run(id1)),
			},
			phrases: map[string][]string{
				lead: {
					"`t-developer-" + run(id1) + "`",
					"Send each member the path of its brief and the start tip of its round by message",
					"Do not send a refused message by another path", "(`select:SendMessage`)", replyByName,
				},
				developer: {
					"send `t-lead-" + run(id1) + "` one message", "Do not send a refused message by another path",
					"(`select:SendMessage`)", replyByName,
				},
			},
		},
		{
			name: "hub run 2", extra: msgs, id: id2,
			recipients: map[string][]string{
				lead:      {"t-developer-" + run(id2), "t-reviewer-" + run(id2)},
				developer: {"t-lead-" + run(id2)}, reviewer: {"t-lead-" + run(id2)},
			},
			sections: map[string]string{
				lead: hubHandoffs(run(id2)), developer: memberHandoffs(developer, run(id2)),
				reviewer: memberHandoffs(reviewer, run(id2)),
			},
		},
		{
			name: "no messages", id: id1,
			recipients: map[string][]string{lead: nil, developer: nil, reviewer: nil},
			sections: map[string]string{
				lead: noMessagesHandoffs, developer: noMessagesHandoffs, reviewer: noMessagesHandoffs,
			},
			phrases: map[string][]string{
				lead: {
					"Tell the user the path of each brief, the start tip of its round and the member that it is for",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, map[string]string{teamTFile: handoffsTeam(tt.extra)})
			team, err := f.env.Team(teamT, "", resolve.Vars{SessionID: tt.id})
			if err != nil {
				t.Fatal(err)
			}
			if len(team.Members) != len(tt.recipients) {
				t.Fatalf("got %d members, want %d", len(team.Members), len(tt.recipients))
			}
			for name, want := range tt.recipients {
				checkHandoffs(t, member(t, team, name), "t-"+name+"-"+run(tt.id), want, tt.sections[name],
					tt.phrases[name])
			}
		})
	}
}

// checkHandoffs checks the session name, the recipients, the section
// Hand-offs and the phrases of the prompt of m.
func checkHandoffs(t *testing.T, m *resolve.Member, session string, recipients []string, section string,
	phrases []string,
) {
	t.Helper()
	if m.SessionName != session {
		t.Errorf("%s: SessionName = %q, want %q", m.Name, m.SessionName, session)
	}
	if !slices.Equal(m.Recipients, recipients) || (recipients == nil) != (m.Recipients == nil) {
		t.Errorf("%s: Recipients = %#v, want %#v", m.Name, m.Recipients, recipients)
	}
	if got := handoffsSection(t, m); got != section {
		t.Errorf("%s: section = %q, want %q", m.Name, got, section)
	}
	for _, p := range phrases {
		if !strings.Contains(words(m.Prompt), p) {
			t.Errorf("%s: prompt has no %q", m.Name, p)
		}
	}
}

// handoffsSection returns the section Hand-offs after the persona text of
// the prompt of m, as personaPrompt splits it.
func handoffsSection(t *testing.T, m *resolve.Member) string {
	t.Helper()
	return strings.TrimPrefix(m.Prompt, personaPrompt(t, m)+"\n")
}

// A member whose persona has no prompt text gets only the section
// Hand-offs.
func TestHandoffsEmptyPersona(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		soloPersona: "extends: " + claudeRef + "\nprompt_mode: replace\nprompt: ''\n",
		teamTFile:   soloTeamBody,
	})
	m := member(t, build(t, f, teamT, ""), "solo")
	if m.Prompt != noMessagesHandoffs {
		t.Errorf("Prompt = %q, want %q", m.Prompt, noMessagesHandoffs)
	}
	if got := personaPrompt(t, m); got != "" {
		t.Errorf("personaPrompt = %q, want empty", got)
	}
}

// The hub of a team with no other member has no recipients.
func TestHandoffsHubAlone(t *testing.T) {
	t.Parallel()
	f := newFixture(t, map[string]string{
		teamTFile: "name: t\nmembers:\n  lead: {persona: \"ext:personas/tester\"}\nmessages: {hub: lead}\n",
	})
	m := member(t, build(t, f, teamT, ""), lead)
	if m.Recipients != nil {
		t.Errorf("Recipients = %#v, want nil", m.Recipients)
	}
	want := handoffsHeading + "\nYour Claude session is `t-lead-" + run("s1") +
		"`. Your team has no other member.\n"
	if got := handoffsSection(t, m); got != want {
		t.Errorf("section = %q, want %q", got, want)
	}
}
