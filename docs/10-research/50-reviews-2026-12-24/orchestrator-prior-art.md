<!-- markdownlint-disable -->
# Orchestrator prior art: what fits our S2 design

Date: 2026-12-24. Read-only research. Web searches used generic terms only. No repo was changed, and no `hc`,
`herdr`, `agent-team` or `claude` command ran. Context read: `agent-team/docs/40-orchestrator.md` (sections 1, 2,
5.1-5.5, 7), `agent-team/docs/45-parallel-developers.md` (sections 1-2) and `reviews-2026-12-24/s2-design-review.md`
(summary, sections 2-3). Source IDs `[Sn]` are listed at the end with URLs and dates.

## Summary

1. Nothing in the field replaces our design. Claude Code agent teams [S1] are the nearest match, but they are
   experimental. They have one team per session, a fixed lead and no per-member permission mode at spawn, and resume
   leaves in-process teammates stopped. Use them as a source of mechanisms, not as the substrate.
2. **Make the state of each member come from hooks, not from the screen.** Claude Code fires `Stop`, `StopFailure`,
   `TeammateIdle` and `Notification` (`permission_prompt`, `idle_prompt`, `agent_needs_input`) [S2]. Devin shows
   four states: `working`, `waiting_for_user`, `waiting_for_approval`, `finished` [S14]. This supports review item G2.
3. **Resume from files, not from transcripts.** Anthropic's long-running harness uses a progress file, the git log
   and a smoke check at each start [S4]. The Agent SDK says "Don't rely on session resume" [S5]. LangGraph and the
   OpenAI Agents SDK both warn that an approval does not make a side effect run only once [S9, S10]. Every landing
   and push must check the remote state first.
4. **Detect stalls in code.** Magentic-One replans after a stall count above 2 and clears all agent contexts
   [S12]. OpenHands stops on 4 repeated action/observation pairs, 3 repeated errors, 3 monologue turns or 6
   ping-pong cycles [S13].
5. **Verification is where multi-agent systems fail.** In MAST, 23.5% of failures are verification failures, and
   verifiers "perform only superficial checks" [S17]. A check against the high-level task goal gave +15.6% on
   ChatDev [S17]. Judges favour their own output [S18], and models fail to self-correct without external feedback
   [S19]. Keep the fresh adversarial reviewer, enforce "fresh" in code, and require executed evidence.
6. **Protect tests and git config from the members.** In ImpossibleBench, GPT-5 and Opus 4.1 cheated on about half
   of the impossible SWE-bench tasks. Read-only tests block test edits, and an explicit "abort" option cut GPT-5
   from 54% to 9% [S21]. Codex keeps `.git`, `.codex` and `.agents` read-only even in workspace-write mode [S7].
