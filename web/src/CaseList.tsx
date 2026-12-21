import { useEffect, useState } from "react";
import { fetchCases, type Case } from "./api";
import CaseCard from "./CaseCard";

export default function CaseList() {
  const [cases, setCases] = useState<Case[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    fetchCases().then(setCases).catch((e: Error) => setError(e.message));
  }, []);

  if (error) return <p className="error page">Không tải được: {error}</p>;
  if (!cases) return <p className="muted page">Đang tải...</p>;

  const sorted = [...cases].sort((a, b) => b.year.localeCompare(a.year));
  return (
    <div className="page">
      <a href="#/">← Danh sách chủ đề</a>
      <h1>Sự cố thật</h1>
      <p className="muted">
        {cases.length} postmortem đã công bố, mỗi cái gắn với chủ đề trong lab. Đọc bản gốc trước, rồi làm bài tập tái hiện thu
        nhỏ. Thêm sự cố trong <code>docs/cases.txt</code>.
      </p>
      {sorted.map((c) => (
        <CaseCard key={c.id} c={c} showTopics />
      ))}
    </div>
  );
}
