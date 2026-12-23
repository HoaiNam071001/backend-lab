import { useEffect, useState } from "react";
import { fetchTopic, type TopicDetail } from "./api";
import Lesson from "./Lesson";
import Markdown from "./Markdown";
import CaseCard from "./CaseCard";
import { usePins } from "./pins";
import { PreparedBadge, TagChips, useTagInfo } from "./Tags";

type Tab = "lab" | "readme" | "cases" | "notes";

const statusLabel: Record<string, string> = { todo: "Chưa làm", doing: "Đang học", done: "Xong" };

export default function TopicView({ id, expId, step }: { id: string; expId?: string; step: number }) {
  const [detail, setDetail] = useState<TopicDetail | null>(null);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<Tab>("lab");
  const [expIdx, setExpIdx] = useState(0);
  const pins = usePins();
  const tagInfo = useTagInfo();

  useEffect(() => {
    setDetail(null);
    setError("");
    fetchTopic(id)
      .then((d) => {
        setDetail(d);
        setExpIdx(Math.max(0, d.experiments.findIndex((e) => e.id === expId)));
        setTab(d.experiments.length > 0 ? "lab" : "readme");
      })
      .catch((e: Error) => setError(e.message));
  }, [id]); // eslint-disable-line react-hooks/exhaustive-deps

  if (error) {
    return (
      <div className="page">
        <a href="#/">← Danh sách</a>
        <p className="error">{error}</p>
      </div>
    );
  }
  if (!detail) return <p className="muted page">Đang tải...</p>;

  const t = detail.topic;
  const exps = detail.experiments;
  const pinned = pins.has(t.id);
  const tabs: { key: Tab; icon: string; label: string; count?: number }[] = [
    { key: "lab", icon: "▶", label: "Bài học", count: exps.length || undefined },
    { key: "readme", icon: "☰", label: "Đề bài" },
    { key: "cases", icon: "⚑", label: "Sự cố thật", count: detail.cases.length },
    { key: "notes", icon: "✎", label: "Ghi chú của bạn" },
  ];

  return (
    <div className="page">
      <a href="#/" className="back">
        ← Danh sách chủ đề
      </a>
      <header className="topic-head">
        <div className="topic-title">
          <span className="topic-id">{t.id}</span>
          <h1>{t.title}</h1>
          <button
            className={`pin-btn ${pinned ? "on" : ""}`}
            onClick={() => pins.toggle(t.id)}
            title={pinned ? "Bỏ ghim" : "Ghim lên đầu danh sách"}
          >
            📌 {pinned ? "Đã ghim" : "Ghim"}
          </button>
        </div>
        <div className="topic-meta">
          <span className="badge">{t.groupTitle}</span>
          <span className={`badge level-${t.level}`}>{t.level}</span>
          <span className={`badge status-${t.status}`}>{statusLabel[t.status] ?? t.status}</span>
          {t.prepared && <PreparedBadge />}
          <TagChips tags={t.tags} docker={t.docker} info={tagInfo} />
          <span className="muted">{t.goal}</span>
        </div>
      </header>

      <nav className="seg" role="tablist">
        {tabs.map((x) => (
          <button
            key={x.key}
            role="tab"
            aria-selected={tab === x.key}
            className={tab === x.key ? "active" : ""}
            onClick={() => setTab(x.key)}
          >
            <span className="seg-icon">{x.icon}</span>
            {x.label}
            {x.count !== undefined && <span className="seg-count">{x.count}</span>}
          </button>
        ))}
      </nav>

      {tab === "lab" &&
        (exps.length === 0 ? (
          <p className="muted">
            Chủ đề này chưa có bài học trên giao diện. Viết <code>experiment.go</code> trong <code>topics/{t.id}-{t.slug}/</code>{" "}
            và gọi <code>lab.Register</code>, rồi import package đó trong <code>cmd/labui/main.go</code>.
          </p>
        ) : (
          <>
            {exps.length > 1 && (
              <div className="path">
                {exps.map((e, k) => (
                  <button key={e.id} className={`path-card ${k === expIdx ? "active" : ""}`} onClick={() => setExpIdx(k)}>
                    <span className="path-num">{k + 1}</span>
                    <span className="path-text">
                      {e.badge && <span className="path-badge">{e.badge}</span>}
                      <span className="path-title">{e.title}</span>
                    </span>
                  </button>
                ))}
              </div>
            )}
            {/* key để đổi bài học thì bắt đầu lại từ bước 1, không giữ kết quả cũ */}
            <Lesson
              key={exps[expIdx].id}
              topic={t.id}
              exp={exps[expIdx]}
              initialStep={exps[expIdx].id === expId ? step : 0}
              next={
                expIdx < exps.length - 1
                  ? { title: exps[expIdx + 1].title, go: () => setExpIdx(expIdx + 1) }
                  : undefined
              }
            />
          </>
        ))}
      {tab === "readme" && <Markdown text={detail.readme} empty="README trống." />}
      {tab === "notes" && <Markdown text={detail.notes} empty="NOTES.md trống." />}
      {tab === "cases" &&
        (detail.cases.length === 0 ? (
          <p className="muted">
            Chưa gắn sự cố nào. Tìm trong <a href="https://github.com/danluu/post-mortems">danluu/post-mortems</a> rồi thêm vào{" "}
            <code>docs/cases.txt</code>.
          </p>
        ) : (
          detail.cases.map((c) => <CaseCard key={c.id} c={c} />)
        ))}
    </div>
  );
}
