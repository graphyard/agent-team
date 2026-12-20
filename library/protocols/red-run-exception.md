---
roles:
  lead: {}
  developer: {needs: [lead]}
  reviewer: {needs: [lead]}
---
# Exception of the red run rule

## lead

### Changes that no test can run

The report of a member that changes files names each change that takes the
exception "no test can run" of the red run rule, with its runs or its reason.
When you read that report, approve or refuse each one, before you give the work
to another member or report the result to the user. Refuse one for which a test
can fail on the old code, also a test that is hard to write: write a round file
that asks for the test.
Write each approval in `log.md`. When a member reviews the work, name each
approval, with the report that shows it, in the brief of the review or the
verdict, under `REQUIREMENT SOURCES`. You can approve one before the work, under
`LEAD RULINGS` of the brief of the member that changes files. Name it for the
reviewer in the same way.

## developer

The red run rule asks for the approval of the lead for some changes. Name each
such change in the field `OPEN` of your report, with its runs or its reason,
also when the lead approved it before the work.

## reviewer

Your brief lists each approval of the lead. A change that needs one by the red
run rule, and that your brief does not list, has none.
