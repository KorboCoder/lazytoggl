// Runs the real Go Model behind a Tear local host. The Go half is
// internal/ui/tear_bridge_test.go; `npm run build` compiles it to .bin/.
import { host } from "@anomaly/tear/mbt";
import { spawn } from "node:child_process";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";

export type Entry = { id: number; desc: string; span: string; project: number; start: number; running: boolean };
export type Snap = {
  ui: Entry[];
  server: Entry[];
  calls: { id: number; name: string; served: boolean }[];
  pending: number;
  deleting: number;
  paused: number;
  dialog: string;
  loading: boolean;
  status: string;
  rows: number;
  cursor: "none" | "header" | "entry" | "gap";
  viewSize: [number, number];
  size: [number, number];
  clobbered: string[];
  invalid: string[];
  quit: boolean;
  quitting: boolean;
};

export type Act =
  | { op: "keys"; keys: string[] }
  | { op: "serve" | "fail" | "deliver"; call: number }
  | { op: "wait"; secs: number }
  | { op: "resize"; width: number; height: number };

type Reply = { snap?: Snap; error?: string };

// One Go process for the whole run; "open" resets it for each trial.
let ask: ((req: object) => Promise<Snap>) | undefined;
function bridge() {
  if (ask) return ask;
  const child = spawn(fileURLToPath(new URL(".bin/ui.test", import.meta.url)), ["-test.run=^TestTearBridge$", "-test.timeout=0"], {
    env: { ...process.env, LAZYTOGGL_TEAR_BRIDGE: "1", TZ: "UTC" },
    stdio: ["pipe", "pipe", "inherit"],
  });
  child.unref();
  const waiting: ((r: Reply) => void)[] = [];
  createInterface({ input: child.stdout! }).on("line", (l) => waiting.shift()?.(JSON.parse(l)));
  child.on("exit", (code) => waiting.splice(0).forEach((w) => w({ error: `bridge exited ${code}` })));
  return (ask = async (req) => {
    const r = await new Promise<Reply>((done) => {
      waiting.push(done);
      child.stdin!.write(JSON.stringify(req) + "\n");
    });
    if (r.error || !r.snap) throw new Error(r.error ?? "no snapshot");
    return r.snap;
  });
}

export const lazytoggl = (width = 100, height = 30) =>
  host<{ snap: Snap }, Act, string, Snap>({
    open: async () => ({ snap: await bridge()({ op: "open", width, height }) }),
    act: async (app, a) => {
      app.snap = await bridge()(a);
      return app.snap.status;
    },
    observe: (app) => app.snap,
  });

export const byId = (es: Entry[]) => [...es].sort((a, b) => a.id - b.id).map((e) => `${e.id} ${e.desc} ${e.span} p${e.project}`);
