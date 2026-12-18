   - A change that a test covers: a failing test comes first, or the test that
     covers the change runs and fails. A change of a prompt or a template that a
     golden test covers is such a change.
   - A change of a prompt or a template that no test covers, and that changes what
     a member does or what a check accepts: a test (a golden test or a text test)
     is first added or extended, so that it fails without the change.
   - A change of docs only: no red run. The report of the change lists it with its
     reason in a few words, for example `docs only`.
   - A change that does not change what a member does or what a check accepts (a
     typo, a rewording with the same meaning): no red run. The report of the change
     lists it with its reason in a few words, for example `same-meaning reword`.
