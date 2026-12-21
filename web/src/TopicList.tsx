import { useEffect, useMemo, useState } from "react";
import { fetchTopics, type TopicSummary } from "./api";

const statusLabel: Record<string, string> = { todo: "Chưa làm", doing: "Đang làm", done: "Xong" };

export default function TopicList() {
  const [topics, setTopics] = useState<TopicSummary[] | null>(null);
  const [error, setError] = useState("");
  const [onlyRunnable, setOnlyRunnable] = useState(false);

  useEffect(() => {
    fetchTopics().then(setTopics).catch((e: Error) => setError(e.message));
  }, []);

  const groups = useMemo(() => {
    const out: { key: string; title: string; items: TopicSummary[] }[] = [];
    for (const t of topics ?? []) {
      if (onlyRunnable && t.experiments === 0) continue;
      let g = out.find((x) => x.key === t.group);
      if (!g) {
        g = { key: t.group, title: t.groupTitle, items: [] };
        out.push(g);
      }
      g.items.push(t);
    }
    return out;
  }, [topics, onlyRunnable]);

  if (error) return <p className="error">Không tải được danh sách: {error}</p>;
  if (!topics) return <p className="muted">Đang tải...</p>;

  const done = topics.filter((t) => t.status === "done").length;
  const runnable = topics.filter((t) => t.experiments > 0).length;

  return (
    <div className="page">
      <div className="list-head">
        <h1>Chủ đề</h1>
        <p className="muted">
          {done}/{topics.length} xong · {runnable} có thí nghiệm chạy được trên giao diện
        </p>
        <label className="check">
          <input type="checkbox" checked={onlyRunnable} onChange={(e) => setOnlyRunnable(e.target.checked)} />
          Chỉ hiện chủ đề có thí nghiệm
        </label>
      </div>
      {groups.map((g) => (
        <section key={g.key} className="group">
          <h2>{g.title}</h2>
          <div className="cards">
            {g.items.map((t) => (
              <a key={t.id} className={`card ${t.experiments > 0 ? "card-live" : ""}`} href={`#/topic/${t.id}`}>
                <div className="card-top">
                  <span className="card-id">{t.id}</span>
                  <span className={`badge level-${t.level}`}>{t.level}</span>
                  <span className={`badge status-${t.status}`}>{statusLabel[t.status] ?? t.status}</span>
                </div>
                <div className="card-title">{t.title}</div>
                <div className="card-goal">{t.goal}</div>
                {(t.experiments > 0 || t.cases > 0) && (
                  <div className="card-run">
                    {t.experiments > 0 && <span>▶ {t.experiments} thí nghiệm</span>}
                    {t.cases > 0 && <span className="card-case">⚑ {t.cases} sự cố thật</span>}
                  </div>
                )}
              </a>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
