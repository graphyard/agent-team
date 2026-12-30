// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package judge makes the model call of the loop guard of TokenEconomizer for a
// member. A hook of a member has no login, so a service with the token makes the
// call: [Serve]. The program claude that stands first on the PATH of the member
// passes the text of a hook to it: [Ask]. [Lift] removes the pause that the
// plugin wrote when a call had no login.
package judge

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// StandInFile is the slash path of the stand-in for claude in the judge folder.
const StandInFile = "bin/" + program

const (
	// wayOut helps for each wrapper of claude that does not get past the stand-in.
	wayOut     = "put the folder of the real claude first on the PATH"
	forWrapper = "If claude is a wrapper, " + wayOut
)

// NoProgram is the text of the stand-in when it has no path of agent-team. It stands
// after the name of the variable.
const NoProgram = "is not set: start the team with agent-team start. " + forWrapper

const (
	// TokenVar names the variable with the login of a member. The claude of a member
	// has it, and a hook has not.
	TokenVar = "CLAUDE_CODE_OAUTH_TOKEN" //nolint:gosec // G101: the name of a variable, not a value.
	// TriedVar names the variable with the paths of the claudes that ran for the
	// start of a member, in the form of a PATH. The launch script puts its claude
	// there, and [Ask] each one that it runs, so no claude runs two times.
	TriedVar = "AGENT_TEAM_CLAUDE_TRIED"

	varPath = "PATH"
	program = "claude"
	// socketFile is the socket in the judge folder. The service and the stand-in
	// go into the folder and use this name, because the path of a socket can have
	// only about 100 bytes.
	socketFile = "socket"

	kib = 1 << 10
	// The limits of a member. ADR 0062 has the reason for each one.
	maxText   = 32 * kib
	maxAnswer = 256 * kib
	maxRead   = 10 * time.Second
	maxCall   = 150 * time.Second
	maxAsk    = 170 * time.Second
	maxHourly = 60
)

// Errors of a call. The plugin turns its model calls off when a text says that
// there is no login, so only errLogin says it.
var (
	errNoToken  = errors.New("the judge is off: there is no token")
	errRelative = errors.New("the judge is off: the folder and claude need an absolute path")
	errEnded    = errors.New("the member ended")
	errForm     = errors.New("refused: this claude only passes on the one model call of TokenEconomizer. " +
		forWrapper)
	errNoOther   = errors.New("there is no other claude on the PATH: " + wayOut)
	errNoService = errors.New("the service of the judge does not answer: see the file log in")
	errNoReply   = errors.New("the service of the judge ended with no answer")
	errEmpty     = errors.New("the text is empty")
	errText      = errors.New("the text")
	errHourly    = errors.New("there were")
	errBusy      = errors.New("another call runs")
	errNoStart   = errors.New("claude did not start")
	errTime      = errors.New("no answer in the time limit")
	errLong      = errors.New("the answer is too long")
	errLogin     = errors.New("Not logged in") //nolint:staticcheck // The plugin looks for these words.
	errNoAnswer  = errors.New("claude gave no answer")
)

// limits are the limits of a service and of its stand-in.
type limits struct {
	text   int           // text is the largest text in bytes.
	answer int           // answer is the largest output of claude in bytes.
	read   time.Duration // read is the time for the text.
	call   time.Duration // call is the time for claude.
	ask    time.Duration // ask is the time of the stand-in in all.
	hourly int           // hourly is the number of calls in one hour.
}

// defaultLimits returns the limits of a member.
func defaultLimits() limits {
	return limits{text: maxText, answer: maxAnswer, read: maxRead, call: maxCall, ask: maxAsk, hourly: maxHourly}
}

// reply is what the service sends to the stand-in: an answer or an error.
type reply struct {
	Answer json.RawMessage `json:"answer,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// callArgs returns the arguments of the one model call, with the file of its MCP
// servers.
func callArgs(mcp string) []string {
	return []string{
		"-p", "--output-format", "json", "--max-turns", "1", "--tools", "", "--strict-mcp-config", "--mcp-config", mcp,
		"--model", "haiku", "--no-session-persistence", "--safe-mode",
	}
}

// sameForm reports whether args is the one model call of the plugin: the same
// words in the same order, with any file of MCP servers, which nothing reads.
func sameForm(args []string) bool {
	at := slices.Index(callArgs(""), "--mcp-config") + 1
	return len(args) > at && slices.Equal(args, callArgs(args[at]))
}

// NetworkVar reports whether name is a variable for a proxy or for certificates. A
// request to the model can fail without it, so the real call gets each of them.
// "" is no such variable. Safe for concurrent use.
func NetworkVar(name string) bool {
	return slices.Contains([]string{
		"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
		"SSL_CERT_FILE", "NODE_EXTRA_CA_CERTS",
	}, name)
}

// callEnv returns the variables of env that claude gets for a call. A variable
// that chooses a config, a server or a model is not one of them.
func callEnv(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return !strings.HasPrefix(name, "LC_") && !NetworkVar(name) && !slices.Contains([]string{
			varPath, "HOME", "USER", "LOGNAME", "SHELL", "LANG", "LANGUAGE", "TZ", "TMPDIR", TokenVar,
		}, name)
	})
}

// token returns the token in env, or "" when TokenVar has only blanks. The blanks are
// those of [:space:], which the launch script uses.
func token(env []string) string { return strings.Trim(value(env, TokenVar), " \t\n\v\f\r") }

// value returns the last value of the variable name in env, or "".
func value(env []string, name string) string {
	found := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			found = v
		}
	}
	return found
}
