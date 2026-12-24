// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/herdr"
	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/session"
)

// Errors of the login and of the Claude config.
var (
	errNoToken      = errors.New("has no value: make a token with claude setup-token, and export it")
	errOtherLogin   = errors.New("another login is set, and Claude Code takes it before the token of the members")
	errLoginSetting = errors.New("the settings have a login that Claude Code takes before the token of the members")
	errRelative     = errors.New("is relative, and it must be an absolute path")
	errNoHome       = errors.New("HOME has no value, so the Claude config folder of the user is not known")
	errTrustPath    = errors.New("the build has a working folder that start cannot trust")
	errLink         = errors.New("is a link, and start does not follow it")
	errNoFile       = errors.New("is no regular file")
	errOldConfig    = errors.New("cannot use the Claude config of an earlier start: build again")
	errVersion      = errors.New("claude --version did not give a version")
)

// otherLogins returns the names of the variables whose login Claude Code takes
// before varToken.
func otherLogins() []string {
	return []string{
		"ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX",
		"CLAUDE_CODE_USE_FOUNDRY", "CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD",
		"CLAUDE_CODE_USE_MANTLE",
	}
}

// checkLogin returns an error unless the token is the login that the members
// of s use. The errors name variables and files, and never a value.
func checkLogin(env []string, s *session.Session) error {
	if value(env, varToken) == "" {
		return fmt.Errorf("%s %w", varToken, errNoToken)
	}
	names := slices.DeleteFunc(otherLogins(), func(name string) bool { return value(env, name) == "" })
	if len(names) > 0 {
		return fmt.Errorf("%w: run env -u %s agent-team start %s", errOtherLogin, strings.Join(names, " -u "),
			herdr.ShellQuote(s.Dir))
	}
	for _, dir := range s.TrustPaths {
		for _, name := range []string{"settings.json", "settings.local.json"} {
			file := filepath.Join(dir, ".claude", name)
			if login := settingsLogin(file); login != "" {
				return fmt.Errorf("%w: %s has %s", errLoginSetting, file, login)
			}
		}
	}
	return nil
}

// settingsLogin returns the name of a login in the settings file, or "". A file
// that is missing or no JSON has none: Claude Code reads it, and says what is
// wrong with it.
func settingsLogin(file string) string {
	const helper = "apiKeyHelper"
	data, err := os.ReadFile(file) //nolint:gosec // G304: a settings file of a working folder.
	if err != nil {
		return ""
	}
	var settings map[string]any
	err = json.Unmarshal(data, &settings)
	if err != nil {
		return ""
	}
	if _, there := settings[helper]; there {
		return helper
	}
	env, ok := settings["env"].(map[string]any)
	if !ok {
		return ""
	}
	for _, name := range otherLogins() {
		if v, there := env[name]; there && v != "" {
			return name
		}
	}
	return ""
}

// userConfig returns the Claude config folder of the user. In a shell of a core
// that start made, varConfigDir names the config of that session, and only
// varUserConfig still names the folder of the user.
func userConfig(env []string) (string, error) {
	name, below := varHome, ".claude"
	for _, n := range []string{varUserConfig, varConfigDir} {
		if value(env, n) != "" {
			name, below = n, ""
			break
		}
	}
	dir := value(env, name)
	if dir == "" {
		return "", errNoHome
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("%s=%q %w", name, dir, errRelative)
	}
	return filepath.Join(dir, below), nil
}

// realPaths returns the target of each folder of paths.
func realPaths(paths []string) ([]string, error) {
	targets := make([]string, 0, len(paths))
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			return nil, fmt.Errorf("%w: trust_paths has %q, which %w", errTrustPath, p, errRelative)
		}
		target, err := filepath.EvalSymlinks(p)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errTrustPath, err)
		}
		targets = append(targets, target)
	}
	return targets, nil
}

// claudeConfigDir returns the Claude config folder of the session s.
func claudeConfigDir(s *session.Session) string { return filepath.Join(s.StateDir, "claude", s.ID) }

