// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/graphyard/agent-team/internal/project"
	"github.com/graphyard/agent-team/internal/session"
)

// Errors of the login and of the Claude config.
var (
	errNoToken = errors.New("has no value: make a token with claude setup-token, and export it, " +
		"also when you are logged in: the members do not use your login")
	errLoginSetting = errors.New("the settings have a login before the token of the members, or a server that gets it")
	errOtherLogin   = errors.New("the members would not log in with the token")
	errRelative     = errors.New("is relative, and it must be an absolute path")
	errNoHome       = errors.New("HOME has no value, so the Claude config folder of the user is not known")
	errTrustPath    = errors.New("the build has a working folder that start cannot trust")
	errLink         = errors.New("is a link, and start does not follow it")
	errNoFile       = errors.New("is no regular file")
	errNoObject     = errors.New("has no JSON object")
	errOldConfig    = errors.New("cannot use the Claude config of an earlier start: build again")
	errVersion      = errors.New("claude --version did not give a version")
)

// checkToken returns an error when the token is missing, or when the settings of
// a working folder of s have a variable that takes its place or sends it to
// another server, and that claude auth status does not show. The errors name
// variables and files, and never a value.
func checkToken(env []string, s *session.Session) error {
	if value(env, varToken) == "" {
		return fmt.Errorf("%s %w", varToken, errNoToken)
	}
	for _, dir := range s.TrustPaths {
		for _, name := range []string{"settings.json", "settings.local.json"} {
			file := filepath.Join(dir, ".claude", name)
			if hidden := hiddenLogin(file); hidden != "" {
				return fmt.Errorf("%w: %s has %s", errLoginSetting, file, hidden)
			}
		}
	}
	return nil
}

// hiddenLogin returns the name of such a variable in the env of the settings
// file, or "". A file that is missing or no JSON has none: Claude Code reads it,
// and says what is wrong with it.
func hiddenLogin(file string) string {
	data, err := os.ReadFile(file) //nolint:gosec // G304: a settings file of a working folder.
	if err != nil {
		return ""
	}
	var settings struct {
		Env map[string]any `json:"env"`
	}
	err = json.Unmarshal(data, &settings)
	if err != nil {
		return ""
	}
	for _, name := range []string{"ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL"} {
		if v, there := settings.Env[name]; there && v != "" {
			return name
		}
	}
	return ""
}

// checkLogin asks claude auth status in each folder of folders which login wins
// there, and returns an error unless it is the token. It runs with the finished
// config of the session, because Claude Code can leave out the settings of a
// folder that it does not trust. The answer does not tell whether the token is
// valid.
func (r *run) checkLogin(ctx context.Context, claude string, folders []string) error {
	for _, dir := range folders {
		a := r.askIn(ctx, dir, claude, r.withToken(), "auth", "status")
		var login struct {
			LoggedIn bool   `json:"loggedIn"`    //nolint:tagliatelle // Claude's key.
			Method   string `json:"authMethod"`  //nolint:tagliatelle // Claude's key.
			Provider string `json:"apiProvider"` //nolint:tagliatelle // Claude's key.
		}
		err := json.Unmarshal([]byte(a.stdout), &login)
		if err != nil {
			return fmt.Errorf("%w in %s: the answer of claude auth status is no JSON, from claude %s: %s",
				errOtherLogin, dir, r.claudeVersion, a.text())
		}
		if !login.LoggedIn || login.Method != "oauth_token" {
			return fmt.Errorf("%w in %s: authMethod %s, apiProvider %s. Look at .claude/settings.json and "+
				".claude/settings.local.json there (apiKeyHelper, env)",
				errOtherLogin, dir, login.Method, login.Provider)
		}
	}
	return nil
}

// withToken returns the environment of the members with the token.
func (r *run) withToken() []string {
	return append(slices.Clone(r.env), entry(varToken, value(r.Environ, varToken)))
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

// Keys of the .claude.json that start reads.
const (
	keyServers = "mcpServers"
	keyTrusted = "hasTrustDialogAccepted"
)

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

// writeConfig makes the Claude config of the session, which trusts the folders
// of trust and no other. It leaves the text of a config that is there as it is,
// because Claude Code wrote it since, and refuses one with a server, a hook, a
// plugin, a trusted folder or an older config file that the build did not write. It
// reads the version of the program claude.
func (r *run) writeConfig(ctx context.Context, trust []string, claude string) error {
	dir := claudeConfigDir(r.s)
	for _, d := range []string{filepath.Dir(dir), dir} {
		info, err := os.Lstat(d)
		if err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s %w", d, errLink)
		}
	}
	file := filepath.Join(dir, ".claude.json")
	err := os.MkdirAll(dir, dirPerm)
	if err == nil {
		err = os.Chmod(dir, dirPerm) //nolint:gosec // G302: a folder needs the x bit
	}
	if err != nil {
		return fmt.Errorf("make the Claude config: %w", err)
	}
	a := r.ask(ctx, claude, r.env, "--version")
	r.claudeVersion, _, _ = strings.Cut(strings.TrimSpace(a.stdout), " ")
	if a.code != 0 || !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(r.claudeVersion) {
		return fmt.Errorf("%w: exit code %d, output: %s", errVersion, a.code, a.text())
	}
	err = checkNoOlderFile(filepath.Join(dir, ".config.json"))
	if err == nil {
		err = checkSettings(filepath.Join(dir, "settings.json"))
	}
	if err != nil {
		return err
	}
	err = checkConfig(file, trust)
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	config := claudeConfig{Onboarded: true, Version: r.claudeVersion, Projects: map[string]projectConfig{}}
	for _, p := range trust {
		config.Projects[p] = projectConfig{Trusted: true}
	}
	return writeJSON(file, config)
}

