// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package teamcore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/graphyard/agent-team/internal/session"
)

// facts is the number of facts that runContract checks.
const facts = 21

// contract is one run of the facts on the programs hc and claude of a PATH.
type contract struct {
	t       *testing.T
	h       *Host
	r       *run
	checked int
}

// fact checks one fact. The detail has no token.
//
//nolint:revive // holds is the result of the check and controls nothing else.
func (c *contract) fact(name string, holds bool, detail string) {
	c.t.Helper()
	c.checked++
	if !holds {
		c.t.Errorf("not so: %s:\n%s", name, mask(detail, value(c.h.Environ, varToken)))
	}
}

// hc runs hc on the core of the contract.
func (c *contract) hc(args ...string) answer {
	return c.h.ask(c.t.Context(), c.r.hc, c.r.env, args...)
}

// poll asks for the terminal t until good accepts the answer, or for a minute.
func (c *contract) poll(t string, good func(state, status string) bool) (answer, bool) {
	var a answer
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(endPoll) {
		a = c.hc("get", "--json", t)
		var doc terminal
		var s status
		if json.Unmarshal([]byte(a.stdout), &doc) != nil {
			continue
		}
		if doc.Status != nil && json.Unmarshal(doc.Status, &s) != nil {
			continue
		}
		if good(doc.State, s.State) {
			return a, true
		}
	}
	return a, false
}

// state returns the state of the core and its processes that are left.
func (c *contract) state() (coreState, core) {
	c.t.Helper()
	state, found, err := findCore("/proc", c.r.core, c.r.s.ConfigHome)
	if err != nil {
		c.t.Fatal(err)
	}
	return state, found
}

// stops runs hc server stop and reports whether each process of the core ends.
func (c *contract) stops() (answer, bool) {
	a := c.hc("server", "stop")
	for deadline := time.Now().Add(endLimit); time.Now().Before(deadline); time.Sleep(endPoll) {
		if s, _ := c.state(); s == coreDown {
			return a, true
		}
	}
	return a, false
}

