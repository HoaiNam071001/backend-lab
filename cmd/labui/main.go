// Command labui là server của giao diện thí nghiệm.
//
//	make ui                 # http://127.0.0.1:8080 (giao diện đã nhúng)
//	make dev                # server Go + vite dev ở http://localhost:5173
//
// Chạy từ gốc repo để đọc được docs/ và topics/.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HoaiNam071001/backend-lab/internal/lab"
	_ "github.com/HoaiNam071001/backend-lab/internal/labdb" // đăng ký probe postgres
	"github.com/HoaiNam071001/backend-lab/internal/topics"
	"github.com/HoaiNam071001/backend-lab/web"

	// Mỗi chủ đề có experiment thì import ở đây (blank import để chạy init()).
	_ "github.com/HoaiNam071001/backend-lab/topics/01-pool-exhaustion"
	_ "github.com/HoaiNam071001/backend-lab/topics/02-explain-analyze-index"
	_ "github.com/HoaiNam071001/backend-lab/topics/03-n-plus-one"
	_ "github.com/HoaiNam071001/backend-lab/topics/04-cursor-pagination"
	_ "github.com/HoaiNam071001/backend-lab/topics/05-isolation-levels"
	_ "github.com/HoaiNam071001/backend-lab/topics/06-deadlock"
	_ "github.com/HoaiNam071001/backend-lab/topics/07-mvcc-vacuum"
	_ "github.com/HoaiNam071001/backend-lab/topics/08-hot-row"
	_ "github.com/HoaiNam071001/backend-lab/topics/09-skip-locked-queue"
	_ "github.com/HoaiNam071001/backend-lab/topics/10-zero-downtime-migration"
	_ "github.com/HoaiNam071001/backend-lab/topics/11-partitioning-archiving"
	_ "github.com/HoaiNam071001/backend-lab/topics/12-race-condition"
	_ "github.com/HoaiNam071001/backend-lab/topics/13-pessimistic-vs-optimistic"
	_ "github.com/HoaiNam071001/backend-lab/topics/14-worker-pool-backpressure"
	_ "github.com/HoaiNam071001/backend-lab/topics/15-goroutine-leak"
	_ "github.com/HoaiNam071001/backend-lab/topics/16-context-propagation"
	_ "github.com/HoaiNam071001/backend-lab/topics/17-sync-primitives"
	_ "github.com/HoaiNam071001/backend-lab/topics/18-go-memory-model"
	_ "github.com/HoaiNam071001/backend-lab/topics/19-idempotency-key"
	_ "github.com/HoaiNam071001/backend-lab/topics/20-retry-backoff-jitter"
	_ "github.com/HoaiNam071001/backend-lab/topics/21-timeout-circuit-breaker"
	_ "github.com/HoaiNam071001/backend-lab/topics/22-distributed-rate-limiter"
	_ "github.com/HoaiNam071001/backend-lab/topics/23-outbox-pattern"
	_ "github.com/HoaiNam071001/backend-lab/topics/24-inbox-idempotent-consumer"
	_ "github.com/HoaiNam071001/backend-lab/topics/25-saga"
	_ "github.com/HoaiNam071001/backend-lab/topics/26-two-phase-commit"
	_ "github.com/HoaiNam071001/backend-lab/topics/27-distributed-lock"
	_ "github.com/HoaiNam071001/backend-lab/topics/28-reconciliation"
	_ "github.com/HoaiNam071001/backend-lab/topics/29-kafka-ordering-partitioning"
	_ "github.com/HoaiNam071001/backend-lab/topics/30-exactly-once"
	_ "github.com/HoaiNam071001/backend-lab/topics/31-cache-stampede"
	_ "github.com/HoaiNam071001/backend-lab/topics/32-cache-invalidation"
	_ "github.com/HoaiNam071001/backend-lab/topics/33-cache-penetration-bloom"
	_ "github.com/HoaiNam071001/backend-lab/topics/34-load-testing-k6"
	_ "github.com/HoaiNam071001/backend-lab/topics/35-pprof-profiling"
	_ "github.com/HoaiNam071001/backend-lab/topics/36-gc-allocation"
	_ "github.com/HoaiNam071001/backend-lab/topics/37-double-entry-ledger"
	_ "github.com/HoaiNam071001/backend-lab/topics/38-event-sourcing-cqrs"
	_ "github.com/HoaiNam071001/backend-lab/topics/39-multi-tenancy"
	_ "github.com/HoaiNam071001/backend-lab/topics/40-sharding-consistent-hashing"
	_ "github.com/HoaiNam071001/backend-lab/topics/41-read-replica-lag"
	_ "github.com/HoaiNam071001/backend-lab/topics/42-api-evolution"
	_ "github.com/HoaiNam071001/backend-lab/topics/43-tracing-otel"
	_ "github.com/HoaiNam071001/backend-lab/topics/44-request-signing-replay"
	_ "github.com/HoaiNam071001/backend-lab/topics/45-token-revocation"
	_ "github.com/HoaiNam071001/backend-lab/topics/46-envelope-encryption"
	_ "github.com/HoaiNam071001/backend-lab/topics/47-audit-log"
	_ "github.com/HoaiNam071001/backend-lab/topics/48-xid-wraparound"
	_ "github.com/HoaiNam071001/backend-lab/topics/49-backup-restore-pitr"
	_ "github.com/HoaiNam071001/backend-lab/topics/50-failover-split-brain"
	_ "github.com/HoaiNam071001/backend-lab/topics/51-safe-config-rollout"
	_ "github.com/HoaiNam071001/backend-lab/topics/52-request-coalescing"
	_ "github.com/HoaiNam071001/backend-lab/topics/53-stale-writer-generation"
	_ "github.com/HoaiNam071001/backend-lab/topics/54-load-shedding"
	_ "github.com/HoaiNam071001/backend-lab/topics/55-independent-observability"
)

