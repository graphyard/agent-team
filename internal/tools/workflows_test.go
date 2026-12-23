// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package tools_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const (
	workflowsDir      = repoRoot + "/.github/workflows"
	ciWorkflow        = "ci.yml"
	platformsWorkflow = "platforms.yml"
	scheduledWorkflow = "scheduled.yml"

	// byHand is the one event that only a person starts.
	byHand = "workflow_dispatch"

	// The keys of a workflow that the checks read.
	jobsKey  = "jobs"
	stepsKey = "steps"
	runKey   = "run"
)

var errSecondDocument = errors.New("the workflow has a second YAML document")

// secretsWord matches the name of the secrets context, which GitHub reads in
// any case. quotedText matches a text between quotes on one line of a script,
// and makeRunsTests a make command with the target test or check.
var (
	secretsWord   = regexp.MustCompile(`(?i)\bsecrets\b`)
	quotedText    = regexp.MustCompile(`"[^"\n]*"|'[^'\n]*'`)
	makeRunsTests = regexp.MustCompile(`\bmake\b.*?[ \t](test|check)([^\w-]|$)`)
)

// decodeWorkflow returns the content of a workflow. A text with no document
// has no key. It refuses a text that is not YAML and a text with a second
// document, whose jobs no check would read.
func decodeWorkflow(text string) (map[string]any, error) {
	var (
		workflow map[string]any
		next     any
	)

	decoder := yaml.NewDecoder(strings.NewReader(text))

	err := decoder.Decode(&workflow)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decode the workflow: %w", err)
	}

	if !errors.Is(decoder.Decode(&next), io.EOF) {
		return nil, errSecondDocument
	}

	return workflow, nil
}

func parseWorkflow(t *testing.T, text string) map[string]any {
	t.Helper()

	workflow, err := decodeWorkflow(text)
	if err != nil {
		t.Fatal(err)
	}

	return workflow
}

// mapping, list and scalar return value as that kind, or nothing when it is
// not one.
func mapping(value any) map[string]any {
	typed, ok := value.(map[string]any)
	if !ok {
		return nil
	}

	return typed
}

func list(value any) []any {
	typed, ok := value.([]any)
	if !ok {
		return nil
	}

	return typed
}

func scalar(value any) string {
	typed, ok := value.(string)
	if !ok {
		return ""
	}

	return typed
}

// quoted returns value as JSON, which quotes each text, so that two different
// values never give one result.
func quoted(t *testing.T, value any) string {
	t.Helper()

	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(value)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSuffix(out.String(), "\n")
}

// outline returns the lines of a workflow that the test pins: each key of the
// file but name and jobs, each job without its steps, and each step of the
// jobs in stepsOf.
func outline(t *testing.T, text string, stepsOf []string) []string {
	t.Helper()

	var lines []string

	workflow := parseWorkflow(t, text)

	for _, key := range slices.Sorted(maps.Keys(workflow)) {
		if key != "name" && key != jobsKey {
			lines = append(lines, key+": "+quoted(t, workflow[key]))
		}
	}

	jobs := mapping(workflow[jobsKey])

	for _, name := range slices.Sorted(maps.Keys(jobs)) {
		job := maps.Clone(mapping(jobs[name]))
		steps := list(job[stepsKey])

		delete(job, stepsKey)

		lines = append(lines, "job "+name+": "+quoted(t, job))

		if !slices.Contains(stepsOf, name) {
			continue
		}

		for _, step := range steps {
			lines = append(lines, "  step "+quoted(t, pinnedStep(mapping(step))))
		}
	}

	return lines
}

// pinnedStep returns step without the version of its action, and with a script
// of several lines as its SHA-256.
func pinnedStep(step map[string]any) map[string]any {
	pinned := maps.Clone(step)

	if uses := scalar(pinned["uses"]); uses != "" {
		pinned["uses"], _, _ = strings.Cut(uses, "@")
	}

	if run := scalar(pinned[runKey]); strings.Contains(run, "\n") {
		delete(pinned, runKey)

		pinned["run sha256"] = fmt.Sprintf("%x", sha256.Sum256([]byte(run)))
	}

	return pinned
}

// offLinux returns the sorted names of the jobs that can start with no person
// and whose runner is not one Linux label.
func offLinux(t *testing.T, text string) []string {
	t.Helper()

	workflow := parseWorkflow(t, text)
	events := mapping(workflow["on"])

	if _, found := events[byHand]; found && len(events) == 1 {
		return nil
	}

	var names []string

	jobs := mapping(workflow[jobsKey])

	for _, name := range slices.Sorted(maps.Keys(jobs)) {
		if !strings.HasPrefix(scalar(mapping(jobs[name])["runs-on"]), "ubuntu-") {
			names = append(names, name)
		}
	}

	return names
}

