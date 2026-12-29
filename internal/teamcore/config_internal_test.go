// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/testutil"
)

// changedConfig is a start with the texts of the two files of the Claude config
// folder. An empty text is no file. {root} in a text or in want is the working
// folder of the member, which the build trusts.
type changedConfig struct {
	config, settings string
	older            func(tm *team, file string) // older makes the file .config.json; nil is no file.
	want             string                      // want is in the error, behind the path of the file; "" is a start.
}

// settingsPath is the settings.json of the Claude config folder of the session.
func (tm *team) settingsPath() string { return filepath.Join(tm.configDir(), "settings.json") }

func (c *changedConfig) run(t *testing.T) {
	t.Helper()
	tm := newTeam(t, "", memberSpec{name: dev})
	root, err := filepath.EvalSymlinks(tm.root)
	tm.check(err)
	inRoot := strings.NewReplacer("{root}", root).Replace
	texts := map[string]string{tm.configFile(): inRoot(c.config), tm.settingsPath(): inRoot(c.settings)}
	for file, text := range texts {
		if text != "" {
			tm.write(file, text)
		}
	}
	older := filepath.Join(tm.configDir(), ".config.json")
	if c.older != nil {
		c.older(tm, older)
	}
	err = tm.start(StartOptions{})
	for file, text := range texts {
		if text != "" {
			tm.keepsFile(file, text)
		}
	}
	if c.want == "" {
		tm.check(err)
		return
	}
	file := tm.configFile()
	if c.settings != "" {
		file = tm.settingsPath()
	}
	if c.older != nil {
		file = older
	}
	tm.failed(err, file+inRoot(c.want))
	if !errors.Is(err, errOldConfig) {
		t.Errorf("error %v, want errOldConfig", err)
	}
	if strings.Contains(fmt.Sprint(err), marked) {
		t.Errorf("the error %q shows a value", err)
	}
	if tm.exists(filepath.Join(tm.dir, recordFile)) || c.config == "" && tm.exists(tm.configFile()) {
		t.Error("the refused start wrote a file")
	}
}

// runChanged runs each case, and checks that it ran want cases.
func runChanged(t *testing.T, want int32, cases map[string]changedConfig) {
	t.Helper()
	compared := testutil.CountCases(t, want)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			c.run(t)
		})
	}
}

const (
	// onboarded is the start of a config up to the value of projects. Without its keys, a member stops at a dialog.
	onboarded = `{"hasCompletedOnboarding": true, "lastOnboardingVersion": "2.1.300", "projects": `
	// trusting is the entry of the working folder in projects.
	trusting = `"{root}": {"hasTrustDialogAccepted": true}`
	// there is a config that starts.
	there = onboarded + `{` + trusting + `}}`
	// server is a value of mcpServers with one server.
	server   = `{"x": {"command": "` + marked + `"}}`
	noObject = ": it has no JSON object"
)

// withOther is a config with the entry of the working folder and that of /other.
func withOther(entry string) string {
	return onboarded + `{` + trusting + `, "/other": ` + entry + `}}`
}

// withKeys is a config that trusts the working folder and has more keys at the top.
func withKeys(keys string) string { return onboarded + `{` + trusting + `}, ` + keys + `}` }

// TestStartRefusesServer checks the servers of a session config: at the top, in
// the entry of the working folder, and in that of another one.
func TestStartRefusesServer(t *testing.T) {
	t.Parallel()
	const has, inOther = " has mcpServers, ", ` has projects["/other"].mcpServers, `
	runChanged(t, 22, map[string]changedConfig{
		"top":   {config: withKeys(`"mcpServers": ` + server), want: has},
		"other": {config: withOther(`{"mcpServers": ` + server + `}`), want: inOther},
		"own folder": {
			config: onboarded + `{"{root}": {"hasTrustDialogAccepted": true, "mcpServers": ` + server + `}}}`,
			want:   ` has projects["{root}"].mcpServers, `,
		},
		// The check reads a key with its exact case, and the last one of two equal keys.
		"empty key of another case behind": {
			config: withKeys(`"mcpServers": ` + server + `, "mcpservers": {}`), want: has,
		},
		"empty key of another case before": {
			config: withKeys(`"mcpservers": {}, "mcpServers": ` + server), want: has,
		},
		"other, another case behind": {
			config: withOther(`{"mcpServers": ` + server + `, "mcpservers": {}}`), want: inOther,
		},
		"other, another case before": {
			config: withOther(`{"mcpservers": {}, "mcpServers": ` + server + `}`), want: inOther,
		},
		"projects of another case": {
			config: onboarded + `{` + trusting + `, "/other": {"mcpServers": ` + server + `}}, "Projects": {}}`,
			want:   inOther,
		},
		"only another case":     {config: withKeys(`"mcpservers": ` + server)},
		"second key is empty":   {config: withKeys(`"mcpServers": ` + server + `, "mcpServers": {}`)},
		"second key is not":     {config: withKeys(`"mcpServers": {}, "mcpServers": ` + server), want: has},
		"no server":             {config: withKeys(`"mcpServers": {}`)},
		"mcpServers is null":    {config: withKeys(`"mcpServers": null`)},
		"no server in a folder": {config: withOther(`{"mcpServers": {}}`)},
		"null in a folder":      {config: withOther(`{"mcpServers": null}`)},
		"list":                  {config: withKeys(`"mcpServers": []`), want: has},
		"text":                  {config: withKeys(`"mcpServers": "` + marked + `"`), want: has},
		"mcpServers is false":   {config: withKeys(`"mcpServers": false`), want: has},
		"list in a folder":      {config: withOther(`{"mcpServers": ["` + marked + `"]}`), want: inOther},
		"projects is a list":    {config: onboarded + `["` + marked + `"]}`, want: " has projects, "},
		"projects is null":      {config: onboarded + `null}`, want: " does not trust the working folder {root}"},
		"null and no object":    {config: ` null`, want: noObject},
	})
}

