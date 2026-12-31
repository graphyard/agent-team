# Plan: the guard reads the variables of a call

Date: 2026-12-29. Items: `B-292`, point 3 of `B-264` and a part of its point 8.
Branch: `task/2026-12-29-guard-variables`, start tip `9f9b53c4`.

This plan holds no product code. T1 to T6 are the criteria of the task, and L1 to L13 the rulings of the lead. The trial is
a changed copy of the guard. Its scripts and outputs are in `outputs/data-developer/` of the task folder, later in its
archive. The trial is no draft of the change: the change starts with its failing tests.

## 1. The design

### 1.1 Two kinds of readings

The guard judges a call more than one time:

1. **The reading as written.** This is the guard of today, with no change. A path from a variable is a built path, and the
   guard knows the value of a variable only in the cases of today. A text that git runs (`check_git_texts`) is judged here
   too, as it is written.
2. **The given readings.** In each one, each variable that a word of the call uses has one of its possible values, and the
   text of the value stands in the place of the variable. The rules then read the words as they read a call with no
   variable. There is one given reading for each choice of the values. A call with no known value has none. A text that git
   runs gets its own given readings here. When only this text has a variable, the call gets one more reading for it.

The guard refuses the call when one of the readings refuses it. The reading as written comes first, so its rule and its
reason stay, also for a call with a text that git runs. This gives two properties:

- **T1.** No rule has code of its own for a variable. An option, a path, a name, a part of a word and a quoted text all have
  the text of the value, before any rule looks. So a form that nobody listed gets the same decision, when the guard knows
  the value.
- **T2.** A value that is known now can only add a refusal. It never takes one away, also for the removals and `mark_known`.

### 1.2 A possible value and a sure value

| | A possible value | A sure value |
|---|---|---|
| What it is | A text that the variable can have at some place of the call | The one text that the call gives the variable. For a recursive `rm`, bash also surely runs the assignment. The other removals do not ask for that |
| Home | `variable_values` (new) gives the values, and `given_readings` (new) the readings | `set_texts` and `mark_known`, with no change |
| Read by | Each rule, in a given reading | `check_recursive` through `known`, and the plain removals through `texts` |
| When the guard does not know it | The variable stays as it is written in this reading | The path is unknown, and the removal is refused, but for the three forms that pass today |

This is the base of [ADR 0055](../../90-decisions/0055-own-places-and-shared-git-state.md): the rule for secrets counts each
possible value, and the rule for a recursive `rm` only a sure one. The trial shows that both work side by side.

Three properties of a word in a given reading keep a careful rule careful, and no more careful than today:

- `built` stays true for a word that a variable built. So `broad`, `check_recursive`, `gh_reads` and each other rule that
  refuses a built word still does. Without it, `o=-R; chmod $o 755 "$D"` would pass where `chmod -R 755 "$D"` is refused.
- A value with an unknown part is not used when the reading as written knows the whole text (`texts`), and only for this variable. An
  example is `"$E"` in `D=$(mktemp -d); E="${D:?}/a"; rm -r -- "$E"`: the reading as written knows more than "unknown text,
  then `/a`". The same holds for `rm -f "$E"`, which is no sure word. Each other variable of the same word gets its value: in `trap "rm -r -- '$E'; tee $p; ls" EXIT`, the
  guard reads `$p`. The first trial kept the whole word, and lost `$p` with no message.
- `open` (new) says that the guard does not have the whole text of the word. The rules that skip a word that they cannot
  read ask for `open` and not for `built`: `check_write` and `check_file_writer`. In the reading as written, the two are
  the same.

### 1.3 The one reader of an expansion

`expansions` (new) finds each expansion in a text, and `value_of` (new) gives its text in a reading. Both work on the text of a
part of a word. So a word and a quoted text have the same reader, and no other new code looks for a `$`:

- `give` puts the values into a word, and splits it at a blank as bash does;
- `give_text` puts the values into the quoted text that another program runs (`text_commands`), also in single quotes, because `trap`
  runs its text in the same shell, and `flock` gets an exported variable. `text_commands` looks for the blank of a text behind the
  values: `c='git config a.b c'; trap '$c' EXIT` has it only in the value. A `~` at the start of a word of the text is `HOME`. One
  that comes with a value in single quotes is not, because bash reads no `~` in a value;
- `used_names` lists the names that a word uses, for `given_readings` and for the values that need other values.

The reader works on the parts of a word and not on its joined text: `"$q"w` uses `q` and not `qw`. The random calls found this.
Section 3 has the forms. A text behind an operator, as in `${n:-<text>}`, goes through the same code, so it can hold a variable, a quote or a `~`.
A variable that has a text behind its operator can also be unset in one more reading, because the call cannot show that it is set.

`VARIABLE`, `DEFAULT` and `expanded` stay for the reading as written. They are the guard of today.

### 1.4 The possible values

`sources` (new) collects each place of the call that gives a variable a value: the rows of section 3 that set one. Then
`variable_values` reads them, each variable behind the ones that its values need. So the place in the call does not matter: a
function that stands in front of an assignment gets the value too. The start values are `HOME` and the two config
variables from the environment of the guard, and each value that the call sets for them counts as well. `${n:=<text>}` sets
`n` at each place of the call, also in a `case`, a `[[ ]]`, an array and backquotes.

A variable that needs its own value, as in `p+=x` and `p=${p}x`, has no such order, and neither do two variables that need
each other. Their places are read one time, in the order of the call, first those that need no value of the group. So
`p=a; p+=b; p+=c` gives `abc`, and the value that a loop builds in more than one pass is a limit.

An empty text is a value. A value of a program, of `read`, of an array, or with a glob is not known: the variable then
stays as it is written. When a variable has such a value and a known one, both count.

### 1.5 The limits

| Limit | What it counts | Past it |
|---|---|---|
| `MAX_VALUES` = 1000 | the values that the places of a call give its variables, and its given readings. The start values do not count | refused as `parse`: "its variables can have too many values" |
| `MAX_WORK` = 11,000 | the steps of all given readings of a call: one for each program, also behind a wrapper or `-exec`, one for each reading of its options, and one for each 50 characters of its words. A quoted text counts three times, because the guard reads it again. A word, a word of a brace, a path, a folder and a file are parts of a step (below) | the same |
| `TIME_LIMIT` = 10 seconds (`internal/claude/hookcommon.py`) | the whole call | refused as `parse`: "it takes too long to judge" (section 1.6) |

The guard refuses past a limit, because a call that passes there passes for no reason that a reader sees. Values multiply,
so a short call reaches a limit: 10 variables with 2 values each give 1024 readings, and so do 10 `+=` of one variable.

**The answers that the guard keeps.** Nothing moves while the guard judges a call. So it keeps the files of each glob (`glob_files`), and
the answer of each rule for one path (`once`). The next reading looks an answer up. A rule that reads the list of the files again
counts them (the table below). Without the kept answers, a loop of 40 words with
`grep -l "$w" /usr/share/*/*/*` adds 3.6 seconds. A count alone refuses such a loop early: with `cp`, whose rule reads the list of the files in each reading, only 9
values pass.

**The loops that we know.** Each one has a unit that counts it, or the guard keeps its answer. The list is no promise that there is
no other loop:

