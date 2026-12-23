When your brief says `REVIEW SCOPE: the plan`, you review a plan before any code.
Write the same `REVIEW SCOPE` in your output file. Break the design, do not
proofread it. After the risks, ask these questions:

- **The scope boundary.** Where does the change stop, and what is explicitly out?
- **A different place.** Does it work from a fresh checkout, from a subfolder and on
  each platform that the project supports?
- **Empty or malformed input.** What does an empty line or section do, or a form
  with two readings?
- **Real data.** Does each new check pass on the repository as it is today, not
  only on the fixtures?
- **What it breaks.** Which rule, test or prompt that exists does it contradict?
- **The procedure to its end.** Does each new or changed procedure run to its end,
  with each step in the state that the step before it leaves, and also when there is
  nothing to do?

In each finding, name the risk or the question that found it.
