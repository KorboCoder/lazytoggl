// Pressing a key again before Toggl answers must not send the same thing twice
// (requests are scarce: 30 an hour, and a second start is a second entry).
import { assert, choice, test, type Choice } from "@anomaly/tear/mbt";
import { lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "double-press",
  maxSteps: 6,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    return [keys(" "), keys("r"), ...s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }))];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const names = w.snapshots.app.calls.map((c) => c.name);
    assert(names.filter((n) => n === "start").length <= 1, "one-start-in-flight", names.join(","));
    assert(names.filter((n) => n === "pause").length <= 1, "one-pause-in-flight", names.join(","));
    assert(names.filter((n) => n === "load").length <= 1, "one-refresh-in-flight", names.join(","));
  },
});