| Loop | Where | Unit |
|---|---|---|
| the words, and their characters | `given_command`, `patterns`, `named_paths`, `glob_pattern` | 1/64 step for a word (`WORD`), and a step for 50 characters |
| the programs, also each reading of a wrapper and each one behind `-exec` | `Call.program` | a step for each |
| the readings of the options | `read_options` | a step for each |
| the commands of a quoted text | `text_commands`, `check_git_commands` | three steps for 50 characters |
| the words that a brace gives | `brace_words` | 1/500 step for each character (`CHARACTER`) |
| a new path | `can_be_secret`, `holds_secret`, `names_git_setting`, `is_repository`, `protected`, `holds_protected`, `own_place`, `removal_limit`, `repository_marks`, `names_task_file` | 1/8 step (`NEW_PATH`). The answer is kept, also for a glob |
| the folders that a new glob reads, and the names in them | `glob_files` | 1/8 (`FOLDER`) and 1/256 step (`NAME`) |
| the files that a glob gave, where a rule reads the list | `files`: `check_folder_copy`, `check_wide`, `write_folders`, `names_task_file` | 1/32 step for each (`FILE`) |
| each target of a copy, for each source with a `.git` or a `HEAD` | `check_folder_copy` | 1/32 step for each pair (`FILE`) |
| the look for the end of an open brace | `first_brace` | 1/3000 step for each character (`LOOK`), up to the end of the word |
| the look for the `]` of a `[` in a new glob | `glob_files`, where `fnmatch` of Python looks | 1/3000 step for each character of the pattern, for each `[` (`LOOK`) |
| the look for the end of a class such as `[:alpha:]` | `glob_pattern`, in `BRACKET` | 1/3000 step for each character of the word, for each start of a class (`LOOK`) |
| the parts of a word that can be a path, behind each of `=`, `@`, `<`, `,` and `:` | `named_paths` | 1/3000 step for each character of a part (`LOOK`), at most 4096 characters. A rule can also read a part as a pattern |
| the folders of a new path | `real`, where Python looks at each one for a link | 1/128 step for each (`PAIR`). The answer is kept |
| the look for the user of a `~name` | `expand_home` | 1/2 step for each (`USER`) |
| the words before a program | `words_before`, for `git_settings` and `removal_folder`: a `find` reads them again for each program behind `-exec` | 1/128 step for each (`PAIR`) |
| each word in each folder | `any_path` | 1/128 step for each pair (`PAIR`) |
| each `cd` before a command | `cd_folders`, which reads them one time for a command | 1/128 step for each (`PAIR`) |
| the characters of a place that gives a value, for each choice of the values that it uses | `Source.texts` | 1/128 step for each (`PAIR`) |
| the characters of each value | `Source.texts` | a step for 50 characters |
| the old values of a variable, which the guard compares with each new text | `variable_values` | 1/3000 step for each pair (`LOOK`). The look at `MAX_VALUES` comes behind each text |
| the folders in the pattern of a new glob | `glob_files`, where Python looks at each part again for each folder | 1/128 step for each (`PAIR`) |
| the names that a text sets, each of which the guard looks for in the whole text | `set_texts`, again for each given reading of a text that git runs | 1/3000 step for each character of the text, for each name (`LOOK`) |
| the text of a variable in a word, which can hold the texts of other variables | `characters`, for each rule that reads the word | 1/500 step for each character (`CHARACTER`) |
| the texts of the words of a `cd` | `cd_texts`, for `cd_folders` and `removal_folder` | the texts are kept for a reading, so each `cd` counts as the words of one command |

`check_write` and `check_file_writer` also take each word in each folder. They have no unit of their own, because `check_git_words`
counts the same words in the same folders, or `check_secret_words` does. The options give at most 64 folders.

The list of the values also had two loops that a unit does not need. `at_home` read all parts of a word again for each part, and now
looks only at a `~`. `give_parts` looked for each expansion in a list, and now in a set: a value of 8000 expansions with 30 values
went from 1.80 to 0.12 seconds (`more_loops.py`).

**The weight of a look.** With 1/4000 step for a character, the slowest call with open braces added up to 1.89 seconds (the
review of the third fix round). The weight is 1/3000, so that these calls stay further below 2 seconds. A look that finds the
end of a closed brace has no unit, because the words of the brace count: the slowest call with 100 braces in braces adds 1.73 seconds, and one with 800 adds 0.16.

**The checks of this table.** A list by hand missed loops, so three tests look for them. The first two measure what one more value
adds, for each step that it adds. The third one measures the work before the first given reading. None uses a clock.

| Test | What it counts | Its shapes | It finds |
|---|---|---|---|
| `TestGuardStepsCountEachLoop` | the function calls of Python: at most 2,178 for a step, and the limit is 3,000 | each program that the guard has a rule for, with 23 kinds of argument | a loop whose work for a step is large with one count of parts. A guard with no unit for a brace makes up to 17,615 calls |
| `TestGuardStepsGrowWithWork` | the lines of Python that run, for a small and for a large count of parts. The lines for a step grow at most 2.5 times, and at most 4 or 5 times for five kinds | 21 programs that give each rule a turn, with 79 kinds of argument | a loop whose work grows faster than its steps, also when it calls no function. Without the unit for an open brace, the lines grow 8.7 times |
| `TestGuardListGrowsWithWork` | the same lines for the list of the values. They grow at most 2.5 times | 6 ways to give a value, with 9 kinds of value: more values, more old values, more places, more names | a loop whose work grows faster than its steps in `sources` and `variable_values`. Without the units of this list, the lines grow up to 13.7 times |

The second test is there because the first one does not see a loop that calls no function: `first_brace` had such a loop. A limit on
the lines for a step does not find each loop: the guard with each unit runs up to 16,411 lines for a step, and the loop behind `-exec`
without its unit ran 5,270. A function of the guard that has a loop and that no shape runs fails the test, or has a reason in it.

No test finds these loops. Each line has the run that shows its size:

- one long call of a function that is written in C, such as a regular expression or a search in a long text: the search below;
- a loop over something that none of the kinds has, or that only another program or another pair of kinds reaches: not measured;
- a loop whose work for a step grows less than its limit, and stays below 3,000 calls: not measured;
- the reading as written, which is as slow as before this change: 5,600 times `x=1;` takes 7.75 seconds on the guard before it, and 700
  times 0.10 seconds (`many-commands.out`). 20 names, each with the text of the name before it two times, take 2.66 seconds there, and
  each more name doubles the time (`doubling.out`).

So a call can still take long. It ends after 10 seconds with a reason (section 1.6).

**The search for long calls in C.** It ran on 2026-12-30, the last time with all units of the table, and it is no test. `clist.py` lists the calls of an
expression, a method or a library function that a given reading reaches: 804. `regex_growth.py` times each of the 81 regular expressions alone. `csweep.py`
judges 10,848 whole calls with a text of 2,000 characters that repeats one piece, and `recheck.py` measures the slowest ones again, each in a new process. The search
found three loops with no unit: the parts of a word, the folders of a path and the look for a user. `BRACKET` was found before it. A change of an
expression or a new rule needs the search again. It did not run again for the units of the list of the values.

**The time of the slowest calls that we found.** It is what the values add to a call that passes, in seconds of a processor. Each number but the
last one is the median of 30 runs on the machine of the team, with a load of 8 to 18:

