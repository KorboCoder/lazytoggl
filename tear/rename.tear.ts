// Renaming an entry must change its name only, whatever else is in flight.
import { assert, choice, test, type Choice } from "@anomaly/tear/mbt";
import { lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "rename",
  maxSteps: 8,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    return [
      keys(" "),
      keys("c", "new", "enter"),
      ...(s.rows ? [keys("e", "ctrl+u", "renamed", "esc", "y")] : []),
      ...s.calls.map((c) => choice<Act>({ op: c.served ? "deliver" : "serve", call: c.id }, 2)),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check: (w) => assert(w.snapshots.app.clobbered.length === 0, "rename-keeps-times", w.snapshots.app.clobbered.join(" | ")),
});