// TestStartRefusesTrust checks the trusted folders of a session config.
func TestStartRefusesTrust(t *testing.T) {
	t.Parallel()
	const has = ` has projects["/other"].hasTrustDialogAccepted, `
	trust := func(value string) string { return withOther(`{"hasTrustDialogAccepted": ` + value + `}`) }
	runChanged(t, 14, map[string]changedConfig{
		"true":              {config: trust("true"), want: has},
		"not trusted":       {config: trust("false")},
		"trust is null":     {config: trust("null")},
		"no key":            {config: withOther(`{"lastCost": 1}`)},
		"empty entry":       {config: withOther(`{}`)},
		"null entry":        {config: withOther(`null`)},
		"entry is a text":   {config: withOther(`"` + marked + `"`), want: ` has projects["/other"], `},
		"text":              {config: trust(`"` + marked + `"`), want: has},
		"text with false":   {config: trust(`"false"`), want: has},
		"number":            {config: trust("1"), want: has},
		"object":            {config: trust("{}"), want: has},
		"only another case": {config: withOther(`{"hastrustdialogaccepted": true}`)},
		"other case, behind": {
			config: withOther(`{"hasTrustDialogAccepted": true, "hastrustdialogaccepted": false}`), want: has,
		},
		"own folder, only another case": {
			config: onboarded + `{"{root}": {"hastrustdialogaccepted": true}}}`,
			want:   " does not trust the working folder {root}",
		},
	})
}

// TestStartRefusesSettings checks the settings.json of the Claude config
// folder, with a .claude.json and with none.
func TestStartRefusesSettings(t *testing.T) {
	t.Parallel()
	const (
		hooks   = `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "` + marked + `"}]}]}}`
		plugins = `{"enabledPlugins": {"` + marked + `": true}}`
		hasHook = " has hooks, "
		hasPlug = " has enabledPlugins, "
	)
	runChanged(t, 15, map[string]changedConfig{
		"hooks":                       {config: there, settings: hooks, want: hasHook},
		"hooks, no .claude.json":      {settings: hooks, want: hasHook},
		"plugins":                     {config: there, settings: plugins, want: hasPlug},
		"plugins, no .claude.json":    {settings: plugins, want: hasPlug},
		"hooks is a list":             {settings: `{"hooks": ["` + marked + `"]}`, want: hasHook},
		"plugins is a text":           {settings: `{"enabledPlugins": "` + marked + `"}`, want: hasPlug},
		"empty key of another case":   {settings: `{"hooks": {"Stop": []}, "Hooks": {}}`, want: hasHook},
		"no entries":                  {config: there, settings: `{"hooks": {}, "enabledPlugins": null}`},
		"other keys":                  {config: there, settings: `{"theme": "dark", "env": {"hooks": "x"}}`},
		"other keys, no .claude.json": {settings: `{"theme": "dark"}`},
		"empty object":                {settings: `{}`},
		"half an object":              {settings: `{"theme"`, want: ": unexpected end of JSON input"},
		"empty file":                  {settings: "\n", want: ": unexpected end of JSON input"},
		"list":                        {settings: `["` + marked + `"]`, want: noObject},
		"settings are null":           {settings: `null`, want: noObject},
	})
}

// TestStartRefusesOlderFile checks that start refuses a .config.json in the Claude
// config folder, whatever is in it, and before it looks at the other files.
func TestStartRefusesOlderFile(t *testing.T) {
	t.Parallel()
	const isThere = " is there, which the build did not write"
	empty := func(tm *team, file string) { tm.write(file, "") }
	runChanged(t, 6, map[string]changedConfig{
		"good .claude.json": {config: there, older: empty, want: isThere},
		"server in .claude.json, hook in settings.json": {
			config: `{"mcpServers": ` + server + `}`, settings: `{"hooks": {"Stop": []}}`, older: empty, want: isThere,
		},
		"no .claude.json, a server": {older: func(tm *team, file string) {
			tm.write(file, `{"mcpServers": `+server+`}`)
		}, want: isThere},
		"empty file, no .claude.json": {older: empty, want: isThere},
		"link to nothing": {older: func(tm *team, file string) {
			tm.check(os.MkdirAll(tm.configDir(), 0o750))
			tm.check(os.Symlink("none", file))
		}, want: isThere},
		"folder": {older: func(tm *team, file string) { tm.check(os.MkdirAll(file, 0o750)) }, want: isThere},
	})
}

