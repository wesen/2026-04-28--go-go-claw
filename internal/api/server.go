package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
)

type Server struct {
	runtime      *runtime.Service
	dashboard    *dashboard.Service
	materializer *presets.Materializer
}

type Option func(*Server)

func WithDashboard(d *dashboard.Service) Option {
	return func(s *Server) { s.dashboard = d }
}

func WithPresetMaterializer(m *presets.Materializer) Option {
	return func(s *Server) { s.materializer = m }
}

func New(rt *runtime.Service, opts ...Option) *Server {
	s := &Server{runtime: rt}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "default_output_db": s.runtime.DefaultOutputDB})
	})
	mux.HandleFunc("GET /", s.ui)
	mux.HandleFunc("GET /app.js", s.js)
	mux.HandleFunc("POST /api/dashboard/sessions", s.createDashboardSession)
	mux.HandleFunc("GET /api/dashboard/sessions/{id}", s.getDashboardSession)
	mux.HandleFunc("POST /api/dashboard/sessions/{id}/stop", s.stopDashboardSession)
	mux.HandleFunc("POST /api/dashboard/sessions/{id}/abort", s.abortDashboardSession)
	mux.HandleFunc("GET /api/dashboard/ws", s.dashboardWS)
	mux.HandleFunc("GET /api/dashboard/presets", s.listPresets)
	mux.HandleFunc("GET /api/dashboard/presets/{presetId}", s.getPreset)
	mux.HandleFunc("POST /api/dashboard/presets/{presetId}/preview", s.previewPreset)
	mux.HandleFunc("POST /api/dashboard/presets/{presetId}/start", s.startPreset)
	mux.HandleFunc("POST /v1/runs", s.startRun)
	mux.HandleFunc("GET /v1/runs", s.listRuns)
	mux.HandleFunc("GET /v1/runs/{id}", s.getRun)
	mux.HandleFunc("GET /v1/runs/{id}/events", s.events)
	mux.HandleFunc("GET /v1/runs/{id}/messages", s.messages)
	mux.HandleFunc("GET /v1/runs/{id}/rpc-events", s.rpcEvents)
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

func (s *Server) outputDB(r *http.Request) string {
	return s.runtime.ResolveOutputDB(r.URL.Query().Get("output_db"))
}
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
	st, err := runtime.OpenStore(s.outputDB(r))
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
	writeJSON(w, 200, map[string]any{"runs": runs, "default_output_db": s.runtime.DefaultOutputDB})
}
func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	st, err := runtime.OpenStore(s.outputDB(r))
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
	st, err := runtime.OpenStore(s.outputDB(r))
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
	st, err := runtime.OpenStore(s.outputDB(r))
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
func (s *Server) rpcEvents(w http.ResponseWriter, r *http.Request) {
	st, err := runtime.OpenStore(s.outputDB(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	defer st.Close()
	rows, err := st.ListRPCEvents(r.Context(), r.PathValue("id"), after(r), limit(r))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"rpc_events": rows})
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

const indexHTML = `<!doctype html><html><head><meta charset="utf-8"><title>Claw Agent Dashboard</title><style>body{font-family:system-ui;margin:2rem;background:#0f172a;color:#e2e8f0}input,textarea,button{font:inherit;padding:.5rem;margin:.25rem}textarea{width:100%;height:7rem}section{margin:1rem 0;padding:1rem;background:#111827;border-radius:8px}.event{color:#93c5fd}.msg{white-space:pre-wrap;border-left:3px solid #22c55e;padding:.5rem;margin:.5rem}.role{font-weight:700;color:#fbbf24}.run{cursor:pointer;padding:.25rem}.run:hover{background:#1f2937}</style></head><body><h1>Claw Agent Dashboard</h1><p>Server uses a default output DB, so you usually only choose an input DB and prompt.</p><section><h2>Start run</h2><label>Input DB <input id="input" size="70" placeholder="tmp/input.db"></label><br><label>Output DB override <input id="db" size="70" placeholder="default: .claw-runs/claw-output.db"></label><textarea id="prompt">Use bash to inspect /data/input.db and summarize what you found.</textarea><br><button id="newrun">Start Dockerized pi run</button> <button id="refresh">Refresh runs</button><div id="status"></div></section><section><h2>Runs</h2><div id="runs"></div></section><section><h2>Events</h2><div id="events"></div></section><section><h2>Messages / streamed stdout</h2><div id="messages"></div></section><script src="/app.js"></script></body></html>`

const appJS = `let currentRun='',lastEvent=0,lastMsg=0,timer=null;function el(id){return document.getElementById(id)}function qs(){const db=el('db').value;return db?'?output_db='+encodeURIComponent(db):''}async function refreshRuns(){let r=await fetch('/v1/runs'+qs()).then(r=>r.json());el('runs').innerHTML='';(r.runs||[]).forEach(x=>{let d=document.createElement('div');d.className='run';d.textContent=x.id+' '+x.status+' '+x.started_at;d.onclick=()=>selectRun(x.id);el('runs').appendChild(d)});if(r.default_output_db&&!el('db').placeholder.includes(r.default_output_db))el('db').placeholder='default: '+r.default_output_db}async function startRun(){let body={input_db_path:el('input').value,prompt:el('prompt').value};if(el('db').value)body.output_db_path=el('db').value;let r=await fetch('/v1/runs',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}).then(r=>r.json());if(r.error){el('status').textContent=r.error;return}el('status').textContent='started '+r.id+' output '+r.output_db_path;selectRun(r.id);refreshRuns()}function selectRun(id){currentRun=id;lastEvent=0;lastMsg=0;el('events').innerHTML='';el('messages').innerHTML='';clearInterval(timer);poll();timer=setInterval(poll,1000)}async function poll(){if(!currentRun)return;let suffix=qs();suffix+=(suffix?'&':'?')+'after_id='+lastEvent;let e=await fetch('/v1/runs/'+currentRun+'/events'+suffix).then(r=>r.json());(e.events||[]).forEach(x=>{lastEvent=x.id;let d=document.createElement('div');d.className='event';d.textContent='['+x.ts+'] '+x.level+' '+x.type+': '+x.message;el('events').appendChild(d)});let msuffix=qs();msuffix+=(msuffix?'&':'?')+'after_id='+lastMsg;let m=await fetch('/v1/runs/'+currentRun+'/messages'+msuffix).then(r=>r.json());(m.messages||[]).forEach(x=>{lastMsg=x.id;let d=document.createElement('div');d.className='msg';d.innerHTML='<span class="role">'+x.role+'</span><br>'+escapeHtml(x.content);el('messages').appendChild(d)})}function escapeHtml(s){return (s||'').replace(/[&<>]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]))}el('newrun').onclick=startRun;el('refresh').onclick=refreshRuns;refreshRuns();`
