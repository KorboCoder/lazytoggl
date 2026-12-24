# Design

## Data

`toggl.NormalizeTags` is the one place a tag set is shaped. It changes from "first
spelling of names equal ignoring case" to "exact duplicates once", keeping trim, blank
dropping, and the A–Z-ignoring-case order with the exact text as tie-break. The client,
the mock, and the dialogs already route every set through it, so the rule changes in
one place.

## Checklist and dropdown

`TagList.chosen` is keyed by the lower-cased name today, so toggling `bug` would also
check `Bug`. It becomes keyed by the exact name. The create option keeps its
case-insensitive test against known and chosen tags, so `+ Create "#bug"` never
appears while `Bug` exists. The dropdown leaves out chosen tags by exact name, so
with `Bug` chosen, `#bug` can still be picked when it is a known tag.

## Rejected

- Merging spellings on save (send both whenever one is present): it would add tags
  the user never chose.