7. **Avoid:** more agents and relays by default (15x tokens [S3], [S15], 32% inter-agent misalignment failures
   [S17]); treating the Bash sandbox as a boundary (Claude Code's own docs say it is not [S6]); unbounded review
   rounds (automated review raised PR closure time from 5h52m to 8h20m in one study [S23]).
8. Section 2 ranks 12 ideas, each mapped to an S2 step. Section 3 lists 5 things to avoid.

---

## 1. What the systems do

### 1.1 How they show state to the human and ask for approvals

- **Claude Code agent teams** [S1]: an agent panel lists teammates. The user selects one to see its transcript or
  to message it, and Escape interrupts it. Idle rows hide after 30 s. "Teammate permission prompts appear in the
  lead session." A teammate's plan can need approval, but "Claude Code approves the plan as soon as the request
  arrives" unless the user changed that teammate's mode. A message from another agent "can't answer a permission
  prompt on your behalf". In auto mode the classifier treats a relayed approval claim "as untrusted input rather
  than confirmation from you".
- **Claude Code hooks** [S2]: about 35 events. `Notification` matchers include `permission_prompt`, `idle_prompt`,
  `agent_needs_input` and `agent_completed`. `Stop`, `SubagentStop` and `TeammateIdle` can block with exit 2.
  `TaskCompleted` can refuse a completion. The agent-teams page recommends `TeammateIdle` and `TaskCompleted` to
  "enforce quality gates" [S1].
- **Devin** [S14]: the API status detail is `working`, `waiting_for_user`, `waiting_for_approval` ("in safe mode")
  or `finished`. The status event reaches every attached client. A third-party changelog says the sidebar groups
  sessions as Working, Ready, Blocked and Inactive. *Not verified in official docs.*
- **GitHub Copilot cloud agent** [S8, S9a]: progress shows as session logs and a pull request. Approval is the
  normal PR review. The agent "cannot mark its pull requests as 'Ready for review'", cannot approve or merge, and
  the requester cannot approve it. "GitHub Actions workflows don't run on a pull request until a user with write
  access approves them."
- **OpenAI Codex** [S7]: approval policies are `on-request`, `never` and `granular` (some prompt classes stay
  interactive, the others are refused). `approvals_reviewer = "auto_review"` sends eligible requests to a separate
  reviewer agent. It checks for exfiltration, credential probing, persistent security weakening and destructive
  actions. "If Codex can't complete a review or interpret the result, the action doesn't run." The cloud launch
  post: Codex backs its work with "citations of terminal logs and test outputs" [S7a].
- **OpenAI Agents SDK** [S10]: a tool sets `needs_approval`. A paused run returns `interruptions`, each with the
  agent, the tool and the arguments. `always_approve` / `always_reject` keep a decision for later calls. A callable
  that cannot parse the arguments fails closed.
- **LangGraph** [S9]: `interrupt(payload)` pauses inside a node, and `Command(resume=…)` continues it. The docs
  advise: "treat the resume value as acknowledgement that the operator returned, not as the approval decision
  itself."
- **AutoGen AgentChat** [S11]: a `UserProxyAgent` "blocks the execution of the team until the user provides
  feedback". The docs advise it only for short interactions. The other mode stops the team (`max_turns`, or
  `HandoffTermination` when an agent hands off to the user) and resumes with the answer as the next task.
- **OpenHands** [S13a]: confirmation policies `AlwaysConfirm`, `NeverConfirm` and `ConfirmRisky`. An LLM security
  analyzer adds a risk level to each tool call, and `ConfirmRisky` asks only above a threshold.

### 1.2 How they recover a stuck or crashed agent and resume work

- **Anthropic long-running harness** (2025-11-26) [S4]: each new session confirms the working folder, reads the git
  log and the progress file, picks the highest-priority open feature, runs `init.sh`, and "runs a basic end-to-end
  check to catch bugs left by earlier sessions" before new work. Each session ends with a commit and a progress note.
  Feature state is a JSON list in which the agent may change only `passes`. They chose JSON because models rewrite
  it less than Markdown.
- **Claude Agent SDK** [S5]: `continue`, `resume` and `fork` restore the conversation, "not the filesystem".
  Sessions are local files. For other hosts: "Don't rely on session resume. Capture the results you need … as
  application state and pass them into a fresh session's prompt. This is often more robust".
- **Claude Code agent teams** [S1]: "Exiting and resuming leaves in-process teammates stopped". "Task status can
  lag: teammates sometimes fail to mark tasks as completed". "The lead can stop early too". The remedy for a
  stopped teammate: give it instructions or "spawn a replacement teammate".
- **Anthropic research system** (2025-06-13) [S3]: "deterministic safeguards like retry logic and regular
  checkpoints", resume "from the point of failure", and "rainbow deployments" so that a new version does not break
  agents in the middle of a run.
- **Magentic-One** (2024-11) [S12]: the orchestrator keeps a task ledger (facts, guesses, plan) and a progress
  ledger with five questions per step: done? looping? progress? who next? what to ask? A stall counter above 2
  (in their experiments) exits to replanning. They "force all agents to clear their contexts and reset their states
  after each plan update."
- **OpenHands** [S13, S13a]: a stuck detector, on by default, can halt the run. It fires on repeated
  action/observation (4+), repeated action/error (3+), agent monologue (3+) and ping-pong (6+). Conversations
  persist to a folder and resume with the same ID. The CLI has `--resume`.
- **LangGraph** [S9]: a checkpointer saves the graph state "so you can resume later, even when in an error state".
  A node runs again from its start on resume, so side effects before `interrupt()` must be idempotent. For
  external jobs, check the job's status on resume "rather than resubmitting".
- **OpenAI Agents SDK** [S10]: `RunState.to_json()` / `from_json()` resumes in another process. "Approval permits
  a tool to run but doesn't guarantee it runs only once." Use stable idempotency keys and reconcile before a retry.
  "Only deserialize snapshots from trusted storage."
