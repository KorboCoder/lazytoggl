// Quitting must not drop a change that Toggl hasn't received yet.
import { assert, choice, test, type Choice } from "@anomaly/tear/mbt";
import { lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "quit",
  maxSteps: 6,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    if (s.quit) return [];
    return [
      keys("d"),
      keys(" "),
      keys("m", "logged", "enter"),
      ...(s.rows ? [keys("e", "ctrl+u", "renamed", "esc", "y")] : []),
      ...(s.quitting ? [] : [keys("q")]),
      ...s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id })),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    const lost = s.calls.filter((c) => !c.served && c.name !== "load").map((c) => c.name);
    assert(!s.quit || lost.length === 0, "quit-keeps-changes", `quit with unsent: ${lost}`);
  },
});
