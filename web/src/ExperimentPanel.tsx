import { useEffect, useMemo, useRef, useState } from "react";
import { runExperiment, type ExperimentInfo, type LabEvent, type Result, type RunHandle } from "./api";

interface Lane {
  status: "idle" | "running" | "done" | "error";
  logs: LabEvent[];
  result?: Result;
  error?: string;
}

const idle: Lane = { status: "idle", logs: [] };

function fmt(v: number): string {
  if (Number.isInteger(v)) return v.toLocaleString("en-US");
  return v.toLocaleString("en-US", { maximumFractionDigits: 1 });
}

export default function ExperimentPanel({ topic, exp }: { topic: string; exp: ExperimentInfo }) {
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
    setLanes((prev) => ({ ...prev, [variant]: fn(prev[variant] ?? idle) }));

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
  const disabled = busy || !exp.available;

  const metricKeys = useMemo(() => {
    const seen = new Map<string, string>();
    for (const l of Object.values(lanes)) for (const m of l.result?.metrics ?? []) if (!seen.has(m.key)) seen.set(m.key, m.label);
    return [...seen.entries()];
  }, [lanes]);
  const hasResults = Object.values(lanes).some((l) => l.result);

  return (
    <section className="exp">
      <h2>{exp.title}</h2>
      <p>{exp.description}</p>
      {!exp.available && <div className="banner">{exp.unavailable}</div>}

      <div className="params">
        {exp.params.map((p) => (
          <label key={p.key} title={p.help}>
            <span>{p.label}</span>
            <input
              type="number"
              min={p.min}
              max={p.max}
              value={values[p.key]}
              disabled={busy}
              onChange={(e) => setValues((v) => ({ ...v, [p.key]: Number(e.target.value) }))}
            />
            {p.help && <small>{p.help}</small>}
          </label>
        ))}
        <div className="actions">
          <button className="primary" disabled={disabled} onClick={() => run(exp.variants.map((v) => v.id))}>
            ▶ Chạy tất cả, lần lượt
          </button>
          {busy && <button onClick={stop}>■ Dừng</button>}
          <button disabled={busy} onClick={() => setLanes({})}>
            Xóa kết quả
          </button>
        </div>
      </div>

      {hasResults && (
        <table className="compare">
          <thead>
            <tr>
              <th>Cách làm</th>
              <th>Đúng?</th>
              {metricKeys.map(([k, label]) => (
                <th key={k}>{label}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {exp.variants.map((v) => {
              const r = lanes[v.id]?.result;
              if (!r) return null;
              return (
                <tr key={v.id}>
                  <td>
                    <span className={`dot kind-${v.kind}`} /> {v.label}
                  </td>
                  <td className={r.ok ? "ok" : "bad"}>{r.ok ? "✓ đúng" : "✗ sai"}</td>
                  {metricKeys.map(([k]) => {
                    const m = r.metrics.find((x) => x.key === k);
                    return (
                      <td key={k} className={m?.bad ? "bad" : ""}>
                        {m ? `${fmt(m.value)}${m.unit ? " " + m.unit : ""}` : "–"}
                      </td>
                    );
                  })}
                </tr>
              );
            })}
          </tbody>
        </table>
      )}

      <div className="lanes">
        {exp.variants.map((v) => {
          const l = lanes[v.id] ?? idle;
          return (
            <div key={v.id} className={`lane kind-${v.kind} lane-${l.status}`}>
              <div className="lane-head">
                <span className={`badge kind-${v.kind}`}>{v.kind === "naive" ? "Có vấn đề" : "Cách sửa"}</span>
                <strong>{v.label}</strong>
              </div>
              {v.help && <div className="muted small">{v.help}</div>}
              <button disabled={disabled} onClick={() => run([v.id])}>
                {l.status === "running" ? "Đang chạy..." : "▶ Chạy riêng cách này"}
              </button>
              {l.result && (
                <div className={`verdict ${l.result.ok ? "ok" : "bad"}`}>{l.result.summary}</div>
              )}
              {l.error && <div className="verdict bad">Lỗi: {l.error}</div>}
              {l.logs.length > 0 && (
                <pre className="log">
                  {l.logs.map((ev, i) => (
                    <div key={i} className={ev.level === "warn" ? "warn" : ""}>
                      <span className="t">{ev.atMs.toFixed(1).padStart(8)} ms</span> {ev.msg}
                    </div>
                  ))}
                </pre>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
