**Recorded reasons.** Each design choice of a change has a recorded reason. A
change that adds, changes, moves or removes one of these is a design choice: a
folder or a file that the program or a member reads or writes; a setting, a
flag, a field, a format, a default or a limit; a dependency; a permission or a
boundary; a rule for members. A change of a file means its name, its place or its
form, not each edit of its content. So is each case where another reasonable way
was rejected. These are no design choice: private code names, tests, and the use
of a pattern whose reason is recorded. A bug fix is no design choice only when it
adds, changes, moves or removes none of the things of that list.

The reason says what problem the choice solves, or what fails with the obvious
other way. "The user chose it" alone is no reason. If you do not know the
reason, ask for it in your report, with the place `open` until you have it. Do
not invent one. When the user was asked and gave no reason, the record says so,
with the date.

The reason stands in a design record (for example an ADR) or a design page, and
the page that describes the thing links to it. In a project with neither, it
stands in the text that describes the thing, for example a README or a comment.
In a round that writes only a plan, it stands in the plan.
