# Plan: the guard reads the variables of a call

Date: 2026-12-29. Items: `B-292`, point 3 of `B-264` and a part of its point 8.
Branch: `task/2026-12-29-guard-variables`, start tip `9f9b53c4`.

This plan holds no product code. T1 to T6 are the criteria of the task, and L1 to L6 the rulings of the lead. The trial is
a changed copy of the guard. Its scripts and outputs are in `outputs/data-developer/` of the task folder, later in its
archive. The trial is no draft of the change: the change starts with its failing tests.

## 1. The design

### 1.1 Two kinds of readings

The guard judges a call more than one time:

1. **The reading as written.** This is the guard of today, with no change. A path from a variable is a built path, and the
   guard knows the value of a variable only in the cases of today.
2. **The given readings.** In each one, each variable of the call has one of its possible values, and the text of the value
   stands in the place of the variable. The rules then read the words as they read a call with no variable. There is one
   given reading for each choice of the values.

The guard refuses the call when one of the readings refuses it. The reading as written comes first, so its rule and its
reason stay. This gives two properties:

- **T1.** No rule has code of its own for a variable. An option, a path, a name, a part of a word and a quoted text all have
  the text of the value, before any rule looks. So a form that nobody listed gets the same decision, when the guard knows
  the value.
- **T2.** A value that is known now can only add a refusal. It never takes one away, also for the removals and `mark_known`.

### 1.2 A possible value and a sure value

| | A possible value | A sure value |
|---|---|---|
| What it is | A text that the variable can have at some place of the call | The one text that the variable has at the place of the word, whatever the commands of the call do |
| Home | `variable_values` (new) gives the values, and `given_readings` (new) the readings | `set_texts` and `mark_known`, with no change |
| Read by | Each rule, in a given reading | `check_recursive` through `known`, and the plain removals through `texts` |
| When the guard does not know it | The variable stays as it is written in this reading | The path is unknown, and the removal is refused, but for the three forms that pass today |

This is the base of [ADR 0055](../../90-decisions/0055-own-places-and-shared-git-state.md): the rule for secrets counts each
possible value, and the rule for a recursive `rm` only a sure one. The trial shows that both work side by side.

Three properties of a word in a given reading keep a careful rule careful, and no more careful than today:

- `built` stays true for a word that a variable built. So `broad`, `check_recursive`, `gh_reads` and each other rule that
  refuses a built word still does. Without it, `o=-R; chmod $o 755 "$D"` would pass where `chmod -R 755 "$D"` is refused.
- A sure word whose value has an unknown part stays as it is written. An example is `"$E"` in
  `D=$(mktemp -d); E="${D:?}/a"; rm -r -- "$E"`. The value of `E` has an unknown start, and the reading as written knows more.
  The first trial put the value in and refused the call. `TestGuardRecursiveRemoval` found this, and no past call has it.
- `open` (new) says that the guard does not have the whole text of the word. The rules that skip a word that they cannot
  read ask for `open` and not for `built`: `check_write` and `check_file_writer`. In the reading as written, the two are
  the same.

### 1.3 The possible values

`variable_values` goes through the commands in the order of the call and collects the values of each variable:

- `n=<text>`, as a command of its own, in front of a command, behind `&&` or `||`, in a branch or in a subshell;
- `n+=<text>`: each value until then, with the text behind it;
- an assignment as a word of `export`, `declare`, `typeset`, `readonly` or `local`, the list `SETTERS`;
- each word of the list of a `for` or `select` loop. The parser keeps the name of the variable, which it drops today;
- a text with other variables: one value for each choice of their values;
- `HOME` and the two config variables: the value of the environment of the guard, and each value that the call sets;
- the empty text. `a=; export ${a}HC_SESSION=x` names `HC_SESSION`.

A value of a program, of `read`, of an array, or with a glob or a brace is not known. It counts as "as it is written". When a
variable has such a value and a known one, both count.

A value takes the place of `$n`, `${n}`, `${n:?<text>}` and `${n:-<text>}`. The last two need a value that is not empty. With
`:-`, the text behind it counts too. Rule 1 of the core tells members to write `"${D:?}"`, so this form must not hide a path.

