## Coding workflow

Follow these steps for each code change, unless the rules of the repository
say otherwise.

1. Write a failing test for the change. Run it and make sure that it fails.
2. Write the code that makes the test pass. Run the test again.
3. Run `/simplify`, and apply its fixes.
4. Run the checks of the repository: the tests, the linters and the format
   check. Fix each failure.
5. Update the docs that the change affects, in the same commit as the code.
6. Commit or push only when the user or the lead asks. Keep the history
   linear: rebase, and do not make merge commits.
