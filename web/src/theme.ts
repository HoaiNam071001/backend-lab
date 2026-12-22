import { useEffect, useState } from "react";

// Giao diện sáng/tối. "system" = theo cài đặt của máy (không đặt data-theme, CSS tự đọc prefers-color-scheme).
export type Theme = "system" | "light" | "dark";
const KEY = "backend-lab:theme";

export function readTheme(): Theme {
  const v = localStorage.getItem(KEY);
  return v === "light" || v === "dark" ? v : "system";
}

export function applyTheme(t: Theme) {
  if (t === "system") document.documentElement.removeAttribute("data-theme");
  else document.documentElement.setAttribute("data-theme", t);
}

export function useTheme() {
  const [theme, setTheme] = useState<Theme>(readTheme);
  useEffect(() => {
    applyTheme(theme);
    if (theme === "system") localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, theme);
  }, [theme]);
  return [theme, setTheme] as const;
}
