// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import "testing"

// claudeCalls are the calls of the program claude. The changes of the variable
// that names its config folder are in variableChanges.
func claudeCalls() []string {
	return []string{
		"claude", "claude mcp add -s user x y", "claude -p x", "/usr/local/bin/claude mcp list", "./claude",
		// Only the one literal argument --version passes.
		"claude -v", "claude --help", "claude --version x", "claude --version --version", "claude mcp --version",
		"claude --version=x", "v=--version; claude $v", "v='--version '; claude $v", "claude $(echo --version)",
		"claude {--version,mcp}",
		// Each wrapper of the guard. xargs adds arguments.
		"builtin claude", "command claude", "doas claude", "env claude", "exec claude", "nice claude", "nohup claude",
		"setsid claude", "stdbuf -o0 claude", "sudo -u x claude", "time claude", "timeout 5 claude", "xargs claude",
		"timeout 5 nice -n 1 claude mcp list", "xargs claude --version", "xargs -n1 timeout 5 claude --version",
		"find . -name x -exec claude mcp add x {} ;", "find . -execdir timeout 5 claude -p {} +",
		"find . -exec claude --version {} +", "find . -exec xargs claude --version ;",
		"(claude mcp list)", "echo $(claude mcp list)", "echo `claude mcp list`", "claude -p x | cat",
		"echo x | claude -p", "true && claude", "if claude; then ls; fi", "ls; claude &",
		"CLAUDE_CONFIG_DIR=x claude --version",
	}
}

// plainClaudeWords are the call that passes, and calls of the normal work that
// only name claude or its variable.
func plainClaudeWords() []string {
	return []string{
		"claude --version", "claude '--version'", "/usr/local/bin/claude --version",
		"timeout 5 claude --version | head", "echo $(claude --version)", "claude --version 2>&1",
		"find . -exec claude --version ;",
		"command -v claude", "command -V claude", "which claude", "type claude", "pgrep -x claude",
		"grep -rn claude docs", "grep -rn 'claude mcp add' docs", "git grep -n claude -- internal",
		"go test ./internal/claude", "ls internal/claude", "cat internal/claude/guard.py", "(cd internal/claude && ls)",
		"git commit -F claude", "git commit -m 'Refuse claude mcp add in a member'", "git log -- internal/claude",
		"echo claude", "claude-other mcp list", "sh claude.sh", "codegraph sync claude",
		"echo $CLAUDE_CONFIG_DIR", "ls \"$CLAUDE_CONFIG_DIR\"", "printenv CLAUDE_CONFIG_DIR",
		"grep -rn 'CLAUDE_CONFIG_DIR=' docs", "echo CLAUDE_CONFIG_DIR=x",
		"CLAUDE_CONFIG_DIRS=x sh script.sh", "export CLAUDE_CONFIG_DIRS=x", "unset CLAUDE_CONFIG_DIRS",
		"env -u CLAUDE_CONFIG_DIRS sh script.sh", "MY_CLAUDE_CONFIG_DIR=x sh script.sh",
		"export CLAUDE_CONFIG_{DIRS,X}=y", "export CLAUDE_CONFIG_DIR{S,X}=y", "export {A,B}=CLAUDE_CONFIG_DIR",
		"export 'CLAUDE_CONFIG_{DIR,X}'",
	}
}

// TestGuardClaude checks that the guard refuses each direct call of claude but
// claude --version. A call that only names claude or its variable passes, and so do
// the forms that the docs list as not covered.
func TestGuardClaude(t *testing.T) {
	t.Parallel()
	checkGuardSets(t, []guardSet{
		{"claude, developer", memberDev, ruleClaude, claudeCalls(), 44},
		{"claude, lead", memberLead, ruleClaude, claudeCalls(), 44},
		{"names of claude, developer", memberDev, pass, plainClaudeWords(), 40},
		{"names of claude, lead", memberLead, pass, plainClaudeWords(), 40},
		{"list of the docs, developer", memberDev, pass, notCovered(t, ruleClaude), 15},
		{"list of the docs, lead", memberLead, pass, notCovered(t, ruleClaude), 15},
	})
}
