

# The SendMessage hook. It allows a message only to a name of RECIPIENTS, and
# denies each other call with REASON. It always prints one decision.
def uds_address(value):
    return isinstance(value, str) and value.lstrip().lower().startswith("uds:")


def refusal(tool_input):
    """Return None to allow the call, else the reason to deny it."""
    try:
        if uds_address(tool_input.get("to")) or uds_address(tool_input.get("recipient")):
            return REPLY_BY_NAME + " " + REASON
        if tool_input["type"] == "message" and tool_input["recipient_kind"] == "name":
            to, recipient = tool_input["to"], tool_input["recipient"]
            if to == recipient and to in RECIPIENTS:
                return None
    except Exception:
        pass
    return REASON


def main():
    tool_input = {}
    try:
        tool_input = json.load(sys.stdin)["tool_input"]
    except Exception:
        pass
    reason = refusal(tool_input)
    if reason is None:
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "allow"}}))
        return
    to = tool_input.get("to") if isinstance(tool_input, dict) else None
    refuse("SendMessage", "recipient", reason, to if isinstance(to, str) else "")


main()