// checkNoOlderFile refuses the older config file of the Claude config folder,
// whatever is in it: Claude Code can take it in place of .claude.json
// (docs/40-orchestrator.md, section 5.2).
func checkNoOlderFile(file string) error {
	_, err := os.Lstat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("%w: %s is there, which the build did not write", errOldConfig, file)
}

// checkSettings refuses hooks and plugins in the settings file of the Claude
// config folder: the build writes no such file. No file is no error.
func checkSettings(file string) error {
	settings, err := readConfig(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, name := range []string{"hooks", "enabledPlugins"} {
		err = checkNoEntry(file, name, settings[name])
		if err != nil {
			return err
		}
	}
	return nil
}

// checkConfig checks the config file of an earlier start: it must have no MCP
// server, and trust each folder of trust, or a member stops at the trust prompt,
// and no other folder. It sets the mode of the file. The error of a missing file
// matches fs.ErrNotExist.
func checkConfig(file string, trust []string) error {
	config, err := readConfig(file)
	if err != nil {
		return err
	}
	err = checkNoEntry(file, keyServers, config[keyServers])
	if err != nil {
		return err
	}
	projects, ok := entries(config["projects"])
	if !ok {
		return notWritten(file, "projects")
	}
	trusted := map[string]bool{}
	for _, folder := range slices.Sorted(maps.Keys(projects)) {
		key := fmt.Sprintf("projects[%q]", folder)
		entry, ok := entries(projects[folder])
		if !ok {
			return notWritten(file, key)
		}
		err = checkNoEntry(file, key+"."+keyServers, entry[keyServers])
		if err != nil {
			return err
		}
		value := string(entry[keyTrusted])
		trusted[folder] = value == "true" && slices.Contains(trust, folder)
		// Claude Code can take a value of another type as true.
		if !trusted[folder] && !slices.Contains([]string{"", "null", "false"}, value) {
			return notWritten(file, key+"."+keyTrusted)
		}
	}
	for _, p := range trust {
		if !trusted[p] {
			return fmt.Errorf("%w: %s does not trust the working folder %s", errOldConfig, file, p)
		}
	}
	err = os.Chmod(file, filePerm)
	if err != nil {
		return fmt.Errorf("%w: %w", errOldConfig, err)
	}
	return nil
}

// readConfig is readKeys with errOldConfig in its errors.
func readConfig(file string) (map[string]json.RawMessage, error) {
	keys, err := readKeys(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errOldConfig, err)
	}
	return keys, nil
}

// readKeys returns the keys of a file of the Claude config folder, with their
// exact case: encoding/json takes keys that differ only in case as one field of a
// struct. Claude Code is expected to read the exact case too, but no run checked it
// (docs/40-orchestrator.md, section 5.2). The file must be a regular file with a
// JSON object.
func readKeys(file string) (map[string]json.RawMessage, error) {
	info, err := os.Lstat(file)
	if err != nil {
		return nil, fmt.Errorf("look at the file: %w", err)
	}
	if !info.Mode().IsRegular() {
		err = errNoFile
		if info.Mode()&fs.ModeSymlink != 0 {
			err = errLink
		}
		return nil, fmt.Errorf("%s %w", file, err)
	}
	data, err := os.ReadFile(file) //nolint:gosec // G304: a config of the session.
	if err != nil {
		return nil, fmt.Errorf("read the file: %w", err)
	}
	var text json.RawMessage
	err = json.Unmarshal(data, &text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	keys, ok := entries(text)
	if !ok || keys == nil {
		return nil, fmt.Errorf("%s: it %w", file, errNoObject)
	}
	return keys, nil
}

// entries returns the entries of the JSON object v, and false for another type.
// A missing v and null have none.
func entries(v json.RawMessage) (map[string]json.RawMessage, bool) {
	if v == nil {
		return nil, true
	}
	var found map[string]json.RawMessage
	err := json.Unmarshal(v, &found)
	return found, err == nil
}

// checkNoEntry refuses the value v of key in file when it has an entry or is no
// object.
func checkNoEntry(file, key string, v json.RawMessage) error {
	found, ok := entries(v)
	if !ok || len(found) > 0 {
		return notWritten(file, key)
	}
	return nil
}

// notWritten returns the error for a key of file that the build did not write. It
// shows no value, because a server can hold a secret.
func notWritten(file, key string) error {
	return fmt.Errorf("%w: %s has %s, which the build did not write", errOldConfig, file, key)
}

// writeJSON replaces file with the JSON of v.
func writeJSON(file string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", file, err)
	}
	return project.WriteFile(file, append(data, '\n'), filePerm)
}
