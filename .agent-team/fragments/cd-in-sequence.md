## Change of folder

Trial, register row `I-15`. When you run `cd '<folder>'`, send it as a
tool call of its own. Wait for its result before you send the next
command. Do not send the `cd` and other commands in one batch of parallel
tool calls: they can run before the `cd`, in the old folder. Then send
the check of the folder, for example `git rev-parse --show-toplevel`, as
a tool call of its own, and read its output before you continue.
