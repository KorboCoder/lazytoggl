# Proposal

## Why

Toggl treats tag names that differ only in case as different tags: a live `PUT`
with `["lt-check-b", "LT-CHECK-B"]` came back with two `tag_ids` (see
`docs/ARCHITECTURE.md`, "Checked live"). lazytoggl folds them into one. An entry
holding both spellings shows one, and saving that entry sends the folded list, so
Toggl drops the other tag without a word. The app should mirror Toggl 1:1.

## What Changes

- **Both spellings kept.** An entry's tags keep every distinct name exactly as Toggl
  sends it. Only exact duplicates collapse. `Bug` and `bug` are two tags on the row,
  in the edit dialog, in the review, and in the checklist, each checked on its own.
- **Order.** Still A–Z ignoring case; two spellings of one name sort by their exact
  text, so the order is stable.
- **No new near-duplicates.** Typing a name that equals a known tag ignoring case
  still offers that tag, not `+ Create`. lazytoggl never makes a second spelling
  itself; it only keeps the ones Toggl already has.
- **Unchanged:** filtering stays case-insensitive, and every API cost stays the same.
