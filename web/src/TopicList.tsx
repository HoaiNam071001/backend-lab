import { useEffect, useMemo, useState } from "react";
import { fetchTopics, type TopicSummary } from "./api";
import { usePins } from "./pins";
import { PreparedBadge, TagChips, useTagInfo } from "./Tags";
import type { TagInfo } from "./api";

const statusLabel: Record<string, string> = { todo: "Chưa làm", doing: "Đang học", done: "Xong" };
type SortMode = "priority" | "group";
const SORT_KEY = "backend-lab:sort";
const TAG_KEY = "backend-lab:tag";
const PREP_KEY = "backend-lab:prepared";
type PrepFilter = "" | "yes" | "no";
// Bộ lọc: "" = tất cả, "no-docker" = không cần Docker, còn lại là một tag.
const NO_DOCKER = "no-docker";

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
  const [tag, setTag] = useState(() => localStorage.getItem(TAG_KEY) ?? "");
  const [prep, setPrep] = useState<PrepFilter>(() => {
    const v = localStorage.getItem(PREP_KEY);
    return v === "yes" || v === "no" ? v : "";
  });
  const pins = usePins();
  const tagInfo = useTagInfo();

  useEffect(() => localStorage.setItem(TAG_KEY, tag), [tag]);
  useEffect(() => localStorage.setItem(PREP_KEY, prep), [prep]);
  useEffect(() => {
    fetchTopics().then(setTopics).catch((e: Error) => setError(e.message));
  }, []);
  useEffect(() => localStorage.setItem(SORT_KEY, sort), [sort]);

  const sections = useMemo(() => {
    const list = (topics ?? []).filter(
      (t) =>
        (!onlyRunnable || t.experiments > 0) &&
        (prep === "" || t.prepared === (prep === "yes")) &&
        (tag === "" || (tag === NO_DOCKER ? !t.docker : t.tags.includes(tag))),
    );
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
  }, [topics, onlyRunnable, sort, tag, prep, pins.list]); // eslint-disable-line react-hooks/exhaustive-deps

  if (error) return <p className="error page">Không tải được danh sách: {error}</p>;
  if (!topics) return <p className="muted page">Đang tải...</p>;

  const done = topics.filter((t) => t.status === "done").length;
  const doingN = topics.filter((t) => t.status === "doing").length;
  const preparedN = topics.filter((t) => t.prepared).length;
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
            {done}/{topics.length} xong · {doingN} đang học · {preparedN} đã soạn bài · {pins.list.length} đã ghim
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

      <PreparedFilter topics={topics} value={prep} onChange={setPrep} />
      <TagFilter topics={topics} info={tagInfo} value={tag} onChange={setTag} />

      {sections.length === 0 && <p className="muted">Không có chủ đề nào khớp bộ lọc.</p>}
      {sections.map((s) => (
        <section key={s.key} className={`group group-${s.key}`}>
          <h2>
            {s.title} <span className="group-count">{s.items.length}</span>
            {s.hint && <span className="group-hint">{s.hint}</span>}
          </h2>
          <div className="cards">
            {s.items.map((t) => (
              <TopicCard key={t.id} t={t} info={tagInfo} pinned={pins.has(t.id)} onPin={() => pins.toggle(t.id)} />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}

function PreparedFilter({
  topics,
  value,
  onChange,
}: {
  topics: TopicSummary[];
  value: PrepFilter;
  onChange: (v: PrepFilter) => void;
}) {
  const n = topics.filter((t) => t.prepared).length;
  const opts: { key: PrepFilter; label: string; count: number; help: string }[] = [
    { key: "", label: "Tất cả", count: topics.length, help: "" },
    { key: "yes", label: "📘 Đã soạn", count: n, help: "Có sẵn bài học, thí nghiệm và số đo, mở ra học được ngay" },
    { key: "no", label: "Chưa soạn", count: topics.length - n, help: "Chưa có bài học hoàn chỉnh" },
  ];
  return (
    <div className="tag-filter" role="group" aria-label="Lọc theo bài soạn">
      <span className="muted small">Lọc theo bài soạn:</span>
      {opts.map((o) => (
        <button
          key={o.key || "all"}
          className={`filter-chip ${o.key === "yes" ? "tag-prepared" : ""} ${value === o.key ? "active" : ""}`}
          onClick={() => onChange(o.key)}
          title={o.help}
          aria-pressed={value === o.key}
        >
          {o.label} <span className="filter-count">{o.count}</span>
        </button>
      ))}
    </div>
  );
}

function TagFilter({
  topics,
  info,
  value,
  onChange,
}: {
  topics: TopicSummary[];
  info: TagInfo[];
  value: string;
  onChange: (v: string) => void;
}) {
  const opts = [
    { key: "", label: "Tất cả", count: topics.length, help: "" },
    { key: NO_DOCKER, label: "Không cần Docker", count: topics.filter((t) => !t.docker).length, help: "Học ngay, không cần make up" },
    ...info.map((i) => ({
      key: i.key,
      label: i.label,
      count: topics.filter((t) => t.tags.includes(i.key)).length,
      help: i.help,
    })),
  ].filter((o) => o.count > 0);
  return (
    <div className="tag-filter" role="group" aria-label="Lọc theo tag">
      <span className="muted small">Lọc theo thứ cần để chạy:</span>
      {opts.map((o) => (
        <button
          key={o.key || "all"}
          className={`filter-chip ${o.key ? `tag-${o.key}` : ""} ${value === o.key ? "active" : ""}`}
          onClick={() => onChange(o.key)}
          title={o.help}
          aria-pressed={value === o.key}
        >
          {o.key === NO_DOCKER ? "✓ " : ""}
          {o.label} <span className="filter-count">{o.count}</span>
        </button>
      ))}
    </div>
  );
}

function TopicCard({ t, info, pinned, onPin }: { t: TopicSummary; info: TagInfo[]; pinned: boolean; onPin: () => void }) {
  return (
    <a className={`card status-card-${t.status} ${pinned ? "card-pinned" : ""}`} href={`#/topic/${t.id}`}>
      <div className="card-top">
        <span className="card-id">{t.id}</span>
        <span className={`badge level-${t.level}`}>{t.level}</span>
        <span className={`badge status-${t.status}`}>{statusLabel[t.status] ?? t.status}</span>
        {t.prepared && <PreparedBadge />}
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
      <TagChips tags={t.tags} docker={t.docker} info={info} />
      {(t.experiments > 0 || t.cases > 0) && (
        <div className="card-run">
          {t.experiments > 0 && <span>▶ {t.experiments} bài học</span>}
          {t.cases > 0 && <span className="card-case">⚑ {t.cases} sự cố thật</span>}
        </div>
      )}
    </a>
  );
}
