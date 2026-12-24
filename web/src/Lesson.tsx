import { useEffect, useMemo, useState } from "react";
import type { ExperimentInfo, Variant } from "./api";
import Markdown from "./Markdown";
import { idleLane, useRunner, type Lane, type Runner } from "./runner";

type Step =
  | { kind: "problem"; title: string }
  | { kind: "variant"; title: string; variant: Variant }
  | { kind: "compare"; title: string }
  | { kind: "takeaways"; title: string };

function buildSteps(exp: ExperimentInfo): Step[] {
  const steps: Step[] = [{ kind: "problem", title: "Vấn đề" }];
  let fix = 0;
  for (const v of exp.variants) {
    const title = v.kind === "naive" ? `Có vấn đề: ${v.label}` : `Cách sửa ${++fix}: ${v.label}`;
    steps.push({ kind: "variant", title, variant: v });
  }
  steps.push({ kind: "compare", title: "So sánh" });
  if (exp.lesson?.takeaways) steps.push({ kind: "takeaways", title: "Kết luận" });
  return steps;
}

function fmt(v: number): string {
  // Số lớn thì bỏ phần lẻ cho dễ đọc, số nhỏ (ms) giữ một chữ số thập phân.
  return v.toLocaleString("vi-VN", { maximumFractionDigits: Math.abs(v) >= 1000 ? 0 : 1 });
}

// Bài học theo từng bước: vấn đề, code lỗi, từng cách sửa, so sánh, kết luận.
interface Props {
  topic: string;
  exp: ExperimentInfo;
  initialStep: number;
  next?: { title: string; go: () => void }; // bài học tiếp theo trong chủ đề
}

export default function Lesson({ topic, exp, initialStep, next }: Props) {
  const steps = useMemo(() => buildSteps(exp), [exp]);
  const clamp = (k: number) => Math.min(Math.max(k, 0), steps.length - 1);
  const [i, setI] = useState(() => clamp(initialStep));

  // Đổi URL bằng tay hoặc bấm Back trên trình duyệt thì nhảy theo.
  useEffect(() => setI(clamp(initialStep)), [initialStep]); // eslint-disable-line react-hooks/exhaustive-deps
  const runner = useRunner(topic, exp);
  const step = steps[i];

  // Ghi bước vào URL để tải lại trang vẫn ở đúng chỗ. replaceState không bắn hashchange nên không render lại cả trang.
  useEffect(() => {
    history.replaceState(null, "", `#/topic/${topic}/${exp.id}/${i + 1}`);
    window.scrollTo({ top: 0 });
  }, [topic, exp.id, i]);

  return (
    <section className="lesson">
      <ol className="stepper">
        {steps.map((s, k) => {
          const lane = s.kind === "variant" ? runner.lanes[s.variant.id] : undefined;
          const mark = lane?.result ? (lane.result.ok ? "ok" : "bad") : "";
          const tone = s.kind === "variant" ? `kind-${s.variant.kind}` : "";
          return (
            <li key={k} className={`${k === i ? "current" : ""} ${k < i ? "past" : ""} ${tone}`}>
              <button onClick={() => setI(k)}>
                <span className={`num ${mark}`}>{mark === "ok" ? "✓" : mark === "bad" ? "✗" : k + 1}</span>
                <span className="label">{s.title}</span>
              </button>
            </li>
          );
        })}
      </ol>

      {/* key theo bước: nếu không, Timeline của bước trước được dùng lại và giữ nhịp đang xem, vượt quá timeline mới thì crash. */}
      <div className="step-body" key={i}>
        <div className="step-kicker">
          Bước {i + 1}/{steps.length}
        </div>
        <h2>{step.title}</h2>

        {step.kind === "problem" && <ProblemStep exp={exp} />}
        {step.kind === "variant" && <VariantStep exp={exp} v={step.variant} runner={runner} />}
        {step.kind === "compare" && <CompareStep exp={exp} runner={runner} />}
        {step.kind === "takeaways" && <Markdown text={exp.lesson?.takeaways} />}
      </div>

      <div className="step-nav">
        <button disabled={i === 0} onClick={() => setI(i - 1)}>
          ← {i > 0 ? steps[i - 1].title : "Trước"}
        </button>
        {i < steps.length - 1 ? (
          <button className="primary" onClick={() => setI(i + 1)}>
            Tiếp: {steps[i + 1].title} →
          </button>
        ) : (
          next && (
            <button className="primary" onClick={next.go}>
              Bài tiếp: {next.title} →
            </button>
          )
        )}
      </div>
    </section>
  );
}

function ProblemStep({ exp }: { exp: ExperimentInfo }) {
  return (
    <>
      <Markdown text={exp.lesson?.problem || exp.description} />
      {exp.lesson?.invariant && (
        <div className="callout">
          <div className="callout-title">Điều phải luôn đúng</div>
          <Markdown text={exp.lesson.invariant} />
        </div>
      )}
      <p className="muted">
        Tiếp theo: xem cách làm có vấn đề, chạy thử để thấy nó sai hoặc chậm ở đâu, rồi xem lần lượt{" "}
        {exp.variants.filter((v) => v.kind === "solution").length} cách sửa.
      </p>
    </>
  );
}

