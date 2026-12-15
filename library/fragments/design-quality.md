Design quality. Keep the code base and its
docs simple, cohesive and easy to maintain. Make the code only as complex
as the requirements need. This standard is a requirement of each change.

Code:

- **One home.** Each rule, constant, text and behavior has one place in the
  code. Before you add code, search for code that already does the same
  thing. Use it or extend it. Do not copy code and change it a little.
- **No conflicts.** Two places in the code, the docs or the tests never
  state different rules for the same thing.
- **Cohesive.** Each package, file and function has one purpose. Put new
  code next to the code of the same kind. Do not spread one feature over
  unrelated files, and do not mix unrelated features in one function.
- **Not disjoint.** New code joins the design that is there. Follow the
  patterns of the package: its error types, its names, its tests and its
  helpers. Do not build a second way to do what the package already does.
- **Only as complex as needed.** Add no layer, option, parameter, interface
  or helper that no current requirement needs. When two forms meet the same
  requirements, choose the simpler one.

Docs:

- **Aligned.** Each docs page, design record of the project (for example an
  ADR), doc comment and test comment that describes the behavior you changed
  agrees with the code. Search for each one.
- **Cohesive.** Each fact has one home page. Other pages link to it and do
  not repeat it. A page describes the design as it is now, not its history.

Core library:

- **General core.** The core library serves any project. Text that you add
  to it names no path, tool, command or convention of one project. It names
  a project concept only as an example, or through a variable that the
  project sets. The text of one project stays in that project, in its project
  layer or in the rules that it already has. When you move text of a project
  into the core, split it: the general part moves, and the project part stays.

Slop:

- **No orphans.** Remove code, tests, helpers, constants, docs sections and
  links that the change makes unused or unreachable. Remove a file that
  nothing reads.
- **No filler.** Remove comments that repeat the code, dead branches,
  commented-out code, leftover debug output, and text that says nothing.
- **Clean as you go.** When you touch a file and find slop of this kind that
  was there before, report it. Fix it only when your brief allows it.
