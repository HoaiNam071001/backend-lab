import { useEffect, useMemo, useState } from "react";
import { fetchTopics, type TopicSummary } from "./api";
import { usePins } from "./pins";

const statusLabel: Record<string, string> = { todo: "Chưa làm", doing: "Đang học", done: "Xong" };
type SortMode = "priority" | "group";
const SORT_KEY = "backend-lab:sort";

interface Section {
  key: string;
  title: string;
  hint?: string;
  items: TopicSummary[];
}

export default function TopicList() {
  const [topics, setTopics] = useState<TopicSummary[] | null>(null);
  const [error, setError] = useState("");
  const [onlyRunnable, setOnlyRunnable] = useState(false);
  const [sort, setSort] = useState<SortMode>(() => (localStorage.getItem(SORT_KEY) === "group" ? "group" : "priority"));
  const pins = usePins();

  useEffect(() => {
    fetchTopics().then(setTopics).catch((e: Error) => setError(e.message));
  }, []);
  useEffect(() => localStorage.setItem(SORT_KEY, sort), [sort]);

  const sections = useMemo(() => {
    const list = (topics ?? []).filter((t) => !onlyRunnable || t.experiments > 0);
    const byGroup = (items: TopicSummary[]) => {
      const out: Section[] = [];
      for (const t of items) {
        let g = out.find((x) => x.key === t.group);
        if (!g) out.push((g = { key: t.group, title: t.groupTitle, items: [] }));
        g.items.push(t);
      }
      return out;
    };
    if (sort === "group") return byGroup(list);

    // Ưu tiên: đã ghim, đang học, đã xong, rồi các chủ đề chưa làm theo nhóm.
    const pinned = list
      .filter((t) => pins.has(t.id))
      .sort((a, b) => Number(b.status === "doing") - Number(a.status === "doing") || pins.list.indexOf(a.id) - pins.list.indexOf(b.id));
    const doing = list.filter((t) => t.status === "doing" && !pins.has(t.id));
    const done = list.filter((t) => t.status === "done" && !pins.has(t.id));
    const rest = list.filter((t) => !pins.has(t.id) && t.status !== "doing" && t.status !== "done");
    const out: Section[] = [];
    if (pinned.length) out.push({ key: "pinned", title: "📌 Đã ghim", items: pinned });
    if (doing.length) out.push({ key: "doing", title: "Đang học", hint: "đổi status: doing trong README của chủ đề", items: doing });
    if (done.length) out.push({ key: "done", title: "✓ Đã xong", items: done });
    return [...out, ...byGroup(rest)];
  }, [topics, onlyRunnable, sort, pins.list]); // eslint-disable-line react-hooks/exhaustive-deps

  if (error) return <p className="error page">Không tải được danh sách: {error}</p>;
  if (!topics) return <p className="muted page">Đang tải...</p>;

  const done = topics.filter((t) => t.status === "done").length;
  const doingN = topics.filter((t) => t.status === "doing").length;
  const pct = Math.round((100 * done) / Math.max(1, topics.length));

  return (
    <div className="page">
      <div className="list-head">
        <div>
          <h1>Chủ đề</h1>
          <div className="progress" title={`${pct}%`}>
            <div className="progress-bar" style={{ width: `${pct}%` }} />
          </div>
          <p className="muted small">
            {done}/{topics.length} xong · {doingN} đang học · {pins.list.length} đã ghim
          </p>
        </div>
        <div className="list-tools">
          <div className="seg seg-sm" role="group" aria-label="Sắp xếp">
            <button className={sort === "priority" ? "active" : ""} onClick={() => setSort("priority")}>
              Ghim, đang học, đã xong trước
            </button>
            <button className={sort === "group" ? "active" : ""} onClick={() => setSort("group")}>
              Theo nhóm
            </button>
          </div>
          <label className="check">
            <input type="checkbox" checked={onlyRunnable} onChange={(e) => setOnlyRunnable(e.target.checked)} />
            Chỉ chủ đề có bài học
          </label>
        </div>
      </div>

      {sections.map((s) => (
        <section key={s.key} className={`group group-${s.key}`}>
          <h2>
            {s.title} <span className="group-count">{s.items.length}</span>
            {s.hint && <span className="group-hint">{s.hint}</span>}
          </h2>
          <div className="cards">
            {s.items.map((t) => (
              <TopicCard key={t.id} t={t} pinned={pins.has(t.id)} onPin={() => pins.toggle(t.id)} />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}

function TopicCard({ t, pinned, onPin }: { t: TopicSummary; pinned: boolean; onPin: () => void }) {
  return (
    <a className={`card status-card-${t.status} ${pinned ? "card-pinned" : ""}`} href={`#/topic/${t.id}`}>
      <div className="card-top">
        <span className="card-id">{t.id}</span>
        <span className={`badge level-${t.level}`}>{t.level}</span>
        <span className={`badge status-${t.status}`}>{statusLabel[t.status] ?? t.status}</span>
        <button
          className={`pin ${pinned ? "on" : ""}`}
          title={pinned ? "Bỏ ghim" : "Ghim lên đầu"}
          aria-label={pinned ? "Bỏ ghim" : "Ghim"}
          onClick={(e) => {
            e.preventDefault(); // nút nằm trong thẻ <a>, không cho mở chủ đề
            e.stopPropagation();
            onPin();
          }}
        >
          📌
        </button>
      </div>
      <div className="card-title">{t.title}</div>
      <div className="card-goal">{t.goal}</div>
      {(t.experiments > 0 || t.cases > 0) && (
        <div className="card-run">
          {t.experiments > 0 && <span>▶ {t.experiments} bài học</span>}
          {t.cases > 0 && <span className="card-case">⚑ {t.cases} sự cố thật</span>}
        </div>
      )}
    </a>
  );
}
