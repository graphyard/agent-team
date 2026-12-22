   Each part of a change gets one case: the first of these cases that fits it.
   One commit can hold several parts, such as code and docs, or a prompt and its
   golden files. The tests of a change of behavior, of a refactoring or of a
   rewording are part of that change.

   - A change of docs only, also of the rules files of a repository: no red run.
     A prompt or a template that the repository builds or ships is not docs, nor
     is another file that its program reads. The report lists it with its reason,
     for example `docs only`.
   - A typo, a rewording with the same meaning, or a comment, when it renames
     nothing and changes nothing of what the code or a member does, or of what a
     check accepts: no red run. For this case, none of these is such a change:
     other words in a message that no program parses, a file that a tool writes
     again, such as a golden file, and a test that holds the old words, or a
     number from them, and gets the new ones. The report lists it with its reason,
     for example `same-meaning reword`.
   - A file that a tool makes from another part of the change or from the tests,
     such as generated code, a golden file or a coverage baseline: no run of its
     own. The report lists it with its reason, for example `generated`. A golden
     file that is written again after the code is not the failing test of the
     change. A lock file that takes a new version is not this case.
   - A change of tests only, also of their helpers: the report quotes a run of
     each case that is new or checks something new, against code that the case
     must reject (a mutant).
     With no such case, it gives the reason, for example `tests tidied`. It also
     gives the reason for each case that the change removes, turns off or makes
     accept more. A test that checks the repository itself, so the docs, the file
     names, the comments or the form of the code, and not what the program does or
     ships, is not this case when it is new or what it accepts changes.
   - A new version of a dependency or a tool to fix a fault that a check shows:
     the report quotes that check, for example a vulnerability scan, before and
     after the change.
   - A change that no test can run, for example of a CI file, and a change of
     behavior for which no test can fail on the old code, such as the fix of a
     fault that depends on timing: the report quotes a run that shows the old and
     the new behavior, or says why no run is possible, and the lead approves it.
     For the second kind, the report also says why no test can fail. A test that
     is only hard to write makes neither kind.
   - A refactoring (the code changes, its behavior does not), also the removal of
     code that nothing uses and each other new version that changes no behavior
     and is not to fix a fault: a test covers it, and the report quotes its
     passing run before and after the change. When no test covers it, add one
     before the change and see it pass. For code that nothing uses, that test
     covers the code around it: add no test for the removed code.
   - Each other change, so each change of what the code or a member does, or of
     what a check accepts, also in a prompt or a template: the test comes first,
     and no code of the change is written before its failing test. Change a test
     to expect the new behavior, or add one (for a prompt, a golden test or a
     text test). For a test that checks the repository itself, first add a case
     that it decides wrongly today; for a new one, run it on a text that it must
     refuse. A test that does not compile is not the
     failing test: you can first add an empty declaration, with no behavior, so
     that it compiles. The failing test is the run that fails on its result. Code
     written before its failing test, also to explore, is removed and written
     again. The report quotes the failing run and the passing run.
