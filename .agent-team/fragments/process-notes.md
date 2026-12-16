## Process feedback rules

We use agent-team to develop agent-team, so we also improve the way that
the team works. Help with notes about the process, not about the product.

End your own output file with the section `## Process notes`. Your persona
names the file and what to note. Give each note these five parts:

- **Observation:** what happened.
- **Evidence:** a file and line, a quote, or a command and its output.
- **Suggested change:** what would prevent it.
- **Destination:** `project` (how this repository runs its team),
  `core` (the framework that ships), or `unsure`.
- **Lesson:** `` `I-<n>` helped ``, `` `I-<n>` broken `` or `new`: the ID of
  the lesson in `.agent-team/feedback/lessons/` that the note is about, and
  whether its rule helped or was broken, or `new` when no lesson covers the
  note. When the rule was broken more than one time, give the number, as in
  `` `I-<n>` broken 3 ``. With no number it means 1. Search the folder for its
  keywords.

Also note each permission prompt, refused tool and open dialog that
stopped you.

If you have no notes, write "None." Process notes are not findings. Do not
put them in `findings.md`, and they do not stop a merge.
