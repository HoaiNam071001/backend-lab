import { useEffect, useState } from "react";

// Hoạt hình từng nhịp: các goroutine (cột) làm gì, bộ nhớ dùng chung đổi ra sao.
// Viết trong markdown bài học bằng khối ```timeline { JSON } ```.

type Kind = "read" | "write" | "lock" | "unlock" | "wait" | "fail" | "ok" | "retry" | "send" | "info";
type Mem = Record<string, string | number>;

export interface TimelineSpec {
  title?: string;
  lanes: string[];
  mem?: Mem;
  steps: { lane: number; kind?: Kind; text: string; note?: string; set?: Mem }[];
  end?: { ok: boolean; text: string };
}

const kindLabel: Record<Kind, string> = {
  read: "đọc",
  write: "ghi",
  lock: "khóa",
  unlock: "mở khóa",
  wait: "chờ",
  fail: "thất bại",
  ok: "thành công",
  retry: "thử lại",
  send: "gửi",
  info: "",
};

export default function Timeline({ spec }: { spec: TimelineSpec }) {
  const [cur, setCur] = useState(-1); // -1: chưa bắt đầu
  const [playing, setPlaying] = useState(false);
  const last = spec.steps.length - 1;

  useEffect(() => {
    if (!playing) return;
    if (cur >= last) {
      setPlaying(false);
      return;
    }
    const t = setTimeout(() => setCur((c) => c + 1), cur < 0 ? 200 : 1500);
    return () => clearTimeout(t);
  }, [playing, cur, last]);

  // Bộ nhớ sau nhịp cur, và các ô vừa đổi ở nhịp đó.
  const mem: Mem = { ...(spec.mem ?? {}) };
  for (let k = 0; k <= cur; k++) Object.assign(mem, spec.steps[k].set ?? {});
  const changed = new Set(cur >= 0 ? Object.keys(spec.steps[cur].set ?? {}) : []);

  const play = () => {
    if (cur >= last) setCur(-1);
    setPlaying(true);
  };
  const go = (k: number) => {
    setPlaying(false);
    setCur(Math.max(-1, Math.min(last, k)));
  };
  const step = cur >= 0 ? spec.steps[cur] : undefined;
  const cols = { gridTemplateColumns: `repeat(${spec.lanes.length}, minmax(0, 1fr))` };

  return (
    <figure className="tl">
      <div className="tl-head">
        {spec.title && <figcaption>{spec.title}</figcaption>}
        <div className="tl-controls">
          <button onClick={() => go(-1)} title="Về đầu" aria-label="Về đầu">
            ⏮
          </button>
          <button onClick={() => go(cur - 1)} disabled={cur < 0} aria-label="Lùi một nhịp">
            ◀
          </button>
          {playing ? (
            <button className="primary" onClick={() => setPlaying(false)}>
              ⏸ Dừng
            </button>
          ) : (
            <button className="primary" onClick={play}>
              ▶ {cur < 0 ? "Xem" : cur >= last ? "Xem lại" : "Chạy tiếp"}
            </button>
          )}
          <button onClick={() => go(cur + 1)} disabled={cur >= last} aria-label="Tới một nhịp">
            ▶|
          </button>
          <span className="tl-count">
            {Math.max(0, cur + 1)}/{spec.steps.length}
          </span>
        </div>
      </div>

      <div className="tl-mem">
        <span className="tl-mem-label">Bộ nhớ dùng chung</span>
        {Object.entries(mem).map(([k, v]) => (
          <span key={`${k}-${cur}`} className={`tl-var ${changed.has(k) ? "flash" : ""}`}>
            <span className="k">{k}</span>
            <span className="v">{String(v)}</span>
          </span>
        ))}
      </div>

      <div className="tl-grid" style={cols}>
        {spec.lanes.map((l, i) => (
          <div key={i} className={`tl-lane ${step?.lane === i ? "active" : ""}`}>
            {l}
          </div>
        ))}
      </div>
      <div className="tl-rows">
        {spec.steps.map((s, k) => (
          <div key={k} className={`tl-grid tl-row ${k > cur ? "hidden" : ""} ${k === cur ? "current" : ""}`} style={cols}>
            {spec.lanes.map((_, i) => (
              <div key={i} className="tl-cell">
                {s.lane === i && (
                  <span className={`tl-act k-${s.kind ?? "info"}`} title={s.kind ? kindLabel[s.kind] : undefined}>
                    {s.text}
                  </span>
                )}
              </div>
            ))}
          </div>
        ))}
      </div>

      <div className="tl-note">
        {cur < 0 ? (
          <span className="muted">Bấm ▶ Xem để chạy từng nhịp, hoặc ▶| để đi từng bước một.</span>
        ) : (
          (step?.note ?? <span className="muted">{step?.text}</span>)
        )}
      </div>
      {cur >= last && spec.end && (
        <div className={`tl-end ${spec.end.ok ? "ok" : "bad"}`}>
          {spec.end.ok ? "✓ " : "✗ "}
          {spec.end.text}
        </div>
      )}
    </figure>
  );
}
