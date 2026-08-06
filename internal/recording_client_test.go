package internal_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kadoshita/skyway-cli/internal"
)

// newRecordingServer stands in for the Recording REST API. Records the last
// request path so tests can assert channels/rooms scope selection.
func newRecordingServer(t *testing.T, status int, respBody any) (*httptest.Server, *[]string) {
	t.Helper()
	paths := &[]string{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*paths = append(*paths, r.URL.Path)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(respBody)
	}))
	t.Cleanup(s.Close)
	return s, paths
}

func TestCreateSessionScopesChannel(t *testing.T) {
	srv, paths := newRecordingServer(t, 201, internal.CreateRecordingSessionResponse{Id: "sess-1"})
	_, err := internal.CreateSession("ch-1", "pub-1", "video", internal.RecordingOutputService{Service: "AMAZON_S3", Bucket: "b"}, "tok", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*paths) != 1 || !strings.HasPrefix((*paths)[0], "/channels/ch-1/sessions") {
		t.Errorf("expected path prefix /channels/ch-1/sessions, got %v", *paths)
	}
}

func TestCreateSessionForRoomScopesRoom(t *testing.T) {
	srv, paths := newRecordingServer(t, 201, internal.CreateRecordingSessionResponse{Id: "sess-1"})
	_, err := internal.CreateSessionForRoom("room-1", "pub-1", "video", internal.RecordingOutputService{Service: "AMAZON_S3", Bucket: "b"}, "tok", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*paths) != 1 || !strings.HasPrefix((*paths)[0], "/rooms/room-1/sessions") {
		t.Errorf("expected path prefix /rooms/room-1/sessions, got %v", *paths)
	}
}

func TestGetSessionForRoom(t *testing.T) {
	srv, paths := newRecordingServer(t, 200, internal.GetRecordingSessionResponse{Id: "sess-1"})
	_, err := internal.GetSessionForRoom("room-1", "sess-1", "tok", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*paths) != 1 || (*paths)[0] != "/rooms/room-1/sessions/sess-1" {
		t.Errorf("expected /rooms/room-1/sessions/sess-1, got %v", *paths)
	}
}

func TestDeleteSessionForRoom(t *testing.T) {
	srv, paths := newRecordingServer(t, 200, internal.GetRecordingSessionResponse{Id: "sess-1"})
	_, err := internal.DeleteSessionForRoom("room-1", "sess-1", "tok", srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(*paths) != 1 || (*paths)[0] != "/rooms/room-1/sessions/sess-1" {
		t.Errorf("expected /rooms/room-1/sessions/sess-1, got %v", *paths)
	}
}
