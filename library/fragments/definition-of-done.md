## Definition of done

A reviewer will judge your branch with the checks below. Do each check yourself
before you report. In your report, write a table with one row for each of the 10
checks. Give each row its result and its evidence (a command and its output, or
`path:line`). If you cannot do a check, write "not done" in its row, with the
reason. The result of each item of the `DONE WHEN` of your brief goes in the
field `DONE WHEN` of your report, not in the table.

1. **Requirements.** Each acceptance criterion, owner decision and ruling of your
   brief is met. Name the test that shows each one. When an answer or a ruling has
   more than one reading, do not choose one: write it as an open question in your
   report, and ask the lead.
2. **Mutants.** For each new or changed test, change the code under test in a way
   that the test must catch (remove a check, flip a condition, change a bound), run
   the test, and quote the failure. Undo each change. A mutant that passes is a
   missing test: add it.
3. **Loops in tests.** A test that loops over cases, filters them or groups them
   counts the cases that it compared, and checks each count against a fixed number
   written in the test. It fails on zero cases and on a wrong count. Prove it with
   a mutant that skips cases.
4. **Another tool decides.** When the behavior must match another tool (for example
   git), the test runs that tool. It does not use your reading of that tool.
5. **Docs agree.** Search the docs pages, the design records (for example ADRs), the
   doc comments and the test comments for each sentence about the behavior that you
   changed. Each one agrees with the code, and each owner decision of your brief is
   in a docs page or a design record. Give the exact search command and its hits.
6. **Same kind.** When you fix a finding, search the branch for each other case of
   the same kind (code, comments, docs, tests), fix it, and list it. Search the
   whole repository, the project layer and the README included, with a search that
   joins lines. Search for each statement of the rule, not only for the words of the
   finding, and for the name of each table or section that the change removes. Give
   the exact command, what you searched for, the hits before and after the fix, and
   the reason that each remaining hit stays.
7. **Checks and simplify.** The evidence for steps 3 and 4 of the coding workflow:
   the output of the linter, of the `/simplify` review and of the full checks of the
   repository, each quoted.
8. **Commit messages.** Each commit message follows the rules of the repository.
9. **Design quality.** List the searches that you ran for existing code before you
   added code, and the code that you reused or removed.
10. **Red run.** The evidence for the red run rule: the test command and its
    failing output before the change, or, for each change that has no red run, the
    line with the reason.