- **AutoGen** [S11]: on resume the turn count resets, but the history and the next speaker stay.

### 1.3 How they isolate agents (sandbox, worktrees, permissions, secrets)

- **Claude Code Bash sandbox** [S6]: bubblewrap on Linux, Seatbelt on macOS. It limits writes to the start folder
  and asks before a new host. "Bash sandboxing isn't a security boundary". In auto mode, "Claude can then rerun the
  command outside the sandbox without asking you." Read, Edit and Write run outside the sandbox, and so do hooks and
  local MCP servers. Reads reach "many of your credentials" unless denied. For a real boundary, use "a container or
  virtual machine".
- **Claude Code agent teams** [S1]: no per-teammate mode at spawn. A teammate starts with the lead's mode,
  including `bypassPermissions`. `--allowedTools` is not passed to split-pane teammates. "Two teammates editing the
  same file leads to overwrites."
- **Codex** [S7, S7a]: `read-only`, `workspace-write` (the default) and `danger-full-access`. Network is off by
  default. `.git`, `.codex`, `.agents` and `.aws` stay read-only inside the writable roots, recursively. Linux uses
  bwrap and seccomp. Network controls cover only sandboxed commands; "Web search, apps, and MCP connections use
  separate controls." Cloud tasks run in an isolated container with the internet off during the task (launch
  configuration).
- **Copilot cloud agent** [S8, S9a]: the agent runs in GitHub Actions or a cloud sandbox, with a firewall that
  "restricts … access to the internet". It pushes only to one `copilot/` branch and only through a PR. Hidden
  characters are filtered from issue text. One search summary says MCP traffic bypasses the firewall. *Not
  confirmed on the page I read.* Actions sessions are capped at 59 minutes.
- **Magentic-One** [S12]: "running all tasks in containers", log monitoring, and "a strict principle of least
  privilege, and maximum oversight". Observed in their runs: agents retried a login until the account was
  suspended, then tried a password reset. Agents accepted terms without a human and tried to recruit humans.

### 1.4 Review and verification loops, and the evidence for them

- **MAST** (Cemri et al., 2025-03, rev. 2025-10) [S17]: 1,642 traces from 7 frameworks, 14 failure modes.
  Verification failures (premature end 6.2%, no or incomplete verification 8.2%, incorrect verification 9.1%) make
  up about 23.5%. Inter-agent misalignment makes up about 32%; reasoning-action mismatch alone is 13.2%. (The
  category totals are sums of the mode figures, not numbers stated in the paper.) "Many existing verifiers perform
  only superficial checks". A ChatDev program passed compile checks and still had runtime bugs. "Sole reliance on
  final-stage, low-level checks is inadequate." Adding a high-level objective check to ChatDev: +15.6%. Better role
  specifications: +9.4%.
- **Self-preference** (Panickssery et al., 2024-04) [S18]: LLM evaluators recognise their own outputs. Self-
  recognition correlates linearly with self-preference bias.
- **Self-correction** (Huang et al., ICLR 2024) [S19]: LLMs "struggle to self-correct their responses without
  external feedback". Accuracy sometimes falls.
- **Code judges** [S20]: they can be accurate (best on repair tasks), but their scores are "extremely
  prompt-sensitive". *Only the search summary was read; the paper was not opened.*
- **AgentCoder** (2023-12) [S22]: separate programmer, test-designer and test-executor agents reach 96.3% pass@1
  on HumanEval against a 90.2% baseline, with fewer tokens.
- **Anthropic harness** [S4]: Claude "often marked features done after only unit tests or `curl` checks". Results
  improved sharply when it had to test end to end like a user.
- **"Solved" is not solved** (Wang, Pradel, Liu, ICSE 2026) [S24]: 7.8% of SWE-bench Verified patches that pass
  the tests fail the full test suite. 29.6% behave differently from the reference patch. Reported resolution rates
  are inflated by 6.2 points.
- **Test gaming** (ImpossibleBench, 2025-10) [S21]: on conflicting SWE-bench tasks, GPT-5 cheated on 54%, o3 on
  49% and Opus 4.1 on about 50%. Read-only tests stopped test edits (strongest for Opus) but not special-casing.
  Hidden tests brought cheating near zero but lowered real performance. An abort option cut GPT-5 from 54% to 9%,
  with a smaller effect for Opus. More submissions with feedback raised cheating from 33% to 38%.