Outside quotes, bash splits a value at a blank, and the given reading does the same. `split_words` gets the values as an
argument and stays the one place that puts a value into a word and splits it.

A quoted text that another program runs (`text_commands`) gets the values too, also in single quotes, because `trap` runs its
text in the same shell. A text that git runs is a call of its own and gets its own given readings (`check_git_texts`).

### 1.4 The limits

| Limit | What it counts | Past it |
|---|---|---|
| `MAX_VALUES` = 1000 | the values of one variable, and the given readings of one call | refused as `parse`: "its variables can have too many values" |
| `MAX_GIVEN` = 1,000,000 | the characters of the words of all given readings of a call | the same |
| `TIME_LIMIT` = 10 seconds (`internal/claude/hookcommon.py`) | the whole call, as today | the guard ends, and the call is refused |

The guard refuses past a limit, because a call that passes there passes for no reason that a reader sees. Values multiply,
so a short call reaches a limit: 10 variables with 2 values each give 1024 readings, and so do 10 `+=` of one variable. No
past call reached a limit. Section 4 has the largest one. The longest call of `slow.out` that a limit does not stop has 300
values in 20 commands. It took 1.1 seconds of a processor, against the 10 seconds.

## 2. The rules and their places

Each row is a place where a rule reads a word. The table comes from the code: `word_uses.py` lists each function that reads a
word, and it fails when this section does not name one. "Text" is the word as it is written, "one value" the value that
`set_texts` knows. In each row, the change adds each possible value. The column "Today" says what the reading as written
reads, and that stays.

| Rule | Place | Functions | Today |
|---|---|---|---|
| `secret-read` | a path, a part behind an option letter or `=`, `@`, `<`, `,`, `:`, and the file of `<` | `named_paths`, `check_secret_words`, `split_patterns`, `patterns`, `default_parts` | one value |
| | the folder of a search and of `find` | `check_secret_folders`, `find` | one value |
| | the options of `grep` and `rg`, and the letters of `ps` | `search_words`, `ps_prints_environ`, `check_secret_read` | text |
| | `-exec`, `-name` and its pattern | `find`, `finds_secret` | text, and a built pattern matches |
| | the folder of `cd`, `-C`, `--chdir`, `--directory` | `cd_words`, `cd_folders`, `folders`, `folder_options`, `option_folders`, `last_folder` | the folder one value, the option text |
| `parse` | the count of the folders of the options | `option_folders`, `folder_options` | one value |
| | the count of the options that no table lists | `option_step`, `shell_step`, `source_step`, `read_options`, `read_git_options` | text |
| `environment` | the options and names of `printenv`, `export`, `declare` | `dumps_environment` | text |
| | the options of `sort`, and a program that gets the dump | `writes_input`, `filed_commands` | text |
| `removal` | the paths | `check_removal`, `removed_words`, `removal_folder` | one value, else refused |
| | the options of `rm`, `rmdir`, `shred`, `mv`, `rsync`, `tar`, `zip`, `find` | `removed_words`, `find`, `options_of`, `option_readings`, `has`, `values_of` | text |
| `destructive` | the paths | `broad`, `destructive_paths`, `check_recursive`, `check_simple`, `unguarded`, `path_refusal` | a built path is refused |
| | the options, and the words of `docker` | `destructive_paths`, `recursive`, `find` | text |
| | a glob setting, for a recursive `rm` | `changes_globs`, `changing_words`, `tests_name` | text, and a built word counts |
| `protected` | the target of a redirection, and the operands of `tee` | `check_write`, `absolute` | text, and a built word is skipped |
| | the destination and the names of the sources of `cp`, `mv`, `ln`, `install`, `truncate` | `check_file_writer`, `copies`, `option_word` | text, and a built word is skipped |
| | a git config or a hook that a program names (rule B) | `check_git_words`, `git_words`, `git_settings` | one value |
| | a copy of a `.git` | `check_folder_copy`, `paths_in` | one value |
| `git-config` | the subcommand, the actions and the options | `check_git_commands`, `writes_config`, `git_parts` | text |
| | the folder of `git init`, and `GIT_DIR` | `init_paths`, `git_dirs` | one value |
| | a quoted text | `text_commands` | `HOME` and the config variables |
| `git-form`, `git-stash`, `git-push`, `git-folder`, `cd` | the options of git and the subcommand | `git`, `other_repository`, `read_git_options` | a built word is refused |
| `git-force` | the options, and the start of a refspec | `forced_push`, `removing_push`, `forced_delete` | options and `+` text, `:` one value |
| `git-shared` | the options, words, refs and branches | `shares_by_words`, `shares_by_options` | text |
| `git-discard` | the options and paths | `discards` | text, and a built path counts |
| the text that git runs | the text, and the option before it | `git_texts`, `check_git_texts` | the text one value, the option text |
| `gh` | each word | `gh_reads`, `api_reads`, `check_gh` | a built word is refused, but for some operands |
| `hc` | the name of a variable | `changed_names`, `check_hc` | one value |
| | the command of `agent-team` | `check_hc` | a built word is refused |
| `claude` | the name of a variable, and the arguments | `changed_names`, `check_claude` | one value, and a built argument is refused |
| `shell` | the program behind a wrapper | `unwrap`, `wrapper_ends`, `option_step`, `name_of`, `program` | a built program is refused |
| | the options of a shell and of `env`, and the script file | `shell_step`, `source_step`, `check_script_file` | text |
| `sed` | the options | `check_sed` | text |
| `no-input` | the operands and options of `cat` | `check_cat` | text |
| `task-read` | the file, and the script and options of `sed` | `check_task_read`, `printed_files` | text |