// testSteps returns, for each step of all jobs that runs the tests with make,
// the job and the condition of the step. An echo of the words runs nothing, so
// the text between quotes does not count. The shell joins a continued line with
// the next one, also inside quotes, so the check joins them first.
func testSteps(t *testing.T, text string) []string {
	t.Helper()

	var found []string

	jobs := mapping(parseWorkflow(t, text)[jobsKey])

	for _, name := range slices.Sorted(maps.Keys(jobs)) {
		for _, value := range list(mapping(jobs[name])[stepsKey]) {
			step := mapping(value)

			script := strings.ReplaceAll(scalar(step[runKey]), "\\\n", " ")
			if makeRunsTests.MatchString(quotedText.ReplaceAllString(script, `""`)) {
				found = append(found, name+": "+quoted(t, step["if"]))
			}
		}
	}

	return found
}

// workflowFiles returns the files of the workflow folder.
func workflowFiles(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob(workflowsDir + "/*")
	if err != nil {
		t.Fatal(err)
	}

	return files
}

// workflowPin is what TestWorkflows expects of one workflow: the jobs whose
// steps the outline has, and the lines of the outline.
type workflowPin struct {
	stepsOf []string
	want    []string
}

// pinnedWorkflows returns the pin of each file of the workflow folder.
func pinnedWorkflows() map[string]workflowPin {
	const (
		readOnly     = `permissions: {"contents":"read"}`
		checkoutStep = `  step {"uses":"actions/checkout","with":{"persist-credentials":false}}`
	)

	return map[string]workflowPin{
		ciWorkflow: {[]string{"go"}, []string{
			`on: {"pull_request":null,"push":null}`,
			readOnly,
			`job coverage-ratchet: {"runs-on":"ubuntu-latest"}`,
			`job docs: {"runs-on":"ubuntu-latest"}`,
			`job fuzz: {"if":"github.ref == 'refs/heads/main' && github.event_name == 'push'",` +
				`"runs-on":"ubuntu-latest"}`,
			`job go: {"runs-on":"ubuntu-latest"}`,
			checkoutStep,
			`  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum\ninternal/tools/go.sum\n",` +
				`"go-version-file":"go.mod"}}`,
			`  step {"id":"lintcache","name":"Cache the lint binary","uses":"actions/cache","with":{` +
				`"key":"agent-team-lint-${{ runner.os }}-` +
				`${{ hashFiles('.custom-gcl.yml', 'internal/tools/go.sum') }}",` +
				`"path":"bin"}}`,
			`  step {"if":"steps.lintcache.outputs.cache-hit == 'true'",` +
				`"name":"Mark the cached lint binary as current","run":"touch bin/agent-team-lint"}`,
			`  step {"run":"make fmt-check lint modcheck"}`,
			`  step {"continue-on-error":true,"name":"Check out the tested notes","uses":"actions/checkout","with":{` +
				`"path":".tested-notes","persist-credentials":false,"ref":"refs/notes/tested"}}`,
			`  step {"env":{"NOTES_DIR":".tested-notes","SHA":"${{ github.sha }}"},"id":"tested",` +
				`"name":"Look for a tested note",` +
				`"run sha256":"7f944e94c2881cb7216ccb259ab5ae760bef89ed3ed0a2c290f422f8932656f3"}`,
			`  step {"if":"steps.tested.outputs.skip != 'true'","run":"make test"}`,
			`  step {"if":"${{ !cancelled() }}","run":"make vuln"}`, //nolint:misspell // a function of GitHub
			`job workflows: {"runs-on":"ubuntu-latest"}`,
		}},
		platformsWorkflow: {[]string{"macos"}, []string{
			`on: {"workflow_dispatch":null}`,
			readOnly,
			`job macos: {"env":{"TIMING_TEST":"^TestBuildUnder200ms$"},"runs-on":"macos-latest","timeout-minutes":20}`,
			checkoutStep,
			`  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum","go-version-file":"go.mod"}}`,
			`  step {"run":"go test -race -shuffle=on -skip \"$TIMING_TEST\" ./..."}`,
			`  step {"if":"success() || failure()",` +
				`"run":"go test -race -count=1 -v -run \"$TIMING_TEST\" ./internal/session/"}`,
			`  step {"if":"success() || failure()","run":"make sources-check"}`,
		}},
		scheduledWorkflow: {[]string{"links", "sources", "vuln"}, []string{
			`on: {"schedule":[{"cron":"0 6 * * 1"}],"workflow_dispatch":null}`,
			readOnly,
			`job links: {"runs-on":"ubuntu-latest"}`,
			checkoutStep,
			`  step {"name":"Check local and external links","uses":"lycheeverse/lychee-action",` +
				`"with":{"args":"--no-progress --config lychee.toml './**/*.md'"}}`,
			`job sources: {"runs-on":"ubuntu-latest"}`,
			checkoutStep,
			`  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"go.sum","go-version-file":"go.mod"}}`,
			`  step {"run":"make sources-check"}`,
			`job vuln: {"runs-on":"ubuntu-latest"}`,
			checkoutStep,
			`  step {"uses":"actions/setup-go","with":{"cache-dependency-path":"internal/tools/go.sum",` +
				`"go-version-file":"go.mod"}}`,
			`  step {"run":"make vuln"}`,
		}},
	}
}