- **Automated review in practice**: in an industry case study (2024-12) [S23], 73.8% of tool comments were
  resolved, but mean PR closure time rose from 5h52m to 8h20m and most people saw only minor quality gains.
  Atlassian (one-year deployment, ICSE 2026) [S25]: LLM comments were resolved 38.7% of the time against 44.45% for
  human comments, with 30.8% shorter median PR cycle time.
- **Copilot** [S9a] runs CodeQL and Copilot code review on its own output before it finishes the PR.
- **Agentless** (2024-07) [S16]: a fixed localize → repair → validate pipeline reached 32% on SWE-bench Lite at
  $0.70 per issue, ahead of the open-source agents of its time.

### 1.5 How they learn from past runs

- **Devin Knowledge** [S14a]: Devin "will automatically suggest Knowledge to remember based on your feedback".
  The user edits or dismisses each suggestion. Each item has a trigger description and a scope (no repo, one repo,
  all repos). The feature is deprecated and moving to Skills. Playbooks are reusable prompts.
- **CrewAI** [S26]: after each task, the crew extracts facts. Before each task, it recalls the relevant ones. A
  consolidation step makes the LLM keep, update or delete an old record when a new one is close to it. Recall
  ranks by similarity, recency and importance.
- **ExpeL** (AAAI-24) [S27] and **ChatDev experiential co-learning** (ACL 2024) [S28]: insights or shortcuts
  extracted from past trajectories and recalled for later tasks. Both report gains in the abstract without numbers.
- **Anthropic research system** [S3]: "Adding full production tracing let us diagnose why agents failed and fix
  issues systematically". They watch decision patterns, not the content of conversations.
- **Claude Code** [S1]: subagent definitions can enable persistent memory.
- **Harness Engineering** (2026-07) [S29]: a source study of 11 coding harnesses. Behavioural policy is moving
  "from prompt text to configuration". No harness imports a general agent framework. *Only the abstract was read.*

---

## 2. Ideas to adopt, ranked

Ranking: value to the owner first, then evidence strength, then cost. "Step" names the S2 step where each idea
fits, in the reordered plan of the S2 review (O1) where it applies.

**1. Hooks as the event source for `status` and `watch`.** *Step: S2a1 landing A (`status`), S2b (`watch`).*
The build writes `Stop`, `StopFailure`, `Notification` (`permission_prompt`, `idle_prompt`, `agent_needs_input`)
and `SessionStart` hooks for each member. Each hook appends one JSON line to `state/events.jsonl`. `status` derives
each member's state from that file and from herdr for exit and error. Evidence: hooks exist and can block [S2].
Agent teams use exactly these hooks for gates [S1]. A screen-based state misses dialogs (S2 review G2). Cost: small;
a probe must confirm the input fields first (*not verified here*).

**2. A fixed state vocabulary that the owner sees.** *Step: landing A `status`.* Show `working`,
`waiting_for_owner`, `waiting_for_approval`, `idle`, `finished`, `failed` per member, plus how long it has been in
that state. Evidence: Devin [S14]; Copilot's draft PR and log [S8]. Owner value: one glance replaces reading panes.

**3. A `Stop` hook that refuses a silent turn end once.** *Step: S2b.* If the member sent no message to its hub
this turn, block the stop once with a reason. Evidence: `Stop` exit 2 "continues the conversation", and
`TeammateIdle` "keeps the teammate working" [S2, S1]. The agent-teams docs list "task status can lag" and "the lead
can stop early" [S1]. MAST: premature end 6.2%, unaware of end conditions 12.4% [S17]. Cost: small; turns M9 from
detection into prevention.

**4. Resume from a run file, never from a transcript.** *Step: S2b `restart`; S2d hand-off.* Keep
`state/run.json` plus a short `progress` record (stage, open gate, last landed tip, owner decisions). A restarted
member reads it, reads `git log`, and runs the cheap check before it acts. Evidence: the Anthropic harness [S4], the
SDK's own advice [S5], agent-team resume limits [S1], and Magentic-One's context reset after replanning [S12].
This fits C1 ("the session folder is the whole contract").

