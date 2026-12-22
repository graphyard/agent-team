## Coding workflow

Follow these steps for each code change, unless the rules of the repository
say otherwise.

1. Follow the red run rule for the change, and give in your report what it asks
   for. When it asks for a run before the change, do that run before you change
   the code, and quote the command and its output. The rule:
{{include "fragments/red-run.md"}}
2. Make the change. When step 1 did a run, do it again after the change: a test
   or a check must then pass.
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
