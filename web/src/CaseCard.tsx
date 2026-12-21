import type { Case } from "./api";

// Một sự cố thật: link postmortem gốc, tóm tắt, bài tập tái hiện, chủ đề liên quan.
export default function CaseCard({ c, showTopics }: { c: Case; showTopics?: boolean }) {
  return (
    <article className="case" id={`case-${c.id}`}>
      <div className="case-head">
        <span className="badge">{c.year}</span>
        <strong>{c.company}</strong>
        <span>{c.title}</span>
      </div>
      <p>{c.summary}</p>
      <p className="case-ex">
        <strong>Bài tập tái hiện:</strong> {c.exercise}
      </p>
      <div className="case-foot">
        <a href={c.url} target="_blank" rel="noreferrer noopener">
          Đọc postmortem gốc ↗
        </a>
        {showTopics && (
          <span className="case-topics">
            Chủ đề:{" "}
            {c.topics.map((t) => (
              <a key={t} href={`#/topic/${t}`} className="chip">
                {t}
              </a>
            ))}
          </span>
        )}
      </div>
    </article>
  );
}
