## Coding workflow

Follow these steps for each code change, unless the rules of the repository
say otherwise.

1. Do the red run before you change the code. Quote the test command and its
   failing output in your report. The cases:
{{include "fragments/red-run.md"}}
2. Write the code that makes the test pass. Run the test again.
3. Run the linter of the repository and fix each issue. Then run `/simplify`, and
   apply its fixes. Give `/simplify` the acceptance criteria of your brief, so that
   it does not report a required item. In a fix round, run `/simplify` on the diff
   of the fix only. A diff under 100 lines, or a diff with no code, is reviewed
   inline in place of the review agents; say so in your report. For a task with
   several commits, one run over the branch before you report is enough.
4. Only then run the full checks of the repository: the tests, the linters and the
   format check. Fix each failure. An edit that the linter or `/simplify` asked for
   needs only a passing run of the full checks. It needs no new `/simplify`.
5. Update the docs that the change affects, in the same commit as the code.
