// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/judge"
	"github.com/graphyard/agent-team/internal/session"
)

// listed reports whether each member gets the variable name of the caller. The
// generator design has the reason for each one (section 7.2).
func listed(name string) bool {
	return strings.HasPrefix(name, "LC_") || slices.Contains([]string{
		varPath, varHome, "USER", "LOGNAME", "SHELL", "LANG", "LANGUAGE", "TZ", "TERM", "COLORTERM", "TMPDIR",
		"XDG_RUNTIME_DIR", "XDG_DATA_HOME", "XDG_CACHE_HOME",
	}, name)
}

// oftenNeeded reports whether a push, gh or each request of a member can fail
// without the variable name, and nothing says why.
func oftenNeeded(name string) bool {
	return name == "SSH_AUTH_SOCK" || name == "GH_TOKEN" || judge.NetworkVar(name)
}

// memberEnv is the environment of a core and so of its members. text tells the
// user which variables of the caller are in it, by their names.
type memberEnv struct {
	vars []string
	text string
}

// membersEnv returns the environment of the core of s with the name name: the
// listed variables of the caller env, the ones of pass_env, and the ones that
// start sets. user is the Claude config folder of the user, and program the path of
// this agent-team.
func membersEnv(env []string, s *session.Session, name, user, program string) memberEnv {
	asked := func(n string) bool { return slices.Contains(s.PassEnv, n) }
	vars := append(coreEnv(without(env, func(n string) bool { return !listed(n) && !asked(n) }), s, name),
		entry(varConfigDir, claudeConfigDir(s)), entry(varUserConfig, user), entry(session.ProgramVar, program))
	callers, got := names(env), names(vars)
	var passed, extra, needed []string
	others := 0
	for _, n := range callers {
		switch {
		case listed(n):
			passed = append(passed, n)
		case asked(n):
			extra = append(extra, n)
		case oftenNeeded(n):
			needed = append(needed, n)
		case n == varToken, slices.Contains(got, n): // The members have it, from start.
		default:
			others++
		}
	}
	missing := slices.DeleteFunc(slices.Clone(s.PassEnv), func(n string) bool { return slices.Contains(callers, n) })
	var text strings.Builder
	for _, line := range []struct {
		label string
		names []string
	}{
		{"variables of the members", passed},
		{"from pass_env", extra},
		{"in pass_env but not set", missing},
		{"not passed, and often needed", needed},
	} {
		if len(line.names) > 0 {
			sayf(&text, "%s: %s\n", line.label, strings.Join(line.names, " "))
		}
	}
	if others > 0 {
		sayf(&text, "not passed: %d other variables of this shell. When a member needs one, add its name to "+
			"pass_env in .agent-team/project.yaml, and build again.\n", others)
	}
	return memberEnv{vars, text.String()}
}

// names returns the names of the variables of env, sorted, each one time.
func names(env []string) []string {
	all := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		all = append(all, name)
	}
	slices.Sort(all)
	return slices.Compact(all)
}
