// A delete Toggl refuses brings the entry back. It must come back as Toggl
// has it, including changes that were answered while the delete was in flight.
import { choice, expect, test, type Choice } from "@anomaly/tear/mbt";
import { byId, lazytoggl, type Act } from "./bridge";

const app = lazytoggl();
const keys = (...k: string[]) => choice<Act>({ op: "keys", keys: k });

export default test<Act, null, { app: typeof app }>({
  id: "delete-fails",
  maxSteps: 10,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    // Replies arrive in the order Toggl answered; the other order is sync's.
    const answered = s.calls.find((c) => c.served);
    if (answered) return [choice<Act>({ op: "deliver", call: answered.id })];
    return [
      keys(" "),
      keys("d"),
      keys("c", "new", "enter"),
      choice<Act>({ op: "wait", secs: 6 }),
      ...s.calls.map((c) => choice<Act>({ op: c.name === "delete" ? "fail" : "serve", call: c.id }, 3)),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    if (s.calls.length === 0 && s.pending === 0) expect(byId(s.ui), "ui-matches-toggl").toEqual(byId(s.server));
  },
});
