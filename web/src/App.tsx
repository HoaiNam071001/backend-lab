import { useEffect, useState } from "react";
import { fetchEnv, type ProbeStatus } from "./api";
import TopicList from "./TopicList";
import TopicView from "./TopicView";
import CaseList from "./CaseList";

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

  useEffect(() => {
    fetchEnv()
      .then((e) => setProbes(e.probes))
      .catch(() => setProbes([]));
  }, [route]);

  const m = route.match(/^\/topic\/([^/]+)/);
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
      </header>
      {down.length > 0 && (
        <div className="banner">
          {down.map((p) => p.name).join(", ")} chưa kết nối được. Chạy <code>make up</code> rồi tải lại trang. Các thí nghiệm
          cần nó sẽ bị khóa.
        </div>
      )}
      <main>{m ? <TopicView id={m[1]} /> : route.startsWith("/cases") ? <CaseList /> : <TopicList />}</main>
    </div>
  );
}