const runTimeout = 90 * time.Second

type server struct {
	root  string
	runMu sync.Mutex // chỉ chạy một thí nghiệm một lúc để số đo không nhiễu nhau
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "địa chỉ lắng nghe")
	root := flag.String("root", ".", "gốc repo (nơi có docs/ và topics/)")
	flag.Parse()

	if _, err := os.Stat(filepath.Join(*root, "docs", "topics.txt")); err != nil {
		log.Fatalf("không thấy docs/topics.txt dưới %q: chạy từ gốc repo hoặc dùng -root", *root)
	}
	s := &server{root: *root}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/env", s.handleEnv)
	mux.HandleFunc("GET /api/topics", s.handleTopics)
	mux.HandleFunc("GET /api/topics/{id}", s.handleTopic)
	mux.HandleFunc("GET /api/run", s.handleRun)
	mux.HandleFunc("GET /api/cases", s.handleCases)
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, topics.Tags) })
	mux.Handle("/", spa())

	log.Printf("labui: http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// ---------- /api/env ----------

type probeStatus struct {
	Name  string `json:"name"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func (s *server) handleEnv(w http.ResponseWriter, r *http.Request) {
	var out []probeStatus
	for _, name := range lab.ProbeNames() {
		st := probeStatus{Name: name, OK: true}
		if err := lab.Probe(r.Context(), name); err != nil {
			st.OK, st.Error = false, err.Error()
		}
		out = append(out, st)
	}
	writeJSON(w, 200, map[string]any{"probes": out})
}

// ---------- /api/topics ----------

type topicSummary struct {
	ID          string   `json:"id"`
	Slug        string   `json:"slug"`
	Group       string   `json:"group"`
	GroupTitle  string   `json:"groupTitle"`
	Level       string   `json:"level"`
	Title       string   `json:"title"`
	Goal        string   `json:"goal"`
	Status      string   `json:"status"`
	Prepared    bool     `json:"prepared"`
	Tags        []string `json:"tags"`
	Docker      bool     `json:"docker"`
	Experiments int      `json:"experiments"`
	Cases       int      `json:"cases"`
}

func summarize(t topics.Topic, experiments, cases int) topicSummary {
	return topicSummary{
		ID: t.ID, Slug: t.Slug, Group: t.Group, GroupTitle: topics.GroupTitle[t.Group],
		Level: t.Level, Title: t.Title, Goal: t.Goal, Status: t.Status, Prepared: t.Prepared,
		Tags: t.Tags, Docker: t.NeedsDocker(), Experiments: experiments, Cases: cases,
	}
}

func (s *server) handleTopics(w http.ResponseWriter, r *http.Request) {
	list, err := topics.Load(s.root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	counts := lab.CountByTopic()
	cases, err := topics.LoadCases(s.root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	out := make([]topicSummary, 0, len(list))
	for _, t := range list {
		out = append(out, summarize(t, counts[t.ID], len(topics.CasesFor(cases, t.ID))))
	}
	writeJSON(w, 200, out)
}

// ---------- /api/cases ----------

func (s *server) handleCases(w http.ResponseWriter, r *http.Request) {
	cases, err := topics.LoadCases(s.root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if cases == nil {
		cases = []topics.Case{}
	}
	writeJSON(w, 200, cases)
}

// ---------- /api/topics/{id} ----------

type experimentView struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Badge       string        `json:"badge,omitempty"`
	Description string        `json:"description"`
	Params      []lab.Param   `json:"params"`
	Variants    []lab.Variant `json:"variants"`
	Lesson      *lab.Lesson   `json:"lesson,omitempty"`
	Available   bool          `json:"available"`
	Unavailable string        `json:"unavailable,omitempty"`
}

func (s *server) handleTopic(w http.ResponseWriter, r *http.Request) {
	list, err := topics.Load(s.root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	t, ok := topics.Find(list, r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "không có chủ đề này")
		return
	}
	readFile := func(name string) string {
		b, err := os.ReadFile(filepath.Join(s.root, t.Dir(), name))
		if err != nil {
			return ""
		}
		return string(b)
	}
	readme := topics.StripMarks(readFile("README.md"))
	allCases, err := topics.LoadCases(s.root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	cases := topics.CasesFor(allCases, t.ID)

	// Các bài trong một chủ đề thường cần cùng một dịch vụ: kiểm tra mỗi dịch vụ một lần cho cả trang.
	probed := map[string]error{}
	probe := func(ctx context.Context, name string) error {
		err, ok := probed[name]
		if !ok {
			err = lab.Probe(ctx, name)
			probed[name] = err
		}
		return err
	}

	exps := []experimentView{}
	for _, e := range lab.ByTopic(t.ID) {
		v := experimentView{ID: e.ID, Title: e.Title, Badge: e.Badge, Description: e.Description, Params: e.Params, Variants: e.Variants, Lesson: e.Lesson, Available: true}
		for _, need := range e.Needs {
			if err := probe(r.Context(), need); err != nil {
				v.Available = false
				v.Unavailable = fmt.Sprintf("Cần %s: %v. Chạy `make up` rồi tải lại trang.", need, err)
				break
			}
		}
		exps = append(exps, v)
	}
	writeJSON(w, 200, map[string]any{
		"topic":       summarize(t, len(exps), len(cases)),
		"cases":       cases,
		"readme":      readme,
		"notes":       readFile("NOTES.md"),
		"experiments": exps,
	})
}

// ---------- /api/run (SSE) ----------

func (s *server) handleRun(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	e, ok := lab.Get(q.Get("topic"), q.Get("exp"))
	if !ok {
		writeErr(w, 404, "không có experiment này")
		return
	}
	variant := q.Get("variant")
	if !e.HasVariant(variant) {
		writeErr(w, 400, "variant không hợp lệ")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "server không hỗ trợ streaming")
		return
	}
	if !s.runMu.TryLock() {
		writeErr(w, http.StatusConflict, "đang có một thí nghiệm khác chạy, đợi nó xong rồi thử lại")
		return
	}
	defer s.runMu.Unlock()

	params := e.ResolveParams(func(key string) (int, bool) {
		raw := q.Get("p." + key)
		if raw == "" {
			return 0, false
		}
		n, err := strconv.Atoi(raw)
		return n, err == nil
	})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	em := lab.NewEmitter(func(ev lab.Event) {
		b, _ := json.Marshal(ev)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	})

	ctx, cancel := context.WithTimeout(r.Context(), runTimeout)
	defer cancel()

	for _, need := range e.Needs {
		if err := lab.Probe(ctx, need); err != nil {
			em.Error(fmt.Errorf("thiếu phụ thuộc %s: %w", need, err))
			em.Done()
			return
		}
	}

	res, err := runSafely(ctx, e, variant, params, em)
	switch {
	case err != nil && errors.Is(err, context.DeadlineExceeded):
		em.Error(fmt.Errorf("quá %s, đã hủy", runTimeout))
	case err != nil:
		em.Error(err)
	default:
		em.Result(res)
	}
	em.Done()
}

// runSafely biến panic trong experiment thành lỗi để server không sập.
func runSafely(ctx context.Context, e *lab.Experiment, variant string, params map[string]int, em *lab.Emitter) (res lab.Result, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return e.Run(ctx, variant, params, em)
}

// ---------- giao diện tĩnh ----------

func spa() http.Handler {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		log.Fatal(err)
	}
	files := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(sub, "index.html"); err != nil {
			http.Error(w, "Giao diện chưa được build. Chạy `make web-build`, hoặc `make dev` để dùng vite dev.", http.StatusServiceUnavailable)
			return
		}
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			files.ServeHTTP(w, r)
			return
		}
		if _, err := fs.Stat(sub, p); err != nil {
			r.URL.Path = "/" // SPA fallback
		}
		files.ServeHTTP(w, r)
	})
}
