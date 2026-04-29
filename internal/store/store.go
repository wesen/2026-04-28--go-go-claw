package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Run struct {
	ID           string     `json:"id"`
	InputDBPath  string     `json:"input_db_path"`
	OutputDBPath string     `json:"output_db_path"`
	SessionPath  string     `json:"session_path,omitempty"`
	AgentImage   string     `json:"agent_image"`
	Status       string     `json:"status"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	Error        string     `json:"error,omitempty"`
}

type Event struct {
	ID          int64           `json:"id"`
	RunID       string          `json:"run_id"`
	TS          time.Time       `json:"ts"`
	Level       string          `json:"level"`
	Type        string          `json:"type"`
	Message     string          `json:"message"`
	PayloadJSON json.RawMessage `json:"payload,omitempty"`
}

type Message struct {
	ID             int64           `json:"id"`
	RunID          string          `json:"run_id"`
	SessionEntryID string          `json:"session_entry_id,omitempty"`
	ParentEntryID  string          `json:"parent_entry_id,omitempty"`
	TS             time.Time       `json:"ts"`
	Role           string          `json:"role"`
	Content        string          `json:"content"`
	RawJSON        json.RawMessage `json:"raw_json,omitempty"`
}

type RPCEvent struct {
	ID            int64           `json:"id"`
	RunID         string          `json:"run_id"`
	TS            time.Time       `json:"ts"`
	EventType     string          `json:"event_type"`
	CorrelationID string          `json:"correlation_id,omitempty"`
	RawJSON       json.RawMessage `json:"raw_json"`
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Init(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schemaSQL)
	return err
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS metadata (key TEXT PRIMARY KEY, value TEXT NOT NULL);
INSERT OR IGNORE INTO metadata(key, value) VALUES ('schema_name', 'claw_output'), ('schema_version', '1');
CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY,
  input_db_path TEXT NOT NULL,
  output_db_path TEXT NOT NULL,
  session_path TEXT,
  agent_image TEXT NOT NULL,
  status TEXT NOT NULL,
  started_at TEXT NOT NULL,
  finished_at TEXT,
  error TEXT
);
CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  level TEXT NOT NULL,
  type TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
CREATE TABLE IF NOT EXISTS messages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  session_entry_id TEXT,
  parent_entry_id TEXT,
  ts TEXT NOT NULL,
  role TEXT NOT NULL,
  content TEXT NOT NULL,
  raw_json TEXT,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
CREATE INDEX IF NOT EXISTS idx_events_run_id_ts ON events(run_id, ts);
CREATE INDEX IF NOT EXISTS idx_messages_run_id_ts ON messages(run_id, ts);
CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_run_entry ON messages(run_id, session_entry_id) WHERE session_entry_id IS NOT NULL;
CREATE TABLE IF NOT EXISTS rpc_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  event_type TEXT NOT NULL,
  correlation_id TEXT,
  raw_json TEXT NOT NULL,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
CREATE INDEX IF NOT EXISTS idx_rpc_events_run_id_id ON rpc_events(run_id, id);
CREATE INDEX IF NOT EXISTS idx_rpc_events_run_id_type ON rpc_events(run_id, event_type);
`

func (s *Store) InsertRun(ctx context.Context, r Run) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO runs(id,input_db_path,output_db_path,session_path,agent_image,status,started_at,error) VALUES(?,?,?,?,?,?,?,?)`, r.ID, r.InputDBPath, r.OutputDBPath, r.SessionPath, r.AgentImage, r.Status, r.StartedAt.Format(time.RFC3339Nano), r.Error)
	return err
}

func (s *Store) UpdateRun(ctx context.Context, id, status, sessionPath, errMsg string, finished bool) error {
	var finishedAt any
	if finished {
		finishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE runs SET status=?, session_path=COALESCE(NULLIF(?, ''), session_path), finished_at=COALESCE(?, finished_at), error=? WHERE id=?`, status, sessionPath, finishedAt, errMsg, id)
	return err
}

