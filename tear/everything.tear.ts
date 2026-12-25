// Every action and every timing at once: any request may be answered late,
// refused, or overtaken by another. The other models each isolate one risk.
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "everything",
  maxSteps: 20,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    return [
      keys(" "),
      keys("r"),
      keys("d"),
      keys("u"),
      keys("g"),
      keys("G"),
      keys("tab"),
      keys("c", "new", "enter"),
      keys("c", "job", " ", "@", "fresh", "enter", "enter"), // in a new project
      keys("m", "logged", "enter"),
      ...(s.rows ? [keys("e", "ctrl+u", "renamed", "esc", "y")] : []),
      choice<Act>({ op: "wait", secs: 1 }),
      choice<Act>({ op: "wait", secs: 6 }),
      ...s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }, 6)),
      ...s.calls.filter((c) => !c.served).map((c) => choice<Act>({ op: "fail", call: c.id }, 2)),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    if (s.dialog) return; // "e" with nothing to edit leaves the keys to others
    assert(s.calls.filter((c) => c.name !== "load").length <= 1, "one-change-in-flight", s.calls.map((c) => c.name).join());
    assert(s.calls.filter((c) => c.name === "load").length <= 1, "one-refresh-in-flight", s.calls.map((c) => c.name).join());
    assert(new Set(s.ui.map((e) => e.id)).size === s.ui.length, "no-duplicate-entries", byId(s.ui).join(" | "));
    assert(s.ui.filter((e) => e.running).length <= 1, "one-running-timer", byId(s.ui).join(" | "));
    assert(s.clobbered.length === 0, "rename-keeps-times", s.clobbered.join(" | "));
    assert(s.ui.every((e, i) => i === 0 || s.ui[i - 1].start >= e.start), "newest-first", byId(s.ui).join(" | "));
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
