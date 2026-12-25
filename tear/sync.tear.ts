// Replies can be processed and delivered in any order. Whatever the order,
// once everything is answered the list must show what Toggl has: the UI never
// refetches after a change, so nothing else would put it right.
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();

export default test<Act, null, { app: typeof app }>({
  id: "sync",
  maxSteps: 12,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    return [
      choice<Act>({ op: "keys", keys: ["r"] }), // refresh
      choice<Act>({ op: "keys", keys: [" "] }), // pause / resume
      choice<Act>({ op: "keys", keys: ["d"] }),
      choice<Act>({ op: "wait", secs: 6 }), // past the undo grace
      ...s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }, 3)),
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
