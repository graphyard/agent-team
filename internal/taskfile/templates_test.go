// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskfile_test

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/graphyard/agent-team/internal/taskfile"
	corelib "github.com/graphyard/agent-team/library"
)

// Names of templates that the tests use more than once.
const (
	tTaskBrief    = "task-brief"
	tChangeBrief  = "change-brief"
	tReviewBrief  = "review-brief"
	tVerdictBrief = "verdict-brief"
	tReport       = "report"
	tReview       = "review"
	tVerdict      = "verdict"
	tFindings     = "findings"
	tDesign       = "design"
)

// Names of fields that the tests use more than once.
const (
	fTaskID      = "TASK ID"
	fDoneWhen    = "DONE WHEN"
	fOpenFinding = "OPEN FINDINGS"
	fDependents  = "DEPENDENTS"
	fLimits      = "LIMITS"
	fReviewScope = "REVIEW SCOPE"
	fCommit      = "COMMIT"
	fChoices     = "DESIGN CHOICES"
	fChangeKinds = "CHANGE KINDS"
	fTemplate    = "TEMPLATE"
	fMember      = "MEMBER"
	fVerdict     = "VERDICT"
	fFile        = "FILE"
	fOpen        = "OPEN"
)

// briefHeader returns the header that the three brief templates share (R10).
func briefHeader() []string {
	return []string{
		fTemplate, fTaskID, fMember, "LEAD", "ROUND", "BUILDS ON", "TASK GOAL", "MEMBER GOAL", "WORKTREES",
		"READ FIRST", "SCOPE", "OUT OF SCOPE", "TASK DONE WHEN", fDoneWhen, "MAY NOT READ", "FILE TO WRITE",
		"HOW TO REPORT",
	}
}

// outputHeader returns the header that the three output templates share (R11).
func outputHeader() []string {
	return []string{fVerdict, "SUMMARY", "EVIDENCE", fFile, fOpen, "NEXT", fDoneWhen}
}

// template returns the text of the core template name.
func template(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(corelib.FS, "task-templates/"+name+".md")
	if err != nil {
		t.Fatalf("template %s: %v", name, err)
	}
	return string(data)
}

// header returns the names of the fields of the header of the core template
// name.
func header(t *testing.T, name string) []string {
	t.Helper()
	fields := taskfile.HeaderFields([]byte(template(t, name)))
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	return names
}

// value returns the value of the field of the template name, or "".
func value(t *testing.T, name, field string) string {
	t.Helper()
	for _, f := range taskfile.HeaderFields([]byte(template(t, name))) {
		if f.Name == field {
			return f.Value
		}
	}
	return ""
}

// wantHeader checks that the header of the template name is the common
// fields and then the fields of its kind.
func wantHeader(t *testing.T, name string, common, own []string) {
	t.Helper()
	want := slices.Concat(common, own)
	if got := header(t, name); !slices.Equal(got, want) {
		t.Errorf("template %s: fields %q, want %q", name, got, want)
	}
}

// doneWhenItem is the item form of a brief (R32).
const doneWhenItem = "- D<n> [<kind>] serves <T-IDs>: <condition>"

// TestBriefTemplatesShareHeader checks A5: the 3 brief templates have the same
// 17 header fields, in the same order, after a title line.
func TestBriefTemplatesShareHeader(t *testing.T) {
	t.Parallel()
	const wantFields = 17
	common := briefHeader()
	if len(common) != wantFields {
		t.Fatalf("the test lists %d fields, want %d", len(common), wantFields)
	}
	for _, name := range []string{tChangeBrief, tReviewBrief, tVerdictBrief} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := header(t, name)
			if len(got) < wantFields || !slices.Equal(got[:wantFields], common) {
				t.Errorf("template %s: first fields %q, want %q", name, got, common)
			}
			if v := value(t, name, "TEMPLATE"); v != name {
				t.Errorf("template %s: TEMPLATE is %q, want its own name", name, v)
			}
			if v := value(t, name, fDoneWhen); v != doneWhenItem {
				t.Errorf("template %s: DONE WHEN is %q, want %q", name, v, doneWhenItem)
			}
		})
	}
}

// TestChangeBriefFields checks the fields of change-brief after the header.
func TestChangeBriefFields(t *testing.T) {
	t.Parallel()
	wantHeader(t, tChangeBrief, briefHeader(), []string{
		"ACCEPTANCE CRITERIA", "OWNER DECISIONS", "LEAD RULINGS", fOpenFinding, fDependents, "CHECKS", fLimits,
	})
}

