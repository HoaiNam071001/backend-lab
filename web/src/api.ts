export interface TopicSummary {
  id: string;
  slug: string;
  group: string;
  groupTitle: string;
  level: string;
  title: string;
  goal: string;
  status: "todo" | "doing" | "done" | string;
  prepared: boolean; // đã soạn sẵn bài học, không liên quan tới status
  tags: string[];
  docker: boolean; // cần dịch vụ chạy bằng Docker
  experiments: number;
  cases: number;
}

export interface Case {
  id: string;
  year: string;
  company: string;
  title: string;
  url: string;
  topics: string[];
  summary: string;
  exercise: string;
}

export interface Param {
  key: string;
  label: string;
  help?: string;
  default: number;
  min: number;
  max: number;
}

export interface Variant {
  id: string;
  label: string;
  kind: "naive" | "solution";
  help?: string;
  explain?: string; // markdown: code rút gọn và giải thích
}

export interface Lesson {
  problem: string;
  invariant?: string;
  compare?: string;
  takeaways?: string;
}

export interface ExperimentInfo {
  id: string;
  title: string;
  badge?: string;
  description: string;
  params: Param[];
  variants: Variant[];
  lesson?: Lesson;
  available: boolean;
  unavailable?: string;
}

export interface TopicDetail {
  topic: TopicSummary;
  readme: string;
  notes: string;
  experiments: ExperimentInfo[];
  cases: Case[];
}

export interface Metric {
  key: string;
  label: string;
  value: number;
  unit?: string;
  bad?: boolean;
}

export interface Result {
  ok: boolean;
  summary: string;
  metrics: Metric[];
}

export interface LabEvent {
  type: "log" | "result" | "error" | "done";
  atMs: number;
  level?: "info" | "warn";
  msg?: string;
  result?: Result;
}

export interface ProbeStatus {
  name: string;
  ok: boolean;
  error?: string;
}

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url);
  if (!res.ok) {
    let msg = res.statusText;
    try {
      msg = (await res.json()).error ?? msg;
    } catch {
      /* giữ statusText */
    }
    throw new Error(msg);
  }
  return res.json() as Promise<T>;
}

export const fetchTopics = () => getJSON<TopicSummary[]>("/api/topics");
export const fetchTopic = (id: string) => getJSON<TopicDetail>(`/api/topics/${encodeURIComponent(id)}`);
export const fetchCases = () => getJSON<Case[]>("/api/cases");
export interface TagInfo {
  key: string;
  label: string;
  docker: boolean;
  help: string;
}

export const fetchTags = () => getJSON<TagInfo[]>("/api/tags");
export const fetchEnv = () => getJSON<{ probes: ProbeStatus[] }>("/api/env");

export interface RunHandle {
  cancel: () => void;
  finished: Promise<void>;
}

// Chạy một variant, nhận sự kiện qua SSE. Server dùng khóa nên 409 nghĩa là đang có thí nghiệm khác.
export function runExperiment(
  topic: string,
  exp: string,
  variant: string,
  params: Record<string, number>,
  onEvent: (ev: LabEvent) => void,
): RunHandle {
  const qs = new URLSearchParams({ topic, exp, variant });
  for (const [k, v] of Object.entries(params)) qs.set(`p.${k}`, String(v));

  const controller = new AbortController();
  const finished = (async () => {
    const res = await fetch(`/api/run?${qs}`, { signal: controller.signal });
    if (!res.ok || !res.body) {
      let msg = res.statusText;
      try {
        msg = (await res.json()).error ?? msg;
      } catch {
        /* giữ statusText */
      }
      onEvent({ type: "error", atMs: 0, msg });
      onEvent({ type: "done", atMs: 0 });
      return;
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx: number;
      while ((idx = buf.indexOf("\n\n")) >= 0) {
        const chunk = buf.slice(0, idx);
        buf = buf.slice(idx + 2);
        for (const line of chunk.split("\n")) {
          if (line.startsWith("data: ")) onEvent(JSON.parse(line.slice(6)) as LabEvent);
        }
      }
    }
  })().catch((err: unknown) => {
    if (controller.signal.aborted) return;
    onEvent({ type: "error", atMs: 0, msg: String(err) });
    onEvent({ type: "done", atMs: 0 });
  });

  return { cancel: () => controller.abort(), finished };
}
