// The time fields and the gap shortcuts, one request at a time: nothing saved
// is shorter than a minute, and a logged gap overlaps no entry.
import { assert, choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });
const field = ["0", "1", "2", "3", "5", "9", "w", "l", "ctrl+a", "ctrl+x", "tab", "enter", "enter", "esc", "down", "down", "up"];

export default test<Act, null, { app: typeof app }>({
  id: "times",
  maxSteps: 40,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    if (s.calls.length) return [choice<Act>({ op: s.calls[0].served ? "deliver" : "serve", call: s.calls[0].id })];
    if (s.dialog) return [...field.map((k) => keys(k)), keys("y")];
    return [
      keys("j"), keys("k"), keys("e"), keys("e", "tab", "enter"), keys("m", "tab", "enter"), keys(" "), keys("d"), keys("u"),
      choice<Act>({ op: "keys", keys: ["o", "gap", "enter"] }, 2),
      choice<Act>({ op: "keys", keys: ["O", "gap", "enter"] }, 2),
      ...[6, 45 * 60, 13 * 3600].map((secs) => choice<Act>({ op: "wait", secs })),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    assert(s.invalid.length === 0, "valid-times", s.invalid.join(" | "));
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