// TestWorkflows pins the events, the permissions and the jobs of each
// workflow, and the steps of the jobs that hold the skip by a tested note and
// the scheduled and macOS checks.
func TestWorkflows(t *testing.T) {
	t.Parallel()

	pins := pinnedWorkflows()
	files := workflowFiles(t)

	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, filepath.Base(file))
	}

	if want := slices.Sorted(maps.Keys(pins)); !slices.Equal(names, want) {
		t.Errorf("the workflow folder holds %q, want %q", names, want)
	}

	compared := countCases(t, 3)

	for name, pin := range pins {
		compared()

		got := outline(t, readText(t, workflowsDir+"/"+name), pin.stepsOf)
		if !slices.Equal(got, pin.want) {
			t.Errorf("%s has the outline\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(pin.want, "\n"))
		}
	}
}

// TestOnlyAStartByHandLeavesLinux checks that no event but a start by hand
// starts a job on a system other than Linux, which costs more. It holds also
// when the lines of TestWorkflows change.
func TestOnlyAStartByHandLeavesLinux(t *testing.T) {
	t.Parallel()

	compared := countCases(t, 3)

	for _, file := range workflowFiles(t) {
		compared()

		if jobs := offLinux(t, readText(t, file)); len(jobs) > 0 {
			t.Errorf("%s: the jobs %q leave Linux, and not only a person starts them", filepath.Base(file), jobs)
		}
	}
}

// TestNoWorkflowReadsASecret checks that no workflow reads a secret. A token
// from a secret can start another workflow, and so a macOS job, with no
// person.
func TestNoWorkflowReadsASecret(t *testing.T) {
	t.Parallel()

	compared := countCases(t, 3)

	for _, file := range workflowFiles(t) {
		compared()

		if secretsWord.MatchString(readText(t, file)) {
			t.Errorf("%s has the word secrets", filepath.Base(file))
		}
	}
}

// TestOneStepRunsTheTests checks that only the step with the condition of the
// skip by a tested note runs the tests in the CI workflow.
func TestOneStepRunsTheTests(t *testing.T) {
	t.Parallel()

	got := testSteps(t, readText(t, workflowsDir+"/"+ciWorkflow))
	if want := []string{`go: "steps.tested.outputs.skip != 'true'"`}; !slices.Equal(got, want) {
		t.Errorf("the steps of %s that run the tests are %q, want %q", ciWorkflow, got, want)
	}
}

func TestOffLinux(t *testing.T) {
	t.Parallel()

	const (
		mac    = "jobs:\n  m:\n    runs-on: macos-latest\n"
		push   = "on:\n  push:\n"
		matrix = "jobs:\n  m:\n    runs-on: ${{ matrix.os }}\n" +
			"    strategy:\n      matrix:\n        os: [ubuntu-latest]\n"
		linux = "jobs:\n  l:\n    runs-on: ubuntu-latest\n"
	)

	cases := []struct{ name, text, want string }{
		{"a push", push + mac, "m"},
		{"a pull request", "on:\n  pull_request:\n" + mac, "m"},
		{"a schedule", "on:\n  schedule:\n    - cron: \"1 2 3 4 5\"\n" + mac, "m"},
		{"a call", "on:\n  workflow_call:\n" + mac, "m"},
		{"a run of another workflow", "on:\n  workflow_run:\n" + mac, "m"},
		{"a dispatch of the repository", "on:\n  repository_dispatch:\n" + mac, "m"},
		{"one event as a text", "on: push\n" + mac, "m"},
		{"events as a list", "on: [push, workflow_dispatch]\n" + mac, "m"},
		{"a push beside a start by hand", "on:\n  workflow_dispatch:\n  push:\n" + mac, "m"},
		{"no event", mac, "m"},
		{"only by hand", "on:\n  workflow_dispatch:\n" + mac, ""},
		{"only by hand as a text", "on: workflow_dispatch\n" + mac, "m"},
		{"Linux", push + linux, ""},
		{"a list of labels", push + "jobs:\n  m:\n    runs-on: [ubuntu-latest]\n", "m"},
		{"a matrix", push + matrix, "m"},
		{"another expression", push + "jobs:\n  m:\n    runs-on: ${{ vars.RUNNER }}\n", "m"},
		{"a call of another workflow", push + "jobs:\n  m:\n    uses: ./.github/workflows/other.yml\n", "m"},
		{"two jobs", push + linux + "  m:\n    runs-on: macos-latest\n", "m"},
		{"a Linux version", push + "jobs:\n  l:\n    runs-on: ubuntu-24.04\n", ""},
		{"a label that starts with ubuntu", push + "jobs:\n  m:\n    runs-on: ubuntumac\n", "m"},
	}
	compared := countCases(t, 20)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if got := strings.Join(offLinux(t, c.text), " "); got != c.want {
				t.Errorf("offLinux gives %q, want %q", got, c.want)
			}

			compared()
		})
	}
}

