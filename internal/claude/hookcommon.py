
# The part that each hook shares: a time limit, the mask of a value and the
# refusal log. The constants SESSION and LOG come before it.
import json
import os
import re
import signal
import sys
import time

# The hook stops itself after this many seconds, before the timeout of its
# settings entry, so that the log gets its line. The signal ends python3, so
# the settings command exits 2. The guard refuses the call here instead (too_long).
TIME_LIMIT = 10
signal.signal(signal.SIGALRM, signal.SIG_DFL)
signal.alarm(TIME_LIMIT)

INPUT_LENGTH = 100

# A NAME=value assignment. The value is a run of quoted and unquoted parts. The
# name starts where a run of name characters starts, so that a long run with no
# = is read one time.
ASSIGNMENT = re.compile(
    r"""(?<![A-Za-z0-9_])([A-Za-z0-9_]+)=(?:'[^']*'?|"(?:\\.|[^"\\])*"?|\\.|[^\s;&|()<>'"\\])+""", re.S)


def mask(text):
    return ASSIGNMENT.sub(r"\1=***", text)


def log_refusal(tool, rule, reason, text):
    """Add one line to the refusal log. Return what the reason must add."""
    if not LOG:
        return ""
    line = json.dumps({
        "time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "member": SESSION,
        "tool": tool, "rule": rule, "reason": reason, "input": mask(text)[:INPUT_LENGTH],
    }) + "\n"
    try:
        os.makedirs(os.path.dirname(LOG), exist_ok=True)
        log = os.open(LOG, os.O_WRONLY | os.O_APPEND | os.O_CREAT, 0o600)
        try:
            os.write(log, line.encode())
        finally:
            os.close(log)
    except OSError:
        return " (the refusal log could not be written)"
    return ""


def refuse(tool, rule, reason, text):
    """Print the deny decision of a call and log it. A reason that holds text
    of the call masks it first."""
    reason += log_refusal(tool, rule, reason, text)
    print(json.dumps({"hookSpecificOutput": {
        "hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": reason,
    }}))
