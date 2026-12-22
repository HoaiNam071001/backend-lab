import { useCallback, useEffect, useState } from "react";

// Chủ đề đã ghim, lưu trong localStorage của trình duyệt (chỉ là sở thích hiển thị, không ghi vào repo).
const KEY = "backend-lab:pinned";
const EVENT = "backend-lab:pins";

function load(): string[] {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? "[]");
    return Array.isArray(v) ? v.filter((x) => typeof x === "string") : [];
  } catch {
    return [];
  }
}

export function usePins() {
  const [pins, setPins] = useState<string[]>(load);

  // Đồng bộ giữa các component trong trang và giữa các tab trình duyệt.
  useEffect(() => {
    const sync = () => setPins(load());
    window.addEventListener(EVENT, sync);
    window.addEventListener("storage", sync);
    return () => {
      window.removeEventListener(EVENT, sync);
      window.removeEventListener("storage", sync);
    };
  }, []);

  const toggle = useCallback((id: string) => {
    const cur = load();
    const next = cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id];
    localStorage.setItem(KEY, JSON.stringify(next));
    window.dispatchEvent(new Event(EVENT));
  }, []);

  return { list: pins, has: (id: string) => pins.includes(id), toggle };
}
