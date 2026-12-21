import { useEffect, useState } from "react";
import { marked } from "marked";
import { fetchTopic, type TopicDetail } from "./api";
import ExperimentPanel from "./ExperimentPanel";
import CaseCard from "./CaseCard";

type Tab = "lab" | "readme" | "cases" | "notes";

// Nội dung markdown lấy từ chính repo này, không phải từ người dùng ngoài.
function Markdown({ text, empty }: { text: string; empty: string }) {
  if (!text.trim()) return <p className="muted">{empty}</p>;
  return <div className="md" dangerouslySetInnerHTML={{ __html: marked.parse(text, { async: false }) as string }} />;
}

export default function TopicView({ id }: { id: string }) {
  const [detail, setDetail] = useState<TopicDetail | null>(null);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<Tab>("lab");

  useEffect(() => {
    setDetail(null);
    setError("");
    fetchTopic(id)
      .then((d) => {
        setDetail(d);
        setTab(d.experiments.length > 0 ? "lab" : "readme");
      })
      .catch((e: Error) => setError(e.message));
  }, [id]);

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
  return (
    <div className="page">
      <a href="#/">← Danh sách</a>
      <h1>
        <span className="card-id">{t.id}</span> {t.title}
      </h1>
      <p className="muted">
        {t.groupTitle} · {t.level} · {t.goal}
      </p>

      <div className="tabs">
        <button className={tab === "lab" ? "active" : ""} onClick={() => setTab("lab")}>
          Thí nghiệm ({detail.experiments.length})
        </button>
        <button className={tab === "readme" ? "active" : ""} onClick={() => setTab("readme")}>
          Đề bài
        </button>
        <button className={tab === "cases" ? "active" : ""} onClick={() => setTab("cases")}>
          Sự cố thật ({detail.cases.length})
        </button>
        <button className={tab === "notes" ? "active" : ""} onClick={() => setTab("notes")}>
          Ghi chú của bạn
        </button>
      </div>

      {tab === "lab" &&
        (detail.experiments.length === 0 ? (
          <p className="muted">
            Chủ đề này chưa có thí nghiệm trên giao diện. Viết <code>experiment.go</code> trong <code>topics/{t.id}-{t.slug}/</code>{" "}
            và gọi <code>lab.Register</code>, rồi import package đó trong <code>cmd/labui/main.go</code>.
          </p>
        ) : (
          detail.experiments.map((e) => <ExperimentPanel key={e.id} topic={t.id} exp={e} />)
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
