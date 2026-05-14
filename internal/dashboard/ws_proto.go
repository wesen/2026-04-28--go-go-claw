package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"

	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

var protoWSMarshalOptions = protojson.MarshalOptions{EmitUnpopulated: false, UseProtoNames: false}

type protoWSSnapshotProvider interface {
	Snapshot(ctx context.Context, sid sessionstream.SessionId) (sessionstream.Snapshot, error)
}

type protoWSServer struct {
	snapshots protoWSSnapshotProvider
	upgrader  websocket.Upgrader
	nextID    uint64

	mu        sync.RWMutex
	conns     map[sessionstream.ConnectionId]*protoWSConn
	bySession map[sessionstream.SessionId]map[sessionstream.ConnectionId]struct{}
}

type protoWSConn struct {
	id     sessionstream.ConnectionId
	ws     *websocket.Conn
	send   chan []byte
	close  sync.Once
	closed atomic.Bool

	mu   sync.RWMutex
	subs map[sessionstream.SessionId]struct{}
}

var _ http.Handler = (*protoWSServer)(nil)
var _ sessionstream.UIFanout = (*protoWSServer)(nil)

func newProtoWSServer(snapshots protoWSSnapshotProvider) (*protoWSServer, error) {
	if snapshots == nil {
		return nil, fmt.Errorf("snapshot provider is nil")
	}
	return &protoWSServer{
		snapshots: snapshots,
		upgrader:  websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }},
		conns:     map[sessionstream.ConnectionId]*protoWSConn{},
		bySession: map[sessionstream.SessionId]map[sessionstream.ConnectionId]struct{}{},
	}, nil
}

func (s *protoWSServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	cid := sessionstream.ConnectionId(fmt.Sprintf("conn-%d", atomic.AddUint64(&s.nextID, 1)))
	c := &protoWSConn{id: cid, ws: conn, send: make(chan []byte, 128), subs: map[sessionstream.SessionId]struct{}{}}

	s.mu.Lock()
	s.conns[cid] = c
	s.mu.Unlock()
	log.Printf("dashboard ws: connected connection_id=%s remote=%s", cid, r.RemoteAddr)

	go s.writeLoop(c)
	_ = s.sendFrame(c, serverFrame("hello", map[string]any{"connectionId": string(cid)}))
	s.readLoop(r.Context(), c)
	s.closeConnection(c)
}

func (s *protoWSServer) PublishUI(_ context.Context, sid sessionstream.SessionId, ord uint64, events []sessionstream.UIEvent) error {
	if len(events) == 0 {
		return nil
	}
	conns := s.connectionsForSession(sid)
	log.Printf("dashboard ws: publish ui session_id=%s ordinal=%d events=%d subscribers=%d", sid, ord, len(events), len(conns))
	for _, c := range conns {
		for _, event := range events {
			payload, err := protoAnyJSON(event.Payload)
			if err != nil {
				s.closeConnection(c)
				continue
			}
			frame := serverFrame("uiEvent", map[string]any{
				"sessionId":    string(sid),
				"eventOrdinal": fmt.Sprintf("%d", ord),
				"name":         event.Name,
				"payload":      payload,
			})
			if err := s.sendFrame(c, frame); err != nil {
				s.closeConnection(c)
				continue
			}
		}
	}
	return nil
}

func (s *protoWSServer) readLoop(ctx context.Context, c *protoWSConn) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		_, raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		var frame map[string]any
		if err := json.Unmarshal(raw, &frame); err != nil {
			_ = s.sendFrame(c, serverFrame("error", map[string]any{"code": "bad_client_frame", "message": err.Error()}))
			continue
		}
		if err := s.handleClientFrame(ctx, c, frame); err != nil {
			_ = s.sendFrame(c, serverFrame("error", map[string]any{"code": "protocol_error", "message": err.Error()}))
		}
	}
}

func (s *protoWSServer) handleClientFrame(ctx context.Context, c *protoWSConn, frame map[string]any) error {
	switch {
	case frame["ping"] != nil:
		ping := asMap(frame["ping"])
		return s.sendFrame(c, serverFrame("pong", map[string]any{"nonce": stringValue(ping["nonce"])}))
	case frame["pong"] != nil:
		return nil
	case frame["subscribe"] != nil:
		sub := asMap(frame["subscribe"])
		sid := sessionstream.SessionId(stringValue(sub["sessionId"]))
		if sid == "" {
			return fmt.Errorf("subscribe missing session id")
		}
		since := ordinalValue(sub["sinceSnapshotOrdinal"])
		snap, err := s.snapshots.Snapshot(ctx, sid)
		if err != nil {
			return fmt.Errorf("load snapshot for %q: %w", sid, err)
		}
		if err := s.sendFrame(c, snapshotFrame(sid, snap)); err != nil {
			return err
		}
		c.mu.Lock()
		c.subs[sid] = struct{}{}
		c.mu.Unlock()
		s.mu.Lock()
		set := s.bySession[sid]
		if set == nil {
			set = map[sessionstream.ConnectionId]struct{}{}
			s.bySession[sid] = set
		}
		set[c.id] = struct{}{}
		s.mu.Unlock()
		log.Printf("dashboard ws: subscribed connection_id=%s session_id=%s since=%d snapshot_ordinal=%d entities=%d", c.id, sid, since, snap.Ordinal, len(snap.Entities))
		return s.sendFrame(c, serverFrame("subscribed", map[string]any{"sessionId": string(sid), "sinceSnapshotOrdinal": fmt.Sprintf("%d", since)}))
	case frame["unsubscribe"] != nil:
		unsub := asMap(frame["unsubscribe"])
		sid := sessionstream.SessionId(stringValue(unsub["sessionId"]))
		if sid == "" {
			return fmt.Errorf("unsubscribe missing session id")
		}
		s.removeSubscription(c, sid)
		return s.sendFrame(c, serverFrame("unsubscribed", map[string]any{"sessionId": string(sid)}))
	default:
		return fmt.Errorf("unknown client frame")
	}
}