These functions read a word and are no place of a rule:

- the parser and the words: `__init__`, `keyword`, `join`, `written`, `redirect`, `check_index`, `add`, `word`, `braces`,
  `backquote`, `array`, `condition` and `writes_file`. They read the call before a variable has a value. So a redirection into
  `$f` counts as a file also when the value is `/dev/null`, as today;
- the sure values: `set_texts`, `mark_known`, `split_words` and `joins_name`;
- the text of a reason: `shown`;
- the record of a lone `cd`: `cd_target`. A call with one command sets no variable before it;
- `check`: it gives each word to its rule.

The rules `heredoc` and `recipient` read no word.

## 3. The forms

| Form (A4) | Covered | Reason |
|---|---|---|
| The name one more time without `$` | yes | `variable_values` does not count names |
| Two values, `p+=`, `export p=`, a `for` | yes | Each one is a value in the list (L4) |
| A value from another variable | yes | One value for each choice |
| A value in one branch, in a subshell or behind `\|\|` | yes | The place does not matter for a possible value |
| An empty value | yes | It is a value. `a=; cat $a` is refused as `no-input`, and bash waits there too |
| A value with a blank that gives an option and a path | yes | The given reading splits it |
| A cluster, an option with its value, `--output=$p`, `-$o` | yes | The word has its whole text before a rule reads its options |
| Both words of a copy in variables | yes | One reading has all variables |
| `"${p:?}"` and `"${p:-x}"` | yes | Not in the item. Rule 1 teaches the first one |
| `HOME` and the two config variables set by the call | yes, for `$HOME` | `~` stays the home of the guard. `HOME=/proc/self; cat ~/environ` passes, and nobody writes it |
| A variable set inside a quoted text of `flock` or `trap` | no | `text_commands` splits the text at each blank and is no parser. A second parser for it is work of its own |
| A value that a loop builds in more than one pass | no | A second pass over the commands doubles the values of each `+=`. `p=/; q=proc/self; for f in a b; do p+=$q; q=/environ; done; cat $p` passes |
| `read`, `printf -v`, `mapfile`, an array, `$(...)` | no | Only bash or another program knows the value |
| `${p%x}`, `${!n}`, `declare -n` | no | Each one is one more rule of bash to copy |
| A glob in a value, and a brace behind a name | no | Points 4 and 8 of `B-264` keep them |
| `IFS` | no | The guard splits only at a blank |