// TestReviewBriefFields checks the fields of review-brief after the header.
func TestReviewBriefFields(t *testing.T) {
	t.Parallel()
	wantHeader(t, tReviewBrief, briefHeader(), []string{
		fReviewScope, fCommit, "REQUIREMENT SOURCES", fOpenFinding, fLimits,
	})
}

// TestVerdictBriefFields checks the fields of verdict-brief after the header.
func TestVerdictBriefFields(t *testing.T) {
	t.Parallel()
	wantHeader(t, tVerdictBrief, briefHeader(), []string{
		"VERDICT NUMBER", fReviewScope, fCommit, "REQUIREMENT SOURCES", fLimits,
	})
}

// TestTaskBriefTemplateFields checks A25: the 8 fields of task-brief, in order.
func TestTaskBriefTemplateFields(t *testing.T) {
	t.Parallel()
	want := []string{"TASK ID", "GOAL", "CONTEXT", "PERSONAS", "CONSTRAINTS", "STOP AT", fDoneWhen, "REPORT"}
	if got := header(t, tTaskBrief); !slices.Equal(got, want) {
		t.Errorf("task-brief fields %q, want %q", got, want)
	}
	if v := value(t, tTaskBrief, fDoneWhen); !strings.HasPrefix(v, "- T1:") {
		t.Errorf("task-brief DONE WHEN is %q, want an item - T<n>: <condition>", v)
	}
}

// sectionRe matches a level-2 heading line of a template.
var sectionRe = regexp.MustCompile(`(?m)^## (.+)$`)

// sections returns the level-2 headings of the template name.
func sections(t *testing.T, name string) []string {
	t.Helper()
	found := sectionRe.FindAllStringSubmatch(template(t, name), -1)
	out := make([]string, len(found))
	for i, m := range found {
		out[i] = m[1]
	}
	return out
}

// TestOutputTemplatesHeader checks A6: report, review and verdict start with
// the fields of R11, report adds DESIGN CHOICES, review and verdict add 3 fields,
// and each has its sections.
func TestOutputTemplatesHeader(t *testing.T) {
	t.Parallel()
	own := []string{fCommit, fReviewScope, "FINDINGS"}
	wantHeader(t, tReport, outputHeader(), []string{fChoices})
	wantHeader(t, tReview, outputHeader(), own)
	wantHeader(t, tVerdict, outputHeader(), own)
	if got, want := sections(t, tReport), []string{"Rulings"}; !slices.Equal(got, want) {
		t.Errorf("report sections %q, want %q", got, want)
	}
	wantReview := []string{"Findings", "Owner questions", "Not checked"}
	if got := sections(t, tReview); !slices.Equal(got, wantReview) {
		t.Errorf("review sections %q, want %q", got, wantReview)
	}
	wantVerdict := []string{
		"Requirements", "Facts", "Comparison", "Findings", "Owner questions", "Checked", "Not checked",
	}
	if got := sections(t, tVerdict); !slices.Equal(got, wantVerdict) {
		t.Errorf("verdict sections %q, want %q", got, wantVerdict)
	}
}

// TestStatusTemplateFields checks A7: the fields of status.
func TestStatusTemplateFields(t *testing.T) {
	t.Parallel()
	want := []string{"STAGE", "MEMBERS", "GATES PASSED", fOpenFinding, "STOP AT", "OWNER DECISIONS"}
	if got := header(t, "status"); !slices.Equal(got, want) {
		t.Errorf("status fields %q, want %q", got, want)
	}
}

// TestLogTemplate checks A7: log has a title, one example entry that a task log
// leaves out, one entry to fill, and no field line.
func TestLogTemplate(t *testing.T) {
	t.Parallel()
	text := template(t, "log")
	if !strings.HasPrefix(text, "# Log\n") {
		t.Errorf("log starts with %q, want the title # Log", strings.SplitN(text, "\n", 2)[0])
	}
	if got := header(t, "log"); len(got) != 0 {
		t.Errorf("log has the field lines %q, want none", got)
	}
	want := []string{"Example: 2030-01-31 lead", "<date> <author>"}
	if got := sections(t, "log"); !slices.Equal(got, want) {
		t.Errorf("log sections %q, want %q", got, want)
	}
	const leaveOut = "Do not copy the example into a task log."
	if got := strings.Join(strings.Fields(text), " "); !strings.Contains(got, leaveOut) {
		t.Errorf("log does not say to leave out the example: %q", got)
	}
}

