import { useEffect, useRef, useState } from "react";
import { runExperiment, type ExperimentInfo, type LabEvent, type Result, type RunHandle } from "./api";

export interface Lane {
  status: "idle" | "running" | "done" | "error";
  logs: LabEvent[];
  result?: Result;
  error?: string;
}

export const idleLane: Lane = { status: "idle", logs: [] };

// useRunner giữ tham số và kết quả của một thí nghiệm, dùng chung cho mọi bước của bài học.
export function useRunner(topic: string, exp: ExperimentInfo) {
  const [values, setValues] = useState<Record<string, number>>(() =>
    Object.fromEntries(exp.params.map((p) => [p.key, p.default])),
  );
  const [lanes, setLanes] = useState<Record<string, Lane>>({});
  const [busy, setBusy] = useState(false);
  const handle = useRef<RunHandle | null>(null);
  const stopped = useRef(false);

  // Rời trang hoặc đổi thí nghiệm thì hủy lần chạy đang dở.
  useEffect(() => () => handle.current?.cancel(), []);

  const patch = (variant: string, fn: (l: Lane) => Lane) =>
    setLanes((prev) => ({ ...prev, [variant]: fn(prev[variant] ?? idleLane) }));

  async function runOne(variant: string) {
    patch(variant, () => ({ status: "running", logs: [] }));
    const h = runExperiment(topic, exp.id, variant, values, (ev) => {
      patch(variant, (l) => {
        switch (ev.type) {
          case "log":
            return { ...l, logs: [...l.logs, ev] };
          case "result":
            return { ...l, result: ev.result, status: "done" };
          case "error":
            return { ...l, error: ev.msg, status: "error" };
          default:
            return { ...l, status: l.status === "running" ? "done" : l.status };
        }
      });
    });
    handle.current = h;
    await h.finished;
    // Bị dừng giữa chừng thì không có sự kiện "done" từ server.
    patch(variant, (l) => (l.status === "running" ? { ...l, status: "error", error: "Đã dừng" } : l));
  }

  async function run(variants: string[]) {
    setBusy(true);
    stopped.current = false;
    try {
      for (const v of variants) {
        if (stopped.current) break;
        await runOne(v);
      }
    } finally {
      setBusy(false);
      handle.current = null;
    }
  }

  const stop = () => {
    stopped.current = true;
    handle.current?.cancel();
  };

  return { values, setValues, lanes, busy, run, stop, clear: () => setLanes({}) };
}

export type Runner = ReturnType<typeof useRunner>;