| Search | The slowest calls | Median |
|---|---|---|
| each shape of `TestGuardStepsGrowWithWork` at the last count that passes (`estimate6.py`) | `gh pr view` with 100 braces in braces and 332 values; `rm` with 600 words | 1.73; 1.68 |
| 845 shapes of the reviewer (`d4_scan.py`, `d4_again.py`) | `xargs -a` with 60 braces in braces; `rsync` with 200 words `~/$w` | 1.54; 1.45 |
| 24 calls with much work in one place (`time_call.py`) | `cat` with 50 or 200 times `=~` before the value | 1.64; 1.60 |
| 8 texts that git runs, with many names (`reach_median.py`) | 100 names that each need 30 others, 5 values | 0.86 |
| 25 lists of values in a text that git runs (`list_calls.py`, one run each) | 900 names, 900 places | 1.18 |

This is no proof for the calls that nobody tried. One run of a call can take more than 2 seconds: the longest one took 8.82 seconds, in a series with a median of 1.46. The number of steps is the same in each run. The longest calls were slow before the change too: `env A=$a ls >f` 272
times with 40 values takes 3.30 seconds on the start tip. No past call reaches a limit. The one with the most work has 7,484 steps.

The steps count the options, because `read_options` tries more than one reading of an option that no table lists. The
characters alone let a call with 100 short commands take 3.2 seconds (the verdict on the first trial).

### 1.6 The end after 10 seconds

The steps can miss a loop. So the guard refuses a call that it cannot judge in 10 seconds, with a reason that the member can read.
Three parts of `guard.py` do it, and only when the script runs as a hook:

| Part | What it does | Reason |
|---|---|---|
| `too_long`, the handler of `SIGALRM` | prints and logs the refusal, and ends the program there with `os._exit` | An error in its place can be lost. The guard catches a `Refusal` in two places and goes on, `main` catches each error of its input, and Python prints an error in a `__del__` and goes on. The call can pass then |
| `faulthandler.dump_traceback_later(LAST_END, exit=True)` | ends the program with exit status 1 and no answer, 4 seconds behind the handler | Python runs a handler only between two of its own steps, so not in one long call of C. This end is a thread of C. Without it, such a call runs into the 30 seconds of the settings, and Claude Code lets the call pass |
| `deny`, for each refusal of the call | ends the time limit before it writes | The handler cannot write a second answer behind the first one, or into it |

`LAST_END` is `TIME_LIMIT` + 4. A busy machine needs some time to print and log the answer, and the end must come far before the 30
seconds of the settings. A test holds it at 5 seconds or less. The time of a processor in front of the end by the kernel is another
way (`c_call.py`), but on a busy machine its reason comes later than the 10 seconds. The tests put slow code into a copy of the
script, because no call that we know is so slow. `stop_pythons.py` tried a loop of Python, a loop in a `__del__` and one long call of C
with Python 3.9 to 3.14 on Linux. macOS: not tried.

The `SendMessage` hook keeps its end by the kernel: it reads no values, and the owner decided on the guard only.

## 2. The rules and their places

Each row is a place where a rule reads a word. The table comes from the code: `word_uses.py` lists each function that reads a
word, and it fails when this section does not name one. "Text" is the word as it is written, "one value" the value that
`set_texts` knows. In each row, the change adds each possible value. The column "Today" says what the reading as written
reads, and that stays. The first column is the name that the seeds of N1 use.

| Row | Rule | Place | Functions | Today |
|---|---|---|---|---|
| `secret-paths` | `secret-read` | a path, a part behind an option letter or `=`, `@`, `<`, `,`, `:`, and the file of `<` | `named_paths`, `check_secret_words`, `split_patterns`, `patterns`, `default_parts` | one value |
| `secret-folders` | | the folder of a search and of `find` | `check_secret_folders`, `find` | one value |
| `secret-options` | | the options of `grep` and `rg`, and the letters of `ps` | `search_words`, `ps_prints_environ`, `check_secret_read` | text |
| `secret-find` | | `-exec`, `-name` and its pattern | `find`, `finds_secret` | text, and a built pattern matches |
| `secret-cd` | | the folder of `cd`, `-C`, `--chdir`, `--directory` | `cd_words`, `cd_folders`, `folders`, `folder_options`, `option_folders`, `last_folder` | the folder one value, the option text |
| `count-folders` | `parse` | the count of the folders of the options | `option_folders`, `folder_options` | one value |
| `count-options` | | the count of the options that no table lists | `option_step`, `shell_step`, `source_step`, `read_options`, `read_git_options` | text |
| `environment-words` | `environment` | the options and names of `printenv`, `export`, `declare` | `dumps_environment` | text |
| `environment-filed` | | the options of `sort`, and a program that gets the dump | `writes_input`, `filed_commands` | text |
| `removal-paths` | `removal` | the paths | `check_removal`, `removed_words`, `removal_folder` | one value, else refused |
| `removal-options` | | the options of `rm`, `rmdir`, `shred`, `mv`, `rsync`, `tar`, `zip`, `find` | `removed_words`, `find`, `options_of`, `option_readings`, `has`, `values_of` | text |
| `destructive-paths` | `destructive` | the paths | `broad`, `destructive_paths`, `check_recursive`, `check_simple`, `unguarded`, `path_refusal` | a built path is refused |
| `destructive-options` | | the options, and the words of `docker` | `destructive_paths`, `recursive`, `find` | text |
| `destructive-globs` | | a glob setting, for a recursive `rm` | `changes_globs`, `changing_words`, `tests_name` | text, and a built word counts |
| `protected-write` | `protected` | the target of a redirection, and the operands of `tee` | `check_write`, `absolute` | text, and a built word is skipped |
| `protected-copy` | | the destination and the names of the sources of `cp`, `mv`, `ln`, `install`, `truncate` | `check_file_writer`, `copies`, `option_word` | text, and a built word is skipped |
| `protected-git` | | a git config or a hook that a program names (rule B) | `check_git_words`, `git_words`, `git_settings` | one value |
| `protected-folder` | | a copy of a `.git` | `check_folder_copy`, `paths_in` | one value |
| `config-words` | `git-config` | the subcommand, the actions and the options | `check_git_commands`, `writes_config`, `git_parts` | text |
| `config-folders` | | the folder of `git init`, and `GIT_DIR` | `init_paths`, `git_dirs` | one value |
| `config-text` | `git-config`, `protected` | a quoted text | `text_commands` | `HOME` and the config variables |
| `git-words` | `git-form`, `git-stash`, `git-push`, `git-folder`, `cd` | the options of git and the subcommand | `git`, `other_repository`, `read_git_options` | a built word is refused |
| `force` | `git-force` | the options, and the start of a refspec | `forced_push`, `removing_push`, `forced_delete` | options and `+` text, `:` one value |
| `shared` | `git-shared` | the options, words, refs and branches | `shares_by_words`, `shares_by_options` | text |
| `discard` | `git-discard` | the options and paths | `discards` | text, and a built path counts |
| `git-text` | the text that git runs | the text, and the option before it | `git_texts`, `check_git_texts` | the text one value, the option text |
| `gh-words` | `gh` | each word | `gh_reads`, `api_reads`, `check_gh` | a built word is refused, but for some operands |
| `hc-names` | `hc` | the name of a variable | `changed_names`, `check_hc` | one value |
| `hc-words` | | the command of `agent-team` | `check_hc` | a built word is refused |
| `claude-words` | `claude` | the name of a variable, and the arguments | `changed_names`, `check_claude` | one value, and a built argument is refused |
| `shell-program` | `shell`, `hc`, `claude` | the program behind a wrapper | `unwrap`, `wrapper_ends`, `option_step`, `name_of`, `program` | a built program is refused |
| `shell-options` | `shell` | the options of a shell and of `env`, and the script file | `shell_step`, `source_step`, `check_script_file` | text |
| `sed-options` | `sed` | the options | `check_sed` | text |
| `no-input` | `no-input` | the operands and options of `cat` | `check_cat` | text |
| `task-read` | `task-read` | the file, and the script and options of `sed` | `check_task_read`, `printed_files` | text |

