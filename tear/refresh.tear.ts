// A refresh that is never stale: Toggl answers it only once it has processed
// every change sent before it. Its reply may still overtake theirs.
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "refresh",
  maxSteps: 12,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    const loading = s.calls.some((c) => c.name === "load");
    const unserved = s.calls.some((c) => !c.served && c.name !== "load");
    return [
      ...(loading ? [] : [keys("r"), keys(" "), keys("d"), keys("u"), keys("c", "new", "enter"), keys("m", "logged", "enter")]),
      choice<Act>({ op: "wait", secs: loading ? 1 : 6 }),
      ...s.calls
        .filter((c) => c.served || c.name !== "load" || !unserved)
        .map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }, 3)),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    assert(new Set(s.ui.map((e) => e.id)).size === s.ui.length, "no-duplicate-entries", byId(s.ui).join(" | "));
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
