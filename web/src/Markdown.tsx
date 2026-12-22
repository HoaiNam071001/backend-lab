import { marked } from "marked";
import Timeline, { type TimelineSpec } from "./Timeline";

const timelineRe = /```timeline\s*\n([\s\S]*?)\n```/g;

// Nội dung markdown lấy từ chính repo này, không phải từ người dùng ngoài.
// Khối ```timeline chứa JSON được thay bằng hoạt hình tương tác.
export default function Markdown({ text, empty }: { text?: string; empty?: string }) {
  if (!text?.trim()) return empty ? <p className="muted">{empty}</p> : null;

  const parts: ({ md: string } | { spec: TimelineSpec } | { error: string })[] = [];
  let last = 0;
  for (const m of text.matchAll(timelineRe)) {
    parts.push({ md: text.slice(last, m.index) });
    try {
      parts.push({ spec: JSON.parse(m[1]) as TimelineSpec });
    } catch (e) {
      parts.push({ error: `Khối timeline không đọc được: ${String(e)}` });
    }
    last = m.index! + m[0].length;
  }
  parts.push({ md: text.slice(last) });

  return (
    <div className="md">
      {parts.map((p, i) =>
        "spec" in p ? (
          <Timeline key={i} spec={p.spec} />
        ) : "error" in p ? (
          <p key={i} className="error">
            {p.error}
          </p>
        ) : (
          p.md.trim() && <div key={i} dangerouslySetInnerHTML={{ __html: marked.parse(p.md, { async: false }) as string }} />
        ),
      )}
    </div>
  );
}