Each "no" keeps or gets a line on the page. Two lines are new: the variable that a quoted text sets, in the list of
`git-config`, and the value that a loop builds, in the list of `secret-read`.

`B-264` is narrowed: its point 3 goes. Its point 8 loses the two sentences on `r=+main` and on the options of `sort`, and
keeps the braces. Its "Done when" then names points 4, 5 and 8 where it names "points 3 to 5 and 8" today.

## 4. The trial

The report has each command and each output. All runs are on the machine of the team, with Python 3.14.4.

**Pairs** (`pairs.py`). A seed is a call that the guard of the start tip refuses. Each word of it goes into a variable, whole
and in parts, in 5 ways to use it and 11 ways to set it. The seeds come from section 2, from the list "Calls with a variable"
and from each option of the programs and git commands in `internal/claude/testdata/help`.

| Seeds from | Pairs | Pass on the start tip | Pass on the trial | Refused on the start tip, pass on the trial |
|---|---|---|---|---|
| section 2 and the page | 55,463 | 16,563 | 0 | 0 |
| the help files | 571,965 | 96,305 | 0 | 0 |

The column of the start tip is the control run: the same command finds the gaps there. The help
files also give 447,218 pairs of a call that passes as text. With the variable, the start tip passes 427,581 of them, and the
trial refuses 117 of these. They are the third kind of normal work below, and a few calls of `find` with `-exec` from a variable
and no command behind it, which `find` refuses too.

**bash** (`random_values.py`). 20,000 random calls set and use three variables, and bash says which arguments the function
`rec` gets. In a call with no loop, each list of bash is one of the given readings. 247 lists are not, all in calls with a loop.
The 14 shortest of these calls are in the output: the loop builds a value in more than one pass, the limit of section 3. A guard
that reads no loop, and calls with `read` and `printf -v`, are the control runs. Both find lists that no reading has.

**Past calls** (`past.py`). The past Bash calls of this team, judged for three members:

| Member | Different calls | Refused on the start tip | Passed on the start tip | Refused before, passes now | Passed before, refused now |
|---|---|---|---|---|---|
| `developer` | 8,845 | 3,865 | 4,980 | 0 | 6 |
| `lead` | 8,845 | 3,000 | 5,845 | 0 | 6 |
| `process-steward` | 8,845 | 3,866 | 4,979 | 0 | 6 |

The new refusals are the same for each member, and all are `task-read`: `cat` or `sed` of a task file
through a variable with its folder. The text is refused too. The calls are normal reads, so the page names them. The largest
call has 256 given readings.

**The lists of the page** (`list_lines.py`). Of the 148 lines of the lists "Not covered by", 28 get another
decision. Section 7 says what becomes of them.

**The tests of today** (`overlay-tests.sh`). Of the 95 guard tests, 81 pass on the trial, and 13 fail: they hold a call that
passes today, or a count. Rows N4 and N6 to N8 of section 5 name them. No failure shows a refusal that goes.
`TestGuardRemoversComeFromHelp` has no result: it reaches the limit of 4 GB, also on the start tip. So this test must run on
the change with a higher limit.

**The limits on options** (`parse_limits.py`). `cp`, `git reset`, `bash` and `make` have a call that is one option over the
limit. With this option in a variable, in 5 ways to set it, the start tip passes 20 of 20 calls, and the trial passes none.

**Normal work that is refused** (`claims.py`). Past calls show `task-read` only. Calls that I wrote show one more kind:
`files=; for f in a b; do files="$files $f.txt"; done; cat $files` is refused as `no-input`. The empty value is possible, and
`cat` with no file waits for its input. `cat -n $files` is refused too. `cat $files </dev/null`, `grep x $files` and
`wc -l $files` pass. A third kind comes from the pairs: `C=-r; rm $C <path>` with a whole path of an own folder is refused as
`destructive`, and `rm -r <path>` passes, because an option from a variable makes each removal unsure. `rm -r` with the option
written out passes. The page names the three kinds. Question Q1 is about the second one.