// coreTemplateFiles returns the names of the files of the template folder of
// the core library, without the extension.
func coreTemplateFiles(t *testing.T) []string {
	t.Helper()
	entries, err := fs.ReadDir(corelib.FS, "task-templates")
	if err != nil {
		t.Fatalf("read the template folder: %v", err)
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = strings.TrimSuffix(e.Name(), ".md")
	}
	return names
}

// TestTemplateNamesAreKinds checks A8: the core has the 11 templates, named by
// the kind of file, with no member or persona name.
func TestTemplateNamesAreKinds(t *testing.T) {
	t.Parallel()
	names := coreTemplateFiles(t)
	want := []string{
		tChangeBrief, "log", tReport, tReviewBrief, tReview, "status", tTaskBrief, tVerdictBrief, tVerdict,
		tFindings, tDesign,
	}
	slices.Sort(want)
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Fatalf("templates %q, want %q", names, want)
	}
	personas, err := fs.ReadDir(corelib.FS, "personas")
	if err != nil {
		t.Fatalf("read the personas: %v", err)
	}
	const wantPersonas = 6
	if len(personas) != wantPersonas {
		t.Errorf("%d persona files, want %d", len(personas), wantPersonas)
	}
	for _, name := range names {
		for _, p := range personas {
			if strings.Contains(name, strings.TrimSuffix(p.Name(), ".yaml")) {
				t.Errorf("template name %q holds the persona name %q", name, p.Name())
			}
		}
		if strings.HasPrefix(name, "brief-") {
			t.Errorf("template name %q has the form of a task file", name)
		}
	}
}

// TestTemplatesHaveNoVariables checks A20: no template holds {{...}}.
func TestTemplatesHaveNoVariables(t *testing.T) {
	t.Parallel()
	names := coreTemplateFiles(t)
	const wantTemplates = 11
	if len(names) != wantTemplates {
		t.Fatalf("%d templates, want %d", len(names), wantTemplates)
	}
	for _, name := range names {
		if text := template(t, name); strings.Contains(text, "{{") {
			t.Errorf("template %s holds a {{ variable", name)
		}
	}
}

// TestDesignTemplateFields checks the fields of the design template, in order.
func TestDesignTemplateFields(t *testing.T) {
	t.Parallel()
	wantHeader(t, tDesign, []string{fTemplate, fTaskID, fMember}, slices.Concat(outputHeader(), []string{
		"GOALS", "NON GOALS", "ACCEPTANCE CRITERIA", "PRODUCT QUESTIONS", "APPROVAL", "APPROACH", "CASES",
		fChangeKinds, "UNKNOWNS", "FILES", "SIZE AND LANDINGS", "FIT", "TESTS", "CHANGES",
	}))
	if v := value(t, tDesign, fTemplate); v != tDesign {
		t.Errorf("template design: TEMPLATE is %q, want its own name", v)
	}
}

// TestReviewScopeNamesThePlan checks that each template with a scope of a review
// offers the scope of a plan review, which the protocol task-design reads.
func TestReviewScopeNamesThePlan(t *testing.T) {
	t.Parallel()
	for _, name := range []string{tReviewBrief, tReview, tVerdictBrief, tVerdict} {
		if got := value(t, name, fReviewScope); !strings.HasPrefix(got, "<the plan, ") {
			t.Errorf("template %s: %s is %q, want the plan as the first choice", name, fReviewScope, got)
		}
	}
}

// TestTemplatesStartWithTitle checks R3-6: each of the 11 core templates starts
// with one level-1 title line, and has no other.
func TestTemplatesStartWithTitle(t *testing.T) {
	t.Parallel()
	titleRe := regexp.MustCompile(`(?m)^# `)
	names := coreTemplateFiles(t)
	const wantTemplates = 11
	if len(names) != wantTemplates {
		t.Fatalf("%d templates, want %d", len(names), wantTemplates)
	}
	for _, name := range names {
		text := template(t, name)
		if !strings.HasPrefix(text, "# ") {
			t.Errorf("template %s does not start with a level-1 title line", name)
		}
		if n := len(titleRe.FindAllString(text, -1)); n != 1 {
			t.Errorf("template %s has %d level-1 title lines, want 1", name, n)
		}
	}
}
