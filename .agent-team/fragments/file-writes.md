## File writes

Trial, register row `I-77`. Write a file with the `Write` or `Edit`
tool. Never write a file with a heredoc or with `sed -i` in a Bash
command. For one change in many places, write a script with `Write`
in your scratchpad, then run it as one Bash command. The script
replaces exact old text, and exits with an error when an old text is
missing. Name the script in your report. A file in a scratch copy of
the repository follows the same rule. The rule covers each file of a
worktree, of the task folder and of a scratch copy of the repository,
and each script that you run. A command may write its own output into a
file of your scratchpad (for example `> out.txt`), and may change that
output file.