func TestSecretsWord(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text string
		want bool
	}{
		{"token: ${{ secrets.PAT }}", true},
		{"token: ${{ secrets['PAT'] }}", true},
		{"token: ${{ SECRETS.PAT }}", true},
		{"token: ${{ fromJSON(toJSON(secrets)).PAT }}", true},
		{"token: ${{ secrets .PAT }}", true},
		{"secrets: inherit", true},
		{"token: ${{ github.token }}", false},
		{"token: ${{ env.nosecrets.PAT }}", false},
		{"run: aws secretsmanager list-secret-ids", false},
	}
	compared := countCases(t, 9)

	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			t.Parallel()

			if got := secretsWord.MatchString(c.text); got != c.want {
				t.Errorf("secretsWord matches: %v, want %v", got, c.want)
			}

			compared()
		})
	}
}

func TestTestSteps(t *testing.T) {
	t.Parallel()

	step := func(run string) string {
		return "jobs:\n  j:\n    steps:\n      - run: |\n          " + run + "\n"
	}

	const found, none = "j: null", ""

	cases := []struct{ name, text, want string }{
		{"test", step("make test"), found},
		{"check", step("make check"), found},
		{"flags and two targets", step("CI=1 make -j4 lint test"), found},
		{"after another command", step("true && make test; echo done"), found},
		{"the second line", step("echo start\n          make test"), found},
		{"a redirect", step("make test>out.log"), found},
		{"a target that starts with test", step("make test-data"), none},
		{"other targets", step("make fmt-check lint modcheck"), none},
		{"a longer target", step("make testdata"), none},
		{"cmake", step("cmake test"), none},
		{"an echo in double quotes", step(`echo "make test runs"`), none},
		{"an echo in single quotes", step(`echo 'make check'`), none},
		{
			"two jobs",
			"jobs:\n  b:\n    steps:\n      - run: make test\n  a:\n    steps:\n" +
				"      - if: always()\n        run: make test\n",
			`a: "always()", b: null`,
		},
		{
			// The second job only prints: the shell joins the lines of a text in
			// double quotes too.
			"a line continuation",
			step("make lint \\\n          test") +
				"  k:\n    steps:\n      - run: |\n          echo \"make \\\n          test\"\n",
			found,
		},
	}
	compared := countCases(t, 14)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			if got := strings.Join(testSteps(t, c.text), ", "); got != c.want {
				t.Errorf("testSteps gives %q, want %q", got, c.want)
			}

			compared()
		})
	}
}

func TestDecodeWorkflow(t *testing.T) {
	t.Parallel()

	const document, second, bad = "on: push\n", "a second document", "not YAML"

	cases := []struct{ name, text, want string }{
		{"one document", document, "map[on:push]"},
		{"a start mark", "---\n" + document, "map[on:push]"},
		{"an empty text", "", "map[]"},
		{"a second document", document + "---\non: push\n", second},
		{"an empty second document", document + "---\n", second},
		{"a text that is not YAML", "on: [\n", bad},
	}
	compared := countCases(t, 6)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			workflow, err := decodeWorkflow(c.text)
			got := fmt.Sprint(workflow)

			switch {
			case errors.Is(err, errSecondDocument):
				got = second
			case err != nil:
				got = bad
			default:
			}

			if got != c.want {
				t.Errorf("decodeWorkflow gives %q and %v, want %q", got, err, c.want)
			}

			compared()
		})
	}
}
