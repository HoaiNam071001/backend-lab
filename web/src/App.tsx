import { useEffect, useState } from "react";
import { fetchEnv, type ProbeStatus } from "./api";
import TopicList from "./TopicList";
import TopicView from "./TopicView";
import CaseList from "./CaseList";
import { useTheme, type Theme } from "./theme";

const themes: { key: Theme; icon: string; label: string }[] = [
  { key: "light", icon: "☀", label: "Sáng" },
  { key: "system", icon: "◐", label: "Theo hệ thống" },
  { key: "dark", icon: "☾", label: "Tối" },
];

// Định tuyến bằng hash: #/ là danh sách, #/topic/12 là một chủ đề.
function useRoute(): string {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const onChange = () => setHash(window.location.hash);
    window.addEventListener("hashchange", onChange);
    return () => window.removeEventListener("hashchange", onChange);
  }, []);
  return hash.replace(/^#/, "") || "/";
}

export default function App() {
  const route = useRoute();
  const [probes, setProbes] = useState<ProbeStatus[]>([]);
  const [theme, setTheme] = useTheme();

  useEffect(() => {
    fetchEnv()
      .then((e) => setProbes(e.probes))
      .catch(() => setProbes([]));
  }, [route]);

  // #/topic/12, #/topic/12/shared-counter, #/topic/12/shared-counter/3 (bước 3)
  const m = route.match(/^\/topic\/([^/]+)(?:\/([^/]+))?(?:\/(\d+))?/);
  const down = probes.filter((p) => !p.ok);

  return (
    <div className="app">
      <header className="topbar">
        <a className="brand" href="#/">
          backend-lab
        </a>
        <span className="tagline">Tái hiện vấn đề, sửa, đo</span>
        <a className="navlink" href="#/">
          Chủ đề
        </a>
        <a className="navlink" href="#/cases">
          Sự cố thật
        </a>
        <span className="spacer" />
        {probes.map((p) => (
          <span key={p.name} className={`pill ${p.ok ? "pill-ok" : "pill-bad"}`} title={p.error}>
            {p.name}: {p.ok ? "sẵn sàng" : "chưa chạy"}
          </span>
        ))}
        <div className="seg theme-switch" role="group" aria-label="Giao diện">
          {themes.map((t) => (
            <button
              key={t.key}
              className={theme === t.key ? "active" : ""}
              onClick={() => setTheme(t.key)}
              title={t.label}
              aria-label={t.label}
              aria-pressed={theme === t.key}
            >
              {t.icon}
            </button>
          ))}
        </div>
      </header>
      {/* Ở trang chủ đề, chỉ thí nghiệm nào cần Postgres mới báo, nên không hiện dải cảnh báo chung. */}
      {down.length > 0 && !m && (
        <div className="banner">
          {down.map((p) => p.name).join(", ")} chưa kết nối được. Chạy <code>make up</code> rồi tải lại trang. Các thí nghiệm
          cần nó sẽ bị khóa.
        </div>
      )}
      <main>{m ? <TopicView id={m[1]} expId={m[2]} step={m[3] ? Number(m[3]) - 1 : 0} /> : route.startsWith("/cases") ? <CaseList /> : <TopicList />}</main>
    </div>
  );
}