These functions read a word and are no place of a rule:

- the new code in front of the rules: `read_parts`, `expansions`, `used_names`, `value_of`, `give_parts`, `give`, `give_text`, `sources`,
  `variable_values`, `given_command` and `given_readings`. It gives the words of a reading, and refuses only past a limit;
- the parser and the words: `__init__`, `keyword`, `join`, `written`, `redirect`, `check_index`, `add`, `word`, `braces`,
  `backquote`, `array`, `loop_head`, `condition` and `writes_file`. They read the call before a variable has a value. So a redirection into
  `$f` counts as a file also when the value is `/dev/null`, as today;
- the sure values: `set_texts`, `mark_known`, `split_words` and `joins_name`;
- the text of a reason: `shown`;
- the record of a lone `cd`: `cd_target`. A call with one command sets no variable before it;
- `check`: it gives each word to its rule.

The rules `heredoc` and `recipient` read no word.

## 3. The forms

The table has each form of the manual of bash (`man bash`, version 5.3) that sets, changes or reads a variable.
`manual_forms.py` reads the forms from the text of the manual: each form of the section on parameter expansion, each special
parameter, each builtin, and each compound command. It fails when one of them has no row here and is not in its list of the forms
with no variable, when it does not know a row, and when a "no" has no line in section 7. Its output is the list
`manual-forms.out`. Ten rows are no form of the manual by themselves: they combine forms, or say when a form gives another text.

