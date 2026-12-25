// No refresh here: only changes racing each other. Failed deletes and
// renames during another request have their own models (delete-fails, rename).
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act, type Snap } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export const answers = (s: Snap): Choice<Act>[] =>
  s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }, 3));

export default test<Act, null, { app: typeof app }>({
  id: "mutations",
  maxSteps: 14,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    return [
      keys(" "), // pause / resume
      keys("d"),
      keys("u"),
      keys("G"), // last entry
      keys("g"),
      keys("c", "new", "enter"), // start
      keys("m", "logged", "enter"), // log the last 30 minutes
      ...(s.rows && !s.calls.length ? [keys("e", "ctrl+u", "renamed", "esc", "y")] : []),
      choice<Act>({ op: "wait", secs: 6 }),
      ...answers(s),
      ...s.calls.filter((c) => !c.served && c.name !== "delete").map((c) => choice<Act>({ op: "fail", call: c.id })),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    assert(new Set(s.ui.map((e) => e.id)).size === s.ui.length, "no-duplicate-entries", byId(s.ui).join(" | "));
    assert(s.ui.filter((e) => e.running).length <= 1, "one-running-timer", byId(s.ui).join(" | "));
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