func (s *protoWSServer) writeLoop(c *protoWSConn) {
	for msg := range c.send {
		if err := c.ws.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
}

func (s *protoWSServer) closeConnection(c *protoWSConn) {
	if c == nil {
		return
	}
	c.close.Do(func() {
		c.mu.Lock()
		subs := make([]sessionstream.SessionId, 0, len(c.subs))
		for sid := range c.subs {
			subs = append(subs, sid)
		}
		c.subs = map[sessionstream.SessionId]struct{}{}
		c.mu.Unlock()

		s.mu.Lock()
		delete(s.conns, c.id)
		for _, sid := range subs {
			delete(s.bySession[sid], c.id)
			if len(s.bySession[sid]) == 0 {
				delete(s.bySession, sid)
			}
		}
		s.mu.Unlock()

		c.closed.Store(true)
		close(c.send)
		_ = c.ws.Close()
		log.Printf("dashboard ws: disconnected connection_id=%s subscriptions=%d", c.id, len(subs))
	})
}

func (s *protoWSServer) sendFrame(c *protoWSConn, frame map[string]any) (err error) {
	if c == nil {
		return fmt.Errorf("connection is nil")
	}
	if c.closed.Load() {
		return fmt.Errorf("connection %s is closed", c.id)
	}
	body, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("connection %s is closed", c.id)
		}
	}()
	select {
	case c.send <- body:
		return nil
	default:
		return fmt.Errorf("connection %s send buffer full", c.id)
	}
}

func (s *protoWSServer) connectionsForSession(sid sessionstream.SessionId) []*protoWSConn {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set := s.bySession[sid]
	if len(set) == 0 {
		return nil
	}
	ids := make([]string, 0, len(set))
	byID := map[string]sessionstream.ConnectionId{}
	for cid := range set {
		id := string(cid)
		ids = append(ids, id)
		byID[id] = cid
	}
	sort.Strings(ids)
	out := make([]*protoWSConn, 0, len(ids))
	for _, id := range ids {
		if conn := s.conns[byID[id]]; conn != nil {
			out = append(out, conn)
		}
	}
	return out
}

func (s *protoWSServer) removeSubscription(c *protoWSConn, sid sessionstream.SessionId) {
	if c == nil || sid == "" {
		return
	}
	c.mu.Lock()
	delete(c.subs, sid)
	c.mu.Unlock()
	s.mu.Lock()
	delete(s.bySession[sid], c.id)
	if len(s.bySession[sid]) == 0 {
		delete(s.bySession, sid)
	}
	s.mu.Unlock()
}

func snapshotFrame(sid sessionstream.SessionId, snap sessionstream.Snapshot) map[string]any {
	entities := make([]any, 0, len(snap.Entities))
	for _, entity := range snap.Entities {
		entities = append(entities, map[string]any{
			"kind":             entity.Kind,
			"id":               entity.Id,
			"createdOrdinal":   "0",
			"lastEventOrdinal": "0",
			"tombstone":        entity.Tombstone,
			"payload":          mustProtoAnyJSON(entity.Payload),
		})
	}
	return serverFrame("snapshot", map[string]any{
		"sessionId":       string(sid),
		"snapshotOrdinal": fmt.Sprintf("%d", snap.Ordinal),
		"entities":        entities,
	})
}

func serverFrame(name string, payload map[string]any) map[string]any {
	if payload == nil {
		payload = map[string]any{}
	}
	return map[string]any{name: payload}
}

func protoAnyJSON(msg proto.Message) (map[string]any, error) {
	if msg == nil {
		return nil, nil
	}
	packed, err := anypb.New(msg)
	if err != nil {
		return nil, err
	}
	body, err := protoWSMarshalOptions.Marshal(packed)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func mustProtoAnyJSON(msg proto.Message) map[string]any {
	payload, err := protoAnyJSON(msg)
	if err != nil {
		return map[string]any{"@type": "type.googleapis.com/google.protobuf.StringValue", "value": err.Error()}
	}
	return payload
}

func asMap(value any) map[string]any {
	m, _ := value.(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func stringValue(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}

func ordinalValue(value any) uint64 {
	switch v := value.(type) {
	case string:
		n, _ := strconv.ParseUint(v, 10, 64)
		return n
	case float64:
		if v >= 0 {
			return uint64(v)
		}
	}
	return 0
}