## 5. The tests

| ID | Test | Proves | Must fail on |
|---|---|---|---|
| N1 | `TestGuardVariablePairs` (new): the pairs of section 4, with each seed of section 2 in each way and form, and each option of the help files in two forms. It counts the pairs of each rule. It reads the names of the rules from the guard script, and fails when a rule has no pair and is not `heredoc`, `recipient` or `run` | T1 | the guard of the start tip; `given_readings` that gives no reading; a rule with its seeds removed |
| N2 | `TestGuardGivenReadingOnlyAdds` (new): each call of N1, of the shell forms and of the page, on the guard and on the guard with no given reading. A call that the second one refuses is refused by the first one with the same rule | T2, R1, for later changes too | a guard that judges only the given readings, and one that judges them first |
| N3 | `TestGuardValuesAgreeWithBash` (new): the random calls of section 4 with bash as the judge. It is written before `variable_values` | R2 | `variable_values` without each of its sources: `+=`, `export`, a loop, another variable, an empty text |
| N4 | `TestGuardVariableNames`: the new kinds of calls of the page, and `nameConditions` and `passingCalls` with the new decisions | T4 | the guard of the start tip |
| N5 | `TestGuardVariableLimits` (new): the last call that passes and the first one that is refused, for each of the two limits, and the time of the longest call | R3 | each limit one lower and one higher, and no limit |
| N6 | The tests that run the lists "Not covered by" (`TestGuardGitNotCovered`, `TestGuardRemovalNotCovered`, `TestGuardRecursiveNotCovered`, `TestGuardSecretReadAgreesWithBash`, `TestGuardEnvironmentFormsAgreeWithBash`, `TestGuardGitConfigAgreesWithGit`, `TestGuardHC`, `TestGuardClaude`), with the lines that go and the new ones | T4 | a line of today that stays on the page |
| N7 | `TestGuardProtected`, where two cases with a path from a variable change to `protected`, and `TestGuardProtectedFormsAgreeWithBash`, with each kind of file in a variable | L3 | `open` in place of `built` taken back, in each of its places |
| N8 | `TestGuardRecursiveRemoval` and `TestGuardRecursiveRemovalAgreesWithBash`, with no change. `TestGuardPlainRemovalAgreesWithBash`, `TestGuardEmptyValueNamesTheFolder` and `TestGuardBuiltinsAgreeWithBash` get new counts, and each call behind a new count is read before the count changes | R3 | a given reading that puts a value with an unknown part into a sure word |

N2 compares the guard with itself, so it holds for each later change. For this one change, the report also gives a run of
`past.py` and `pairs.py` with the guard of the start tip next to the final guard: no call may go from refused to passed.

**Mutants.** One for each condition and call of the new code: each source of a value, each limit, the order of the readings,
`built` and `open` of a given word, the split at a blank, a word that is empty and has no quotes, a sure word with an unknown
part, the values in assignments, in redirections and in quoted texts, and the start values of a text that git runs. Each one runs
with all tests of the package, with the time limit of the brief.

## 6. The files

| File | Change |
|---|---|
| `internal/claude/guard.py` | `Word`, `Parser.loop_head`, `Parser.simple`, `split_words`, `check_write`, `check_file_writer`, `text_commands`, `option_word`, `check_git_texts`, `check_call`, and the new `variable_values` and `given_readings`. The comments of `check_file_writer` and `check_folder_copy` ("A path that a variable builds is not checked") go. The one of `check_script_file` becomes "A path that the guard does not know is not checked" |
| `internal/claude/guard_names_test.go`, a new `guard_values_test.go`, and the files of the tests of N6 and N7 | The tests |
| `internal/session/testdata/golden/` | The copies of the guard, written again with the flag of the golden test |
| `docs/20-config-generator.md` | Section 7 |
| `docs/90-decisions/0061-values-of-variables-in-the-guard.md`, `0044-guard-hook-and-member-boundary.md` (status line), `README.md` there | Section 8 |
| `docs/80-development/backlog/`: `B-292.md` to `done/`, `B-264.md`, and the index by `make index` | Section 3 |

