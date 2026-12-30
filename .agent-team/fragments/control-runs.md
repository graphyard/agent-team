Checks that can fail (trial `L-20261219-511928`). A check here is a test, a
lint, a search or a live probe. These rules add to each other rule about
checks and mutants.

- Who asks for a check names the defect that the check must find, and a
  control run that must fail because of that defect. In a brief, a
  `DONE WHEN` item asks for the output of the control run.
- The control run goes through the same command and the same filter as the
  check.
- Your output file quotes both runs, the count of what the check covered
  (files, cases or hits), and what the check misses.
- Mutants (trial `L-20261219-1dfe4e`): a mutant is the control run of a test.
  Also make one mutant for each new call, for each new condition and for each
  sentence that a test pins.
- Mutant runs have a time limit. The brief names it, and without one it is 30
  minutes for one run. On the last tip of the round, run the mutants of the
  code that changed since the last full run, and those that no test caught in
  it (trial `L-20261219-138c97`). Run all mutants one time, and only when the
  brief asks for it. When the limit ends a run, your report lists the mutants
  that did not run. Run each mutant with all tests of its package and no test
  filter. For a mutant of a prompt text, first write the golden files again, so
  that a text test must catch it.
- A claim that a mutant is equivalent names each job of the code that the
  mutant removes, and gives one probe for each job.

Tried on (trial `L-20261219-29bbac`): before a design rule, a ruling or an
owner option that has cases goes out, its writer runs it on real input and
adds one line, `Tried on: <input, command, result>`. The line says which
files or cases the writer used, the exact command or reader that it ran on
them, and what came out.

Trial `L-20261221-f6fb41`: write the load (`/proc/loadavg`) next to each
timing that you report. Trial `L-20261221-edd576`: run the tests of
`internal/tools` with `-count=1`, so that the Go test cache cannot give an old
result.

Generated shell text (lesson `L-20261228-a72440`): before a probe or a test gives generated text to a shell, read section 13.8 of
`docs/80-development/50-process-feedback.md`.
