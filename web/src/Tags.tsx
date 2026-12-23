import { useEffect, useState } from "react";
import { fetchTags, type TagInfo } from "./api";

let cache: Promise<TagInfo[]> | null = null;

// useTagInfo tải danh sách tag một lần cho cả trang.
export function useTagInfo(): TagInfo[] {
  const [tags, setTags] = useState<TagInfo[]>([]);
  useEffect(() => {
    cache ??= fetchTags().catch(() => []);
    cache.then(setTags);
  }, []);
  return tags;
}

// PreparedBadge đánh dấu chủ đề đã soạn sẵn bài học. Khác với trạng thái học (Chưa làm, Đang học, Xong).
export function PreparedBadge() {
  return (
    <span className="badge badge-prepared" title="Đã soạn sẵn bài học, thí nghiệm và số đo">
      📘 Đã soạn
    </span>
  );
}

// TagChips hiện các tag của một chủ đề, thêm 🐳 nếu cần Docker.
export function TagChips({ tags, docker, info }: { tags: string[]; docker: boolean; info: TagInfo[] }) {
  return (
    <span className="tags">
      {docker && (
        <span className="tag-chip tag-docker" title="Cần chạy dịch vụ bằng Docker (make up)">
          🐳
        </span>
      )}
      {tags.map((t) => {
        const i = info.find((x) => x.key === t);
        return (
          <span key={t} className={`tag-chip tag-${t}`} title={i?.help}>
            {i?.label ?? t}
          </span>
        );
      })}
    </span>
  );
}
