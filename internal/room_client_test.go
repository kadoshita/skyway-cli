package internal_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kadoshita/skyway-cli/internal"
)

// jsonrpcReq captures just the fields we assert on so we don't have to model
// the full JSON-RPC envelope.
type jsonrpcReq struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// newTestServer returns an httptest.Server that echoes a given jsonrpc.Result
// while recording the last request for assertions.
func newTestServer(t *testing.T, result any) (*httptest.Server, *jsonrpcReq) {
	t.Helper()
	var seen jsonrpcReq
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &seen)
		resp := map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result":  result,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(s.Close)
	return s, &seen
}

func TestCreateRoom(t *testing.T) {
	srv, seen := newTestServer(t, internal.CreateRoomResult{
		Room: internal.Room{Id: "room-id-1", Name: "lesson"},
	})

	room, err := internal.CreateRoom("lesson", "meta", "admin-token", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Id != "room-id-1" || room.Name != "lesson" {
		t.Errorf("unexpected room returned: %+v", room)
	}
	if seen.Method != "createRoom" {
		t.Errorf("expected method createRoom, got %s", seen.Method)
	}
	if !strings.Contains(string(seen.Params), `"name":"lesson"`) {
		t.Errorf("expected params to include name=lesson, got %s", string(seen.Params))
	}
}

func TestFindRoom(t *testing.T) {
	srv, seen := newTestServer(t, internal.FindRoomResult{
		Room: internal.Room{Id: "room-id-1", Name: "lesson"},
	})

	room, err := internal.FindRoom("room-id-1", "", "admin-token", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Id != "room-id-1" {
		t.Errorf("unexpected room returned: %+v", room)
	}
	if seen.Method != "findRoom" {
		t.Errorf("expected method findRoom, got %s", seen.Method)
	}
}

func TestFindOrCreateRoom(t *testing.T) {
	srv, seen := newTestServer(t, internal.CreateRoomResult{
		Room: internal.Room{Id: "room-id-1", Name: "lesson"},
	})

	room, err := internal.FindOrCreateRoom("lesson", "meta", "admin-token", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.Id != "room-id-1" {
		t.Errorf("unexpected room returned: %+v", room)
	}
	if seen.Method != "findOrCreateRoom" {
		t.Errorf("expected method findOrCreateRoom, got %s", seen.Method)
	}
}

func TestCloseRoom(t *testing.T) {
	srv, seen := newTestServer(t, map[string]any{})

	if err := internal.CloseRoom("room-id-1", "admin-token", srv.URL); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seen.Method != "closeRoom" {
		t.Errorf("expected method closeRoom, got %s", seen.Method)
	}
	if !strings.Contains(string(seen.Params), `"id":"room-id-1"`) {
		t.Errorf("expected params to include id, got %s", string(seen.Params))
	}
}

func TestRemoveMember(t *testing.T) {
	srv, seen := newTestServer(t, map[string]any{})

	if err := internal.RemoveMember("room-id-1", "member-id-1", "admin-token", srv.URL); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seen.Method != "removeMember" {
		t.Errorf("expected method removeMember, got %s", seen.Method)
	}
	if !strings.Contains(string(seen.Params), `"roomId":"room-id-1"`) {
		t.Errorf("expected roomId in params, got %s", string(seen.Params))
	}
	if !strings.Contains(string(seen.Params), `"memberId":"member-id-1"`) {
		t.Errorf("expected memberId in params, got %s", string(seen.Params))
	}
}