func (s *Store) GetRun(ctx context.Context, id string) (*Run, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,input_db_path,output_db_path,COALESCE(session_path,''),agent_image,status,started_at,COALESCE(finished_at,''),COALESCE(error,'') FROM runs WHERE id=?`, id)
	return scanRun(row)
}

func (s *Store) ListRuns(ctx context.Context, limit int) ([]Run, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,input_db_path,output_db_path,COALESCE(session_path,''),agent_image,status,started_at,COALESCE(finished_at,''),COALESCE(error,'') FROM runs ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var runs []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, *r)
	}
	return runs, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanRun(row rowScanner) (*Run, error) {
	var r Run
	var started, finished string
	if err := row.Scan(&r.ID, &r.InputDBPath, &r.OutputDBPath, &r.SessionPath, &r.AgentImage, &r.Status, &started, &finished, &r.Error); err != nil {
		return nil, err
	}
	r.StartedAt, _ = time.Parse(time.RFC3339Nano, started)
	if finished != "" {
		t, _ := time.Parse(time.RFC3339Nano, finished)
		r.FinishedAt = &t
	}
	return &r, nil
}

func (s *Store) AddEvent(ctx context.Context, runID, level, typ, message string, payload any) error {
	b, _ := json.Marshal(payload)
	_, err := s.db.ExecContext(ctx, `INSERT INTO events(run_id,ts,level,type,message,payload_json) VALUES(?,?,?,?,?,?)`, runID, time.Now().UTC().Format(time.RFC3339Nano), level, typ, message, string(b))
	return err
}

func (s *Store) AddMessage(ctx context.Context, m Message) error {
	if m.TS.IsZero() {
		m.TS = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO messages(run_id,session_entry_id,parent_entry_id,ts,role,content,raw_json) VALUES(?,?,?,?,?,?,?)`, m.RunID, nullable(m.SessionEntryID), nullable(m.ParentEntryID), m.TS.Format(time.RFC3339Nano), m.Role, m.Content, string(m.RawJSON))
	return err
}

func nullable(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func (s *Store) ListEvents(ctx context.Context, runID string, afterID int64, limit int) ([]Event, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,run_id,ts,level,type,message,COALESCE(payload_json,'{}') FROM events WHERE run_id=? AND id>? ORDER BY id ASC LIMIT ?`, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var ts, payload string
		if err := rows.Scan(&e.ID, &e.RunID, &ts, &e.Level, &e.Type, &e.Message, &payload); err != nil {
			return nil, err
		}
		e.TS, _ = time.Parse(time.RFC3339Nano, ts)
		e.PayloadJSON = json.RawMessage(payload)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) ListMessages(ctx context.Context, runID string, afterID int64, limit int) ([]Message, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,run_id,COALESCE(session_entry_id,''),COALESCE(parent_entry_id,''),ts,role,content,COALESCE(raw_json,'{}') FROM messages WHERE run_id=? AND id>? ORDER BY id ASC LIMIT ?`, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		var ts, raw string
		if err := rows.Scan(&m.ID, &m.RunID, &m.SessionEntryID, &m.ParentEntryID, &ts, &m.Role, &m.Content, &raw); err != nil {
			return nil, err
		}
		m.TS, _ = time.Parse(time.RFC3339Nano, ts)
		m.RawJSON = json.RawMessage(raw)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) AddRPCEvent(ctx context.Context, e RPCEvent) error {
	if e.TS.IsZero() {
		e.TS = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO rpc_events(run_id,ts,event_type,correlation_id,raw_json) VALUES(?,?,?,?,?)`, e.RunID, e.TS.Format(time.RFC3339Nano), e.EventType, nullable(e.CorrelationID), string(e.RawJSON))
	return err
}

func (s *Store) ListRPCEvents(ctx context.Context, runID string, afterID int64, limit int) ([]RPCEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,run_id,ts,event_type,COALESCE(correlation_id,''),raw_json FROM rpc_events WHERE run_id=? AND id>? ORDER BY id ASC LIMIT ?`, runID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RPCEvent
	for rows.Next() {
		var e RPCEvent
		var ts, raw string
		if err := rows.Scan(&e.ID, &e.RunID, &ts, &e.EventType, &e.CorrelationID, &raw); err != nil {
			return nil, err
		}
		e.TS, _ = time.Parse(time.RFC3339Nano, ts)
		e.RawJSON = json.RawMessage(raw)
		out = append(out, e)
	}
	return out, rows.Err()
}

func ValidateInput(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("input DB has no tables")
	}
	return nil
}
