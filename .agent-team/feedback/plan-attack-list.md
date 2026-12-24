# Attack list of the plan review

The core fragment `plan-questions` (`library/fragments/plan-questions.md`) has the
six questions that each plan review asks. This file has the questions that this
project adds. The plan review asks them after the six. The section
[13.6 of the process page](../../docs/80-development/50-process-feedback.md#136-the-plan-review)
says who adds and removes a question, and when.

| ID | Name | Question | Added by |
|---|---|---|---|
| a | A bad input with no message | Which bad input does each new or changed check pass with no message? For each place where the check ends early or skips input, name one bad input whose mistake comes after that place. For a check that reads a file format, name another reader of the format that gives the expected result. That reader, or a list of each form of the format, also chooses the inputs, good and bad, and not the output of the check itself. | V2-1, R3-2 and V3-1 of `2026-12-23-backport-g4b` |