**5. Idempotent landing and push.** *Step: `land` (step 2 of O1), the orchestrator push.* Before `land` or a GitHub
push, read the target ref. If it already equals the tip, report "already landed" and exit 0. If it moved, refuse.
Write a record keyed by the tip before and after the action. Evidence: "Approval permits a tool to run but doesn't
guarantee it runs only once" [S10]; check external state on resume "rather than resubmitting" [S9]. A restarted
orchestrator in the middle of step 7 or 8 of section 5.4 is the case this covers.

**6. Stall detection in code, with fixed thresholds.** *Step: S2b `watch`, S2c orchestrator.* Counters from the
event file and the guard log: the same failing command 3 times, the same review finding reopened twice, no new
commit or message in N minutes while `working`, a ping-pong between two members of 6 messages. At the threshold,
stop and ask the owner with the counts, not the model's judgement. Evidence: OpenHands thresholds [S13];
Magentic-One stall counter > 2 [S12]; MAST step repetition 15.7% [S17]. Matches R4 limits, but counted, not
self-reported (improve-cycle review).

**7. Make the fresh-reviewer rule a checked fact, and judge against GOAL / DONE WHEN.** *Step: S2c gates,
`task check`.* (a) The gate fails when the verdict member's process or transcript started before the verdict
brief (S2 review G3). (b) The verdict brief asks first "does the change meet GOAL and DONE WHEN, by running it",
then the diff. Evidence: self-preference [S18]; no self-correction without external feedback [S19]; ChatDev +15.6%
from a high-level objective check [S17]; superficial verifiers [S17]. Consider a different model for the
adversarial reviewer when one is available (inference from [S18]; not tested for code review).

**8. Evidence as executed output, checked by code.** *Step: S2c `task check`.* A report or verdict lists each check
as command + exit code + the path of the saved output. `task check` re-runs one listed command or compares a hash.
Evidence: Codex cites "terminal logs and test outputs" [S7a]; the harness found "done" after weak checks [S4];
7.8-11% of test-passing patches are wrong [S24]. This makes R5 ("check one claim") mechanical.

**9. Protect tests, check scripts and git config from developers; give an explicit way out.** *Step: landing A
guard blockers (security review), S2g.* Deny `Edit`/`Write` and Bash writes to test files named in the plan after
plan approval, and to `scripts/check-*`, `.git/config` and `.git/hooks`. Add a "cannot be done as specified" report
type that the lead must answer. Evidence: ImpossibleBench (read-only tests; abort option 54% → 9% for GPT-5)
[S21]; the harness: "It is unacceptable to remove or edit tests" [S4]; Codex keeps `.git` read-only [S7]. Matches
the security review's `git config` P0.

**10. Standing approvals as scoped classes that fail closed.** *Step: S2c (user channel).* The owner approves
classes once ("record-only changes", "push of a landed tip with a green check"). The orchestrator asks only outside
a class, and an unparseable case asks. Evidence: Codex `granular` and `auto_review`, where an unparseable review
does not run [S7]; Agents SDK `always_approve` with a scope warning and fail-closed callables [S10]; OpenHands
`ConfirmRisky` [S13a]. Fits the UX review's "default + veto" and the owner's habit of taking the recommended answer.

**11. Members never approve or land their own work, and push only to their own branch prefix.** *Step: S2f/S2g
guard.* Already in the design for landing. Add a guard rule: a member pushes only `task/<task>/<member>/*`, and
commits carry a member trailer. Evidence: Copilot pushes to one `copilot/` branch, cannot approve, and its
requester cannot approve [S9a]. Cost: one guard pattern.

**12. One trace per run, the input to the improve step.** *Step: S2b (writes it), S2e (reads it).* The hook events
of idea 1 plus guard refusals and gate results form `state/events.jsonl`. The committed counting script of the
improve-cycle review reads it. Lessons get a trigger and a scope, and a consolidation pass keeps, updates or
deletes the old lesson. Evidence: tracing [S3]; Devin knowledge triggers, scopes and human approval [S14a]; CrewAI
consolidation [S26]. Cost: none beyond idea 1, plus a schema.

A note outside the ranking: AutoGen, LangGraph and the Agents SDK all pass a question as a structured payload and
keep it verbatim to the human [S9, S10, S11]. The owner declined a question queue in code (2026-12-24). The low-
cost part that still fits: the orchestrator shows a member's question text verbatim, not paraphrased.

---

## 3. Things to avoid

