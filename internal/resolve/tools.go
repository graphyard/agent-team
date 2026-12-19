// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package resolve

import (
	"errors"
	"slices"
	"strings"
)

// ErrUnknownTool matches the [*ToolError] that [CheckTools] returns.
var ErrUnknownTool = errors.New("unknown tool")

// ToolError reports a tool rule that names no known tool, or an MCP tool
// of a server that is not declared. It matches [ErrUnknownTool].
// A *ToolError is safe for concurrent reads.
type ToolError struct {
	Rule   string // Rule is the tool rule as written.
	Server string // Server is the undeclared MCP server, or empty.
}

// Error returns "unknown tool <rule>", or "tool <rule>: MCP server <server>
// is not declared".
func (e *ToolError) Error() string {
	if e.Server != "" {
		return "tool " + e.Rule + ": MCP server " + e.Server + " is not declared"
	}
	return "unknown tool " + e.Rule
}

// Unwrap returns [ErrUnknownTool].
func (*ToolError) Unwrap() error { return ErrUnknownTool }

// KnownTools returns the names of the built-in Claude tools that a tool rule
// can name, sorted. Each call returns a new slice. Safe for concurrent use.
func KnownTools() []string {
	return []string{
		"Agent", "Bash", "CronCreate", "CronDelete", "CronList", "DesignSync",
		"Edit", "EnterWorktree", "ExitWorktree", "Glob", "Grep", "ListAgents",
		"McpTaskCheck", "Monitor", "NotebookEdit", "PushNotification", "Read",
		"RemoteTrigger", "ReportFindings", "SavePlugin", "ScheduleWakeup",
		"SendMessage", "Skill", "Task", "TaskStop", "TodoWrite", "ToolSearch",
		"WebFetch", "WebSearch", "Workflow", "Write",
	}
}

// CheckTools checks each tool rule in rules. A rule is a known tool name
// ([KnownTools]), a name with an argument pattern such as "Bash(git:*)", of
// which only the name is checked, or an MCP tool "mcp__<server>__<tool>"
// whose server is in servers. The first rule that fails returns a
// [*ToolError] that matches [ErrUnknownTool]. Nil rules are valid. Safe for
// concurrent use.
func CheckTools(rules, servers []string) error {
	known := KnownTools()
	for _, rule := range rules {
		name, _, _ := strings.Cut(rule, "(")
		if rest, ok := strings.CutPrefix(name, "mcp__"); ok {
			server, tool, ok := strings.Cut(rest, "__")
			if !ok || server == "" || tool == "" {
				return &ToolError{Rule: rule}
			}
			if !slices.Contains(servers, server) {
				return &ToolError{Rule: rule, Server: server}
			}
			continue
		}
		if !slices.Contains(known, name) {
			return &ToolError{Rule: rule}
		}
	}
	return nil
}
