# ADR 0061: The guard also judges a call with the values of its variables

- Status: Accepted
- Date: 2026-12-29
- Amends: [ADR 0044](0044-guard-hook-and-member-boundary.md) (a path or an option that a
  variable builds is in scope when the call shows its value)

## Decision

The guard judges each call as it is written, and then one more time for each choice of the
values that its variables can have. A refusal in one of these readings refuses the call. The
[design of the guard](../20-config-generator.md#the-guard-and-the-member-boundary) has the forms
under "Calls with a variable".

- **The reading as written stays, and comes first.** It keeps its rule and its reason. So a
  value can add a refusal, and never takes one away.
- **A possible value and a sure value.** Each value that a place of the call gives counts for
  each rule, also when bash can skip the place. Only a sure value lets a recursive `rm`
  pass ([ADR 0055](0055-own-places-and-shared-git-state.md)).
- **An empty value counts for each rule.** An exception for one rule is a gap that the next call finds.
- **Past a limit, the call is refused**: 1000 values, 1000 readings, or 11,000 steps. A step counts the work that a value
  or a reading repeats, with a weight for its time, and no clock, so that a call has the same decision on a slow machine.
  The steps count the loops that we know. We do not promise that they count each loop: the reviews of this change found one more five times.
  Three tests look for more. `TestGuardStepsCountEachLoop` counts
  function calls, so it does not see a loop that calls no function. `TestGuardStepsGrowWithWork` counts lines, and compares a
  small with a large count. `TestGuardListGrowsWithWork` does the same for the list of the values. The
  [plan](../80-development/plans/2026-12-29-guard-variables-plan.md#15-the-limits) has the numbers, and the time of the
  slowest calls that we found.
- **A call that takes too long is refused with a reason.** After 10 seconds, the guard refuses the call as `parse`: "it takes too
  long to judge". So a call with a loop that we missed ends with a text that the member can read. Before, the guard ended with no
  output. The [plan](../80-development/plans/2026-12-29-guard-variables-plan.md#16-the-end-after-10-seconds) has the way and its
  reasons. The `SendMessage` hook still ends with no reason, because it reads no values.
- **The answer for a path and the files of a glob are kept until the call ends.** A count alone refuses normal work, such as a
  loop of 40 words with a `grep` in many files. The texts of a `cd` are kept for one reading.
- **The lists are closed.** The owner decided on 2026-12-29 that the page lists the ways to set and
  to use a variable, and that a test is the contract. The lead confirmed the ways that stay out. Each one has its line
  and its reason under "Values that the guard does not know".

## Rejected alternatives

- **Teach each rule to read a value at each place.** The guard has 35 places where a rule reads a word. The next
  option is the next gap.
- **Replace the reading as written.** Then `p=/tmp/x/a; read p; rm -f "$p"` passes, because the
  reading with values does not know that `read` can change the value.
- **Judge each command alone with its values.** It gives fewer readings, but a `cd`, `GIT_DIR` and a pipe join commands,
  and the rules read them from the whole call.
- **Read a value as sure when the call shows it.** An option from a variable then makes a careful rule trust the path from
  another variable.
- **Let a call past a limit pass, or stop at the first 1000 readings.** Ten `+=` then hide each path, or the decision depends on the
  order of the values.
- **A limit on the characters alone.** 100 short commands then take 3.2 seconds of a processor.
- **A test that finds each loop.** The tests know only the kinds of argument in their lists. A loop over something else, and one
  long call of a function that is written in C, stay hidden. So the end after 10 seconds has a reason.
- **64 readings.** It refuses 4 past calls of normal work. The past call with the most has 256.

## Rationale

The task before this one found five forms of one kind of gap, one after the other. Each fix taught
one rule one more place. One change in front of the rules gives each form the same decision for each
rule: in the trial, 374,574 pairs of a call with the text and with a variable had no pair where only the
text is refused.

The cost is normal work that is refused. An empty value with no quotes takes its word away, so
`cat $files` can wait for its input. And each value counts at each place, so a variable that names two files in turn
can meet a rule for the wrong one. The refusal names the variable as the cause, and the way out. In 9,244 past
calls, the only new refusals are 7 reads of a task file through a variable.

The limits also refuse plain loops. A variable that gets its value from a loop variable counts as if it did not depend on it, so
its values multiply the readings. A loop with a source and a target from the loop variable is past the limit with few words. The owner
decided on 2026-12-31 to keep the limits, and to explain these loops: the page has the counts and the ways out under "Normal work that
is refused", and the refusal of a call past a limit names the ways out. The other way is to read such a variable together with its loop
variable. It waits, because the values of one pass are not enough. In `git checkout $a $w; a=$w` in a loop, `$a` has the value of an earlier pass.
A guard that pairs the two values of the same pass never sees the call that bash runs, and can let it pass.

## Related

- [Generator design](../20-config-generator.md#the-guard-and-the-member-boundary), section 9.1: the ways to set and to use a
  variable, and the values that the guard does not know
- [Plan of this change](../80-development/plans/2026-12-29-guard-variables-plan.md): the results of the trial, and each design
  choice with its reason
- [ADR 0044](0044-guard-hook-and-member-boundary.md): the guard and its rules, which this ADR amends
- [ADR 0055](0055-own-places-and-shared-git-state.md): the rules for removals, and why a recursive `rm` needs a value that is
  sure
