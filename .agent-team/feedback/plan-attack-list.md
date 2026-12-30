# Attack list of the plan review

The core fragment `plan-questions` (`library/fragments/plan-questions.md`) has the
six questions that each plan review asks. This file has the questions that this
project adds. The plan review asks them after the six. The section
[13.6 of the process page](../../docs/80-development/50-process-feedback.md#136-the-plan-review)
says who adds and removes a question, and when.

| ID | Name | Question | Added by |
|---|---|---|---|
| a | A bad input with no message | Which bad input does each new or changed check pass with no message? For each place where the check ends early or skips input, name one bad input whose mistake comes after that place. For a check that reads a file format, name another reader of the format that gives the expected result. That reader, or a list of each form of the format, also chooses the inputs, good and bad, and not the output of the check itself. | V2-1, R3-2 and V3-1 of `2026-12-23-backport-g4b` |
| b | A parser that follows another program | Does the change read text that another program reads or runs, for example a shell command? Then the plan has these four things. (1) A random test over the whole syntax, with that program as the judge, that is written before the parser. It takes no shape from a finding. (2) What the parser does with text that it cannot read for sure: it refuses the text, or says so. (3) The settings and options of that program that change how it reads the text. (4) The cases come from the documentation of the program, in full, and not from memory or from the list in the code. Each rule has harmless cases next to the ones that it refuses. A stand-in refuses what the real program refuses. | V1-2, N11, R2-1 and V2-1 of `2026-12-24-guard-rules`; part (4): V3-2, V4-2, V4-4 and V6-2 of the same task (owner, 2026-12-28, task `2026-12-28-improve-step-10`) |
| c | The other side | For each condition of a rule: who meets it and must not, and who does not meet it and must? For each read and each write between two processes: what is its time limit, also when the other side stops? | R2-1 to R2-3 and V3-1 of `2026-12-29-judge-login` (owner, 2026-12-30, task `2026-12-30-improve-step-11`) |
