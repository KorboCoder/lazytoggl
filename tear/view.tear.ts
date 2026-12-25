// Whatever is on screen fits the terminal, and the cursor is on something
// selectable. Every request is answered at once, so only the UI is at work.
import { assert, choice, test, type Choice } from "@anomaly/tear/mbt";
import { lazytoggl, type Act } from "./bridge";

const app = lazytoggl(80, 24);
const press = ["j", "k", "g", "G", "]", "[", "ctrl+d", "tab", " ", "d", "u", "r", "o", "O", "c", "m", "e", "enter", "esc", "/", "?", "x", "@", "#", "ctrl+a", "down", "up", "y"];

export default test<Act, null, { app: typeof app }>({
  id: "view",
  maxSteps: 25,
  hosts: { app },
  choices(w): Choice<Act>[] {
    const s = w.snapshots.app;
    if (s.calls.length) return [choice<Act>({ op: s.calls[0].served ? "deliver" : "serve", call: s.calls[0].id })];
    return [
      ...press.map((k) => choice<Act>({ op: "keys", keys: [k] })),
      choice<Act>({ op: "wait", secs: 6 }),
      choice<Act>({ op: "wait", secs: 3600 }),
      ...[[60, 15], [80, 24], [100, 30], [160, 40]].map(([width, height]) => choice<Act>({ op: "resize", width, height })),
    ];
  },
  act: (w, a) => w.hosts.app.send(a),
  check(w) {
    const s = w.snapshots.app;
    assert(s.viewSize[0] <= s.size[0], "fits-width", `${s.viewSize} in ${s.size}, dialog ${s.dialog}`);
    assert(s.viewSize[1] <= s.size[1], "fits-height", `${s.viewSize} in ${s.size}, dialog ${s.dialog}`);
    if (s.rows) assert(s.cursor === "entry" || s.cursor === "gap", "cursor-selectable", s.cursor);
  },
});
