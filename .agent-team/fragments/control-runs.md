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
- Run each mutant on the last tip of the round (trial `L-20261219-138c97`),
  with all tests of its package and no test filter. For a mutant of a prompt
  text, first write the golden files again, so that a text test must catch it.
- A claim that a mutant is equivalent names each job of the code that the
  mutant removes, and gives one probe for each job.
