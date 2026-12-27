# ADR 0019: The core library is general

- Status: Accepted; amended by [ADR 0020](0020-replies-and-general-core.md) (the check and the rank live in the project layer of this repository, a test also scans the text that Go code writes), [ADR 0031](0031-lesson-files-for-process-feedback.md) (the record of a backport and of a partial backport), [ADR 0037](0037-task-file-templates.md) (the rule covers the task file templates)
- Date: 2026-12-15
- Amends: [ADR 0018](0018-review-rules-in-core.md) (the check of project
  text in the core: the test now has a deny list and covers each file that
  the core ships; the rubric ranks a project-specific statement)

## Decision

The owner decided on 2026-12-15 (D12 of the second dogfood run) that the
core library serves any project.

- A persona, fragment, capability or team of the core names a project
  concept only as an example, or through a variable that the project sets
  (`{{repo.path}}`, `{{team.work_dir}}`). It names no path, tool, command or
  convention of one project. The text of one project stays in the project: a
  patch in `.agent-team/`, or nothing new when the rules of the repository
  already state it. [Section 7.8 of the configuration generator design](../20-config-generator.md#78-general-core)
  has the rule.
- A backport splits a rule into its general part, which moves to the core,
  and its project part, which stays in the project. Section 8.2 of the
  [process feedback design](../80-development/50-process-feedback.md#82-backports)
  has the step and the record of a partial backport.
- The review rubric ranks a project-specific statement in the core as a
  violation of the design quality standard: P1 when the change adds it, P2
  when it was there before (`fragments/review-rubric.md`; owner decision of
  2026-12-15, after the first review round). The design quality standard has a
  "General core" check (`fragments/design-quality.md`).
- The test `TestCoreLibraryIsGeneral` fails when a file that the core
  library ships matches a term of a deny list: the paths, tools and
  conventions of this repository. The deny list and the allow list (file,
  term and reason) are Go tables in `internal/resolve/generalcore_test.go`.
  The test reads each kind of file that `library/` ships, also the YAML
  files and the patch of TokenEconomizer. It does not read the project layer.
  It counts the files and the terms that it compared.
- Ruling: the test replaces `TestCoreTextHasNoProjectText` of
  `reviewrules_test.go`. The register IDs, the word trial and `.agent-team/`
  are terms of the new deny list, so each term has one home. The new test
  also reads the capabilities and the patch, which the old test did not
  read. Cost if wrong: a term that the old test caught and the new list
  lacks. The new list keeps these three terms.
- Ruling: the four convention phrases of `TestCorePromptsNeedNothingOfOthers`
  (`the Go standard library`, `the package map`, `the ADRs`, `no ADR`) move
  into the deny list, so the conventions of one project have one home. That
  test is the narrow check that [ADR 0018](0018-review-rules-in-core.md)
  names, and it keeps only the phrases about other members. Each phrase is a
  term with `\s+` between its words, because a prompt file wraps its lines
  (the old test read the prompt with the line breaks removed). `the ADRs`
  stays a term, and "design records (for example ADRs)" stays general. Cost
  if wrong: a core text that needs one of these words as an example uses an
  allow entry with a reason.

## Rejected alternatives

- **Review only.** The second dogfood run found five project-specific
  statements in `library/` by a hand check (run record, section 4.2). A rule
  that only people check is found late, and costs a review round for each
  case.
- **A test with no allow list.** A general text can look like a term, and a
  test with no exception would force a worse wording. The allow list names
  the file, the term and the reason, and the test fails for an entry that
  matches nothing.
- **A deny list in a data file.** A Go table in the test is read with the
  test, and the build has no new file to load (owner decision of 2026-12-15).
- **A list of allowed words instead of a deny list.** The core text is
  prose, and no list of words can be complete.
- **Keep the old test and add the new one.** Two tests would hold the same
  three terms.

## Rationale

The first backport of review rules moved text of this repository into the
core (a findings file, a backlog row, a package map, the ADRs). Each case was
found in a review round. A principle with a rule, a test and a rank makes the
author of the change find it first. The cost: the deny list finds only the
paths and tools that it names, so the review rank stays, and the allow list
needs a reason for each exception.

## Related

- [General core](../20-config-generator.md#78-general-core): the rule.
- [Process feedback](../80-development/50-process-feedback.md#82-backports):
  the split of a backport.
- [Overview](../05-overview.md#goals): the goal.
- [ADR 0018](0018-review-rules-in-core.md): the review rules in the core,
  which named this check as a follow-up.
- [Run record of the second dogfood run](../90-decisions/0031-lesson-files-for-process-feedback.md):
  section 4.2.

## Notes

- 2026-12-16: the link of the run record of the second dogfood run now points to ADR 0031, because the run record was removed (commit `0ce57291` has it), by [ADR 0031](0031-lesson-files-for-process-feedback.md).