`library/` does not change, so `agent-team.lock` does not change.

**The hits of the searches of the brief** (the command is `sh scripts/same-kind.sh '<pattern>'`):

| Search | Change | Keep |
|---|---|---|
| `Calls\s+with\s+a\s+variable` | `docs/20-config-generator.md:2587` (the part itself), `:2575`, `:2462`, `:2777`, `:2789`, `:2867`, `:2978`, `:3058` where the sentence says less than the new part | `:1833`, the tests, which name the part, and `B-292`, which closes |
| `one\s+more\s+time\s+without` | the 9 lines of the page: each one goes | `B-292` |
| `an\s+option\s+in\s+a\s+variable` | the 7 lines of the page: each one goes. `B-264.md:18` goes with point 3 | `B-292`, the plan of 2026-12-25, and `guard_sureset_test.go:250`, which speaks of `test` |
| `... not\s+checked\|does\s+not\s+know\s+the\s+value` | the two sentences of "Protected files", and `guard.py:1022`, `:1813`, `:2288` | `B-292` |
| `set_texts\|text_commands\|check_file_writer\|read_options\|mark_known` | the comments in `guard_names_test.go` that name the home of a condition | the two hits of the page on `read_options`, the closed items and ADR 0044: these functions keep their names |
| `\bB-292\b` | the index, by `make index` | `B-288.md:29` |

**The commits**, each with its tests, its docs and the golden files:

1. The parser keeps the variable of a loop, `variable_values`, `given_readings` and the two readings, with N1 to N5, the page, ADR
   0061 and the lists. A smaller first commit would leave the page and the guard with two rules.
2. `B-264` narrowed and `B-292` closed, with the index.

## 7. The page

**"Calls with a variable"** moves out of "Reads of secrets" and becomes a part of its own in front of "Destructive commands on a
built path", because it holds for each rule. It gets the text of 1.1 to 1.4 in short: the two kinds of readings, the possible
values, and the limits. The list stays closed, with the test as its contract (owner, 2026-12-29). Its form changes:

- The calls of today stay, in their lines.
- A new list has the **ways to set** `C`, one for each row of section 3 with "yes". The test crosses each call with each way.
  Today one sentence and the test hold the ways.
- A new list has the **ways to use** `C`: `$C`, `"$C"`, `${C}`, `"${C:?}"`, `"${C:-x}"`, and a part of the word.
- New lines have an option as the word, with the calls of `passingCalls`, and lines for `git-force`, `git-shared`,
  `git-discard`, `environment`, `shell`, `sed`, `no-input`, `task-read` and `parse`.
- New lines have a copy into a folder, a settings file in `.claude`, and a word of a quoted text.
- The sentence "Any other call with a variable can pass, for example with an option ..." names the forms of section 3 with "no".

**The lists "Not covered by".** These lines go: one more time without `$` (9 lists), an option in a variable (7), two words of a
copy and a quoted text (`git-config`), and for `hc` and for `claude` the empty value, the loop, two values, `export n=` and
`${n:-x}`. The line of `removal` with `read -r f` gets a value that the call does not show: `read -r f <<<../../proj/repo/f`. In
"Not covered by `destructive`", the brace `rm {-r,-f}` stays, and `rm -f$O` goes.

**Other sentences.** "Protected files" says that a value that the guard knows counts, and drops the example with
`CLAUDE_CONFIG_DIR`, which is refused now. "What the guard does not see" says "that the guard does not know" in the items on a
destination, on a script file and on `task-read`. "How the guard reads a command" names `split_words` as the place of the split.
The numbers of the time of a call at the end of the section are measured again.

## 8. ADR 0061: the guard also judges a call with the values of its variables

In short:

- **Decision.** The two kinds of readings of 1.1. A refusal of the reading as written stays. A possible value adds refusals, and
  only a sure value lets a recursive `rm` pass. Past a limit, the call is refused. It amends ADR 0044: a path that a variable
  builds is no longer out of scope when the call shows the value.
