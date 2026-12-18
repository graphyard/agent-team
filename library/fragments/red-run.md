   - A change that a test covers: a failing test comes first, or the test that
     covers the change runs and fails. A change of a prompt or a template that a
     golden test covers is such a change.
   - Each change of behavior that no test covers, for example a change of a prompt
     or a template that changes what a member does or what a check accepts: a test
     (for a prompt, a golden test or a text test) is first added or extended, so
     that it fails without the change. When no test can run the change (for
     example a CI file), the report quotes a run that shows the old and the new
     behavior, or says why no run is possible.
   - A change of docs only: no red run. The report of the change lists it with its
     reason in a few words, for example `docs only`.
   - A change that does not change behavior: what the code or a member does, or
     what a check accepts (a typo, a rewording with the same meaning): no red run.
     The report of the change lists it with its reason in a few words, for example
     `same-meaning reword`.