function VariantStep({ exp, v, runner }: { exp: ExperimentInfo; v: Variant; runner: Runner }) {
  const lane = runner.lanes[v.id] ?? idleLane;
  return (
    <>
      <div className={`tag kind-${v.kind}`}>{v.kind === "naive" ? "Cách làm có vấn đề" : "Cách sửa"}</div>
      {v.explain ? <Markdown text={v.explain} /> : <p>{v.help || exp.description}</p>}

      <div className="run-box">
        <div className="run-head">
          <strong>Chạy thử</strong>
          <button className="primary" disabled={runner.busy || !exp.available} onClick={() => runner.run([v.id])}>
            {lane.status === "running" ? "Đang chạy..." : lane.result ? "▶ Chạy lại" : "▶ Chạy"}
          </button>
          <Params exp={exp} runner={runner} />
        </div>
        {!exp.available && <div className="banner">{exp.unavailable}</div>}
        <RunResult lane={lane} />
      </div>
    </>
  );
}

function Params({ exp, runner }: { exp: ExperimentInfo; runner: Runner }) {
  if (exp.params.length === 0) return null;
  const summary = exp.params.map((p) => `${p.label.toLowerCase()} ${runner.values[p.key]}`).join(" · ");
  return (
    <details className="params-box">
      <summary>Tham số: {summary}</summary>
      <div className="params">
        {exp.params.map((p) => (
          <label key={p.key}>
            <span>{p.label}</span>
            <input
              type="number"
              min={p.min}
              max={p.max}
              value={runner.values[p.key]}
              disabled={runner.busy}
              onChange={(e) => runner.setValues((x) => ({ ...x, [p.key]: Number(e.target.value) }))}
            />
            {p.help && <small>{p.help}</small>}
          </label>
        ))}
      </div>
    </details>
  );
}

function RunResult({ lane }: { lane: Lane }) {
  if (lane.status === "idle") return <p className="muted small">Chưa chạy.</p>;
  return (
    <>
      {lane.result && (
        <>
          <div className={`verdict ${lane.result.ok ? "ok" : "bad"}`}>
            {lane.result.ok ? "✓ " : "✗ "}
            {lane.result.summary}
          </div>
          <div className="tiles">
            {lane.result.metrics.map((m) => (
              <div key={m.key} className={`tile ${m.bad ? "bad" : ""}`}>
                <div className="tile-label">{m.label}</div>
                <div className="tile-value">
                  {fmt(m.value)}
                  {m.unit && <span className="unit"> {m.unit}</span>}
                </div>
              </div>
            ))}
          </div>
        </>
      )}
      {lane.error && <div className="verdict bad">Lỗi: {lane.error}</div>}
      {lane.logs.length > 0 && (
        <details className="log-box" open={lane.status === "running"}>
          <summary>Nhật ký chạy ({lane.logs.length} dòng)</summary>
          <pre className="log">
            {lane.logs.map((ev, k) => (
              <div key={k} className={ev.level === "warn" ? "warn" : ""}>
                <span className="t">{ev.atMs.toFixed(1).padStart(8)} ms</span> {ev.msg}
              </div>
            ))}
          </pre>
        </details>
      )}
    </>
  );
}

function CompareStep({ exp, runner }: { exp: ExperimentInfo; runner: Runner }) {
  const metricKeys = useMemo(() => {
    const seen = new Map<string, string>();
    for (const l of Object.values(runner.lanes))
      for (const m of l.result?.metrics ?? []) if (!seen.has(m.key)) seen.set(m.key, m.label);
    return [...seen.entries()];
  }, [runner.lanes]);

  return (
    <>
      <Markdown text={exp.lesson?.compare} />
      <div className="run-box">
        <div className="run-head">
          <button
            className="primary"
            disabled={runner.busy || !exp.available}
            onClick={() => runner.run(exp.variants.map((v) => v.id))}
          >
            ▶ Chạy tất cả ({exp.variants.length} cách)
          </button>
          {runner.busy && <button onClick={runner.stop}>■ Dừng</button>}
          <button disabled={runner.busy} onClick={runner.clear}>
            Xóa kết quả
          </button>
          <Params exp={exp} runner={runner} />
        </div>
        {!exp.available && <div className="banner">{exp.unavailable}</div>}
        <div className="table-wrap">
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
              const l = runner.lanes[v.id];
              const r = l?.result;
              return (
                <tr key={v.id}>
                  <td>
                    <span className={`dot kind-${v.kind}`} /> {v.label}
                  </td>
                  {r ? (
                    <>
                      <td className={r.ok ? "ok" : "bad"}>{r.ok ? "✓ đúng" : "✗ sai"}</td>
                      {metricKeys.map(([k]) => {
                        const m = r.metrics.find((x) => x.key === k);
                        return (
                          <td key={k} className={m?.bad ? "bad" : ""}>
                            {m ? `${fmt(m.value)}${m.unit ? " " + m.unit : ""}` : "–"}
                          </td>
                        );
                      })}
                    </>
                  ) : (
                    <td className="muted" colSpan={metricKeys.length + 1}>
                      {l?.status === "running" ? "Đang chạy..." : l?.error ? `Lỗi: ${l.error}` : "chưa chạy"}
                    </td>
                  )}
                </tr>
              );
            })}
          </tbody>
        </table>
        </div>
      </div>
    </>
  );
}