// runContract checks on the programs of the environment environ what the code
// reads from hc and claude. It starts a core with the name prefix
// "at-tmp-contract-" and folders of its own, and one member with a first message.
func runContract(t *testing.T, environ []string) {
	t.Helper()
	_, err := os.Stat("/proc/self/environ")
	if err != nil {
		t.Skipf("%s has no /proc", runtime.GOOS)
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := newContract(t, base, environ)
	ctx := t.Context()
	claude, err := c.h.find(progClaude)
	if err != nil {
		t.Fatal(err)
	}

	empty := filepath.Join(base, "empty")
	a := c.h.ask(ctx, claude, append(slices.Clone(c.r.env), varConfigDir+"="+empty), "--version")
	_, err = os.Lstat(filepath.Join(empty, ".claude.json"))
	c.fact("claude --version makes no .claude.json", a.code == 0 && os.IsNotExist(err), a.text())
	err = c.r.writeConfig(ctx, []string{base}, claude)
	c.fact("claude --version starts with three numbers", err == nil, a.text())
	if err != nil {
		t.FailNow()
	}
	err = c.r.checkLogin(ctx, claude, []string{base})
	c.fact("claude auth status says that the token is the login", err == nil, errText(err))

	// The cleanup calls hc server stop only, which starts no core.
	// The context of the test has ended then.
	t.Cleanup(func() { c.h.ask(context.Background(), c.r.hc, c.r.env, "server", "stop") })
	err = c.r.serve(ctx)
	c.fact("hc server start prints pid, live 0 and version, and the process is ours",
		err == nil && c.r.version != "", errText(err))
	if err != nil {
		t.FailNow()
	}
	c.terminals()
	c.member(base)

	a, ok := c.stops()
	c.fact("hc server stop exits 0, and each process ends", a.code == 0 && ok, a.text())
	c.hc("get", "--json", "plain")
	s, _ := c.state()
	c.fact("hc get starts a stopped core", s == coreOurs, fmt.Sprintf("state %d", s))
	c.stops()
	err = c.r.serve(ctx)
	c.fact("a core that starts again has live 0", err == nil, errText(err))
	c.stops()
	c.tooLong()
	if c.checked != facts {
		t.Errorf("checked %d facts, want %d", c.checked, facts)
	}
}

// terminals checks the facts of terminals with no agent in a core that runs.
func (c *contract) terminals() {
	c.t.Helper()
	_, running := c.state()

	first := c.hc("run", "--bg", "--name", "plain", "--", "sleep", "60")
	c.fact("hc run --bg prints address and state live", strings.Contains(first.stdout, `"address":"t`) &&
		strings.Contains(first.stdout, `"state":"live"`), first.text())
	c.fact("a holder with our folder runs", c.holder(), "")
	a, ok := c.poll("plain", func(state, status string) bool { return state == stateLive && status == "" })
	c.fact("a program that reports nothing has the status null", ok, a.text())
	a = c.hc("ls", "--json")
	var list terminals
	err := json.Unmarshal([]byte(a.stdout), &list)
	c.fact("hc ls --json has a live terminal with its address, name and state", err == nil &&
		slices.ContainsFunc(list.Terminals, func(l listedTerminal) bool {
			return l.Name == "plain" && l.State == stateLive &&
				strings.Contains(first.stdout, `"address":"`+l.Address+`"`)
		}), a.text())
	a = c.hc("server", "start")
	c.fact("a second hc server start exits 0, with the same pid and live 1", a.code == 0 &&
		strings.Contains(a.stdout, `"pid":`+strconv.Itoa(running.pid)+",") &&
		strings.Contains(a.stdout, `"live":1,`), a.text())
	c.hc("run", "--bg", "--name", "ended", "--", "sh", "-c", "echo bye; exit 3")
	a, ok = c.poll("ended", func(state, _ string) bool { return state == stateFinished })
	c.fact("a program that ended is finished, with its exit code",
		ok && strings.Contains(a.stdout, `"exit_code":3`), a.text())
	a = c.hc("read", "--lines", "0", "ended")
	c.fact("hc read prints the last screen of it", strings.Contains(a.stdout, "bye"), a.text())
	a = c.hc("get", "--json", "t999")
	c.fact("hc get exits 3 for a terminal that is not there", a.code == exitNotFound, a.text())
}

// newContract makes the folders of a session with one template.
func newContract(t *testing.T, base string, environ []string) *contract {
	t.Helper()
	id := make([]byte, 4)
	_, _ = rand.Read(id)
	s := &session.Session{
		ID: "contract", Dir: base, StateDir: filepath.Join(base, "state-of-the-team"),
		ConfigHome: filepath.Join(base, "herdr", "config"), StateHome: filepath.Join(base, "herdr", "state"),
	}
	template := filepath.Join(s.ConfigHome, "herdr-core", "templates", "m.md")
	err := os.MkdirAll(filepath.Dir(template), 0o750)
	if err == nil {
		err = os.MkdirAll(s.StateHome, 0o750)
	}
	if err == nil {
		err = os.WriteFile(template, []byte("---\ndescription: contract\ncommand: claude --strict-mcp-config "+
			"--setting-sources project,local --permission-mode auto --settings "+
			`'{"skillOverrides":{"auto-mode-setup":"off"}}'`+"\nready: status\n---\n"), filePerm)
	}
	h := (&Host{Environ: environ}).withDefaults()
	r := &run{Host: h, s: s, core: "at-tmp-contract-" + hex.EncodeToString(id)}
	if err == nil {
		r.hc, err = h.find(progHC)
	}
	if err != nil {
		t.Fatal(err)
	}
	r.env = membersEnv(environ, s, r.core, filepath.Join(base, "user"), "").vars
	return &contract{t: t, h: h, r: r}
}

// member checks the facts of a member with a first message that starts with a
// hyphen.
func (c *contract) member(dir string) {
	c.t.Helper()
	const message = "- Write the numbers from 1 to 60, one on each line, and use no tool."
	a := c.hc("run", "--bg", "--name", "m1", argCWD, dir, "m", message)
	c.fact("hc run --bg prints first_message.sent true",
		a.code == 0 && strings.Contains(a.stdout, `"sent":true`), a.text())
	screen, footers := "", 0
	a, ok := c.poll("m1", func(_, status string) bool {
		if status == stateWorking {
			screen = c.hc("read", "--lines", "0", "m1").stdout
			if showsAuto(screen) {
				footers++
			}
		}
		return footers > 0 || status == stateDone
	})
	c.fact("a member with a task is working", ok && screen != "", a.text())
	c.fact("the screen of a member that works has auto mode on", footers > 0, screen)
	a = c.hc("get", "--json", "m1")
	c.fact("hc get has first_message null after a success", strings.Contains(a.stdout, `"first_message":null`) ||
		!strings.Contains(a.stdout, "first_message"), a.text())
	c.statusTime()
}

// statusTime checks when status_ms of the member m1 changes, which works.
func (c *contract) statusTime() {
	c.t.Helper()
	since := func(a answer) int64 {
		var doc terminal
		if json.Unmarshal([]byte(a.stdout), &doc) != nil || doc.StatusMS == nil {
			return 0
		}
		return *doc.StatusMS
	}
	works, one := c.poll("m1", func(_, status string) bool { return status == stateWorking })
	again, two := c.poll("m1", func(_, status string) bool { return status == stateWorking })
	done, ok := c.poll("m1", func(_, status string) bool { return status == stateDone || status == stateIdle })
	c.fact("status_ms is the time of the last change of the status",
		one && two && ok && since(works) > 0 && since(again) == since(works) && since(done) > since(works),
		works.text()+"\n"+again.text()+"\n"+done.text())
}

// holder reports whether a holder with our folder runs.
func (c *contract) holder() bool {
	all, err := Processes("/proc")
	if err != nil {
		c.t.Fatal(err)
	}
	return slices.ContainsFunc(all, func(p Process) bool {
		return p.role() == roleHold && value(p.Env, varSession) == c.r.core &&
			value(p.Env, varConfigHome) == c.r.s.ConfigHome
	})
}

// tooLong checks a core name of 100 characters.
func (c *contract) tooLong() {
	c.t.Helper()
	c.r.core += strings.Repeat("x", 100-len(c.r.core))
	c.r.env = append(c.r.env, varSession+"="+c.r.core)
	err := c.r.serve(c.t.Context())
	s, _ := c.state()
	c.fact("hc refuses a name that is too long, and starts no core", err != nil && s == coreDown &&
		strings.Contains(err.Error(), "--hc-prefix"), errText(err))
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestContract checks the facts on the fake, as two programs on the PATH.
func TestContract(t *testing.T) {
	t.Parallel()
	runContract(t, append(installFake(t), varToken+"="+token))
}
