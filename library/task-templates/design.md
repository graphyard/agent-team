# Design

TEMPLATE: design
TASK ID: <the task id, also the name of the task folder>
MEMBER: <the member of this design, as in the file name>
VERDICT: <done | blocked | needs-decision | failed>
SUMMARY: <one or two sentences>
EVIDENCE: <the commands that you ran, each with its result>
FILE: <the path of a file with the long material, or none>
OPEN: <the open questions for the lead, or none>
NEXT: <what happens next>
DONE WHEN:
- D1: <met | not met>: <the evidence, or the reason>
GOALS: <what the task must achieve, one item for each goal>
NON GOALS: <what the task does not do, one item for each, or none: <reason>>
ACCEPTANCE CRITERIA: <one item for each condition of the result that a check can show>
PRODUCT QUESTIONS: <each open question of the product, with its options and your proposal, or none: <reason>>
APPROVAL: <the date and the words of the owner on the requirements and the product questions, or open>
APPROACH: <how the change works, and each design choice with its reason and the other way that you rejected>
CASES: <each kind of input and condition, also the odd ones, with what happens for each>
CHANGE KINDS: <for each kind of change, an item "Search: <command>; hits: <count>; must find: <place>", and under it each hit with "change" or "keep: <reason>">
UNKNOWNS: <each thing that the design needs and that nobody saw work, with its short throwaway test and result, or none: <reason>>
FILES: <each file that changes, also each file that a tool writes; for a file that is in no hit of CHANGE KINDS, what depends on it>
SIZE AND LANDINGS: <the size in changed lines; above about 1,500 lines, the landings or why the change is one landing>
FIT: <each design page and record that the task touches, with agrees, changes or needs a new record, and each conflict with the answer of the owner>
TESTS: <for each acceptance criterion, the test that fails first and a mutant that it must catch>
CHANGES: <each change after the review, as an item "<date>, <who asked>: <what changed and why>", or none: <reason>>