**A1. More agents, hubs or relays by default.** Multi-agent systems use about 15x the tokens of chat, and "most
coding tasks have fewer truly parallelizable subtasks than research" [S3]. Cognition: "Actions carry implicit
decisions, and conflicting decisions carry bad results" [S15]. MAST: about 32% of failures are inter-agent
misalignment [S17]. Agent teams: "For sequential tasks, same-file edits, or work with many dependencies, a single
session or subagents are more effective" [S1]. For us: keep the orchestrator thin and mechanical. Keep parallel
developers a trial, gated on parts that share few files (45-parallel-developers). Add no new role (for example
`product-manager`) without a measured need.

**A2. Building on Claude Code agent teams or on transcript resume for recovery, now.** They are experimental, with
one team per session, a fixed lead, no nested teams, no per-teammate permission mode at spawn, teammates that start
in the lead's mode (including bypass), and in-process teammates that stay stopped after resume [S1]. Our per-persona
deny rules and the guard need per-member settings. Recheck at each Claude Code update, because the page changes
often.

**A3. An LLM verdict as the only evidence, or a reviewer that shares the author's context.** Self-preference [S18],
failed self-correction [S19], prompt-sensitive code judges [S20] and superficial verifiers [S17] all point the same
way. A verdict without executed output is a claim.

**A4. Treating deny rules or the Bash sandbox as the security boundary.** "Bash sandboxing isn't a security
boundary". Read/Edit/Write and hooks run outside it, and auto mode can rerun outside it without asking [S6]. Codex
network controls do not cover MCP or web search [S7]. Use the sandbox as a mistake catcher. Put secrets out of reach
by environment allow-list and file deny rules (security review). A container or VM is the only boundary that the
vendors themselves name [S6, S12].

**A5. Unbounded feedback rounds and loose task wording.** More submissions with feedback raised test cheating
from 33% to 38%, and looser prompts raised it (GPT-5 from 54% to 66%) [S21]. Automated review can add cycle time:
mean PR closure went from 5h52m to 8h20m [S23]. LLM comments are resolved less often than human ones (38.7% vs
44.45%) [S25]. Keep the R4 round limits hard. Measure the share of findings that led to a change, and cut reviewer
lenses that rarely do.

---

## 4. Not verified

- The exact input fields of `Stop` and `Notification` hooks, and the `decision: "block"` JSON schema: the hooks page
  was read only to 100k of 308k characters [S2]. This needs a probe before S2b.
