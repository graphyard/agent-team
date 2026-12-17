// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"slices"
	"strings"
)

// runDigits is the number of hex digits of the run part of a session name.
const runDigits = 6

// handoffsHeading starts the section Hand-offs of each prompt.
const handoffsHeading = "## Hand-offs\n\n"

// noMessagesHandoffs is the section Hand-offs of each member of a team
// without messages.
const noMessagesHandoffs = handoffsHeading +
	`Members do not send messages. The lead tells the user the path of each
brief, the start tip of its round and the member that it is for, and the
user passes them. Tell the user the path of each brief, the start tip of
its round and the member that it is for, if you are the lead.
`

// outputKinds names the files that a member writes and hands over: the
// report of a developer, the review of a reviewer and the verdict of an
// adversarial reviewer.
const outputKinds = "report, review or verdict"

// hubHandoffs is the part of the section Hand-offs of the hub after the
// list of the members.
const hubHandoffs = `Send each member the path of its brief and the start tip of its round by
message, for example "Your brief is ` + "`<path>`" + `. Its start tip is ` + "`<commit>`" + `."
Do not ask the user to pass a brief or a
report. Each member sends you the path of its ` + outputKinds + ` by
message.
`

// ReplyByName is the sentence that tells a member how to address a reply. A
// received message has a uds: address in from and the session name of its
// sender in from-name, and the send-message hook denies a call to such an
// address. The section Hand-offs of each member with recipients holds the
// sentence, and the reason of the hook for a uds: address starts with it.
const ReplyByName = "Reply to a member by its session name (the `from-name` of a message), " +
	"never by the `uds:` address in `from`."

// sendHandoffs ends the section Hand-offs of each member of a team with
// messages that has recipients.
const sendHandoffs = "`SendMessage` is a deferred tool: load it with the tool search\n" +
	"(`select:SendMessage`) before your first message.\n" +
	ReplyByName + "\n" +
	"Do not send a refused message by another path, such as `hc send`.\n" +
	"Report the refusal.\n"

// sessionName returns the Claude session name of a member of a team in the
// session sessionID.
func sessionName(teamName, memberName, sessionID string) string {
	return teamName + "-" + memberName + "-" + shortHash(sessionID, runDigits)
}

// recipients returns the sorted session names that m can send to in t, or
// nil when t has no hub or m has no recipient.
func recipients(t *Team, m *Member) []string {
	if t.Hub == "" {
		return nil
	}
	var out []string
	for _, o := range t.Members {
		if o != m && (m.Name == t.Hub || o.Name == t.Hub) {
			out = append(out, o.SessionName)
		}
	}
	slices.Sort(out)
	return out
}

// handoffs returns the section Hand-offs of m in t, ending with one
// newline. It reads m.SessionName and m.Recipients. A member without
// recipients keeps SendMessage denied, so its section leaves out the text
// of sendHandoffs.
func handoffs(t *Team, m *Member) string {
	if t.Hub == "" {
		return noMessagesHandoffs
	}
	start := handoffsHeading + "Your Claude session is `" + m.SessionName + "`. "
	if !m.HasRecipients() {
		return start + "Your team has no other member.\n"
	}
	if m.Name == t.Hub {
		return start + "The members of your team are\n`" + strings.Join(m.Recipients, "`, `") + "`.\n" + hubHandoffs +
			sendHandoffs
	}
	hub := m.Recipients[0]
	return start + "Your team hands work over through\n`" + hub + "`. When your " + outputKinds +
		" is written, send `" + hub + "` one\nmessage with its path. " +
		"Send no other message unless your brief says\nso.\n" + sendHandoffs
}