// claudeConfig is the .claude.json of a new session. With these keys, a member
// that has a token shows no dialog.
type claudeConfig struct {
	Onboarded bool                     `json:"hasCompletedOnboarding"` //nolint:tagliatelle // Claude's key.
	Version   string                   `json:"lastOnboardingVersion"`  //nolint:tagliatelle // Claude's key.
	Projects  map[string]projectConfig `json:"projects"`
}

// projectConfig is the entry of one folder in a claudeConfig.
type projectConfig struct {
	Trusted bool `json:"hasTrustDialogAccepted"` //nolint:tagliatelle // Claude's key.
}

// writeConfig makes the Claude config folder dir, which trusts the folders of
// trust and no other. It leaves the text of a config that is there as it is,
// because Claude Code wrote it since. The program claude runs with env, whose varConfigDir is
// dir, to give its version.
func (h *Host) writeConfig(ctx context.Context, dir string, trust []string, claude string, env []string) error {
	for _, d := range []string{filepath.Dir(dir), dir} {
		info, err := os.Lstat(d)
		if err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s %w", d, errLink)
		}
	}
	file := filepath.Join(dir, ".claude.json")
	info, err := os.Lstat(file)
	if err == nil {
		return checkConfig(file, info.Mode(), trust)
	}
	err = os.MkdirAll(dir, dirPerm)
	if err == nil {
		err = os.Chmod(dir, dirPerm)
	}
	if err != nil {
		return fmt.Errorf("make the Claude config: %w", err)
	}
	a := h.ask(ctx, claude, env, "--version")
	version, _, _ := strings.Cut(strings.TrimSpace(a.stdout), " ")
	if a.code != 0 || !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(version) {
		return fmt.Errorf("%w: exit code %d, output: %s", errVersion, a.code, a.text())
	}
	config := claudeConfig{Onboarded: true, Version: version, Projects: map[string]projectConfig{}}
	for _, p := range trust {
		config.Projects[p] = projectConfig{Trusted: true}
	}
	return writeJSON(file, config)
}

// checkConfig checks the config file, with the mode mode, of an earlier start:
// it must trust each folder of trust, or a member stops at the trust prompt. It
// sets the modes of the file and of its folder.
func checkConfig(file string, mode fs.FileMode, trust []string) error {
	if !mode.IsRegular() {
		err := errNoFile
		if mode&fs.ModeSymlink != 0 {
			err = errLink
		}
		return fmt.Errorf("%s %w", file, err)
	}
	data, err := os.ReadFile(file) //nolint:gosec // G304: the config of the session.
	if err == nil {
		err = os.Chmod(filepath.Dir(file), dirPerm)
	}
	if err == nil {
		err = os.Chmod(file, filePerm)
	}
	if err != nil {
		return fmt.Errorf("%w: %w", errOldConfig, err)
	}
	var config claudeConfig
	err = json.Unmarshal(data, &config)
	if err != nil {
		return fmt.Errorf("%w: %s: %w", errOldConfig, file, err)
	}
	for _, p := range trust {
		if !config.Projects[p].Trusted {
			return fmt.Errorf("%w: %s does not trust the working folder %s", errOldConfig, file, p)
		}
	}
	return nil
}

// writeJSON replaces file with the JSON of v.
func writeJSON(file string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", file, err)
	}
	return project.WriteFile(file, append(data, '\n'), filePerm)
}

// memberEnv is the environment of a core and so of its members. left has the
// names of the variables that are not in it because the caller is a Claude
// session.
type memberEnv struct{ vars, left []string }

// membersEnv returns the environment of the core of s with the name name.
func membersEnv(env []string, s *session.Session, name, user string) memberEnv {
	var left []string
	if value(env, varInClaude) != "" {
		env = without(env, func(n string) bool {
			tied := n == varAgent || strings.HasPrefix(n, prefixClaude)
			if tied && n != varConfigDir && n != varToken {
				left = append(left, n)
			}
			return tied
		})
	}
	slices.Sort(left)
	env = without(env, func(n string) bool { return n == varConfigDir || n == varUserConfig })
	return memberEnv{
		append(coreEnv(env, s, name), entry(varConfigDir, claudeConfigDir(s)), entry(varUserConfig, user)), left,
	}
}