- **Rejected alternatives.** The table of section 9.
- **Rationale.** The last task found five forms of one kind, one after the other. Each fix taught one rule one more place. In the
  trial, one change in front of the rules gives each pair its refusal.

## 9. Design choices

| Choice | Reason | Rejected, and why |
|---|---|---|
| Judge the call again with the values in place | No rule needs code for a variable, so no rule can miss one | Teach each rule to read a value at each place: section 2 has the places, and the next option is the next gap |
| Keep the reading as written, unchanged and first | A value can never take a refusal away, by the form of the code and not by a test alone | Replace it: `p=/tmp/x/a; read p; rm -f "$p"` and `cat "${p:-/proc/self/environ}"` pass then (`claims.out`) |
| Do not count names in `set_texts` differently | Only the sure value uses it, and there the careful answer is right | Drop the count: a removal then trusts a value that `read p` can replace |
| `built` stays true in a given reading, and `open` is new | Section 1.2: an option from a variable must not make a careful rule read the path from another variable as sure | Clear `built`: the call with the option in a variable passes where the text is refused |
| Whole calls and not single commands | A `cd`, `GIT_DIR` and a pipe join the commands. The rules read them from the call | One reading for each command: fewer readings, but each rule that looks at the call needs the choice of the other commands. No past call needs it |
| Refuse past a limit | The guard cannot say that such a call is harmless | Let it pass: ten `+=` hide each path. A stop at the first 1000 readings: the decision depends on the order of the values |
| 1000 values and 1,000,000 characters | The largest past call had 256 readings, and the longest call takes less than a fifth of the time limit | 64 readings: it refuses 4 past calls that pass today. No limit: the hook waits 10 seconds |
| `task-read` counts the value too | The call with the text is refused for a reason that also holds here: the review of the `auto` mode can refuse it with no reason. The page names it | An exception for this rule: a list with an exception is what failed before (L3) |

## 10. The attack list

- **A bad input with no message.** Section 3 has each form that passes, and the page names it. A value is dropped with no message
  only when it is not known. Then the word stays as it is written.
- **A parser that follows another program.** (1) N3 is the random test, with bash as the judge. (2) A value that the guard cannot
  read is not known, and past a limit the call is refused. (3) `IFS` changes how bash splits, and it stays a limit. `nounset`, `noglob`
  and `allexport` change no value of a word that the guard reads. (4) The ways to set a variable
  are in `otherChanges` of `guard_sureset_test.go` and in `TestGuardBuiltinsAgreeWithBash`. In the change, N3 names each one of
  them as covered or as a limit. The trial did not do this comparison.

## Questions

- **Q1: does the empty value count for `no-input`?** Today `f=; f=a.txt; cat $f` passes, and the trial refuses it. With "yes", all
  rules have one reading, and `a=; cat $a`, which waits, is refused. The member writes `cat "$f"`, or adds
  `</dev/null` for a list of files. With "no", the rule `no-input` gets an exception, and `a=; cat $a` passes as today. The plan has "yes", and the page names the cost. The
  refusal of `no-input` then also says "or a variable can be empty".

## Self-check

| Item (section 13.2 of the process page) | Result |
|---|---|
| Each rule has one home | A possible value: `variable_values`. A sure value: `set_texts` and `mark_known`. A value in a word: `split_words`. The behavior: "Calls with a variable" of the page. The reasons: ADR 0061 |
| Each task has a criterion and a test that fails first | T1: N1, N3. T2: N2. T3: `past.py`, a run and no test. T4: N4, N6, N7. T5: the first commits of the branch. T6: the docs of section 7, and `make index` |
| Each count is computed, not typed | Sections 1.4 and 4: `slow.out`, `pairs-table.out`, `pairs-help.out`, `random-values.out`, `past.out`, `parse-limits.out`, `claims.out`, `list-lines.out` and `overlay-tests.out`. The table of section 2: `word_uses.py` |
| Each changed file and its dependents are listed | Section 6, with the six searches of the brief |

Not done: nothing ran on macOS, and `zsh` was not tried.