| Row | Form | Covered | Reason |
|---|---|---|---|
| `plain` | `$n` and `${n}`, also in double quotes and in a quoted text | yes | The value stands in the call |
| `default` | `${n:-<text>}` and `${n-<text>}`, also with `1`, `@`, `*` or `!` as the name, which no place of the call sets | yes | The text is one more value of this word |
| `assigns` | `${n:=<text>}` and `${n=<text>}` | yes | The text is one more value of `n`, at each place |
| `error` | `${n:?<text>}` and `${n?<text>}` | yes | Rule 1 of the core tells members to write it. With `:`, only a value that is not empty counts |
| `other` | `${n:+<text>}` and `${n+<text>}` | yes | The text, or nothing |
| `exported` | an assignment as a word of `export`, `declare`, `typeset`, `readonly` or `local` | yes | The list `SETTERS` of today |
| `loop` | each word of the list of `for` and `select`, also from a brace | yes | The parser keeps the name of the variable, which it drops today |
| `function` | a function in front of the value that it uses | yes | The place does not matter |
| `branch` | an assignment in a branch, in a loop, in a subshell, or behind `&&` and `\|\|` | yes | The same |
| `append` | `n+=<text>` | yes | Each value, with the text behind it. In the first place of the call that sets `n`, also the text alone |
| `another` | a value from another variable | yes | One value for each choice |
| `split` | a value with a blank, outside quotes | yes | bash splits it, and the given reading does the same |
| `part` | a part of a word: `-$o`, `--output=$p`, `$D/x` | yes | The word has its whole text before a rule reads it |
| `tilde` | `~` and `~/x` when the call sets `HOME` | yes | `~` is the value of `HOME` |
| `text` | each row above in a text that `trap`, `flock -c` or another program runs | yes | The one reader reads this text too |
| `changed` | `${n#x}`, `${n%x}`, `${n/x/y}`, `${n^}`, `${n,}`, `${n:1:2}`, `${#n}`, `${n@Q}` | no | Each one is one more rule of bash to copy |
| `indirect` | `${!n}`, `${!n*}`, `${!n[@]}`, and `declare -n` | no | The value names a variable |
| `array` | `n=(...)`, `n[0]=x`, `${n[0]}` | no | The parser keeps no words of an array |
| `positional` | `$1`, `$@`, `$#` with no text behind an operator, with `set --`, `shift` or the arguments of a function | no | The guard does not follow a call of a function |
| `shell` | a variable that bash sets: `$PWD`, `$_`, `$?`, `$RANDOM` | no | The text is not in the call |
| `program` | `read`, `mapfile`, `printf -v`, `getopts`, `let`, `((...))`, `wait -p`, `coproc`, `$(...)` | no | Only bash or another program knows the value |
| `unset` | `$n` that the call never sets, or that `unset` takes away | no | A variable of the environment can have any text, and the call does not say which one is empty |
| `brace` | a range such as `{1..9}` in the list of a `for` | no | `brace_words` does not make its words. `{a,b}` is in the row `loop` |
| `glob` | a glob in a value, and a brace behind a name | no | Points 4 and 8 of `B-264` keep them |
| `file` | a variable that a sourced file sets | no | The text is in another file. `eval` is refused as `shell` |
| `named` | a name of a variable from a variable: `declare $k=x`, `export $a` | no | The name is known only in a given reading, and the values come before it |
| `passes` | a value that a loop or a function builds in more than one pass | no | A second pass doubles the values of each `+=` |
| `inside` | a variable that a quoted text sets | no | `text_commands` splits the text at each blank and is no parser |
| `nested` | a variable in a text that is itself in a variable, as in `c='tee $f'; flock l -c "$c"`, and one in a text with a `\` in place of quotes | no | The values go into a text one time |
| `IFS` | a value that `IFS` splits at another character | no | The guard splits only at a blank |
| `colon` | `~` behind a `:` in a value, `~user` and `~+` | no | `option_word` reads a `~` only at the start |
| `late` | the text alone of a second `n+=`, when bash skipped the first value of `n` | no | It adds a value for each `+=` of normal work |
| `twice` | a variable that gets another value between two words that a rule reads together: a `cd` and the command behind it in one subshell, or two words of one command, as in `${n:-a} ${n:=b}` | no | A given reading has one value for each variable. With a value for each place, a loop with 32 folders and a `cd` is over the limit |
| `typed` | `declare -l`, `-u` and `-i`, which change each value of `n` | no | The guard reads the text before the change |

A "no" that the rulings do not name: `shell`, `unset`, `brace`, `file`, `named`, `IFS`, `colon`, `late`, `twice` and `typed`. Each one has its
reason here and its line on the page.

One form is read as more than bash gives: in `"${n:-'<text>'}"`, bash keeps the single quotes as text, and the reader of today takes them
away. No path, option or name of a rule has such a quote, so this can only refuse more.

`B-264` is narrowed: its point 3 goes. Its point 8 loses the two sentences on `r=+main` and on the options of `sort`, and
keeps the braces. Its "Done when" then names points 4, 5 and 8 where it names "points 3 to 5 and 8" today.

## 4. The trial

`run-all.sh` runs everything, and the report has each command and each output. All runs are on the machine of the team, with Python 3.14.4.

**Pairs** (`pairs.py`, `seeds.py`). A seed is a call that the guard of the start tip refuses. Each word of it goes into a variable, whole
and in parts. A seed names its row of section 2 and the kind of its word: a path, an option, a name or a quoted text. The
first seed of each row and kind gets each way to use a variable, crossed with each way to set one. 22 ways and 26 forms come from the
"yes" rows of section 3. Each seed with a quoted text also has it in single quotes, alone and beside a variable with an unknown part.
Other seeds come from the list "Calls with a variable" and from each option of the programs and git commands in
`internal/claude/testdata/help`.

| Seeds from | Pairs | Pass on the start tip | Pass on the trial | Refused on the start tip, pass on the trial |
|---|---|---|---|---|
| section 2 and the page | 140,001 | 42,465 | 0 | 0 |
| the help files | 234,573 | 36,346 | 0 | 0 |

The column of the start tip is the control run: the same command finds the gaps there. The script fails when a row and a kind have no pair.
Its control leaves out the option seeds of `force`: the rule `git-force` still has pairs, and the script says that the row has none.
29 harmless calls with a variable must pass, and do.

The help files also give 229,482 pairs of a call that passes as text. With the variable, the start tip passes 220,165 of them, and the
trial refuses 105 of these. They are the second cause of normal work below (`rm` with its option in a variable), and a few calls of `find` with `-exec` from a variable
and no command behind it, which `find` refuses too.

**The calls of the verdict** (`forms.py`, `sure_word.py`, `forms3.py`, copied into `verdict-1/`). Each call is refused but `set -- -r; grep $1 x ~/.claude`, which is the row `positional`, and the calls of normal work, which pass or have one of the causes below.

**bash** (`bash_values.py`). 20,000 random calls set and use three variables and `HOME`, and bash says which arguments the function
`rec` gets. They have a default text in words and in assignments, and functions that a call behind a later assignment runs.
bash runs with `set -u`, so it stops at a variable of the row `unset`. Of the lists of arguments, 22,801 are one of the given readings, and
one is not: its command has `${r:-$q} ${r="$q w"}`, the row `twice`. The test leaves such a command out. Two excuses are counted:

- 1,702 lists: a word has an unknown part, and a variable of this word gets its value from `$(echo k)`, also through another variable;
- 60 lists: the row `passes`, when a variable needs its own value and the call has a loop or a function.

3,156 calls are over a limit, because random calls have many values. The controls: with the ways of the "no" rows, the script finds 242 misses; with `$(echo k)` for a variable that no word uses, it excuses 0 lists as unknown; a guard that reads no loop has 56 misses; a guard that reads `+=` as `=` has 28 misses; a guard that ignores a default text has 65 misses; a guard that reads the variables in the order of the call has 52 misses; a guard that says that each value of `+=` is not known has 97 misses.

**Past calls** (`past.py`). The past Bash calls of this team, judged for three members:

| Member | Different calls | Refused on the start tip | Passed on the start tip | Refused before, passes now | Passed before, refused now |
|---|---|---|---|---|---|
| `developer` | 9,244 | 3,907 | 5,337 | 0 | 7 |
| `lead` | 9,244 | 3,019 | 6,225 | 0 | 7 |
| `process-steward` | 9,244 | 3,908 | 5,336 | 0 | 7 |

The new refusals are the same for each member, and all are `task-read`: `cat` or `sed` of a task file
through a variable with its folder. The text is refused too. The calls are normal reads, so the page names them. The largest
call has 256 given readings.

**The lists of the page** (`list_lines.py`). Of the 148 lines of the lists "Not covered by", 29 get another
decision. Section 7 says what becomes of them.

**The tests of today** (`overlay-tests.sh`). Of the 95 guard tests, 82 pass on the trial, and 13 fail: they hold a call that
passes today, or a count. Rows N4 and N6 to N8 of section 5 name them. No failure shows a refusal that goes.

**The limits on options** (`parse_limits.py`). `cp`, `git reset`, `bash` and `make` have a call that is one option over the
limit. With this option in a variable, in 5 ways to set it, the start tip passes 20 of 20 calls, and the trial passes none.

**Normal work that is refused** (`claims.py`, `forms3.py`). Past calls show `task-read` only. The page has four causes for the rest.
The trial showed the first two:

- **An empty value with no quotes takes its word away.** Then `cat $files` waits for its input (`no-input`), `bash $f` has no script file
  (`shell`), and `printenv $v >f` prints each variable (`environment`). `v=; for n in a b; do v="$v $n"; done` in front of it is enough.
- **Each value counts at each place.** `f=.claude/settings.json; cat $f; f=out; echo x >$f` is refused as `protected`, and
  `C=-r; rm $C <path>` as `destructive`, because an option from a variable makes each removal unsure.

The way out of these two is the same for each rule: put the variable in double quotes, and give the other value a name of its own. The refusal
of a value says both in one sentence. The lead decided that the empty value counts for each rule (L8).

The other two are loops past a limit, which need another way out. `adding-past.out` of fix round 7 has the search for the first one in
11,702 past calls. `loops8.py` of fix round 8 has the counts and the ways out. [ADR 0061](../../90-decisions/0061-values-of-variables-in-the-guard.md#rationale)
has the reason to keep the limits.

## 5. The tests

| ID | Test | Proves | Must fail on |
|---|---|---|---|
| N1 | `TestGuardVariablePairs` (new): the pairs of section 4 for each row of section 2. The first seed of a row and kind has each way with each form, but for the two rows that count words, and each other word has the first way and form. A quoted text also stands in single quotes, and beside a variable with an unknown part. Each option of the help files that a rule refuses has one form. Each seed names its row and its kind. The test counts the pairs of each row and kind, and fails when one has none, when a seed has a rule that is not in its row, and when a rule of the guard script is in no row and is not `heredoc`, `recipient` or `run`. The harmless calls must pass. The sections `refused` of the seeds have calls with a form that no pair has, and each one must be refused | T1 | the guard of the start tip; `given_readings` that gives no reading; the option seeds of `force` removed; a sure word that stays whole; a guard that refuses each call with a variable |
| N1, places | `TestGuardVariablePlaces` (new): the whole product of the ways to set a variable, the ways to use it with `~`, and the places: a word, a part of a word, a word of a quoted text, the whole text, the part of a text with its blank, and the last three in a text that git runs, each quoted one in both kinds of quotes. Each combination has two calls, or a line with a reason in the list `noSense` | T1 | a combination taken out of the pairs, a line of the list for a combination that has a pair, and the guard of the first review |
| N2 | `TestGuardGivenReadingOnlyAdds` (new): a sample of calls, on the guard and on the guard with no given reading: every seventh pair of each seed of N1, the harmless calls, 2,000 random calls of the shell forms, and 60 calls with a text that git runs. It takes no call from the page. A call that the second one refuses is refused by the first one with the same rule. It has no excuse, and it counts the refused calls | T2, R1, for later changes too | a guard that judges only the given readings, one that judges them first, and one that judges the given readings of a text of git in the reading as written |
| N3 | `TestGuardValuesAgreeWithBash` (new): random calls as in section 4 with bash as the judge, also with an operator behind `HOME`. An excuse needs a source with an unknown value for a variable of this word. The test holds the counts of the excused lists and of the lists that agree against limits, and 13 parts of the calls, such as `+=` and `export`, against a least number. It is written before `variable_values` | R2 | `variable_values` without each of its sources, and with each source as "not known": `+=`, `export`, a loop, another variable, a default text, `:=`, `HOME`, an empty text, a later assignment. The control calls have an unknown value for a variable that no word uses, and a guard with a fault there: the excuse must not cover it |
| N4 | `TestGuardVariableNames`: the new kinds of calls, ways and forms of the page, and `nameConditions` and `passingCalls` with the new decisions | T4 | the guard of the start tip |
| N5 | `TestGuardVariableLimits` (new): the last call that passes and the first one that is refused, for 45 shapes: many values, readings, commands, options, folders, `cd`, wrappers and `-exec`, long words, words with many parts, a brace, open braces, brackets and classes, parts of a word that can be paths, looks for a user, quoted texts, a glob, the folders in its pattern, a copy of folders, two kinds of names in a text that git runs, four kinds of the list of the values, and each loop whose count the page gives. The steps are counted and not the time. `TestGuardUnknownValueHasNoReading` (new): a variable with only unknown values gives no reading | R3 | `MAX_VALUES` one lower and one higher, `MAX_WORK` 5 lower and 5 higher, no limit, and each kind of step of section 1.5 not counted. It passes with `MAX_WORK` one lower or one higher, because no shape ends at exactly 11,000 steps |
| N5, loops | `TestGuardStepsCountEachLoop` (new): the function calls of Python for each step, for each program that the guard has a rule for with each kind of argument (section 1.5). `guard-step-programs.txt` has the programs, and the test fails when a program of the guard has no row. `guard-step-refusals.txt` has each shape that is refused, with its reason | R3 | the guard with no unit for the words of a brace, the guard that does not keep the texts of a `cd`, a `cat` that neither counts the files of a glob nor keeps its answer for them, and a program with no row |
| N5, growth | `TestGuardStepsGrowWithWork` (new): the lines of Python for each step, for a small and for a large count of parts (section 1.5) | R3 | the guard without the unit for an open brace, for an open bracket or for the words before a program, a loop with no function call over the words of `sed`, and a kind that gives the same call for both counts |
| N5, list | `TestGuardListGrowsWithWork` (new): the same for the list of the values (section 1.5). `TestGuardListEndsAtMaxValues` (new): the list ends at the first value over the limit | R3 | the guard without the unit for a choice or for the old values, `at_home` that reads each part, and the look at `MAX_VALUES` behind the whole place |
| N5, time | `TestGuardTooLongHasReason`, `TestGuardTooLongEndsTheProgram`, `TestGuardEndsWithNoAnswer`, `TestGuardAnswersOnce` and `TestGuardQuickCallHasOneOutput` (new), and `TestTimeLimitOfHooks`: the end after 10 seconds (section 1.6) | T2 | the guard with no handler, a handler that raises `Refusal` or `SystemExit`, no last end, a last end behind the timeout of the settings, and a refusal that does not end the time limit |
| N6 | `TestGuardValuesNotCovered` (new): each line of the new list of section 7 passes, and the guard refuses one of the commands that bash makes of it, as text. Also the tests that run the lists "Not covered by" (`TestGuardGitNotCovered`, `TestGuardRemovalNotCovered`, `TestGuardRecursiveNotCovered`, `TestGuardSecretReadAgreesWithBash`, `TestGuardEnvironmentFormsAgreeWithBash`, `TestGuardGitConfigAgreesWithGit`, `TestGuardHC`, `TestGuardClaude`), with the lines that go. Each one counts the lines that it read | T4 | a line of today that stays on the page; a line that is refused |
| N7 | `TestGuardProtected`, where two cases with a path from a variable change to `protected`, and `TestGuardProtectedFormsAgreeWithBash`, with each kind of file in a variable, and with the config and the hooks of git also in a quoted text | L3 | `open` in place of `built` taken back, in each of its places |
| N8 | `TestGuardRecursiveRemoval` and `TestGuardRecursiveRemovalAgreesWithBash`, with no change. `TestGuardPlainRemovalAgreesWithBash`, `TestGuardEmptyValueNamesTheFolder` and `TestGuardBuiltinsAgreeWithBash` get new counts, and each call behind a new count is read before the count changes | R3 | a given reading that uses a value with an unknown part where the reading as written knows the text |
| N9 | `TestGuardValueReason` (new): the refusal of a given reading ends with the cause and the way out, one time. For `no-input`, `shell`, `environment`, `protected`, `secret-read`, a text that git runs and the limit on the options, this is the text for a value. For each limit on the names, the values, the readings and the steps, it is the text for a limit. A call that is refused as written, and one with no variable, has neither | L8 | the text missing, two times, in a refusal of the reading as written, or the text for a value at a limit |

N2 compares the guard with itself, so it holds for each later change. For this one change, the report also gives a run of
`past.py` and `pairs.py` with the guard of the start tip next to the final guard: no call may go from refused to passed.

What each test cannot find: N1, a form that is no "yes" row, which N3 finds when bash can run it; N2, a changed reading as written, which
the run of the two guards finds for this change; N3, a value that only a program outside bash gives.

**Mutants.** They cover these parts of the new code: each source of a value, each operator of an expansion, each limit and each kind of step,
the order of the readings, `built` and `open` of a given word, the split at a blank, a word that is empty and has no quotes, a variable with
an unknown part where the reading as written knows the text, the values in assignments, in redirections and in quoted texts, the order in which the variables are read,
the start values of a text that git runs, and the two texts of the reason. `claims.out` of fix round 8 has one run for each entry of the column "Must fail on", but for the row "N5, time":
`controls-stop.out` of fix round 7 has these.

## 6. The files

| File | Change |
|---|---|
| `internal/claude/guard.py` | `Word`, `Command`, `Parser.loop_head`, `Parser.simple`, `default_parts`, `check_write`, `check_file_writer`, `text_commands`, `option_word`, `read_options`, `check_git_texts`, `check_call`, and the new code of sections 1.3 to 1.5. The comments of `check_file_writer` and `check_folder_copy` ("A path that a variable builds is not checked") go. The one of `check_script_file` becomes "A path that the guard does not know is not checked" |
| `internal/claude/guard_names_test.go`, the new `guard_values_test.go` and `guard_steps_test.go`, and the files of the tests of N6 and N7 | The tests |
| `internal/session/testdata/golden/` | The copies of the guard, written again with the flag of the golden test |
| `docs/20-config-generator.md` | Section 7 |
| `docs/90-decisions/0061-values-of-variables-in-the-guard.md`, `0044-guard-hook-and-member-boundary.md` (status line), `README.md` there | Section 8 |
| `docs/80-development/backlog/`: `B-292.md` to `done/`, `B-264.md`, and the index by `make index` | Section 3 |

`library/` does not change, so `agent-team.lock` does not change.

**The hits of the searches** (the command is `sh scripts/same-kind.sh '<pattern>'`). Each number is a line of the start tip:

| Search | Change | Keep |
|---|---|---|
| `Calls\s+with\s+a\s+variable` | `docs/20-config-generator.md:2587` (the part itself), `:2575`, `:2462`, `:2777`, `:2789`, `:2867`, `:2978`, `:3058` where the sentence says less than the new part | `:1833`, the tests, which name the part, and `B-292`, which closes |
| `one\s+more\s+time\s+without` | the 9 lines of the page: each one goes | `B-292` |
| `an\s+option\s+in\s+a\s+variable` | the 7 lines of the page: each one goes. `B-264.md:18` goes with point 3 | `B-292`, the plan of 2026-12-25, and `guard_sureset_test.go:250`, which speaks of `test` |
| `... not\s+checked\|does\s+not\s+know\s+the\s+value` | the two sentences of "Protected files", and `guard.py:1022`, `:1813`, `:2288` | `B-292` |
| `set_texts\|text_commands\|check_file_writer\|read_options\|mark_known` | the comments in `guard_names_test.go` that name the home of a condition | the two hits of the page on `read_options`, the closed items and ADR 0044: these functions keep their names |
| `\bB-292\b` | the index, by `make index` | `B-288.md:29` |
| `from\s+its\s+own\s+environment\|not\s+from\s+the\s+call` | `docs/20-config-generator.md:2574` and the comment at `guard_names_test.go:184`, whose calls with `HOME=` are refused now | `docs/20-config-generator.md:2959` and `guard.py:1039`, on the folder of the user settings: they name where the reading as written gets it. `docs/10-research`, `10-static-analysis.md`, `internal/testutil` |
| `set\s+or\s+change\s+a\s+variable` | `docs/20-config-generator.md:2658` | none |
| `gets\s+its\s+text\s+from\|not\s+from\s+.export` | `docs/20-config-generator.md:2480` | none |
| `knows?\s+(only\s+)?the\s+value\|value\s+of\s+(a\|the\|each\|that)\s+variable` | `docs/20-config-generator.md:2587`, and `guard.py:1358`, on `split_words`, which says that it is for the reading as written | `docs/20-config-generator.md:2670` (the row `glob`) and `:2852`, `guard.py:1085`, `:1220` and `:1243`, on the sure value. The other plans, `B-292`, `internal/teamcore` and `internal/tools` |

**The commits**, each with its tests, its docs and the golden files:

1. The parser keeps the variable of a loop, the values, the two kinds of readings and the reason, with N1 to N9, the page, ADR
   0061 and the lists. A smaller first commit would leave the page and the guard with two rules.
2. `B-264` narrowed and `B-292` closed, with the index.

## 7. The page

**"Calls with a variable"** moves out of "Reads of secrets" and becomes a part of its own in front of "Destructive commands on a
built path", because it holds for each rule. It gets the text of 1.1 to 1.5 in short: the two kinds of readings, the possible
values, and the limits. The list stays closed, with the test as its contract (owner, 2026-12-29). Its form changes:

- The calls of today stay, in their lines.
- A new list has the **ways to set** `C`, one for each row of section 3 with "yes" that sets a variable. The test crosses each call with
  each way. Today one sentence and the test hold the ways.
- A new list has the **ways to use** `C`: `$C`, `"$C"`, `${C}`, the expansions with a text, a part of the word, and each one in a quoted
  text, also in single quotes.
- New lines have an option as the word, with the calls of `passingCalls`, and lines for `git-force`, `git-shared`,
  `git-discard`, `environment`, `shell`, `sed`, `no-input`, `task-read` and `parse`.
- New lines have a copy into a folder, a settings file in `.claude`, and a word of a quoted text.
- The sentence "Any other call with a variable can pass, for example with an option ..." names the new list of the values that are
  not known.
- A paragraph **"Normal work that is refused"** has the causes and the ways out of section 4, and the reads of a task
  file through a variable.

**The new list "Values that the guard does not know"** has one line for each "no" of section 3. It holds for each rule, so the lists
"Not covered by" link to it and do not repeat it. `TestGuardValuesNotCovered` reads it. The calls, without the end `x ~/.claude`:

- **changed**: `o=-rx; grep ${o%x}`, and the other forms that change a value.
- **indirect**: `o=-r; n=o; grep ${!n}`, and `declare -n n=o; o=-r; grep $n`.
- **array**: `o=(-r); grep ${o[0]}`, and `o[0]=-r; grep $o`.
- **positional**: `set -- -r; grep $1`, and `f() { grep $1 x ~/.claude; }; f -r`.
- **shell**: `true -r; grep $_`.
- **program**: `read -r o <<<-r; grep $o`, `printf -v o %s -r; grep $o`, and `o=$(echo -r); grep $o`.
- **unset**: `grep ${n}-r`, and `n=x; unset n; grep $n-r`.
- **brace**: `for o in -{q..s}; do grep $o x ~/.claude; done`.
- **glob**: `o=-[r]; grep $o` in a folder with a file `-r`, and `o=-r; grep {$o,-n}`.
- **file**: `. ./set.sh; grep $o`, when the file sets `o`.
- **named**: `n=o; declare $n=-r; grep $o`.
- **passes**: `o=; for c in - r; do o+=$c; done; grep $o`.
- **inside**: `flock l -c 'o=-r; grep $o x ~/.claude'`.
- **IFS**: `IFS=,; v=-r,x; grep $v ~/.claude`.
- **colon**: `p=x:~/.claude; IFS=:; grep -r x $p`. `~user` and `~+` count as they are written.
- **late**: `(o=x); o+=-r; grep $o`.
- **twice**: `d=.claude; (cd "$d"; d=settings.json; tee "$d")`.
- **typed**: `declare -l p=/PROC/SELF/ENVIRON; cat $p`.
- **nested**: `export f=.git/config; c='tee $f'; flock l -c "$c"`, and `flock l -c tee\ \$f`.

**The lists "Not covered by".** These lines go: one more time without `$` (9 lists), an option in a variable (7), two words of a
copy and a quoted text (`git-config`), and for `hc` and for `claude` the empty value, the loop, two values, `export n=` and
`${n:-x}`. A line that shows a row of the new list goes too, when its rule has no reason of its own for it. The line of `removal` with
`read -r f` gets a value that the call does not show: `read -r f <<<../../proj/repo/f`. In
"Not covered by `destructive`", the brace `rm {-r,-f}` stays, and `rm -f$O` goes.

**Sentences that the change makes false.** Each one is a line of the start tip. They come from the searches of section 6, and from a read of
each sentence of the section that names a variable, `$`, `~`, `HOME` or `CLAUDE_CONFIG_DIR`:

| Line | Today | Then |
|---|---|---|
| `:2573` | S2 takes the values of `HOME` and the two config variables "from its own environment, and not from the call" | from its own environment, and each value that the call sets counts too, also for `~` |
| `:2575`, `:2587` | "another variable in the kinds of calls of the list" | the new part, with its two lists |
| `:2582` | "`secret-read` reads the text in `${x:-<text>}`" | each rule reads it |
| `:2595` | "The call sets the variable one time, and names it at each other place as `$C`" | goes: the ways to set `C` are a list |
| `:2657` | "each other way to set or change a variable than `p=<text>`" | the link to the new list |
| `:2480` | "A variable gets its text from `D=<text>` and not from `export D=<text>`" | holds for the sure value of a removal, and the sentence says so |
| `:2778` | a target is checked "when its text still names the file" | also when the guard knows the value |
| `:2971` | "`echo x > "$CLAUDE_CONFIG_DIR/settings.json"` passes" | is refused, and the example goes |
| `:3084` | "A script file of a shell that a variable builds" | that the guard does not know |

"What the guard does not see" says "that the guard does not know" also in the items on a destination and on `task-read`. "How the guard
reads a command" names `give` next to `split_words` as the place of the split. The numbers of the time of a call at the end of the section
are measured again.

## 8. ADR 0061: the guard also judges a call with the values of its variables

In short:

- **Decision.** The two kinds of readings of 1.1. A refusal of the reading as written stays. A possible value adds refusals, and
  only a sure value lets a recursive `rm` pass. An empty value counts for each rule. Past a limit, the call is refused. It amends ADR 0044: a
  path that a variable builds is no longer out of scope when the call shows the value.
- **The limit.** The "no" rows of section 3, with their reasons.
- **Rejected alternatives.** The table of section 9.
- **Rationale.** The last task found five forms of one kind, one after the other. Each fix taught one rule one more place. In the
  trial, one change in front of the rules gives each pair its refusal.

## 9. Design choices

| Choice | Reason | Rejected, and why |
|---|---|---|
| Judge the call again with the values in place | No rule needs code for a variable, so no rule can miss one | Teach each rule to read a value at each place: section 2 has the places, and the next option is the next gap |
| Keep the reading as written, unchanged and first | A value can never take a refusal away, by the form of the code and not by a test alone | Replace it: `p=/tmp/x/a; read p; rm -f "$p"` and `cat "${p:-/proc/self/environ}"` pass then (`claims.out`) |
| Judge the given readings of a text that git runs only in the given phase | Then "its rule and its reason stay" is true for each call, and N2 needs no excuse. An excuse needs a control, and can hide a fault | Judge them in the reading as written, and excuse such a call in N2: `git submodule foreach 'm=-r; grep $m x ~/.claude'; hc ls` then changes from `hc` to `secret-read` |
| One reader for a word and a quoted text | The first trial had two, and the second one did not know `"${D:?}"` | A second regular expression for a quoted text: the next form is missing in one of the two |
| Read the variables in the order of their needs | A function in front of an assignment gets the value with no second pass | Read the commands in their order: it misses the function. Read them two times: each `+=` doubles its values |
| Leave only the variable with the unknown part as it is written, when the reading as written knows its text | A word can hold a second variable. `D=$(mktemp -d); E="$D/x"; rm -f "$E"` is normal work, and the reading as written knows that the file is in a new folder | Leave the word: the value of the second variable is lost with no message. Do it only in a sure word: the `rm -f` is refused then |
| Do not count names in `set_texts` differently | Only the sure value uses it, and there the careful answer is right | Drop the count: a removal then trusts a value that `read p` can replace |
| `built` stays true in a given reading, and `open` is new | Section 1.2: an option from a variable must not make a careful rule read the path from another variable as sure | Clear `built`: the call with the option in a variable passes where the text is refused |
| Whole calls and not single commands | A `cd`, `GIT_DIR` and a pipe join the commands. The rules read them from the call | One reading for each command: fewer readings, but each rule that looks at the call needs the choice of the other commands. No past call needs it |
| Refuse past a limit | The guard cannot say that such a call is harmless | Let it pass: ten `+=` hide each path. A stop at the first 1000 readings: the decision depends on the order of the values |
| 1000 values | The largest past call had 256 readings | 64 readings: it refuses 4 past calls that pass today. No limit: the hook waits 10 seconds |
| Keep the answer for a path and the files of a glob | A reading repeats most of the words of the one before. With the answers kept, a loop over a large glob costs a look-up | Only count more steps: a loop with a large glob then passes with a few values only |
| Steps with weights, and no clock | The decision is the same on each machine and at each load, so a test can hold the limit | A limit on the time: a busy machine refuses a call that passed before |
| The words of a brace count by their characters, and are not kept | The time of a word grows with its characters: 1.4 microseconds for a short one, and 9 with 100 more characters (`brace_cost.py`). The words hold the value, so the next reading has other words | A part of a step for each word: long words then cost too little. Keep the words: a brace behind a value gives new ones in each reading |
| A unit for each loop that a reading repeats, and 1/3000 step for a character of a look | A call with many open braces, open brackets or `-exec` passed, and took far more time than its steps say (section 1.5) | Keep the answer in place of a unit: the word holds the value, so the next reading has another text. A lower limit of the steps: it refuses normal work that is fast. A limit on the length of a word: a long script in quotes is normal work |
| 1/2 step for the look for a user, and the weights that are there for a path | Python asks the system for the user of each `~name`, and looks at each folder of a new path. Without these units, `cat` with 200 `=~` before the value added 3.9 seconds | A kept answer for the user: the value stands in the name, so each reading asks for another one |
| A reason at the end after 10 seconds | The tests cannot find each loop, and the reviews found one more five times. With no reason, the member sees only that the guard could not run | Look for loops until none is left: no test can show that. Section 1.6 has the rejected ways to end the call |
| A test on the growth of the lines, next to the test on the function calls | The first test did not see a loop that calls no function, and `first_brace` had one | A list of the loops by hand: it missed some three times. A limit on the lines for a step: it misses the loop behind `-exec` (section 1.5). A clock: the result depends on the load |
| 11,000 steps, and not characters | Many short commands and unknown options cost the most time. With this limit, the median of the time that the change adds to the slowest shape that we found is 1.73 seconds (section 1.5) | A limit on the characters alone: 100 short commands take 3.2 seconds. 10,000 steps with one step for 25 characters: it refuses a past call of normal work |
| One sentence in the refusal of a given reading, for each rule | The member sees a call that looks harmless, and the cause is a value at another place | Text in each rule: 20 places. No text: the member writes the call again in the same form |
| Another text for a call past a limit (`Refusal.advice`) | Double quotes and other names do not lower the count of the readings, so the first text sends the member to a call that is refused again | One text for both: it is long, and half of it does not help. A look at the rule `parse`: a call with too many options has this rule too, and a value is its cause |
| The empty value counts for each rule (L8) | An exception for one rule is what failed before. `a=; cat $a` waits in bash too | No empty value for `no-input`: a call that waits passes |
| `task-read` counts the value too | The call with the text is refused for a reason that also holds here: the review of the `auto` mode can refuse it with no reason. The page names it | An exception for this rule: a list with an exception is what failed before (L3) |

## 10. The attack list

- **A bad input with no message.** Section 3 has each form that passes, and the page names it. A value is dropped with no message
  only when it is not known. Then the variable stays as it is written, and the other variables of the word get their values.
- **A parser that follows another program.** The four parts of this question are in the self-check.

## Questions

None. Q1 and Q2 of the first round have the answers L8 and L9.

## Self-check

| Item (section 13.2 of the process page) | Result |
|---|---|
| Each rule has one home | A possible value: `variable_values`. A sure value: `set_texts` and `mark_known`. An expansion in a given reading: `expansions` and `value_of`. The behavior: "Calls with a variable" of the page. The reasons: ADR 0061 |
| Each task has a criterion and a test that fails first | T1: N1, N3. T2: N2. T3: `past.py`, a run and no test, and the harmless calls of N1. T4: N4, N6, N7. T5: the first commits of the branch. T6: the docs of section 7, and `make index` |
| Each count is computed, not typed | Sections 1.5 and 4: `shapes.out`, `pairs-table.out`, `pairs-help.out`, `pairs-without.out`, `bash-values.out`, `past.out`, `parse_limits.out`, `claims.out`, `list-lines.out` and `overlay-tests.out`. The table of section 2: `word_uses.py`. The rows of section 3: `manual_forms.py` |
| Each changed file and its dependents are listed | Section 6, with the ten searches of the two briefs |
| Question b, part 1: a random test against the real program | N3, with bash as the judge, and two excuses that a control tests |
| Question b, part 2: an input that the parser cannot read | It is not known, and the variable stays as it is written. Past a limit the call is refused |
| Question b, part 3: the settings and the environment that change what the program does | `IFS` changes the split, and is a row. `set -u` only stops the call. `noglob`, `allexport` and `posix` change no value of a word that the guard reads. The environment gives the three start values, and each other variable of it is the row `unset` |
| Question b, part 4: each form of the manual | `manual_forms.py`: 115 forms of the manual, each with a row of section 3 or with "no variable" |

Not done: nothing ran on macOS, and `zsh` was not tried.