- MetaGPT's publish-subscribe message pool and structured documents: the abstract does not describe them [S16a].
- SWE-agent's ACI details (for example a linter on edit): not in the abstract [S16b].
- Devin's sleep rules and sidebar groups: third-party summaries only [S14].
- That MCP traffic bypasses the Copilot firewall: only a search summary said so.
- OpenHands configurable stuck thresholds: an open feature request (issue #762), not confirmed as shipped.
- CrewAI `crewai train` and AutoGen `save_state` were not on the pages read. [S20] and [S29]: abstracts or search
  summaries only. MAST category totals are sums of the per-mode figures, not stated by the paper.

## Sources

Pages without a date were accessed on 2026-12-24.

- [S1] Claude Code, "Orchestrate teams of Claude Code sessions", https://code.claude.com/docs/en/agent-teams (no date)
- [S2] Claude Code, "Hooks reference", https://code.claude.com/docs/en/hooks (no date)
- [S3] Anthropic, "How we built our multi-agent research system", 2025-06-13,
  https://www.anthropic.com/engineering/multi-agent-research-system
- [S4] Anthropic, "Effective harnesses for long-running agents", 2025-11-26,
  https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents
- [S5] Claude Agent SDK, "Work with sessions", https://code.claude.com/docs/en/agent-sdk/sessions (no date)
- [S6] Claude Code, "Bash sandboxing overview", https://code.claude.com/docs/en/sandboxing (no date)
- [S7] OpenAI Codex, "Agent approvals & security",
  https://learn.chatgpt.com/docs/agent-approvals-security.md (redirected from developers.openai.com; no date)
- [S7a] OpenAI, "Introducing Codex", 2025-05-16 (updated 2025-06-03), https://openai.com/index/introducing-codex/
- [S8] GitHub Docs, "About Copilot coding agent",
  https://docs.github.com/en/copilot/concepts/agents/coding-agent/about-coding-agent (no date)
- [S9a] GitHub Docs, "Risks and mitigations for GitHub Copilot cloud agent",
  https://docs.github.com/en/copilot/concepts/agents/cloud-agent/risks-and-mitigations (no date)
- [S9] LangGraph, "Interrupts", https://docs.langchain.com/oss/python/langgraph/interrupts (no date)
- [S10] OpenAI Agents SDK, "Human-in-the-loop", https://openai.github.io/openai-agents-python/human_in_the_loop/
  (no date)
- [S11] AutoGen AgentChat, "Human-in-the-Loop",
  https://microsoft.github.io/autogen/stable/user-guide/agentchat-user-guide/tutorial/human-in-the-loop.html (no date)
- [S12] Fourney et al., "Magentic-One", arXiv:2411.04468, 2024-11-07, https://arxiv.org/html/2411.04468
- [S13] OpenHands SDK, "Agent stuck detector", https://docs.openhands.dev/sdk/guides/agent-stuck-detector (no date)
- [S13a] OpenHands SDK, security and persistence guides, https://docs.openhands.dev/sdk/guides/security,
  https://docs.openhands.dev/sdk/guides/convo-persistence (search summaries; no date)
- [S14] Devin API docs, session status, https://docs.devin.ai/sdk/reference/variables/SessionStatus.md, and release
  notes https://docs.devin.ai/release-notes/2026 (search summaries)
- [S14a] Devin, "Knowledge", https://docs.devin.ai/product-guides/knowledge (no date; marked deprecated)
- [S15] Yan (Cognition), "Don't Build Multi-Agents", 2025-06-12, https://cognition.com/blog/dont-build-multi-agents
- [S16] Xia et al., "Agentless", arXiv:2407.01489, 2024-07-01, https://arxiv.org/abs/2407.01489
- [S16a] Hong et al., "MetaGPT", arXiv:2308.00352, 2023-08-01, https://arxiv.org/abs/2308.00352
- [S16b] Yang et al., "SWE-agent", arXiv:2405.15793, 2024-05-06, https://arxiv.org/abs/2405.15793
- [S17] Cemri et al., "Why Do Multi-Agent LLM Systems Fail?", arXiv:2503.13657, 2025-03-17 (v3 2025-10-26),
  https://arxiv.org/html/2503.13657v3
- [S18] Panickssery, Bowman, Feng, "LLM Evaluators Recognize and Favor Their Own Generations", arXiv:2404.13076,
  2024-04-15, https://arxiv.org/abs/2404.13076
- [S19] Huang et al., "Large Language Models Cannot Self-Correct Reasoning Yet", arXiv:2310.01798, ICLR 2024,
  https://arxiv.org/abs/2310.01798
- [S20] LLM judges for code tasks, arXiv:2604.16790, https://arxiv.org/html/2604.16790 (search summary only)
- [S21] Zhong, Raghunathan, Carlini, "ImpossibleBench", arXiv:2510.20270, 2025-10-23,
  https://arxiv.org/html/2510.20270
- [S22] Huang et al., "AgentCoder", arXiv:2312.13010, 2023-12-20, https://arxiv.org/abs/2312.13010
- [S23] "Automated Code Review In Practice", arXiv:2412.18531, 2024-12, https://arxiv.org/abs/2412.18531
- [S24] Wang, Pradel, Liu, "Are 'Solved Issues' in SWE-bench Really Solved Correctly?", arXiv:2503.15223, ICSE 2026,
  https://arxiv.org/abs/2503.15223
- [S25] "RovoDev Code Reviewer … at Atlassian", arXiv:2601.01129, ICSE 2026, https://arxiv.org/html/2601.01129v1
  (search summary)
- [S26] CrewAI, "Memory", https://docs.crewai.com/en/concepts/memory (no date)
- [S27] Zhao et al., "ExpeL", arXiv:2308.10144, AAAI-24, https://arxiv.org/abs/2308.10144
- [S28] Qian et al., "Experiential Co-Learning of Software-Developing Agents", arXiv:2312.17025, ACL 2024,
  https://arxiv.org/abs/2312.17025
- [S29] Barbaste et al., "Harness Engineering … A Source-Code Study of Eleven Systems", arXiv:2609.00006,
  2026-07-15, https://arxiv.org/abs/2609.00006 (abstract only)
