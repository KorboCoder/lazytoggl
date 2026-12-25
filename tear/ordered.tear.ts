// The mildest network: each reply is delivered as soon as Toggl has answered,
// though Toggl may process two requests in either order.
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "ordered",
  maxSteps: 16,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    const answered = s.calls.find((c) => c.served);
    if (answered) return [choice<Act>({ op: "deliver", call: answered.id })];
    // Renames racing other requests are rename.tear.ts's subject.
    if (s.calls.some((c) => c.name === "update")) return s.calls.map((c) => choice<Act>({ op: "serve", call: c.id }));
    return [
      keys(" "),
      keys("r"),
      keys("d"),
      keys("u"),
      keys("G"),
      keys("c", "new", "enter"),
      keys("c", "job", "@", "fresh", "enter", "enter"), // start in a new project
      keys("m", "logged", "enter"),
      ...(s.rows && !s.calls.length ? [keys("e", "ctrl+u", "renamed", "esc", "y")] : []),
      choice<Act>({ op: "wait", secs: 6 }),
      ...s.calls.map((c) => choice<Act>({ op: "serve", call: c.id }, 3)),
      ...s.calls.filter((c) => c.name !== "delete").map((c) => choice<Act>({ op: "fail", call: c.id })),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    assert(new Set(s.ui.map((e) => e.id)).size === s.ui.length, "no-duplicate-entries", byId(s.ui).join(" | "));
    assert(s.ui.filter((e) => e.running).length <= 1, "one-running-timer", byId(s.ui).join(" | "));
    assert(s.ui.every((e, i) => i === 0 || s.ui[i - 1].start >= e.start), "newest-first", s.ui.map((e) => `${e.id} ${e.span}`).join(" | "));
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