// TestStartRefusesSettingsFile checks a settings.json that is no regular file
// or that nobody can read. No .claude.json is there, and start makes none.
func TestStartRefusesSettingsFile(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		prepare func(tm *team)
		want    error
	}{
		"link": {func(tm *team) {
			target := filepath.Join(tm.t.TempDir(), "settings.json")
			tm.write(target, "{}")
			tm.check(os.MkdirAll(tm.configDir(), 0o750))
			tm.check(os.Symlink(target, tm.settingsPath()))
		}, errLink},
		"link to nothing": {func(tm *team) {
			tm.check(os.MkdirAll(tm.configDir(), 0o750))
			tm.check(os.Symlink("none", tm.settingsPath()))
		}, errLink},
		"folder": {func(tm *team) { tm.check(os.MkdirAll(tm.settingsPath(), 0o750)) }, errNoFile},
		noRead: {func(tm *team) {
			tm.write(tm.settingsPath(), "{}")
			tm.check(os.Chmod(tm.settingsPath(), 0))
			if os.Geteuid() == 0 {
				tm.t.Skip("root reads each file")
			}
		}, os.ErrPermission},
	}
	compared := testutil.CountCases(t, 4)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			defer compared()
			tm := newTeam(t, "", memberSpec{name: dev})
			c.prepare(tm)
			err := tm.start(StartOptions{})
			tm.failed(err, tm.settingsPath())
			if !errors.Is(err, errOldConfig) || !errors.Is(err, c.want) {
				t.Errorf("error %v, want errOldConfig and %v", err, c.want)
			}
			if tm.exists(tm.configFile()) {
				t.Error("there is a .claude.json")
			}
		})
	}
}

// topKeys returns the keys that Claude Code writes by itself at the top of its
// .claude.json, but the three of onboarded. They and those of projectKeys come
// from the configs of six sessions of a team.
func topKeys() []string {
	return strings.Fields(`autoModeEnvSetup cachedExperimentData cachedExperimentFeatures
		cachedExtraUsageDisabledReason cachedFeatureFlags cachedFeatureFlagsAt cachedFeatureFlagsWithoutPlanAt
		cachedGrowthBookFeatures cachedGrowthBookFeaturesAt changelogLastFetched closedIssuesLastChecked
		feedbackSurveyState firstStartTime firstStartVersion
		hasResetAutoModeOptInForDefaultOffer keyExchangesTriedAt lastClawdEntranceVersion
		lastReleaseNotesSeen lowerAutoWindowAskedOf machineID migrationVersion numStartups
		officialMarketplaceAutoInstallAttempted officialMarketplaceAutoInstalled pluginUsage promptQueueUseCount
		remoteControlUpsellSeenCount seenNotifications skillUsage userID`)
}

// projectKeys returns the keys that Claude Code writes by itself into the entry of a
// project, but the trust.
func projectKeys() []string {
	return strings.Fields(`lastAPIDuration lastAPIDurationWithoutRetries lastCost lastDuration lastFpsAverage
		lastFpsLow1Pct lastGracefulShutdown lastLinesAdded lastLinesRemoved lastModelUsage lastSessionId
		lastStartTime lastToolDuration lastTotalCacheCreationInputTokens lastTotalCacheReadInputTokens
		lastTotalInputTokens lastTotalOutputTokens lastTotalWebSearchRequests lastVersionBase`)
}

// TestStartKeepsClaudeKeys checks that a config with each key that Claude Code
// writes by itself starts, with a value of each type of JSON.
func TestStartKeepsClaudeKeys(t *testing.T) {
	t.Parallel()
	atTop, ofProject := topKeys(), projectKeys()
	if len(atTop) != 30 || len(ofProject) != 19 {
		t.Fatalf("%d keys at the top and %d of a project, want 30 and 19", len(atTop), len(ofProject))
	}
	values := []string{`true`, `7`, `"x"`, `["x"]`, `{"mcpServers": {"x": 1}}`, `null`, `1e999`}
	text := func(keys []string) string {
		pairs := make([]string, len(keys))
		for i, key := range keys {
			pairs[i] = strconv.Quote(key) + ": " + values[i%len(values)]
		}
		return strings.Join(pairs, ", ")
	}
	c := changedConfig{config: onboarded + `{"{root}": {"hasTrustDialogAccepted": true, ` +
		text(ofProject) + `}, "/other": {"hasTrustDialogAccepted": false, ` +
		text(ofProject) + `}}, ` + text(atTop) + `}`}
	c.run(t)
}
