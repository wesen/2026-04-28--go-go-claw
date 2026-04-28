package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
)

type Server struct{ runtime *runtime.Service }

func New(rt *runtime.Service) *Server { return &Server{runtime: rt} }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]any{"ok": true}) })
	mux.HandleFunc("GET /", s.ui)
	mux.HandleFunc("GET /app.js", s.js)
	mux.HandleFunc("POST /v1/runs", s.startRun)
	mux.HandleFunc("GET /v1/runs", s.listRuns)
	mux.HandleFunc("GET /v1/runs/{id}", s.getRun)
	mux.HandleFunc("GET /v1/runs/{id}/events", s.events)
	mux.HandleFunc("GET /v1/runs/{id}/messages", s.messages)
	return mux
}

func (s *Server) startRun(w http.ResponseWriter, r *http.Request) {
	var req runtime.StartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, err)
		return
	}
	run, err := s.runtime.StartRun(r.Context(), req)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	writeJSON(w, 202, run)
}

func outputDB(r *http.Request) string { return r.URL.Query().Get("output_db") }
func limit(r *http.Request) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if n == 0 {
		n = 200
	}
	return n
}
func after(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.URL.Query().Get("after_id"), 10, 64)
	return n
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	db := outputDB(r)
	if db == "" {
		writeErrText(w, 400, "output_db query parameter is required")
		return
	}
	st, err := runtime.OpenStore(db)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	defer st.Close()
	runs, err := st.ListRuns(r.Context(), limit(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"runs": runs})
}
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	db := outputDB(r)
	if db == "" {
		writeErrText(w, 400, "output_db query parameter is required")
		return
	}
	st, err := runtime.OpenStore(db)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	defer st.Close()
	run, err := st.GetRun(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, 404, err)
		return
	}
	writeJSON(w, 200, run)
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	db := outputDB(r)
	if db == "" {
		writeErrText(w, 400, "output_db query parameter is required")
		return
	}
	st, err := runtime.OpenStore(db)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	defer st.Close()
	rows, err := st.ListEvents(r.Context(), r.PathValue("id"), after(r), limit(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"events": rows})
}
func (s *Server) messages(w http.ResponseWriter, r *http.Request) {
	db := outputDB(r)
	if db == "" {
		writeErrText(w, 400, "output_db query parameter is required")
		return
	}
	st, err := runtime.OpenStore(db)
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	defer st.Close()
	rows, err := st.ListMessages(r.Context(), r.PathValue("id"), after(r), limit(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"messages": rows})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, err error) { writeErrText(w, code, err.Error()) }
func writeErrText(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func (s *Server) ui(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}
func (s *Server) js(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(appJS))
}

const indexHTML = `<!doctype html><html><head><meta charset="utf-8"><title>Claw Agent Dashboard</title><style>body{font-family:system-ui;margin:2rem;background:#0f172a;color:#e2e8f0}input,button{font:inherit;padding:.5rem}section{margin:1rem 0;padding:1rem;background:#111827;border-radius:8px}.event{color:#93c5fd}.msg{white-space:pre-wrap;border-left:3px solid #22c55e;padding:.5rem;margin:.5rem}.role{font-weight:700;color:#fbbf24}</style></head><body><h1>Claw Agent Dashboard</h1><p>Polls a run's events and messages from the output SQLite DB through the Go API.</p><label>Output DB <input id="db" size="70" placeholder="./tmp/output.db"></label> <label>Run ID <input id="run" size="30"></label> <button id="start">Start polling</button><section><h2>Events</h2><div id="events"></div></section><section><h2>Messages</h2><div id="messages"></div></section><script src="/app.js"></script></body></html>`

const appJS = `let lastEvent=0,lastMsg=0,timer=null;function el(id){return document.getElementById(id)}async function poll(){const db=encodeURIComponent(el('db').value),run=el('run').value;if(!db||!run)return;let e=await fetch('/v1/runs/'+run+'/events?output_db='+db+'&after_id='+lastEvent).then(r=>r.json());(e.events||[]).forEach(x=>{lastEvent=x.id;let d=document.createElement('div');d.className='event';d.textContent='['+x.ts+'] '+x.level+' '+x.type+': '+x.message;el('events').appendChild(d)});let m=await fetch('/v1/runs/'+run+'/messages?output_db='+db+'&after_id='+lastMsg).then(r=>r.json());(m.messages||[]).forEach(x=>{lastMsg=x.id;let d=document.createElement('div');d.className='msg';d.innerHTML='<span class="role">'+x.role+'</span><br>'+escapeHtml(x.content);el('messages').appendChild(d)})}function escapeHtml(s){return s.replace(/[&<>]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]))}el('start').onclick=()=>{clearInterval(timer);poll();timer=setInterval(poll,1500)};`

var _ = strings.Builder{}
