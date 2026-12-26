# ADR 0056: A member is ready when it accepts a message

- Status: Accepted
- Date: 2026-12-25
- Amends: [ADR 0053](0053-start-and-stop.md) (the rule for "ready", and the settings of a member)

## Decision

- **Reduced motion.** The settings of each member have `prefersReducedMotion: true`. Then the start screen of Claude Code
  stands still, and `hc` accepts a message early. There is no option to turn it off, because nobody asked for one.
- **Ready.** `start` says that a member is ready when it is `idle`, `working` or `done`, its screen has "auto mode on" (in
  the mode `auto`), and one of these is true:
  - its screen did not change for 1.5 seconds, or
  - 6 seconds passed since `hc run` came back for it.
- **All members in one round.** `start` looks at each member again in each round, every 250 ms, and ends the wait when all of
  them are ready in one round. A member that stood still can move again, or show a dialog, while `start` waits for another
  one, and then it would refuse the message. A look that ctrl+c or the limit cuts says nothing, so a member that was ready
  stays ready then.
- **A member that works** counts too, also one with no task. `start` must not fail for a member that works, whoever wrote to
  it, and with `idle` alone it would fail after 2 minutes. No live check showed this case: the hub got its task at most 1.8
  seconds before `start` came back, and no other member got a message from it in that time.
- **The screen** is the whole screen without the blanks at the line ends and the empty lines at its end, because the
  animation is in the banner at the top. An empty screen, or one that `hc read` did not give, does not stand still. After a
  look at which the member had no such status, or `hc get` failed, the 1.5 seconds begin again.
- **The age.** `start` counts it itself, from the return of `hc run`. The terminal is at least that old, so the count is
  never too early. `start` depends on no other clock and on no field of `hc` that can be missing.
- **With `--task`**, the hub is ready by the rule of ADR 0053. It has its message already, and it works, so its screen moves.
- **A member that never settles** is ready at 6 seconds, because `hc send` to an idle member works then. The limit of 2
  minutes stays for a member that never gets such a status or whose mode does not show, and a dialog, an error or an end
  still fails at once.

`start` types nothing into a member.

### Consequences

- The members show fewer animations, or none. The Claude sessions of the user outside the team do not change.
- `start` waits 1.5 seconds after the last `idle` of a team that stands still, and else until the members that move are 6
  seconds old. A script can send a message to an idle member as soon as `start` came back.
- A session folder that an older agent-team built has no such setting. The age decides there.
- `start` sees the screen, and `hc` sees the output. A program that prints with no change on the screen looks still, and
  `hc` can refuse a message to it. No member did this in the probes.
- The rule breaks in two cases. An animation can begin between the last look of `start` and the `send`. And a new `hc` can
  wait longer for a quiet output than the version of the probes.

## Rejected alternatives

| Rejected | Reason |
|---|---|
| Only the setting | With another animation, or another name of the setting, the defect comes back with no sign |
| Only the age of 6 seconds | Each start takes 6.6 to 7.0 seconds, and the first `send` 4 seconds more |
| Only a screen that stands still | With the animation, the 10 watched members that got no message never stood still for longer than 0.3 seconds in 10 seconds, so `start` would fail at its limit |
| `created_ms` of `hc get` as the age | A missing value needs a rule of its own, and the count of `start` is at most later by the time that `hc run` takes: 21 to 142 ms in 14 calls |
| `hc wait` | It comes back at the first `idle`, before `hc` accepts a message |
| `hc send --if <status>` as a question | It takes only `idle` and `working`, so the question could type a text |
| `/snow` typed into each member | `start` types nothing into a member |
| `agent-team hc` sends again after a refusal | It hides the defect, and it changes a command that passes its arguments on as they are |
| One decision for each member, with no later look | A model of `hc send` refused 74 of 8400 messages: an animation began after the member was ready, and `start` still waited for another one |
| An error for a member that never settles | It would fail a team that accepts messages |

## Rationale

`start` said "ready" for a member that refused the first message: `hc send` failed for 22 of 22 members right after such a
start. The numbers come from two probes and two live checks of the new rule
([When a member accepts a message](../10-research/50-start-stop-probes.md#when-a-member-accepts-a-message)).
One Linux computer gave them on one day, with hc 0.1.23 and Claude Code 2.1.358.

**Measured:**

- `hc send` waits 5 seconds for an output that settles, and then refuses.
- Claude Code draws snow on its start screen. A member stood still for up to 1.1 seconds before the snow began. So a time
  of 1 second is too short, and 1.5 seconds leaves a margin.
- With reduced motion, no snow came, and 4 of 4 messages were accepted right after `idle`.
- 28 of 28 messages that began when the terminal was 6 seconds old were accepted. Each member was `idle` then.
- The hub accepted 6 of 6 messages while it worked on its task: 2 with the setting, at an age of 3.1 and 3.6 seconds, and 4
  without it, at an age of 10.3 to 10.4 seconds.
- With the new rule, `start` took 3.1 to 4.1 seconds with the setting. Without it, `start` took 6.3 seconds, and 10.5 to 10.7
  seconds with a task. 55 of 55 messages right after 14 starts were accepted.

**Not measured:** a message to a member with no task that works, and a message to any member that works at an age between
3.6 and 10.3 seconds.

***Inference:***

- `hc` stops to wait for a quiet output when the terminal is about 10 seconds old: 11 of 11 messages were accepted at 10.2
  to 10.4 seconds. A `send` that begins at 6 seconds reaches that age in its 5 seconds. The manual of `hc` names a "startup age limit" with no number.
- The setting keeps other animations away too. Its [page](https://code.claude.com/docs/en/accessibility#accessibility-settings)
  says "Reduced or no" animations, and does not name the snow.

The owner decided on 2026-12-25 to use the setting, with the still screen or the age as a protection for the day on which
another animation appears.

## Related

- [Commands of a team run](../40-orchestrator.md#52-commands): step 5 of `start`.
- [Claude provider mapping](../20-config-generator.md#91-claude-provider-mapping)
- The backlog item `B-265`
