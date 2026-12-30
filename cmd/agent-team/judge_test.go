// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/teamcore"
	"github.com/graphyard/agent-team/internal/testutil"
)

const (
	judgeCmd = "judge"
	serveCmd = "serve"
	askCmd   = "ask"
)

// TestJudgeCommands checks what the two commands do with their command line. No case
// gets as far as a service, which needs a process of its own.
func TestJudgeCommands(t *testing.T) {
	t.Parallel()
	const (
		parent, own  = "--parent", "7"
		path, claude = "--claude", "/bin/claude"
		folder       = "a judge folder is required"
		number       = "the flag --parent needs the number of a process"
		way          = "put the folder of the real claude first on the PATH"
	)
	usage := func(command, text string) result {
		return result{2, "", "agent-team judge " + command + ": " + text + "\n" + usageOf(t, "judge "+command)}
	}
	failed := func(text string) result { return result{1, "", "agent-team: " + text + "\n"} }
	cases := []struct {
		args []string
		want result
	}{
		{[]string{serveCmd}, usage(serveCmd, "the flag --parent needs a value")},
		{[]string{serveCmd, parent, "x", path, claude}, usage(serveCmd, number)},
		{[]string{serveCmd, parent, "0", path, claude}, usage(serveCmd, number)},
		{[]string{serveCmd, parent, own}, usage(serveCmd, "the flag --claude needs a value")},
		{[]string{serveCmd, parent, own, path, claude}, usage(serveCmd, folder)},
		{[]string{serveCmd, parent, own, path, claude, "/d", "x"}, usage(serveCmd, `unexpected argument "x"`)},
		{[]string{serveCmd, parent, own, path, claude, "/d"}, failed("the judge is off: there is no token")},
		{[]string{askCmd}, usage(askCmd, folder)},
		{[]string{askCmd, "/d"}, failed("refused: this claude only passes on the one model call of TokenEconomizer. " +
			"If claude is a wrapper, " + way)},
		{[]string{askCmd, "/d", "--", "--version"}, failed("there is no other claude on the PATH: " + way)},
	}
	compared := testutil.CountCases(t, 10)
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			t.Parallel()
			defer compared()
			if r := bare(t, append([]string{judgeCmd}, c.args...)...); r != c.want {
				t.Errorf("%+v, want %+v", r, c.want)
			}
		})
	}
	r := bare(t, judgeCmd, askCmd, "/d", "--", helpFlag)
	if r.code != 0 || !strings.Contains(r.stdout, "\n  --safe-mode\n") {
		t.Errorf("the --help of the plugin: %+v", r)
	}
}

// TestJudgeAskPassesOver checks that the terminal shows a claude that cannot run.
func TestJudgeAskPassesOver(t *testing.T) {
	t.Parallel()
	folder := testutil.Testdata(t, "broken")
	e := environment{host: &teamcore.Host{Environ: []string{"PATH=" + folder}}}
	var out, errOut strings.Builder
	code := run(t.Context(), []string{judgeCmd, askCmd, "/d", "--", "--version"}, &out, &errOut, e)
	want := "agent-team: passed over " + folder + "/claude: no such file or directory\n" +
		"agent-team: there is no other claude on the PATH: put the folder of the real claude first on the PATH\n"
	if code != 1 || out.String() != "" || errOut.String() != want {
		t.Errorf("%d, %q, %q; want 1 and %q", code, &out, &errOut, want)
	}
}
